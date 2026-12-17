package store_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
)

type deleteStaff struct {
	own          shop
	other        shop
	target       staff
	targetTokens model.Tokens
	res          *apitest.Response
}

func initializeDeleteStaff(sc *godog.ScenarioContext) {
	s := &deleteStaff{}

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t := godog.T(ctx)
		s.own = insertShop(t, "十三駅前店", "own")
		s.other = insertShop(t, "梅田店", "other")
		s.target = s.own.general
		loginAs(&s.own.manager)
		return ctx, nil
	})

	sc.Given(`^自店舗に一般のスタッフがいる$`, func() {})
	sc.Given(`^削除するスタッフがログインしている$`, s.targetLoggedIn)
	sc.Given(`^管理責任者としてログインしている$`, s.targetManager)
	sc.Given(`^他店舗にスタッフがいる$`, s.targetOtherStore)
	sc.Given(`^アカウントを削除できない状態である$`, agencyPool.FailDeleteAccount)
	sc.Given(`^一般のスタッフとしてログインしている$`, s.loginAsGeneral)

	sc.When(`^そのスタッフを削除する$`, s.delete)
	sc.When(`^管理責任者を指定して削除しようとする$`, s.delete)
	sc.When(`^そのスタッフを指定して削除しようとする$`, s.delete)
	sc.When(`^スタッフを削除する$`, s.delete)
	sc.When(`^他のスタッフを削除しようとする$`, s.delete)

	sc.Then(`^自店舗のスタッフから外れる$`, s.removed)
	sc.Then(`^そのスタッフのアカウントでログインできなくなる$`, s.cannotSignIn)
	sc.Then(`^そのスタッフが次に操作すると拒否される$`, s.sessionRejected)
	sc.Then(`^拒否される$`, s.forbidden)
	sc.Then(`^管理責任者は削除されない$`, s.notDeleted)
	sc.Then(`^スタッフが見つからない旨が返る$`, s.notFound)
	sc.Then(`^スタッフは削除されない$`, s.notDeleted)
	sc.Then(`^削除できなかった旨が返る$`, s.failed)
	sc.Then(`^スタッフは自店舗に残り、ログインもできる$`, s.remains)
}

func (s *deleteStaff) targetManager() {
	s.target = s.own.manager
}

func (s *deleteStaff) targetOtherStore() {
	s.target = s.other.general
}

func (s *deleteStaff) loginAsGeneral(ctx context.Context) {
	loginAs(&s.own.general)
	s.target = staff{lastName: "高橋", firstName: "次郎", email: "own-general2@example.com", role: "general"}
	insertStaff(godog.T(ctx), s.own.id, &s.target)
}

func (s *deleteStaff) targetLoggedIn() {
	s.targetTokens = agencyPool.IssueTokens(s.target.sub)
}

func (s *deleteStaff) delete(ctx context.Context) {
	s.res = client.Delete(godog.T(ctx), "/agency/members/"+s.target.id.String())
}

func (s *deleteStaff) removed(ctx context.Context) {
	s.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
	assert.False(godog.T(ctx), staffExists(godog.T(ctx), s.target.id))
}

func (s *deleteStaff) cannotSignIn(ctx context.Context) {
	t := godog.T(ctx)
	client.ClearCookies()
	assertError(signIn(t, s.target.email), http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}

func (s *deleteStaff) sessionRejected(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusNoContent)
	client.SetCookie("agency_session", s.targetTokens.AccessToken)
	client.SetCookie("agency_refresh", s.targetTokens.RefreshToken)
	assertError(client.Get(t, "/agency/session"), http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}

func (s *deleteStaff) forbidden() {
	assertForbidden(s.res)
}

func (s *deleteStaff) notDeleted(ctx context.Context) {
	assert.True(godog.T(ctx), staffExists(godog.T(ctx), s.target.id))
}

func (s *deleteStaff) notFound() {
	assertError(s.res, http.StatusNotFound, apperr.ErrCodeNotFound)
}

func (s *deleteStaff) failed() {
	assertError(s.res, http.StatusInternalServerError, apperr.ErrCodeInternal)
}

func (s *deleteStaff) remains(ctx context.Context) {
	t := godog.T(ctx)
	assert.True(t, staffExists(t, s.target.id))
	client.ClearCookies()
	res := signIn(t, s.target.email)
	res.AssertStatus(http.StatusCreated).AssertConformsToSpec()
	var body apihttp.AgencySession
	res.DecodeJSON(&body)
	assert.Equal(t, apihttp.AgencySessionStatusCODEREQUIRED, body.Status)
}
