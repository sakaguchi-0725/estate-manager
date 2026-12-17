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

const (
	tempPassword = "Temp0Pass!"
	newPassword  = "New0Passw!"
)

type loginStaff struct {
	email    string
	password string
	session  string
	res      *apitest.Response
}

func initializeLoginStaff(sc *godog.ScenarioContext) {
	s := &loginStaff{email: "suzuki@example.com"}

	sc.Given(`^仮パスワードを受け取った店舗スタッフがいる$`, s.staffWithTempPassword)
	sc.Given(`^パスワードを変更済みの店舗スタッフがいる$`, s.staff)
	sc.Given(`^店舗スタッフとして登録されている$`, s.staff)
	sc.Given(`^ワンタイムコードを待っている$`, s.waitingForCode)
	sc.Given(`^ワンタイムコードの送信から有効期限が過ぎている$`, s.codeExpired)
	sc.Given(`^管理責任者に削除されたスタッフがいる$`, s.deletedStaff)
	sc.Given(`^店舗スタッフとして登録されていないユーザーのメールアドレスがある$`, s.userEmail)

	sc.When(`^メールアドレスと仮パスワードでログインする$`, s.login)
	sc.When(`^正しいメールアドレスとパスワードでログインする$`, s.login)
	sc.When(`^削除前のメールアドレスとパスワードでログインする$`, s.login)
	sc.When(`^そのメールアドレスとユーザーのパスワードで店舗スタッフとしてログインする$`, s.login)
	sc.When(`^誤ったパスワードでログインする$`, s.loginWithWrongPassword)
	sc.When(`^新しいパスワードを送る$`, s.changePassword)
	sc.When(`^ワンタイムコードを送る$`, s.sendCode)
	sc.When(`^そのワンタイムコードを送る$`, s.sendCode)
	sc.When(`^誤ったワンタイムコードを送る$`, s.sendWrongCode)

	sc.Then(`^パスワードの変更が必要な旨が返る$`, s.newPasswordRequired)
	sc.Then(`^パスワードが変更され、ワンタイムコードがメールで送られる$`, s.passwordChanged)
	sc.Then(`^ワンタイムコードがメールで送られる$`, s.codeSent)
	sc.Then(`^ログインした状態になる$`, s.loggedIn)
	sc.Then(`^以降は仮パスワードでログインできない$`, s.tempPasswordRejected)
	sc.Then(`^メールアドレスまたはパスワードが正しくない旨が返る$`, s.invalidCredentials)
	sc.Then(`^ワンタイムコードは送られない$`, s.noCodeSent)
	sc.Then(`^ワンタイムコードが正しくない旨が返る$`, s.wrongCode)
	sc.Then(`^ワンタイムコードを待っている状態のまま変わらない$`, s.stillWaiting)
	sc.Then(`^有効期限が切れている旨が返る$`, s.expired)
	sc.Then(`^ログインからやり直す$`, s.loginAgainRequired)
}

func (s *loginStaff) addStaff(ctx context.Context, opts mock.AccountOptions) {
	t := godog.T(ctx)
	sub := agencyPool.AddAccount(s.email, s.password, opts)
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: fixture.InsertStore(t, db, "十三駅前店"), CognitoSub: sub,
		LastName: "鈴木", FirstName: "一郎", Email: s.email, Role: "manager",
	})
}

func (s *loginStaff) staffWithTempPassword(ctx context.Context) {
	s.password = tempPassword
	s.addStaff(ctx, mock.AccountOptions{NewPasswordRequired: true, OneTimeCode: true})
}

func (s *loginStaff) staff(ctx context.Context) {
	s.password = newPassword
	s.addStaff(ctx, mock.AccountOptions{OneTimeCode: true})
}

func (s *loginStaff) waitingForCode(ctx context.Context) {
	s.staff(ctx)
	s.login(ctx)
	s.session = s.sessionWithStatus(ctx, http.StatusCreated, apihttp.AgencySessionStatusCODEREQUIRED)
}

func (s *loginStaff) codeExpired(ctx context.Context) {
	s.waitingForCode(ctx)
	agencyPool.ExpireSessions(s.email)
}

func (s *loginStaff) deletedStaff(ctx context.Context) {
	t := godog.T(ctx)
	s.password = newPassword
	storeID := fixture.InsertStore(t, db, "十三駅前店")
	fixture.InsertStaff(t, db, &fixture.Staff{
		StoreID: storeID, CognitoSub: agencyPool.AddAccount("yamada@example.com", newPassword, mock.AccountOptions{OneTimeCode: true}),
		LastName: "山田", FirstName: "太郎", Email: "yamada@example.com", Role: "manager",
	})
	agencyPool.AddAccount(s.email, s.password, mock.AccountOptions{OneTimeCode: true})
	agencyPool.RemoveAccount(s.email)
}

func (s *loginStaff) userEmail(ctx context.Context) {
	s.password = "User0Pass!"
	fixture.InsertUser(godog.T(ctx), db, &fixture.User{
		CognitoSub: uuid.New(), LastName: "佐藤", FirstName: "花子", Email: s.email, Phone: "080-1111-2222",
	})
}

func (s *loginStaff) login(ctx context.Context) {
	s.loginWith(ctx, s.password)
}

func (s *loginStaff) loginWithWrongPassword(ctx context.Context) {
	s.loginWith(ctx, "Wrong0Pass!")
}

func (s *loginStaff) loginWith(ctx context.Context, pw string) {
	s.res = client.Post(godog.T(ctx), "/agency/session", apihttp.CreateSessionRequest{Email: openapi_types.Email(s.email), Password: pw})
}

func (s *loginStaff) changePassword(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/agency/session/change-password", apihttp.AgencyChangeSessionPasswordRequest{
		Email: openapi_types.Email(s.email), NewPassword: newPassword, Session: s.session,
	})
}

func (s *loginStaff) lastCode(ctx context.Context) string {
	codes := agencyPool.OneTimeCodes(s.email)
	require.NotEmpty(godog.T(ctx), codes)
	return codes[len(codes)-1]
}

func (s *loginStaff) sendCode(ctx context.Context) {
	s.sendCodeWith(ctx, s.lastCode(ctx))
}

func (s *loginStaff) sendWrongCode(ctx context.Context) {
	s.sendCodeWith(ctx, "000000")
}

func (s *loginStaff) sendCodeWith(ctx context.Context, code string) {
	s.res = client.Post(godog.T(ctx), "/agency/session/verify", apihttp.VerifySessionRequest{
		Email: openapi_types.Email(s.email), Code: code, Session: s.session,
	})
}

func (s *loginStaff) body(status int) apihttp.AgencySession {
	s.res.AssertStatus(status).AssertConformsToSpec()
	var body apihttp.AgencySession
	s.res.DecodeJSON(&body)
	return body
}

func (s *loginStaff) sessionWithStatus(ctx context.Context, status int, want apihttp.AgencySessionStatus) string {
	t := godog.T(ctx)
	body := s.body(status)
	require.Equal(t, want, body.Status)
	require.NotNil(t, body.Session)
	return *body.Session
}

func (s *loginStaff) newPasswordRequired(ctx context.Context) {
	t := godog.T(ctx)
	s.session = s.sessionWithStatus(ctx, http.StatusCreated, apihttp.AgencySessionStatusNEWPASSWORDREQUIRED)
	assert.Empty(t, agencyPool.OneTimeCodes(s.email))
	assert.Empty(t, client.Cookie("agency_session"))
}

func (s *loginStaff) passwordChanged(ctx context.Context) {
	t := godog.T(ctx)
	s.session = s.sessionWithStatus(ctx, http.StatusOK, apihttp.AgencySessionStatusCODEREQUIRED)
	assert.Len(t, agencyPool.OneTimeCodes(s.email), 1)
}

func (s *loginStaff) codeSent(ctx context.Context) {
	t := godog.T(ctx)
	s.session = s.sessionWithStatus(ctx, http.StatusCreated, apihttp.AgencySessionStatusCODEREQUIRED)
	assert.Len(t, agencyPool.OneTimeCodes(s.email), 1)
	assert.Empty(t, client.Cookie("agency_session"))
}

func (s *loginStaff) loggedIn(ctx context.Context) {
	t := godog.T(ctx)
	body := s.body(http.StatusOK)
	assert.Equal(t, apihttp.AgencySessionStatusACTIVE, body.Status)
	assert.Equal(t, apihttp.MANAGER, body.Role)
	assert.Equal(t, "十三駅前店", body.StoreName)
	assert.NotEmpty(t, client.Cookie("agency_session"))

	got := client.Get(t, "/agency/session")
	got.AssertStatus(http.StatusOK).AssertConformsToSpec()
	var session apihttp.AgencySession
	got.DecodeJSON(&session)
	assert.Equal(t, apihttp.AgencySessionStatusACTIVE, session.Status)
	assert.Equal(t, s.email, string(session.Email))
}

func (s *loginStaff) tempPasswordRejected(ctx context.Context) {
	s.loginWith(ctx, tempPassword)
	s.invalidCredentials()
}

func (s *loginStaff) invalidCredentials() {
	s.res.AssertStatus(http.StatusUnauthorized).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeUnauthenticated)
}

func (s *loginStaff) noCodeSent(ctx context.Context) {
	assert.Empty(godog.T(ctx), agencyPool.OneTimeCodes(s.email))
}

func (s *loginStaff) wrongCode() {
	s.res.AssertStatus(http.StatusBadRequest).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeInvalidArgument)
}

func (s *loginStaff) stillWaiting(ctx context.Context) {
	t := godog.T(ctx)
	assert.Empty(t, client.Cookie("agency_session"))
	s.sendCode(ctx)
	assert.Equal(t, apihttp.AgencySessionStatusACTIVE, s.body(http.StatusOK).Status)
}

func (s *loginStaff) expired(ctx context.Context) {
	s.res.AssertStatus(http.StatusConflict).AssertConformsToSpec().AssertErrorCode(apperr.ErrCodeFailedPrecondition)
	assert.Empty(godog.T(ctx), client.Cookie("agency_session"))
}

func (s *loginStaff) loginAgainRequired(ctx context.Context) {
	s.login(ctx)
	s.session = s.sessionWithStatus(ctx, http.StatusCreated, apihttp.AgencySessionStatusCODEREQUIRED)
	assert.Len(godog.T(ctx), agencyPool.OneTimeCodes(s.email), 2)
}
