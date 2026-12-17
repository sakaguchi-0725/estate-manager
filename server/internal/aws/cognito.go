package aws

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/google/uuid"
	"github.com/lestrrat-go/httprc/v3"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/config"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const emailOTP = "EMAIL_OTP"

type Cognito struct {
	client     *cip.Client
	userPoolID string
	clientID   string
	issuer     string
	keys       jwk.Set
}

func NewCognito(ctx context.Context, region string, cfg config.Cognito) (*Cognito, error) {
	awsCfg, err := loadConfig(ctx, region)
	if err != nil {
		return nil, err
	}
	issuer := fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", region, cfg.UserPoolID)
	jwksURL := issuer + "/.well-known/jwks.json"

	cache, err := jwk.NewCache(ctx, httprc.NewClient())
	if err != nil {
		return nil, fmt.Errorf("aws.NewCognito: %w", err)
	}
	if err = cache.Register(ctx, jwksURL); err != nil {
		return nil, fmt.Errorf("aws.NewCognito: %w", err)
	}
	keys, err := cache.CachedSet(jwksURL)
	if err != nil {
		return nil, fmt.Errorf("aws.NewCognito: %w", err)
	}

	return &Cognito{
		client:     cip.NewFromConfig(awsCfg),
		userPoolID: cfg.UserPoolID,
		clientID:   cfg.ClientID,
		issuer:     issuer,
		keys:       keys,
	}, nil
}

func (c *Cognito) SignUp(ctx context.Context, email, password string) error {
	_, err := c.client.SignUp(ctx, &cip.SignUpInput{
		ClientId: aws.String(c.clientID),
		Username: aws.String(email),
		Password: aws.String(password),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
		},
	})
	switch {
	case err == nil:
		return nil
	case isErr[*types.UsernameExistsException](err):
		return apperr.AlreadyExists("このメールアドレスは既に登録されています")
	case isErr[*types.InvalidPasswordException](err):
		return apperr.Invalid("パスワードが条件を満たしていません")
	default:
		return fmt.Errorf("aws.SignUp: %w", err)
	}
}

func (c *Cognito) ConfirmSignUp(ctx context.Context, email, code string) error {
	_, err := c.client.ConfirmSignUp(ctx, &cip.ConfirmSignUpInput{
		ClientId:         aws.String(c.clientID),
		Username:         aws.String(email),
		ConfirmationCode: aws.String(code),
	})
	switch {
	case err == nil:
		return nil
	case isErr[*types.CodeMismatchException](err):
		return apperr.Invalid("確認コードが正しくありません")
	case isErr[*types.ExpiredCodeException](err):
		return apperr.Conflict("確認コードの有効期限が切れています。確認コードを送り直してください")
	case isErr[*types.NotAuthorizedException](err), isErr[*types.UserNotFoundException](err):
		return apperr.Conflict("メールアドレスの確認待ちではありません")
	default:
		return fmt.Errorf("aws.ConfirmSignUp: %w", err)
	}
}

func (c *Cognito) ResendConfirmationCode(ctx context.Context, email string) error {
	_, err := c.client.ResendConfirmationCode(ctx, &cip.ResendConfirmationCodeInput{
		ClientId: aws.String(c.clientID),
		Username: aws.String(email),
	})
	switch {
	case err == nil:
		return nil
	case isErr[*types.InvalidParameterException](err), isErr[*types.UserNotFoundException](err):
		return apperr.Conflict("メールアドレスの確認待ちではありません")
	default:
		return fmt.Errorf("aws.ResendConfirmationCode: %w", err)
	}
}

func (c *Cognito) SignIn(ctx context.Context, email, password string) (model.AuthResult, error) {
	out, err := c.client.InitiateAuth(ctx, &cip.InitiateAuthInput{
		ClientId: aws.String(c.clientID),
		AuthFlow: types.AuthFlowTypeUserPasswordAuth,
		AuthParameters: map[string]string{
			"USERNAME": email,
			"PASSWORD": password,
		},
	})
	switch {
	case err == nil:
		return authResult("aws.SignIn", out.ChallengeName, out.Session, out.AuthenticationResult)
	case isErr[*types.UserNotConfirmedException](err):
		return model.AuthResult{Status: model.EmailVerificationRequired}, nil
	case isErr[*types.NotAuthorizedException](err),
		isErr[*types.UserNotFoundException](err),
		isErr[*types.PasswordResetRequiredException](err):
		return model.AuthResult{}, apperr.Unauthorized("メールアドレスまたはパスワードが正しくありません")
	default:
		return model.AuthResult{}, fmt.Errorf("aws.SignIn: %w", err)
	}
}

func (c *Cognito) RespondNewPassword(ctx context.Context, email, session, newPassword string) (model.AuthResult, error) {
	out, err := c.client.RespondToAuthChallenge(ctx, &cip.RespondToAuthChallengeInput{
		ClientId:      aws.String(c.clientID),
		ChallengeName: types.ChallengeNameTypeNewPasswordRequired,
		Session:       aws.String(session),
		ChallengeResponses: map[string]string{
			"USERNAME":     email,
			"NEW_PASSWORD": newPassword,
		},
	})
	switch {
	case err == nil:
		return authResult("aws.RespondNewPassword", out.ChallengeName, out.Session, out.AuthenticationResult)
	case isErr[*types.InvalidPasswordException](err):
		return model.AuthResult{}, apperr.Invalid("パスワードが条件を満たしていません")
	case isErr[*types.NotAuthorizedException](err), isErr[*types.ExpiredCodeException](err):
		return model.AuthResult{}, apperr.Conflict("有効期限が切れています。ログインからやり直してください")
	default:
		return model.AuthResult{}, fmt.Errorf("aws.RespondNewPassword: %w", err)
	}
}

func (c *Cognito) RespondEmailOTP(ctx context.Context, email, session, code string) (model.AuthResult, error) {
	out, err := c.client.RespondToAuthChallenge(ctx, &cip.RespondToAuthChallengeInput{
		ClientId:      aws.String(c.clientID),
		ChallengeName: types.ChallengeNameTypeEmailOtp,
		Session:       aws.String(session),
		ChallengeResponses: map[string]string{
			"USERNAME":       email,
			"EMAIL_OTP_CODE": code,
		},
	})
	switch {
	case err == nil:
		return authResult("aws.RespondEmailOTP", out.ChallengeName, out.Session, out.AuthenticationResult)
	case isErr[*types.CodeMismatchException](err):
		return model.AuthResult{}, apperr.Invalid("ワンタイムコードが正しくありません")
	case isErr[*types.NotAuthorizedException](err), isErr[*types.ExpiredCodeException](err):
		return model.AuthResult{}, apperr.Conflict("有効期限が切れています。ログインからやり直してください")
	default:
		return model.AuthResult{}, fmt.Errorf("aws.RespondEmailOTP: %w", err)
	}
}

func (c *Cognito) VerifyAccessToken(_ context.Context, token string) (uuid.UUID, error) {
	t, err := jwt.ParseString(token,
		jwt.WithKeySet(c.keys),
		jwt.WithIssuer(c.issuer),
		jwt.WithClaimValue("token_use", "access"),
		jwt.WithClaimValue("client_id", c.clientID),
	)
	if err != nil {
		return uuid.Nil, apperr.Unauthorized("ログインしてください").Wrap(err)
	}

	subject, ok := t.Subject()
	if !ok {
		return uuid.Nil, apperr.Unauthorized("ログインしてください")
	}
	sub, err := uuid.Parse(subject)
	if err != nil {
		return uuid.Nil, apperr.Unauthorized("ログインしてください").Wrap(err)
	}
	return sub, nil
}

func (c *Cognito) RefreshTokens(ctx context.Context, refreshToken string) (model.Tokens, error) {
	out, err := c.client.InitiateAuth(ctx, &cip.InitiateAuthInput{
		ClientId:       aws.String(c.clientID),
		AuthFlow:       types.AuthFlowTypeRefreshTokenAuth,
		AuthParameters: map[string]string{"REFRESH_TOKEN": refreshToken},
	})
	switch {
	case err == nil:
		if out.AuthenticationResult == nil {
			return model.Tokens{}, errors.New("aws.RefreshTokens: no authentication result")
		}
		tokens := toTokens(out.AuthenticationResult)
		if tokens.RefreshToken == "" {
			tokens.RefreshToken = refreshToken
		}
		return tokens, nil
	case isErr[*types.NotAuthorizedException](err), isErr[*types.UserNotFoundException](err):
		return model.Tokens{}, apperr.Unauthorized("ログインしてください")
	default:
		return model.Tokens{}, fmt.Errorf("aws.RefreshTokens: %w", err)
	}
}

func (c *Cognito) SignOut(ctx context.Context, sub uuid.UUID) error {
	if _, err := c.client.AdminUserGlobalSignOut(ctx, &cip.AdminUserGlobalSignOutInput{
		UserPoolId: aws.String(c.userPoolID),
		Username:   aws.String(sub.String()),
	}); err != nil {
		return fmt.Errorf("aws.SignOut: %w", err)
	}
	return nil
}

func (c *Cognito) CreateAccount(ctx context.Context, email string) (uuid.UUID, error) {
	out, err := c.client.AdminCreateUser(ctx, &cip.AdminCreateUserInput{
		UserPoolId: aws.String(c.userPoolID),
		Username:   aws.String(email),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
			{Name: aws.String("email_verified"), Value: aws.String("true")},
		},
		DesiredDeliveryMediums: []types.DeliveryMediumType{types.DeliveryMediumTypeEmail},
	})
	switch {
	case err == nil:
	case isErr[*types.UsernameExistsException](err):
		return uuid.Nil, apperr.AlreadyExists("このメールアドレスは既に店舗スタッフとして登録されています")
	default:
		return uuid.Nil, fmt.Errorf("aws.CreateAccount: %w", err)
	}

	if out.User != nil {
		for _, attr := range out.User.Attributes {
			if aws.ToString(attr.Name) == "sub" {
				sub, err := uuid.Parse(aws.ToString(attr.Value))
				if err != nil {
					return uuid.Nil, fmt.Errorf("aws.CreateAccount: %w", err)
				}
				return sub, nil
			}
		}
	}
	return uuid.Nil, errors.New("aws.CreateAccount: sub not found")
}

func (c *Cognito) DeleteAccount(ctx context.Context, sub uuid.UUID) error {
	if _, err := c.client.AdminDeleteUser(ctx, &cip.AdminDeleteUserInput{
		UserPoolId: aws.String(c.userPoolID),
		Username:   aws.String(sub.String()),
	}); err != nil {
		return fmt.Errorf("aws.DeleteAccount: %w", err)
	}
	return nil
}

func (c *Cognito) GetAccount(ctx context.Context, sub uuid.UUID) (model.AuthAccount, error) {
	out, err := c.client.AdminGetUser(ctx, &cip.AdminGetUserInput{
		UserPoolId: aws.String(c.userPoolID),
		Username:   aws.String(sub.String()),
	})
	if err != nil {
		return model.AuthAccount{}, fmt.Errorf("aws.GetAccount: %w", err)
	}

	acc := model.AuthAccount{OneTimeCodeEnabled: slices.Contains(out.UserMFASettingList, emailOTP)}
	for _, attr := range out.UserAttributes {
		if aws.ToString(attr.Name) == "email" {
			acc.Email = aws.ToString(attr.Value)
		}
	}
	return acc, nil
}

func (c *Cognito) SetOneTimeCode(ctx context.Context, sub uuid.UUID, enabled bool) error {
	if _, err := c.client.AdminSetUserMFAPreference(ctx, &cip.AdminSetUserMFAPreferenceInput{
		UserPoolId:       aws.String(c.userPoolID),
		Username:         aws.String(sub.String()),
		EmailMfaSettings: &types.EmailMfaSettingsType{Enabled: enabled, PreferredMfa: enabled},
	}); err != nil {
		return fmt.Errorf("aws.SetOneTimeCode: %w", err)
	}
	return nil
}

func authResult(op string, challenge types.ChallengeNameType, session *string, res *types.AuthenticationResultType) (model.AuthResult, error) {
	switch challenge {
	case "":
		if res == nil {
			return model.AuthResult{}, fmt.Errorf("%s: no authentication result", op)
		}
		return model.AuthResult{Status: model.Active, Tokens: toTokens(res)}, nil
	case types.ChallengeNameTypeEmailOtp:
		return model.AuthResult{Status: model.CodeRequired, Session: aws.ToString(session)}, nil
	case types.ChallengeNameTypeNewPasswordRequired:
		return model.AuthResult{Status: model.NewPasswordRequired, Session: aws.ToString(session)}, nil
	default:
		return model.AuthResult{}, fmt.Errorf("%s: unsupported challenge %q", op, challenge)
	}
}

func toTokens(res *types.AuthenticationResultType) model.Tokens {
	return model.Tokens{
		AccessToken:  aws.ToString(res.AccessToken),
		RefreshToken: aws.ToString(res.RefreshToken),
	}
}

func isErr[T error](err error) bool {
	_, ok := errors.AsType[T](err)
	return ok
}
