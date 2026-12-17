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
	"github.com/sakaguchi-0725/estate-manager/server/test/internal/mock"
)

type signUp struct {
	email   string
	oldCode string
	res     *apitest.Response
}

func initializeSignUp(sc *godog.ScenarioContext) {
	s := &signUp{email: "new@example.com"}

	sc.Given(`^会員登録されていないメールアドレスがある$`, s.unregisteredEmail)
	sc.Given(`^確認コードを待っている$`, s.waitingForCode)
	sc.Given(`^会員登録されているメールアドレスがある$`, s.registeredEmail)
	sc.Given(`^確認コードの送信から有効期限が過ぎている$`, s.codeExpired)

	sc.When(`^メールアドレス・パスワードを送って登録する$`, s.signUp)
	sc.When(`^そのメールアドレスで登録する$`, s.signUp)
	sc.When(`^確認コードを送る$`, s.confirm)
	sc.When(`^その確認コードを送る$`, s.confirm)
	sc.When(`^誤った確認コードを送る$`, s.confirmWrongCode)
	sc.When(`^確認コードの送り直しを求める$`, s.resend)

	sc.Then(`^送ったメールアドレスに確認コードが送られる$`, s.codeSent)
	sc.Then(`^メールアドレスが確認済みになる$`, s.emailConfirmed)
	sc.Then(`^ログインした状態にはならない$`, s.notLoggedIn)
	sc.Then(`^新しい確認コードがメールで送られる$`, s.newCodeSent)
	sc.Then(`^前の確認コードは使えなくなる$`, s.oldCodeRejected)
	sc.Then(`^既に登録されている旨が返る$`, s.alreadyExists)
	sc.Then(`^確認コードは送られない$`, s.noCodeSent)
	sc.Then(`^確認コードが正しくない旨が返る$`, s.wrongCode)
	sc.Then(`^確認コードを待っている状態のまま変わらない$`, s.stillWaiting)
	sc.Then(`^有効期限が切れている旨が返る$`, s.expired)
}

func (s *signUp) unregisteredEmail(ctx context.Context) {
	require.False(godog.T(ctx), userPool.Confirmed(s.email))
	require.Empty(godog.T(ctx), userPool.ConfirmationCodes(s.email))
}

func (s *signUp) waitingForCode(ctx context.Context) {
	s.signUp(ctx)
	s.res.AssertStatus(http.StatusCreated)
	s.oldCode = userPool.ConfirmationCodes(s.email)[0]
}

func (s *signUp) registeredEmail() {
	userPool.AddAccount(s.email, password, mock.AccountOptions{})
}

func (s *signUp) codeExpired(ctx context.Context) {
	s.waitingForCode(ctx)
	userPool.ExpireConfirmationCode(s.email)
}

func (s *signUp) signUp(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/users", apihttp.CreateUserRequest{Email: openapi_types.Email(s.email), Password: password})
}

func (s *signUp) lastCode(ctx context.Context) string {
	codes := userPool.ConfirmationCodes(s.email)
	require.NotEmpty(godog.T(ctx), codes)
	return codes[len(codes)-1]
}

func (s *signUp) confirm(ctx context.Context) {
	s.confirmWith(ctx, s.lastCode(ctx))
}

func (s *signUp) confirmWrongCode(ctx context.Context) {
	s.confirmWith(ctx, "000000")
}

func (s *signUp) confirmWith(ctx context.Context, code string) {
	s.res = client.Post(godog.T(ctx), "/users/confirm", apihttp.ConfirmUserRequest{Email: openapi_types.Email(s.email), Code: code})
}

func (s *signUp) resend(ctx context.Context) {
	s.res = client.Post(godog.T(ctx), "/users/resend-code", apihttp.ResendUserCodeRequest{Email: openapi_types.Email(s.email)})
}

func (s *signUp) codeSent(ctx context.Context) {
	t := godog.T(ctx)
	body := decodeSession(s.res, http.StatusCreated)
	assert.Equal(t, apihttp.SessionStatusEMAILVERIFICATIONREQUIRED, body.Status)
	assert.Len(t, userPool.ConfirmationCodes(s.email), 1)
}

func (s *signUp) emailConfirmed(ctx context.Context) {
	s.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
	assert.True(godog.T(ctx), userPool.Confirmed(s.email))
}

func (s *signUp) notLoggedIn(ctx context.Context) {
	assertNotLoggedIn(godog.T(ctx))
}

func (s *signUp) newCodeSent(ctx context.Context) {
	t := godog.T(ctx)
	s.res.AssertStatus(http.StatusNoContent).AssertConformsToSpec()
	codes := userPool.ConfirmationCodes(s.email)
	require.Len(t, codes, 2)
	assert.NotEqual(t, s.oldCode, codes[1])
}

func (s *signUp) oldCodeRejected(ctx context.Context) {
	s.confirmWith(ctx, s.oldCode)
	assertError(s.res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
	assert.False(godog.T(ctx), userPool.Confirmed(s.email))
}

func (s *signUp) alreadyExists() {
	assertError(s.res, http.StatusConflict, apperr.ErrCodeAlreadyExists)
}

func (s *signUp) noCodeSent(ctx context.Context) {
	assert.Empty(godog.T(ctx), userPool.ConfirmationCodes(s.email))
}

func (s *signUp) wrongCode() {
	assertError(s.res, http.StatusBadRequest, apperr.ErrCodeInvalidArgument)
}

func (s *signUp) stillWaiting(ctx context.Context) {
	t := godog.T(ctx)
	assert.False(t, userPool.Confirmed(s.email))
	s.confirm(ctx)
	s.res.AssertStatus(http.StatusNoContent)
	assert.True(t, userPool.Confirmed(s.email))
}

func (s *signUp) expired(ctx context.Context) {
	assertError(s.res, http.StatusConflict, apperr.ErrCodeFailedPrecondition)
	assert.False(godog.T(ctx), userPool.Confirmed(s.email))
}
