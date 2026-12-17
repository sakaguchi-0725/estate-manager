package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

func (d *DB) GetUserByCognitoSub(ctx context.Context, sub uuid.UUID) (model.User, error) {
	var u model.User
	if err := d.GetContext(ctx, &u, `
		SELECT id, cognito_sub, last_name, first_name, email, phone
		FROM users
		WHERE cognito_sub = $1`, sub); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, apperr.NotFound("ユーザーが見つかりません")
		}
		return model.User{}, fmt.Errorf("postgres.GetUserByCognitoSub: %w", err)
	}

	return u, nil
}

func (d *DB) CreateUser(ctx context.Context, u *model.User) error {
	if err := d.GetContext(ctx, &u.ID, `
		INSERT INTO users (cognito_sub, last_name, first_name, email, phone)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`, u.CognitoSub, u.LastName, u.FirstName, u.Email, u.Phone); err != nil {
		if isUniqueViolation(err) {
			return apperr.Conflict("ユーザーは登録済みです")
		}
		return fmt.Errorf("postgres.CreateUser: %w", err)
	}
	return nil
}

func isUniqueViolation(err error) bool {
	pqErr, ok := errors.AsType[*pq.Error](err)
	return ok && pqErr.Code == uniqueViolation
}

func isForeignKeyViolation(err error) bool {
	pqErr, ok := errors.AsType[*pq.Error](err)
	return ok && pqErr.Code == foreignKeyViolation
}
