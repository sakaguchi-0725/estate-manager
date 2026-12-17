package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
	"github.com/sakaguchi-0725/estate-manager/server/internal/storeapplication"
)

const storeApplicationColumns = `id, store_name, address,
	license_authority AS "license.authority",
	license_renewal_count AS "license.renewal_count",
	license_number AS "license.number",
	manager_last_name, manager_first_name, manager_email,
	status, reviewer_id, reviewed_at, rejection_reason, store_id, created_at, updated_at`

func (d *DB) GetStoreApplication(ctx context.Context, id uuid.UUID) (model.StoreApplication, error) {
	return d.getStoreApplication(ctx, "postgres.GetStoreApplication", "", id)
}

func (d *DB) GetStoreApplicationForUpdate(ctx context.Context, id uuid.UUID) (model.StoreApplication, error) {
	return d.getStoreApplication(ctx, "postgres.GetStoreApplicationForUpdate", " FOR UPDATE", id)
}

func (d *DB) getStoreApplication(ctx context.Context, op, lock string, id uuid.UUID) (model.StoreApplication, error) {
	var a model.StoreApplication
	if err := d.GetContext(ctx, &a, `
		SELECT `+storeApplicationColumns+`
		FROM applications
		WHERE id = $1`+lock, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.StoreApplication{}, apperr.NotFound("申請が見つかりません")
		}
		return model.StoreApplication{}, fmt.Errorf("%s: %w", op, err)
	}
	return a, nil
}

func (d *DB) ListStoreApplications(ctx context.Context, f *storeapplication.Filter) ([]model.StoreApplication, int, error) {
	where, args := storeApplicationFilterWhere(f)

	var total int
	if err := d.GetContext(ctx, &total, "SELECT count(*) FROM applications"+where, args...); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListStoreApplications: %w", err)
	}

	args = append(args, f.Pagination.Limit(), f.Pagination.Offset())
	query := fmt.Sprintf(`
		SELECT %s
		FROM applications%s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, storeApplicationColumns, where, len(args)-1, len(args))

	apps := []model.StoreApplication{}
	if err := d.SelectContext(ctx, &apps, query, args...); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListStoreApplications: %w", err)
	}
	return apps, total, nil
}

func storeApplicationFilterWhere(f *storeapplication.Filter) (string, []any) {
	var (
		conds []string
		args  []any
	)
	add := func(cond string, arg any) {
		args = append(args, arg)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != nil {
		add("status = $%d", *f.Status)
	}
	if f.LicenseAuthority != nil {
		add("license_authority = $%d", *f.LicenseAuthority)
	}
	if f.LicenseNumber != nil {
		add("license_number = $%d", *f.LicenseNumber)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func (d *DB) CreateStoreApplication(ctx context.Context, a *model.StoreApplication) error {
	if err := d.GetContext(ctx, a, `
		INSERT INTO applications (
			store_name, address, license_authority, license_renewal_count, license_number,
			manager_last_name, manager_first_name, manager_email, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING `+storeApplicationColumns,
		a.StoreName, a.Address, a.License.Authority, a.License.RenewalCount, a.License.Number,
		a.ManagerLastName, a.ManagerFirstName, a.ManagerEmail, a.Status); err != nil {
		return fmt.Errorf("postgres.CreateStoreApplication: %w", err)
	}
	return nil
}

func (d *DB) UpdateStoreApplication(ctx context.Context, a *model.StoreApplication) error {
	if err := d.GetContext(ctx, a, `
		UPDATE applications
		SET status = $2, reviewer_id = $3, reviewed_at = $4, rejection_reason = $5, store_id = $6
		WHERE id = $1
		RETURNING `+storeApplicationColumns,
		a.ID, a.Status, a.ReviewerID, a.ReviewedAt, a.RejectionReason, a.StoreID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.NotFound("申請が見つかりません")
		}
		return fmt.Errorf("postgres.UpdateStoreApplication: %w", err)
	}
	return nil
}
