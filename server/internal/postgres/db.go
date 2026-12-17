package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	migrate "github.com/rubenv/sql-migrate"
)

type contextKey struct{}

var txKey = contextKey{}

type DB struct {
	db *sqlx.DB
}

func NewDB(dsn string) (*DB, error) {
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, err
	}
	return &DB{db: db}, nil
}

func (d *DB) ext(ctx context.Context) sqlx.ExtContext {
	if tx, ok := ctx.Value(txKey).(*sqlx.Tx); ok {
		return tx
	}
	return d.db
}

func (d *DB) beginTx(ctx context.Context) (*sqlx.Tx, error) {
	return d.db.BeginTxx(ctx, nil)
}

func (d *DB) Close() error {
	return d.db.Close()
}

func (d *DB) Migrate(fs embed.FS) error {
	source := &migrate.EmbedFileSystemMigrationSource{FileSystem: fs, Root: "."}
	_, err := migrate.MigrationSet{TableName: "migrations"}.Exec(d.db.DB, "postgres", source, migrate.Up)
	return err
}

func formatQuery(query string, args []any) string {
	for i := len(args) - 1; i >= 0; i-- {
		query = strings.ReplaceAll(query, fmt.Sprintf("$%d", i+1), formatArg(args[i]))
	}
	return query
}

func formatArg(arg any) string {
	switch v := arg.(type) {
	case string, []byte:
		return "'****'"
	case *string:
		if v == nil {
			return "NULL"
		}
		return "'****'"
	default:
		return fmt.Sprintf("'%v'", arg)
	}
}

func (d *DB) GetContext(ctx context.Context, dest any, query string, args ...any) error {
	slog.DebugContext(ctx, "", "sql", formatQuery(query, args))
	return sqlx.GetContext(ctx, d.ext(ctx), dest, query, args...)
}

func (d *DB) SelectContext(ctx context.Context, dest any, query string, args ...any) error {
	slog.DebugContext(ctx, "", "sql", formatQuery(query, args))
	return sqlx.SelectContext(ctx, d.ext(ctx), dest, query, args...)
}

func (d *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	slog.DebugContext(ctx, "", "sql", formatQuery(query, args))
	return d.ext(ctx).ExecContext(ctx, query, args...)
}

func (d *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	slog.DebugContext(ctx, "", "sql", formatQuery(query, args))
	return d.ext(ctx).QueryContext(ctx, query, args...)
}

func (d *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	slog.DebugContext(ctx, "", "sql", formatQuery(query, args))
	if tx, ok := ctx.Value(txKey).(*sqlx.Tx); ok {
		return tx.QueryRowContext(ctx, query, args...)
	}
	return d.db.QueryRowContext(ctx, query, args...)
}

func (d *DB) NamedExecContext(ctx context.Context, query string, arg any) (sql.Result, error) {
	slog.DebugContext(ctx, "", "sql", query)
	if tx, ok := ctx.Value(txKey).(*sqlx.Tx); ok {
		return tx.NamedExecContext(ctx, query, arg)
	}
	return d.db.NamedExecContext(ctx, query, arg)
}

func (d *DB) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey).(*sqlx.Tx); ok {
		return fn(ctx)
	}
	tx, err := d.beginTx(ctx)
	if err != nil {
		return err
	}
	ctx = context.WithValue(ctx, txKey, tx)
	if err := fn(ctx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return errors.Join(err, rbErr)
		}
		return err
	}
	return tx.Commit()
}
