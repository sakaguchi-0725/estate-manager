package auth_test

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/auth"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/postgres"
	"github.com/sakaguchi-0725/estate-manager/server/internal/user"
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
		UserHandler: apihttp.NewUserHandler(user.New(db, userPool)),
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
	featuretest.Run(t, scenario(initializeSignUp), "sign-up.feature")
	featuretest.Run(t, scenario(initializeLoginUser), "login-user.feature")
	featuretest.Run(t, scenario(initializeLoginStaff), "login-staff.feature")
	featuretest.Run(t, scenario(initializeLoginAdmin), "login-admin.feature")
	featuretest.Run(t, scenario(initializeLogout), "logout.feature")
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

type registeredUser struct {
	id    uuid.UUID
	sub   uuid.UUID
	email string
}

func addUser(t require.TestingT, email string, opts mock.AccountOptions) registeredUser {
	sub := userPool.AddAccount(email, password, opts)
	id := fixture.InsertUser(t, db, &fixture.User{
		CognitoSub: sub, LastName: "山田", FirstName: "太郎", Email: email, Phone: "090-1234-5678",
	})
	return registeredUser{id: id, sub: sub, email: email}
}

func setUserCookies(sub uuid.UUID) {
	tokens := userPool.IssueTokens(sub)
	client.SetCookie("user_session", tokens.AccessToken)
	client.SetCookie("user_refresh", tokens.RefreshToken)
}

func decodeSession(res *apitest.Response, status int) apihttp.Session {
	res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.Session
	res.DecodeJSON(&body)
	return body
}

func assertLoggedIn(t godog.TestingT, want apihttp.SessionStatus) {
	assert.NotEmpty(t, client.Cookie("user_session"))
	got := decodeSession(client.Get(t, "/session"), http.StatusOK)
	assert.Equal(t, want, got.Status)
}

func assertNotLoggedIn(t godog.TestingT) {
	assert.Empty(t, client.Cookie("user_session"))
	client.Get(t, "/session").
		AssertStatus(http.StatusUnauthorized).
		AssertConformsToSpec().
		AssertErrorCode(apperr.ErrCodeUnauthenticated)
}

func assertError(res *apitest.Response, status int, code apperr.ErrCode) {
	res.AssertStatus(status).AssertConformsToSpec().AssertErrorCode(code)
}
