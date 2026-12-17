package auth_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

type actor struct {
	path   string
	cookie string
	pool   *mock.Cognito
	sub    uuid.UUID
	res    *apitest.Response
}

type logout struct {
	actors []*actor
}

func initializeLogout(sc *godog.ScenarioContext) {
	s := &logout{}

	sc.Given(`^ユーザー・店舗スタッフ・システム管理者のいずれかとしてログインしている$`, s.loggedIn)
	sc.When(`^ログアウトする$`, s.logout)
	sc.Then(`^ログインしていない状態になる$`, s.loggedOut)
}

func (s *logout) loggedIn(ctx context.Context) {
	t := godog.T(ctx)

	usr := addUser(t, "user@example.com", mock.AccountOptions{})

	staffSub := agencyPool.AddAccount("staff@example.com", password, mock.AccountOptions{OneTimeCode: true})
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "十三駅前店"), CognitoSub: staffSub,
		LastName: "鈴木", FirstName: "一郎", Email: "staff@example.com", Role: "manager",
	})

	adminSub := adminPool.AddAccount("admin@example.com", password, mock.AccountOptions{OneTimeCode: true})
	fixture.InsertAdmin(t, db, adminSub, "admin@example.com")

	s.actors = []*actor{
		{path: "/session", cookie: "user", pool: userPool, sub: usr.sub},
		{path: "/agency/session", cookie: "agency", pool: agencyPool, sub: staffSub},
		{path: "/admin/session", cookie: "admin", pool: adminPool, sub: adminSub},
	}
	for _, a := range s.actors {
		tokens := a.pool.IssueTokens(a.sub)
		client.SetCookie(a.cookie+"_session", tokens.AccessToken)
		client.SetCookie(a.cookie+"_refresh", tokens.RefreshToken)
	}
}

func (s *logout) logout(ctx context.Context) {
	for _, a := range s.actors {
		a.res = client.Delete(godog.T(ctx), a.path)
	}
}

func (s *logout) loggedOut(ctx context.Context) {
	t := godog.T(ctx)
	for _, a := range s.actors {
		a.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
		assert.Empty(t, client.Cookie(a.cookie+"_session"), a.path)
		assert.Empty(t, client.Cookie(a.cookie+"_refresh"), a.path)
		assert.True(t, a.pool.SignedOut(a.sub), a.path)
		assertError(client.Get(t, a.path), http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
	}
}
