package favorite_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	"github.com/sakaguchi-0725/estate-manager/server/internal/favorite"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/featuretest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

const (
	password     = "Passw0rd!"
	imageBaseURL = "https://example.com/images"
)

var (
	db         *postgres.DB
	client     *apitest.Client
	userPool   = mock.NewCognito()
	agencyPool = mock.NewCognito()
	adminPool  = mock.NewCognito()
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
		AuthHandler: apihttp.NewAuthHandler(auth.New(db, auth.Providers{
			User:  userPool,
			Staff: agencyPool,
			Admin: adminPool,
		})),
		FavoriteHandler: apihttp.NewFavoriteHandler(favorite.New(db, imageBaseURL)),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, scenario(initializeToggleFavorite), "toggle-favorite.feature")
	featuretest.Run(t, scenario(initializeGetFavorites), "get-favorites.feature")
}

func scenario(initialize func(sc *godog.ScenarioContext)) func(sc *godog.ScenarioContext) {
	return func(sc *godog.ScenarioContext) {
		sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
			client.ClearCookies()
			userPool.Reset()
			agencyPool.Reset()
			adminPool.Reset()
			return ctx, pgtest.Truncate(ctx, db)
		})
		initialize(sc)
	}
}

func insertUser(t require.TestingT) (uuid.UUID, uuid.UUID) {
	email := "user-" + uuid.NewString() + "@example.com"
	sub := userPool.AddAccount(email, password, mock.AccountOptions{})
	id := fixture.InsertUser(t, db, &fixture.User{
		CognitoSub: sub, LastName: "佐藤", FirstName: "花子", Email: email, Phone: "080-1111-2222",
	})
	return id, sub
}

func loginUser(t require.TestingT) uuid.UUID {
	id, sub := insertUser(t)
	tokens := userPool.IssueTokens(sub)
	client.SetCookie("user_session", tokens.AccessToken)
	client.SetCookie("user_refresh", tokens.RefreshToken)
	return id
}

type world struct {
	storeID uuid.UUID
	station int64
}

func newWorld(t require.TestingT) world {
	return world{storeID: fixture.InsertStore(t, db, "十三駅前店"), station: fixture.InsertStation(t, db, "十三")}
}

func (w world) insertProperty(t require.TestingT, name string, published bool) uuid.UUID {
	return fixture.InsertProperty(t, db, &fixture.Property{
		StoreID: w.storeID, Name: name, Rent: 80000, Layout: "1LDK", Published: published,
		Stations: []fixture.NearestStation{{StationID: w.station, WalkMinutes: 5}}, CreatedAt: baseTime,
	})
}

func countFavorites(t require.TestingT, userID uuid.UUID) int {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, `SELECT count(*) FROM favorites WHERE user_id = $1`, userID))
	return n
}

func countAllFavorites(t require.TestingT) int {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, `SELECT count(*) FROM favorites`))
	return n
}

func assertError(res *apitest.Response, status int, code apperr.ErrCode) {
	res.AssertStatus(status).AssertConformsToSpec().AssertErrorCode(code)
}

func assertUnauthenticated(res *apitest.Response) {
	assertError(res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}
