package user_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

type setOneTimeCode struct {
	user registeredUser
	res  *apitest.Response
}

func initializeSetOneTimeCode(sc *godog.ScenarioContext) {
	s := &setOneTimeCode{}

	sc.Given(`^ワンタイムコードを無効にしているユーザーとしてログインしている$`, s.loggedInWithoutCode)
	sc.Given(`^ワンタイムコードを有効にしているユーザーとしてログインしている$`, s.loggedInWithCode)
	sc.Given(`^ログインしていない$`, s.notLoggedIn)

	sc.When(`^アカウント設定を取得する$`, s.getUser)
	sc.When(`^ワンタイムコードを有効にして保存する$`, s.enable)
	sc.When(`^ワンタイムコードを無効にして保存する$`, s.disable)
	sc.When(`^ワンタイムコードの設定を保存しようとする$`, s.enable)

	sc.Then(`^氏名・メールアドレス・電話番号が返る$`, s.profileReturned)
	sc.Then(`^ワンタイムコードが無効であることが返る$`, s.disabledReturned)
	sc.Then(`^ワンタイムコードの設定が有効になる$`, s.enabled)
	sc.Then(`^ワンタイムコードの設定が無効になる$`, s.disabled)
	sc.Then(`^拒否される$`, s.rejected)
}

func (s *setOneTimeCode) loggedIn(ctx context.Context, opts mock.AccountOptions) {
	s.user = addUser(godog.T(ctx), "yamada@example.com", opts)
	setUserCookies(s.user.sub)
}

func (s *setOneTimeCode) loggedInWithoutCode(ctx context.Context) {
	s.loggedIn(ctx, mock.AccountOptions{})
}

func (s *setOneTimeCode) loggedInWithCode(ctx context.Context) {
	s.loggedIn(ctx, mock.AccountOptions{OneTimeCode: true})
}

func (s *setOneTimeCode) notLoggedIn() {
	client.ClearCookies()
}

func (s *setOneTimeCode) getUser(ctx context.Context) {
	s.res = client.Get(godog.T(ctx), "/me")
}

func (s *setOneTimeCode) enable(ctx context.Context) {
	s.save(ctx, true)
}

func (s *setOneTimeCode) disable(ctx context.Context) {
	s.save(ctx, false)
}

func (s *setOneTimeCode) save(ctx context.Context, enabled bool) {
	s.res = client.Patch(godog.T(ctx), "/me", apihttp.UpdateUserRequest{OneTimeCodeEnabled: &enabled})
}

func (s *setOneTimeCode) body() apihttp.User {
	s.res.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var body apihttp.User
	s.res.DecodeJSON(&body)
	return body
}

func (s *setOneTimeCode) profileReturned(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body()
	assert.Equal(t, s.user.id, body.Id)
	assert.Equal(t, "山田", body.LastName)
	assert.Equal(t, "太郎", body.FirstName)
	assert.Equal(t, s.user.email, string(body.Email))
	assert.Equal(t, "090-1234-5678", body.Phone)
}

func (s *setOneTimeCode) disabledReturned(ctx context.Context) {
	assert.False(godog.T(ctx), s.body().OneTimeCodeEnabled)
}

func (s *setOneTimeCode) enabled(ctx context.Context) {
	t := godog.T(ctx)
	assert.True(t, s.body().OneTimeCodeEnabled)
	assert.True(t, userPool.OneTimeCodeEnabled(s.user.email))
}

func (s *setOneTimeCode) disabled(ctx context.Context) {
	t := godog.T(ctx)
	assert.False(t, s.body().OneTimeCodeEnabled)
	assert.False(t, userPool.OneTimeCodeEnabled(s.user.email))
}

func (s *setOneTimeCode) rejected() {
	assertError(s.res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
}
