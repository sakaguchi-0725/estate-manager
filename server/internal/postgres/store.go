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

const storeColumns = `s.id, s.name, s.address,
	s.license_authority AS "license.authority",
	s.license_renewal_count AS "license.renewal_count",
	s.license_number AS "license.number"`

func (d *DB) GetStore(ctx context.Context, id uuid.UUID) (model.Store, error) {
	st, err := d.getStore(ctx, `
		SELECT `+storeColumns+`
		FROM stores s
		WHERE s.id = $1`, id)
	if err != nil {
		return model.Store{}, wrapStoreError("postgres.GetStore", err)
	}
	return st, nil
}

func (d *DB) GetStoreForUpdate(ctx context.Context, id uuid.UUID) (model.Store, error) {
	st, err := d.getStore(ctx, `
		SELECT `+storeColumns+`
		FROM stores s
		WHERE s.id = $1
		FOR UPDATE`, id)
	if err != nil {
		return model.Store{}, wrapStoreError("postgres.GetStoreForUpdate", err)
	}
	return st, nil
}

func (d *DB) GetStoreByStaffEmail(ctx context.Context, email string) (model.Store, error) {
	st, err := d.getStore(ctx, `
		SELECT `+storeColumns+`
		FROM stores s
		JOIN staffs f ON f.store_id = s.id
		WHERE f.email = $1`, email)
	if err != nil {
		return model.Store{}, wrapStoreError("postgres.GetStoreByStaffEmail", err)
	}
	return st, nil
}

func (d *DB) GetStoreByStaffCognitoSub(ctx context.Context, sub uuid.UUID) (model.Store, error) {
	st, err := d.getStore(ctx, `
		SELECT `+storeColumns+`
		FROM stores s
		JOIN staffs f ON f.store_id = s.id
		WHERE f.cognito_sub = $1`, sub)
	if err != nil {
		return model.Store{}, wrapStoreError("postgres.GetStoreByStaffCognitoSub", err)
	}
	return st, nil
}

func (d *DB) getStore(ctx context.Context, query string, args ...any) (model.Store, error) {
	var st model.Store
	if err := d.GetContext(ctx, &st, query, args...); err != nil {
		return model.Store{}, err
	}
	if err := d.SelectContext(ctx, &st.Staffs, `
		SELECT id, cognito_sub, last_name, first_name, email, role
		FROM staffs
		WHERE store_id = $1
		ORDER BY created_at, id`, st.ID); err != nil {
		return model.Store{}, err
	}
	return st, nil
}

func (d *DB) CreateStore(ctx context.Context, s *model.Store) error {
	return d.WithTx(ctx, func(ctx context.Context) error {
		if err := d.GetContext(ctx, &s.ID, `
			INSERT INTO stores (name, address, license_authority, license_renewal_count, license_number)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id`, s.Name, s.Address, s.License.Authority, s.License.RenewalCount, s.License.Number); err != nil {
			return fmt.Errorf("postgres.CreateStore: %w", err)
		}
		for i := range s.Staffs {
			if err := d.saveStaff(ctx, s.ID, &s.Staffs[i]); err != nil {
				if isUniqueViolation(err) {
					return apperr.AlreadyExists("このメールアドレスは既に店舗スタッフとして登録されています")
				}
				return fmt.Errorf("postgres.CreateStore: %w", err)
			}
		}
		return nil
	})
}

func (d *DB) UpdateStore(ctx context.Context, s *model.Store) error {
	return d.WithTx(ctx, func(ctx context.Context) error {
		res, err := d.ExecContext(ctx, `
			UPDATE stores
			SET name = $2, address = $3, license_authority = $4, license_renewal_count = $5, license_number = $6
			WHERE id = $1`, s.ID, s.Name, s.Address, s.License.Authority, s.License.RenewalCount, s.License.Number)
		if err != nil {
			return fmt.Errorf("postgres.UpdateStore: %w", err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("postgres.UpdateStore: %w", err)
		}
		if n == 0 {
			return apperr.NotFound("店舗が見つかりません")
		}

		ids := make([]string, 0, len(s.Staffs))
		for i := range s.Staffs {
			if s.Staffs[i].ID != uuid.Nil {
				ids = append(ids, s.Staffs[i].ID.String())
			}
		}
		if _, err := d.ExecContext(ctx, `
			DELETE FROM staffs
			WHERE store_id = $1 AND id <> ALL($2::uuid[])`, s.ID, pq.Array(ids)); err != nil {
			return fmt.Errorf("postgres.UpdateStore: %w", err)
		}

		for i := range s.Staffs {
			if err := d.saveStaff(ctx, s.ID, &s.Staffs[i]); err != nil {
				if isUniqueViolation(err) {
					return apperr.AlreadyExists("このメールアドレスは既に店舗スタッフとして登録されています")
				}
				return fmt.Errorf("postgres.UpdateStore: %w", err)
			}
		}
		return nil
	})
}

func (d *DB) saveStaff(ctx context.Context, storeID uuid.UUID, st *model.Staff) error {
	if st.ID == uuid.Nil {
		return d.GetContext(ctx, &st.ID, `
			INSERT INTO staffs (store_id, cognito_sub, last_name, first_name, email, role)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`, storeID, st.CognitoSub, st.LastName, st.FirstName, st.Email, st.Role)
	}
	_, err := d.ExecContext(ctx, `
		UPDATE staffs
		SET last_name = $3, first_name = $4, email = $5, role = $6
		WHERE id = $1 AND store_id = $2`, st.ID, storeID, st.LastName, st.FirstName, st.Email, st.Role)
	return err
}

func wrapStoreError(op string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.NotFound("店舗が見つかりません")
	}
	return fmt.Errorf("%s: %w", op, err)
}
