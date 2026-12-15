package property_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/featuretest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

const imageBaseURL = "https://example.com/images"

var (
	db     *postgres.DB
	client *apitest.Client
)

func TestMain(m *testing.M) {
	var teardown func()
	db, teardown = pgtest.Setup()

	srv, err := apihttp.NewServer("")
	if err != nil {
		teardown()
		panic(err)
	}
	srv.Routes(&apihttp.Handlers{
		PropertyHandler: apihttp.NewPropertyHandler(property.New(db, imageBaseURL)),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, initializeScenario, "search-properties.feature")
}

func initializeScenario(sc *godog.ScenarioContext) {
	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, pgtest.Truncate(ctx, db)
	})
	initializeSearchProperties(sc)
}

func insertStore(t require.TestingT) uuid.UUID {
	var id uuid.UUID
	err := db.GetContext(context.Background(), &id, `
		INSERT INTO stores (name, address, license_authority, license_renewal_count, license_number)
		VALUES ('十三駅前店', '大阪市淀川区十三本町1-1-1', 27, 1, 12345)
		RETURNING id`)
	require.NoError(t, err)
	return id
}

func insertStation(t require.TestingT, name string) int64 {
	var id int64
	err := db.GetContext(context.Background(), &id, `INSERT INTO stations (name) VALUES ($1) RETURNING id`, name)
	require.NoError(t, err)
	return id
}

type nearestStation struct {
	stationID   int64
	walkMinutes int
}

type propertyFixture struct {
	storeID   uuid.UUID
	name      string
	rent      int
	layout    string
	published bool
	stations  []nearestStation
	imageKeys []string
	createdAt time.Time
}

func insertProperty(t require.TestingT, f *propertyFixture) uuid.UUID {
	ctx := context.Background()

	var id uuid.UUID
	err := db.GetContext(ctx, &id, `
		INSERT INTO properties (store_id, name, address, rent, management_fee, deposit, key_money, layout, published, created_at)
		VALUES ($1, $2, '大阪市淀川区十三東1-1-1', $3, 5000, 80000, 80000, $4, $5, $6)
		RETURNING id`, f.storeID, f.name, f.rent, f.layout, f.published, f.createdAt)
	require.NoError(t, err)

	for _, s := range f.stations {
		_, err := db.ExecContext(ctx, `
			INSERT INTO property_stations (property_id, station_id, walk_minutes) VALUES ($1, $2, $3)`,
			id, s.stationID, s.walkMinutes)
		require.NoError(t, err)
	}
	for i, key := range f.imageKeys {
		_, err := db.ExecContext(ctx, `
			INSERT INTO property_images (property_id, storage_key, display_order) VALUES ($1, $2, $3)`,
			id, key, i+1)
		require.NoError(t, err)
	}
	return id
}
