package auth_test

import (
	"context"
	"net/http"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	apihttp "github.com/sakaguchi-0725/estate-manager/server/internal/http"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/apitest"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/fixture"
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

const adminPassword = "Admin0Pass!"

type loginAdmin struct {
	email    string
	password string
	session  string
	res      *apitest.Response
}

func initializeLoginAdmin(sc *godog.ScenarioContext) {
	s := &loginAdmin{email: "admin@example.com", password: adminPassword}

	sc.Given(`^システム管理者のアカウントがある$`, s.admin)
	sc.Given(`^ワンタイムコードを待っている$`, s.waitingForCode)
	sc.Given(`^ワンタイムコードの送信から有効期限が過ぎている$`, s.codeExpired)
	sc.Given(`^システム管理者として登録されていない店舗スタッフのメールアドレスがある$`, s.staffEmail)

	sc.When(`^正しいメールアドレスとパスワードでログインする$`, s.login)
	sc.When(`^そのメールアドレスと店舗スタッフのパスワードでシステム管理者としてログインする$`, s.login)
	sc.When(`^誤ったパスワードでログインする$`, s.loginWithWrongPassword)
	sc.When(`^ワンタイムコードを送る$`, s.sendCode)
	sc.When(`^そのワンタイムコードを送る$`, s.sendCode)
	sc.When(`^誤ったワンタイムコードを送る$`, s.sendWrongCode)

	sc.Then(`^ワンタイムコードがメールで送られる$`, s.codeSent)
	sc.Then(`^ログインした状態になる$`, s.loggedIn)
	sc.Then(`^メールアドレスまたはパスワードが正しくない旨が返る$`, s.invalidCredentials)
	sc.Then(`^ワンタイムコードは送られない$`, s.noCodeSent)
	sc.Then(`^ワンタイムコードが正しくない旨が返る$`, s.wrongCode)
	sc.Then(`^ワンタイムコードを待っている状態のまま変わらない$`, s.stillWaiting)
	sc.Then(`^有効期限が切れている旨が返る$`, s.expired)
	sc.Then(`^ログインからやり直す$`, s.loginAgainRequired)
}

func (s *loginAdmin) admin(ctx context.Context) {
	sub := adminPool.AddAccount(s.email, s.password, mock.AccountOptions{OneTimeCode: true})
	fixture.InsertAdmin(godog.T(ctx), db, sub, s.email)
}

func (s *loginAdmin) waitingForCode(ctx context.Context) {
	s.admin(ctx)
	s.login(ctx)
	s.session = s.codeRequiredSession(ctx)
}

func (s *loginAdmin) codeExpired(ctx context.Context) {
	s.waitingForCode(ctx)
	adminPool.ExpireSessions(s.email)
}

func (s *loginAdmin) staffEmail(ctx context.Context) {
	t := godog.T(ctx)
	s.email = "staff@example.com"
	s.password = "Staff0Pass!"
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "十三駅前店"), CognitoSub: uuid.New(),
		LastName: "鈴木", FirstName: "一郎", Email: s.email, Role: "manager",
	})
}

func (s *loginAdmin) login(ctx context.Context) {
	s.loginWith(ctx, s.password)
}

func (s *loginAdmin) loginWithWrongPassword(ctx context.Context) {
	s.loginWith(ctx, "Wrong0Pass!")
}

func (s *loginAdmin) loginWith(ctx context.Context, pw string) {
	s.res = client.Post(godog.T(ctx), "/admin/session", apihttp.CreateSessionRequest{Email: openapi_types.Email(s.email), Password: pw})
}

func (s *loginAdmin) lastCode(ctx context.Context) string {
	codes := adminPool.OneTimeCodes(s.email)
	require.NotEmpty(godog.T(ctx), codes)
	return codes[len(codes)-1]
}

func (s *loginAdmin) sendCode(ctx context.Context) {
	s.sendCodeWith(ctx, s.lastCode(ctx))
}

func (s *loginAdmin) sendWrongCode(ctx context.Context) {
	s.sendCodeWith(ctx, "000000")
}

func (s *loginAdmin) sendCodeWith(ctx context.Context, code string) {
	s.res = client.Post(godog.T(ctx), "/admin/session/verify", apihttp.VerifySessionRequest{
		Email: openapi_types.Email(s.email), Code: code, Session: s.session,
	})
}

func (s *loginAdmin) body(status int) apihttp.AdminSession {
	s.res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.AdminSession
	s.res.DecodeJSON(&body)
	return body
}

func (s *loginAdmin) codeRequiredSession(ctx context.Context) string {
	t := godog.T(ctx)
	body := s.body(http.StatusCreated)
	require.Equal(t, apihttp.AdminSessionStatusCODEREQUIRED, body.Status)
	require.NotNil(t, body.Session)
	return *body.Session
}

func (s *loginAdmin) codeSent(ctx context.Context) {
	t := godog.T(ctx)
	s.session = s.codeRequiredSession(ctx)
	assert.Len(t, adminPool.OneTimeCodes(s.email), 1)
	assert.Empty(t, client.Cookie("admin_session"))
}

func (s *loginAdmin) loggedIn(ctx context.Context) {
	t := godog.T(ctx)
	assert.Equal(t, apihttp.AdminSessionStatusACTIVE, s.body(http.StatusOK).Status)
	assert.NotEmpty(t, client.Cookie("admin_session"))

	got := client.Get(t, "/admin/session")
	got.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var session apihttp.AdminSession
	got.DecodeJSON(&session)
	assert.Equal(t, apihttp.AdminSessionStatusACTIVE, session.Status)
	assert.Equal(t, s.email, string(session.Email))
}

func (s *loginAdmin) invalidCredentials() {
	s.res.AssertStatus(http.StatusUnauthorized).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeUnauthenticated)
}

func (s *loginAdmin) noCodeSent(ctx context.Context) {
	assert.Empty(godog.T(ctx), adminPool.OneTimeCodes(s.email))
}

func (s *loginAdmin) wrongCode() {
	s.res.AssertStatus(http.StatusBadRequest).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeInvalidArgument)
}

func (s *loginAdmin) stillWaiting(ctx context.Context) {
	t := godog.T(ctx)
	assert.Empty(t, client.Cookie("admin_session"))
	s.sendCode(ctx)
	assert.Equal(t, apihttp.AdminSessionStatusACTIVE, s.body(http.StatusOK).Status)
}

func (s *loginAdmin) expired(ctx context.Context) {
	s.res.AssertStatus(http.StatusConflict).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeFailedPrecondition)
	assert.Empty(godog.T(ctx), client.Cookie("admin_session"))
}

func (s *loginAdmin) loginAgainRequired(ctx context.Context) {
	s.login(ctx)
	s.session = s.codeRequiredSession(ctx)
	assert.Len(godog.T(ctx), adminPool.OneTimeCodes(s.email), 2)
}
