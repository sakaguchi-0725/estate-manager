package store_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/store"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/featuretest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/pgtest"
)

const password = "Passw0rd!"

var (
	db         *postgres.DB
	client     *apitest.Client
	userPool   = mock.NewCognito()
	agencyPool = mock.NewCognito()
	adminPool  = mock.NewCognito()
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
		StoreHandler: apihttp.NewStoreHandler(store.New(db, agencyPool)),
	})
	client = apitest.New(srv, apitest.MustLoadSpec())

	code := m.Run()

	client.Close()
	teardown()
	os.Exit(code)
}

func TestFeatures(t *testing.T) {
	featuretest.Run(t, scenario(initializeAddStaff), "add-staff.feature")
	featuretest.Run(t, scenario(initializeDeleteStaff), "delete-staff.feature")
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

type staff struct {
	id        uuid.UUID
	sub       uuid.UUID
	lastName  string
	firstName string
	email     string
	role      string
}

func insertStaff(t require.TestingT, storeID uuid.UUID, s *staff) {
	s.sub = agencyPool.AddAccount(s.email, password, mock.AccountOptions{OneTimeCode: true})
	s.id = fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: storeID, CognitoSub: s.sub,
		LastName: s.lastName, FirstName: s.firstName, Email: s.email, Role: s.role,
	})
}

type shop struct {
	id      uuid.UUID
	manager staff
	general staff
}

func insertShop(t require.TestingT, name, prefix string) shop {
	s := shop{
		id:      fixture.InsertStore(t, db, name),
		manager: staff{lastName: "山田", firstName: "太郎", email: prefix + "-manager@example.com", role: "manager"},
		general: staff{lastName: "鈴木", firstName: "一郎", email: prefix + "-general@example.com", role: "general"},
	}
	insertStaff(t, s.id, &s.manager)
	insertStaff(t, s.id, &s.general)
	return s
}

func loginAs(s *staff) {
	tokens := agencyPool.IssueTokens(s.sub)
	client.SetCookie("agency_session", tokens.AccessToken)
	client.SetCookie("agency_refresh", tokens.RefreshToken)
}

func signIn(t godog.TestingT, email string) *apitest.Response {
	return client.Post(t, "/agency/session", apihttp.CreateSessionRequest{Email: openapi_types.Email(email), Password: password})
}

func staffExists(t require.TestingT, id uuid.UUID) bool {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, `SELECT count(*) FROM staffs WHERE id = $1`, id))
	return n == 1
}

func countStaffs(t require.TestingT) int {
	var n int
	require.NoError(t, db.GetContext(context.Background(), &n, `SELECT count(*) FROM staffs`))
	return n
}

func assertError(res *apitest.Response, status int, code apperr.ErrCode) {
	res.AssertStatus(status).AssertConformsToSpec().AssertErrorCode(code)
}

func assertForbidden(res *apitest.Response) {
	assertError(res, http.StatusForbidden, apperr.ErrCodePermissionDenied)
}
