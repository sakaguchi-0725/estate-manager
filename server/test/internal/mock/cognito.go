package mock

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type AccountOptions struct {
	Unconfirmed         bool
	OneTimeCode         bool
	NewPasswordRequired bool
}

type account struct {
	sub                 uuid.UUID
	password            string
	confirmed           bool
	confirmationCode    string
	codeExpired         bool
	oneTimeCode         bool
	newPasswordRequired bool
}

type session struct {
	email   string
	status  model.SessionStatus
	code    string
	expired bool
}

type Cognito struct {
	mu                sync.Mutex
	seq               int
	accounts          map[string]*account
	sessions          map[string]*session
	tokens            map[string]uuid.UUID
	confirmationCodes map[string][]string
	oneTimeCodes      map[string][]string
	tempPasswords     map[string][]string
	signedOut         []uuid.UUID
	createFails       bool
	deleteFails       bool
}

func NewCognito() *Cognito {
	m := &Cognito{}
	m.Reset()
	return m
}

func (m *Cognito) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq = 0
	m.accounts = map[string]*account{}
	m.sessions = map[string]*session{}
	m.tokens = map[string]uuid.UUID{}
	m.confirmationCodes = map[string][]string{}
	m.oneTimeCodes = map[string][]string{}
	m.tempPasswords = map[string][]string{}
	m.signedOut = nil
	m.createFails = false
	m.deleteFails = false
}

func (m *Cognito) FailCreateAccount() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createFails = true
}

func (m *Cognito) FailDeleteAccount() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.deleteFails = true
}

func (m *Cognito) TemporaryPasswords(email string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.tempPasswords[email])
}

func (m *Cognito) HasAccount(email string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.accounts[email]
	return ok
}

func (m *Cognito) CreateAccount(_ context.Context, email string) (uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.createFails {
		return uuid.Nil, errors.New("mock: create account failed")
	}
	if _, ok := m.accounts[email]; ok {
		return uuid.Nil, apperr.AlreadyExists("このメールアドレスは既に店舗スタッフとして登録されています")
	}
	password := "Temp-" + m.next()
	a := &account{sub: uuid.New(), password: password, confirmed: true, oneTimeCode: true, newPasswordRequired: true}
	m.accounts[email] = a
	m.tempPasswords[email] = append(m.tempPasswords[email], password)
	return a.sub, nil
}

func (m *Cognito) DeleteAccount(_ context.Context, sub uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.deleteFails {
		return errors.New("mock: delete account failed")
	}
	for email, a := range m.accounts {
		if a.sub == sub {
			delete(m.accounts, email)
		}
	}
	return nil
}

func (m *Cognito) next() string {
	m.seq++
	return fmt.Sprintf("%06d", 100000+m.seq)
}

func (m *Cognito) AddAccount(email, password string, opts AccountOptions) uuid.UUID {
	m.mu.Lock()
	defer m.mu.Unlock()
	a := &account{
		sub:                 uuid.New(),
		password:            password,
		confirmed:           !opts.Unconfirmed,
		oneTimeCode:         opts.OneTimeCode,
		newPasswordRequired: opts.NewPasswordRequired,
	}
	m.accounts[email] = a
	return a.sub
}

func (m *Cognito) RemoveAccount(email string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.accounts, email)
}

func (m *Cognito) IssueTokens(sub uuid.UUID) model.Tokens {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.issueTokens(sub)
}

func (m *Cognito) issueTokens(sub uuid.UUID) model.Tokens {
	t := model.Tokens{AccessToken: "access-" + m.next(), RefreshToken: "refresh-" + m.next()}
	m.tokens[t.AccessToken] = sub
	return t
}

func (m *Cognito) ConfirmationCodes(email string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.confirmationCodes[email])
}

func (m *Cognito) OneTimeCodes(email string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.oneTimeCodes[email])
}

func (m *Cognito) Confirmed(email string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[email]
	return ok && a.confirmed
}

func (m *Cognito) OneTimeCodeEnabled(email string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[email]
	return ok && a.oneTimeCode
}

func (m *Cognito) SignedOut(sub uuid.UUID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Contains(m.signedOut, sub)
}

func (m *Cognito) ExpireConfirmationCode(email string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if a, ok := m.accounts[email]; ok {
		a.codeExpired = true
	}
}

func (m *Cognito) ExpireSessions(email string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.sessions {
		if s.email == email {
			s.expired = true
		}
	}
}

func (m *Cognito) SignUp(_ context.Context, email, password string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.accounts[email]; ok {
		return apperr.AlreadyExists("このメールアドレスは既に登録されています")
	}
	a := &account{sub: uuid.New(), password: password}
	m.accounts[email] = a
	m.sendConfirmationCode(email, a)
	return nil
}

func (m *Cognito) sendConfirmationCode(email string, a *account) {
	a.confirmationCode = m.next()
	a.codeExpired = false
	m.confirmationCodes[email] = append(m.confirmationCodes[email], a.confirmationCode)
}

func (m *Cognito) ConfirmSignUp(_ context.Context, email, code string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[email]
	switch {
	case !ok || a.confirmed:
		return apperr.Conflict("メールアドレスの確認待ちではありません")
	case code != a.confirmationCode:
		return apperr.Invalid("確認コードが正しくありません")
	case a.codeExpired:
		return apperr.Conflict("確認コードの有効期限が切れています。確認コードを送り直してください")
	}
	a.confirmed = true
	return nil
}

func (m *Cognito) ResendConfirmationCode(_ context.Context, email string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[email]
	if !ok || a.confirmed {
		return apperr.Conflict("メールアドレスの確認待ちではありません")
	}
	m.sendConfirmationCode(email, a)
	return nil
}

func (m *Cognito) SignIn(_ context.Context, email, password string) (model.AuthResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, ok := m.accounts[email]
	if !ok || a.password != password {
		return model.AuthResult{}, apperr.Unauthorized("メールアドレスまたはパスワードが正しくありません")
	}
	if !a.confirmed {
		return model.AuthResult{Status: model.EmailVerificationRequired}, nil
	}
	return m.nextChallenge(email, a), nil
}

func (m *Cognito) nextChallenge(email string, a *account) model.AuthResult {
	switch {
	case a.newPasswordRequired:
		return m.newSession(email, model.NewPasswordRequired, "")
	case a.oneTimeCode:
		code := m.next()
		m.oneTimeCodes[email] = append(m.oneTimeCodes[email], code)
		return m.newSession(email, model.CodeRequired, code)
	default:
		return model.AuthResult{Status: model.Active, Tokens: m.issueTokens(a.sub)}
	}
}

func (m *Cognito) newSession(email string, status model.SessionStatus, code string) model.AuthResult {
	id := "session-" + m.next()
	m.sessions[id] = &session{email: email, status: status, code: code}
	return model.AuthResult{Status: status, Session: id}
}

func (m *Cognito) session(email, id string, status model.SessionStatus) (*session, *account, error) {
	s, ok := m.sessions[id]
	if !ok || s.expired || s.email != email || s.status != status {
		return nil, nil, apperr.Conflict("有効期限が切れています。ログインからやり直してください")
	}
	a, ok := m.accounts[email]
	if !ok {
		return nil, nil, apperr.Conflict("有効期限が切れています。ログインからやり直してください")
	}
	return s, a, nil
}

func (m *Cognito) RespondNewPassword(_ context.Context, email, sessionID, newPassword string) (model.AuthResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, a, err := m.session(email, sessionID, model.NewPasswordRequired)
	if err != nil {
		return model.AuthResult{}, err
	}
	delete(m.sessions, sessionID)
	a.password = newPassword
	a.newPasswordRequired = false
	return m.nextChallenge(email, a), nil
}

func (m *Cognito) RespondEmailOTP(_ context.Context, email, sessionID, code string) (model.AuthResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, a, err := m.session(email, sessionID, model.CodeRequired)
	if err != nil {
		return model.AuthResult{}, err
	}
	if code != s.code {
		return model.AuthResult{}, apperr.Invalid("ワンタイムコードが正しくありません")
	}
	delete(m.sessions, sessionID)
	return model.AuthResult{Status: model.Active, Tokens: m.issueTokens(a.sub)}, nil
}

func (m *Cognito) VerifyAccessToken(_ context.Context, token string) (uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sub, ok := m.tokens[token]
	if !ok {
		return uuid.Nil, apperr.Unauthorized("ログインしてください")
	}
	return sub, nil
}

func (m *Cognito) RefreshTokens(context.Context, string) (model.Tokens, error) {
	return model.Tokens{}, apperr.Unauthorized("ログインしてください")
}

func (m *Cognito) SignOut(_ context.Context, sub uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signedOut = append(m.signedOut, sub)
	return nil
}

func (m *Cognito) GetAccount(_ context.Context, sub uuid.UUID) (model.AuthAccount, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for email, a := range m.accounts {
		if a.sub == sub {
			return model.AuthAccount{Email: email, OneTimeCodeEnabled: a.oneTimeCode}, nil
		}
	}
	return model.AuthAccount{}, fmt.Errorf("mock: account %s not found", sub)
}

func (m *Cognito) SetOneTimeCode(_ context.Context, sub uuid.UUID, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range m.accounts {
		if a.sub == sub {
			a.oneTimeCode = enabled
			return nil
		}
	}
	return fmt.Errorf("mock: account %s not found", sub)
}
