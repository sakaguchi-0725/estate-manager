package pgtest

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/migrations"
)

const (
	dbName = "app_test"
	dbUser = "test"
	dbPass = "test"
	image  = "postgres:17"
)

func Setup() (*postgres.DB, func()) {
	ctx := context.Background()

	ctr, err := tcpostgres.Run(ctx, image,
		tcpostgres.WithDatabase(dbName),
		tcpostgres.WithUsername(dbUser),
		tcpostgres.WithPassword(dbPass),
		tcpostgres.WithSQLDriver("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgtest: start container: %v\n", err)
		os.Exit(1)
	}

	connStr, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgtest: connection string: %v\n", err)
		terminate(ctx, ctr)
		os.Exit(1)
	}

	db, err := postgres.NewDB(connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pgtest: connect: %v\n", err)
		terminate(ctx, ctr)
		os.Exit(1)
	}

	if err := db.Migrate(migrations.FS); err != nil {
		fmt.Fprintf(os.Stderr, "pgtest: migrate: %v\n", err)
		terminate(ctx, ctr)
		os.Exit(1)
	}

	return db, func() {
		_ = db.Close()
		terminate(ctx, ctr)
	}
}

func terminate(ctx context.Context, ctr *tcpostgres.PostgresContainer) {
	if err := ctr.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "pgtest: terminate container: %v\n", err)
	}
}

func Cleanup(t *testing.T, db *postgres.DB) {
	t.Helper()
	t.Cleanup(func() {
		ctx := context.Background()

		var tables []string
		if err := db.SelectContext(ctx, &tables, `
			SELECT quote_ident(tablename)
			FROM pg_tables
			WHERE schemaname = 'public' AND tablename <> 'migrations'
		`); err != nil {
			t.Fatalf("pgtest: list tables: %v", err)
		}
		if len(tables) == 0 {
			return
		}

		if _, err := db.ExecContext(ctx,
			"TRUNCATE TABLE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE",
		); err != nil {
			t.Fatalf("pgtest: truncate: %v", err)
		}
	})
}
