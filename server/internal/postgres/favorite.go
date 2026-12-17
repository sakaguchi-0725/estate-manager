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

func (d *DB) GetFavorite(ctx context.Context, userID, propertyID uuid.UUID) (model.Favorite, error) {
	var f model.Favorite
	if err := d.GetContext(ctx, &f, `
		SELECT user_id, property_id, created_at
		FROM favorites
		WHERE user_id = $1 AND property_id = $2`, userID, propertyID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Favorite{}, apperr.NotFound("お気に入りに登録されていません")
		}
		return model.Favorite{}, fmt.Errorf("postgres.GetFavorite: %w", err)
	}
	return f, nil
}

func (d *DB) ListFavorites(ctx context.Context, userID uuid.UUID, p model.Pagination) ([]model.Favorite, int, error) {
	var total int
	if err := d.GetContext(ctx, &total, `SELECT count(*) FROM favorites WHERE user_id = $1`, userID); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListFavorites: %w", err)
	}

	var favs []model.Favorite
	if err := d.SelectContext(ctx, &favs, `
		SELECT user_id, property_id, created_at
		FROM favorites
		WHERE user_id = $1
		ORDER BY created_at DESC, property_id DESC
		LIMIT $2 OFFSET $3`, userID, p.Limit(), p.Offset()); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListFavorites: %w", err)
	}
	return favs, total, nil
}

func (d *DB) CreateFavorite(ctx context.Context, f *model.Favorite) error {
	if err := d.GetContext(ctx, &f.CreatedAt, `
		INSERT INTO favorites (user_id, property_id)
		VALUES ($1, $2)
		RETURNING created_at`, f.UserID, f.PropertyID); err != nil {
		if isUniqueViolation(err) {
			return apperr.AlreadyExists("この物件は既にお気に入りに登録されています")
		}
		return fmt.Errorf("postgres.CreateFavorite: %w", err)
	}
	return nil
}

func (d *DB) DeleteFavorite(ctx context.Context, userID, propertyID uuid.UUID) error {
	res, err := d.ExecContext(ctx, `DELETE FROM favorites WHERE user_id = $1 AND property_id = $2`, userID, propertyID)
	if err != nil {
		return fmt.Errorf("postgres.DeleteFavorite: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("postgres.DeleteFavorite: %w", err)
	}
	if n == 0 {
		return apperr.NotFound("お気に入りに登録されていません")
	}
	return nil
}
