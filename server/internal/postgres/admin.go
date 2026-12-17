package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (d *DB) GetAdminByCognitoSub(ctx context.Context, sub uuid.UUID) (model.Admin, error) {
	var a model.Admin
	if err := d.GetContext(ctx, &a, `
		SELECT id, cognito_sub, email
		FROM admins
		WHERE cognito_sub = $1`, sub); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Admin{}, apperr.NotFound("システム管理者が見つかりません")
		}
		return model.Admin{}, fmt.Errorf("postgres.GetAdminByCognitoSub: %w", err)
	}
	return a, nil
}
