package user_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"

	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

type registerUser struct {
	email      string
	registered registeredUser
	res        *apitest.Response
}

func initializeRegisterUser(sc *godog.ScenarioContext) {
	s := &registerUser{email: "new@example.com"}

	sc.Given(`^メールアドレスを確認し、氏名・電話番号を登録していない$`, s.confirmedWithoutProfile)
	sc.Given(`^ユーザーとしてログインしている$`, s.loggedIn)

	sc.When(`^正しいメールアドレスとパスワードでログインする$`, s.login)
	sc.When(`^姓・名・電話番号を送って登録する$`, s.registerProfile)

	sc.Then(`^氏名・電話番号の登録が必要な旨とともに、ログインした状態になる$`, s.profileRequired)
	sc.Then(`^姓・名・メールアドレス・電話番号でユーザーが登録される$`, s.userRegistered)
	sc.Then(`^登録済みである旨が返る$`, s.profileAlreadyRegistered)
	sc.Then(`^登録内容は変わらない$`, s.profileUnchanged)
}

func (s *registerUser) confirmedWithoutProfile() {
	userPool.AddAccount(s.email, password, mock.AccountOptions{})
}

func (s *registerUser) loggedIn(ctx context.Context) {
	s.registered = addUser(godog.T(ctx), s.email, mock.AccountOptions{})
	setUserCookies(s.registered.sub)
}

func (s *registerUser) login(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/session", apihttp.CreateSessionRequest{Email: openapi_types.Email(s.email), Password: password})
}

func (s *registerUser) registerProfile(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/me", apihttp.RegisterUserRequest{LastName: "佐藤", FirstName: "花子", Phone: "080-1111-2222"})
}

func (s *registerUser) profileRequired(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.SessionStatusPROFILEREQUIRED, body.Status)
	assertLoggedIn(t, apihttp.SessionStatusPROFILEREQUIRED)
}

func (s *registerUser) userRegistered(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusCreated).AssertConformsToSpec()
	var body apihttp.User
	s.res.DecodeJSON(&body)
	assert.Equal(t, "佐藤", body.LastName)
	assert.Equal(t, "花子", body.FirstName)
	assert.Equal(t, s.email, string(body.Email))
	assert.Equal(t, "080-1111-2222", body.Phone)

	got := selectUser(t, s.email)
	assert.Equal(t, body.Id, got.ID)
	assert.Equal(t, [3]string{"佐藤", "花子", "080-1111-2222"}, [3]string{got.LastName, got.FirstName, got.Phone})
	assertLoggedIn(t, apihttp.SessionStatusACTIVE)
}

func (s *registerUser) profileAlreadyRegistered() {
	assertError(s.res, http.StatusConflict, apperr.ErrCodeFailedPrecondition)
}

func (s *registerUser) profileUnchanged(ctx context.Context) {
	t := godog.T(ctx)
	got := selectUser(t, s.email)
	assert.Equal(t, s.registered.id, got.ID)
	assert.Equal(t, [3]string{"山田", "太郎", "090-1234-5678"}, [3]string{got.LastName, got.FirstName, got.Phone})
}
