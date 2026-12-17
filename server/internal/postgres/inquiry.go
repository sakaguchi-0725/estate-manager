package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/inquiry"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const inquiryColumns = `q.id, q.property_id, q.user_id, q.last_name, q.first_name, q.email, q.phone, q.body, q.created_at, q.updated_at`

func (d *DB) GetInquiry(ctx context.Context, id uuid.UUID) (model.Inquiry, error) {
	var q model.Inquiry
	if err := d.GetContext(ctx, &q, `
		SELECT `+inquiryColumns+`
		FROM inquiries q
		WHERE q.id = $1`, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Inquiry{}, apperr.NotFound("問い合わせが見つかりません")
		}
		return model.Inquiry{}, fmt.Errorf("postgres.GetInquiry: %w", err)
	}
	return q, nil
}

func (d *DB) ListInquiries(ctx context.Context, f *inquiry.Filter) ([]model.Inquiry, int, error) {
	var total int
	if err := d.GetContext(ctx, &total, `
		SELECT count(*)
		FROM inquiries q
		JOIN properties p ON p.id = q.property_id
		WHERE p.store_id = $1`, f.StoreID); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListInquiries: %w", err)
	}

	var qs []model.Inquiry
	if err := d.SelectContext(ctx, &qs, `
		SELECT `+inquiryColumns+`
		FROM inquiries q
		JOIN properties p ON p.id = q.property_id
		WHERE p.store_id = $1
		ORDER BY q.created_at DESC, q.id DESC
		LIMIT $2 OFFSET $3`, f.StoreID, f.Pagination.Limit(), f.Pagination.Offset()); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListInquiries: %w", err)
	}
	return qs, total, nil
}

func (d *DB) CreateInquiry(ctx context.Context, q *model.Inquiry) error {
	if err := d.GetContext(ctx, q, `
		INSERT INTO inquiries AS q (property_id, user_id, last_name, first_name, email, phone, body)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+inquiryColumns,
		q.PropertyID, q.UserID, q.LastName, q.FirstName, q.Email, q.Phone, q.Body); err != nil {
		return fmt.Errorf("postgres.CreateInquiry: %w", err)
	}
	return nil
}
