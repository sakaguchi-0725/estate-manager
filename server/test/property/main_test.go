package property_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/featuretest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

const imageBaseURL = "https://example.com/images"

const password = "Passw0rd!"

var (
	db         *postgres.DB
	client     *apitest.Client
	userPool   = mock.NewCognito()
	agencyPool = mock.NewCognito()
	adminPool  = mock.NewCognito()
	storage    = mock.NewS3()
	baseTime   = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

func TestMain(m *testing.M) {
	var teardown func()
	db, teardown = pgtest.Setup()

	srv, err := apihttp.NewServer(apihttp.Config{})
	if err != nil {
		teardown()
		panic(err)
	}
	srv.Routes(&apihttp.Handlers{
		PropertyHandler: apihttp.NewPropertyHandler(property.New(db, storage, imageBaseURL)),
		AuthHandler: apihttp.NewAuthHandler(auth.New(db, auth.Providers{
			User:  userPool,
			Staff: agencyPool,
			Admin: adminPool,
		})),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, scenario(initializeSearchProperties), "search-properties.feature")
	featuretest.Run(t, scenario(initializeCreateProperty), "create-property.feature")
	featuretest.Run(t, scenario(initializeUpdateProperty), "update-property.feature")
	featuretest.Run(t, scenario(initializeTogglePropertyVisibility), "toggle-property-visibility.feature")
	featuretest.Run(t, scenario(initializeGetStoreProperties), "get-store-properties.feature")
	featuretest.Run(t, scenario(initializeGetProperty), "get-property.feature")
}

func scenario(initialize func(sc *godog.ScenarioContext)) func(sc *godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
			client.ClearCookies()
			userPool.Reset()
			agencyPool.Reset()
			adminPool.Reset()
			storage.Reset()
			return ctx, pgtest.Truncate(ctx, db)
		})
		initialize(sc)
	}
}

func insertStore(t require.TestingT) uuid.UUID {
	return fixture.InsertStore(t, db, "十三駅前店")
}

func insertStation(t require.TestingT, name string) int64 {
	return fixture.InsertStation(t, db, name)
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
	stations := make([]fixture.NearestStation, len(f.stations))
	for i, s := range f.stations {
		stations[i] = fixture.NearestStation{StationID: s.stationID, WalkMinutes: s.walkMinutes}
	}
	return fixture.InsertProperty(t, db, &fixture.Property{
		StoreID: f.storeID, Name: f.name, Rent: f.rent, Layout: f.layout, Published: f.published,
		Stations: stations, ImageKeys: f.imageKeys, CreatedAt: f.createdAt,
	})
}
