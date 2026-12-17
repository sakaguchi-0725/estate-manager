package auth_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"

	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

type loginUser struct {
	email    string
	password string
	session  string
	res      *apitest.Response
}

func initializeLoginUser(sc *godog.ScenarioContext) {
	s := &loginUser{email: "yamada@example.com", password: password}

	sc.Given(`^ワンタイムコードを無効にしているユーザーがいる$`, s.userWithoutCode)
	sc.Given(`^ワンタイムコードを有効にしているユーザーがいる$`, s.userWithCode)
	sc.Given(`^登録時に確認コードを送っていないゲストがいる$`, s.unconfirmedGuest)
	sc.Given(`^氏名・電話番号を登録せずにログインしている$`, s.loggedInWithoutProfile)
	sc.Given(`^会員登録している$`, s.userWithoutCode)
	sc.Given(`^ワンタイムコードを待っている$`, s.waitingForCode)
	sc.Given(`^ワンタイムコードの送信から有効期限が過ぎている$`, s.codeExpired)
	sc.Given(`^ユーザーとして登録されていない店舗スタッフのメールアドレスがある$`, s.staffEmail)

	sc.When(`^正しいメールアドレスとパスワードでログインする$`, s.login)
	sc.When(`^もう一度ログインする$`, s.login)
	sc.When(`^誤ったパスワードでログインする$`, s.loginWithWrongPassword)
	sc.When(`^そのメールアドレスと店舗スタッフのパスワードでユーザーとしてログインする$`, s.login)
	sc.When(`^ワンタイムコードを送る$`, s.sendCode)
	sc.When(`^そのワンタイムコードを送る$`, s.sendCode)
	sc.When(`^誤ったワンタイムコードを送る$`, s.sendWrongCode)
	sc.When(`^確認コードを送る$`, s.confirm)
	sc.When(`^ログイン状態を取得する$`, s.getSession)

	sc.Then(`^ログインした状態になる$`, s.loggedIn)
	sc.Then(`^ワンタイムコードがメールで送られる$`, s.codeSent)
	sc.Then(`^新しい確認コードがメールで送られる$`, s.confirmationCodeSent)
	sc.Then(`^ログインした状態にはならない$`, s.notLoggedIn)
	sc.Then(`^メールアドレスが確認済みになる$`, s.emailConfirmed)
	sc.Then(`^氏名・電話番号の登録が必要な旨とともに、ログインした状態になる$`, s.loggedInWithProfileRequired)
	sc.Then(`^氏名・電話番号の登録が必要な旨が返る$`, s.profileRequired)
	sc.Then(`^メールアドレスまたはパスワードが正しくない旨が返る$`, s.invalidCredentials)
	sc.Then(`^ワンタイムコードが正しくない旨が返る$`, s.wrongCode)
	sc.Then(`^ワンタイムコードを待っている状態のまま変わらない$`, s.stillWaiting)
	sc.Then(`^有効期限が切れている旨が返る$`, s.expired)
	sc.Then(`^ログインからやり直す$`, s.loginAgainRequired)
}

func (s *loginUser) userWithoutCode(ctx context.Context) {
	addUser(godog.T(ctx), s.email, mock.AccountOptions{})
}

func (s *loginUser) userWithCode(ctx context.Context) {
	addUser(godog.T(ctx), s.email, mock.AccountOptions{OneTimeCode: true})
}

func (s *loginUser) unconfirmedGuest() {
	userPool.AddAccount(s.email, s.password, mock.AccountOptions{Unconfirmed: true})
}

func (s *loginUser) loggedInWithoutProfile() {
	setUserCookies(userPool.AddAccount(s.email, s.password, mock.AccountOptions{}))
}

func (s *loginUser) waitingForCode(ctx context.Context) {
	s.userWithCode(ctx)
	s.login(ctx)
	s.session = s.codeRequiredSession(ctx)
}

func (s *loginUser) codeExpired(ctx context.Context) {
	s.waitingForCode(ctx)
	userPool.ExpireSessions(s.email)
}

func (s *loginUser) staffEmail(ctx context.Context) {
	t := godog.T(ctx)
	s.password = "Staff0Pass!"
	sub := agencyPool.AddAccount(s.email, s.password, mock.AccountOptions{})
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "十三駅前店"), CognitoSub: sub,
		LastName: "鈴木", FirstName: "一郎", Email: s.email, Role: "manager",
	})
}

func (s *loginUser) login(ctx context.Context) {
	s.loginWith(ctx, s.password)
}

func (s *loginUser) loginWithWrongPassword(ctx context.Context) {
	s.loginWith(ctx, "Wrong0Pass!")
}

func (s *loginUser) loginWith(ctx context.Context, pw string) {
	s.res = client.Post(godog.T(ctx), "/session", apihttp.CreateSessionRequest{Email: openapi_types.Email(s.email), Password: pw})
}

func (s *loginUser) lastCode(ctx context.Context) string {
	codes := userPool.OneTimeCodes(s.email)
	require.NotEmpty(godog.T(ctx), codes)
	return codes[len(codes)-1]
}

func (s *loginUser) sendCode(ctx context.Context) {
	s.sendCodeWith(ctx, s.lastCode(ctx))
}

func (s *loginUser) sendWrongCode(ctx context.Context) {
	s.sendCodeWith(ctx, "000000")
}

func (s *loginUser) sendCodeWith(ctx context.Context, code string) {
	s.res = client.Post(godog.T(ctx), "/session/verify", apihttp.VerifySessionRequest{Email: openapi_types.Email(s.email), Code: code, Session: s.session})
}

func (s *loginUser) confirm(ctx context.Context) {
	codes := userPool.ConfirmationCodes(s.email)
	require.NotEmpty(godog.T(ctx), codes)
	s.res = client.Post(godog.T(ctx), "/users/confirm", apihttp.ConfirmUserRequest{Email: openapi_types.Email(s.email), Code: codes[len(codes)-1]})
}

func (s *loginUser) getSession(ctx context.Context) {
	s.res = client.Get(godog.T(ctx), "/session")
}

func (s *loginUser) codeRequiredSession(ctx context.Context) string {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusCreated)
	require.Equal(t, apihttp.SessionStatusCODEREQUIRED, body.Status)
	require.NotNil(t, body.Session)
	return *body.Session
}

func (s *loginUser) loggedIn(ctx context.Context) {
	t := godog.T(ctx)
	status := http.StatusCreated
	if s.session != "" {
		status = http.StatusOK
	}
	body := decodeSession(s.res, status)
	assert.Equal(t, apihttp.SessionStatusACTIVE, body.Status)
	assertLoggedIn(t, apihttp.SessionStatusACTIVE)
}

func (s *loginUser) codeSent(ctx context.Context) {
	t := godog.T(ctx)
	s.session = s.codeRequiredSession(ctx)
	assert.Len(t, userPool.OneTimeCodes(s.email), 1)
	assert.Empty(t, client.Cookie("user_session"))
}

func (s *loginUser) confirmationCodeSent(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.SessionStatusEMAILVERIFICATIONREQUIRED, body.Status)
	assert.Len(t, userPool.ConfirmationCodes(s.email), 1)
}

func (s *loginUser) notLoggedIn(ctx context.Context) {
	assertNotLoggedIn(godog.T(ctx))
}

func (s *loginUser) emailConfirmed(ctx context.Context) {
	s.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
	assert.True(godog.T(ctx), userPool.Confirmed(s.email))
}

func (s *loginUser) loggedInWithProfileRequired(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.SessionStatusPROFILEREQUIRED, body.Status)
	assertLoggedIn(t, apihttp.SessionStatusPROFILEREQUIRED)
}

func (s *loginUser) profileRequired(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusOK)
	assert.Equal(t, apihttp.SessionStatusPROFILEREQUIRED, body.Status)
	assert.Equal(t, s.email, string(body.Email))
}

func (s *loginUser) invalidCredentials(ctx context.Context) {
	assertError(s.res, http.StatusUnauthorized, apperr.ErrCodeUnauthenticated)
	assert.Empty(godog.T(ctx), client.Cookie("user_session"))
}

func (s *loginUser) wrongCode() {
	assertError(s.res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
}

func (s *loginUser) stillWaiting(ctx context.Context) {
	t := godog.T(ctx)
	assert.Empty(t, client.Cookie("user_session"))
	s.sendCode(ctx)
	body := decodeSession(s.res, http.StatusOK)
	assert.Equal(t, apihttp.SessionStatusACTIVE, body.Status)
}

func (s *loginUser) expired(ctx context.Context) {
	assertError(s.res, http.StatusConflict, apperr.ErrCodeFailedPrecondition)
	assert.Empty(godog.T(ctx), client.Cookie("user_session"))
}

func (s *loginUser) loginAgainRequired(ctx context.Context) {
	t := godog.T(ctx)
	s.login(ctx)
	s.session = s.codeRequiredSession(ctx)
	assert.Len(t, userPool.OneTimeCodes(s.email), 2)
}
