package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type AuthenticateInput struct {
	AccessToken  string
	RefreshToken string
}

type AuthenticateOutput struct {
	Context      context.Context
	AccessToken  string
	RefreshToken string
}

func unauthenticated() error {
	return apperr.Unauthorized("ログインしてください")
}

func invalidCredentials() error {
	return apperr.Unauthorized("メールアドレスまたはパスワードが正しくありません")
}

func unexpectedStatus(op string, s model.SessionStatus) error {
	return fmt.Errorf("%s: unexpected session status %q", op, s)
}

func verifyToken(ctx context.Context, p AuthProvider, in AuthenticateInput) (uuid.UUID, model.Tokens, error) {
	if in.AccessToken != "" {
		sub, err := p.VerifyAccessToken(ctx, in.AccessToken)
		if err == nil {
			return sub, model.Tokens{}, nil
		}
		if !apperr.IsKind(err, apperr.KindUnauthorized) {
			return uuid.Nil, model.Tokens{}, err
		}
	}
	if in.RefreshToken == "" {
		return uuid.Nil, model.Tokens{}, unauthenticated()
	}

	tokens, err := p.RefreshTokens(ctx, in.RefreshToken)
	if err != nil {
		return uuid.Nil, model.Tokens{}, err
	}
	sub, err := p.VerifyAccessToken(ctx, tokens.AccessToken)
	if err != nil {
		return uuid.Nil, model.Tokens{}, err
	}
	return sub, tokens, nil
}

func authenticated(ctx context.Context, tokens model.Tokens) AuthenticateOutput {
	return AuthenticateOutput{Context: ctx, AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken}
}
