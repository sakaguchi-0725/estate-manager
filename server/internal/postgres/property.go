package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/sakaguchi-0725/estate-manager/server/internal/apperr"
	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

const propertyColumns = `p.id, p.store_id, p.name, p.address, p.rent, p.management_fee, p.deposit, p.key_money,
	p.layout, p.published, p.created_at, p.updated_at`

func (d *DB) GetProperty(ctx context.Context, id uuid.UUID) (model.Property, error) {
	return d.getProperty(ctx, "postgres.GetProperty", "", id)
}

func (d *DB) GetPropertyForUpdate(ctx context.Context, id uuid.UUID) (model.Property, error) {
	return d.getProperty(ctx, "postgres.GetPropertyForUpdate", " FOR UPDATE", id)
}

func (d *DB) getProperty(ctx context.Context, op, lock string, id uuid.UUID) (model.Property, error) {
	var p model.Property
	if err := d.GetContext(ctx, &p, `
		SELECT `+propertyColumns+`
		FROM properties p
		WHERE p.id = $1`+lock, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Property{}, apperr.NotFound("物件が見つかりません")
		}
		return model.Property{}, fmt.Errorf("%s: %w", op, err)
	}
	props := []model.Property{p}
	if err := d.loadPropertyChildren(ctx, props); err != nil {
		return model.Property{}, fmt.Errorf("%s: %w", op, err)
	}
	return props[0], nil
}

func (d *DB) CreateProperty(ctx context.Context, p *model.Property) error {
	return d.WithTx(ctx, func(ctx context.Context) error {
		if err := d.GetContext(ctx, p, `
			INSERT INTO properties AS p (id, store_id, name, address, rent, management_fee, deposit, key_money, layout, published)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING `+propertyColumns,
			p.ID, p.StoreID, p.Name, p.Address, p.Rent, p.ManagementFee, p.Deposit, p.KeyMoney, p.Layout, p.Published); err != nil {
			return fmt.Errorf("postgres.CreateProperty: %w", err)
		}
		return d.savePropertyChildren(ctx, p, "postgres.CreateProperty")
	})
}

func (d *DB) UpdateProperty(ctx context.Context, p *model.Property) error {
	return d.WithTx(ctx, func(ctx context.Context) error {
		if err := d.GetContext(ctx, p, `
			UPDATE properties p
			SET name = $2, address = $3, rent = $4, management_fee = $5, deposit = $6, key_money = $7, layout = $8, published = $9
			WHERE p.id = $1
			RETURNING `+propertyColumns,
			p.ID, p.Name, p.Address, p.Rent, p.ManagementFee, p.Deposit, p.KeyMoney, p.Layout, p.Published); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.NotFound("物件が見つかりません")
			}
			return fmt.Errorf("postgres.UpdateProperty: %w", err)
		}
		for _, table := range []string{"property_stations", "property_images"} {
			if _, err := d.ExecContext(ctx, `DELETE FROM `+table+` WHERE property_id = $1`, p.ID); err != nil {
				return fmt.Errorf("postgres.UpdateProperty: %w", err)
			}
		}
		return d.savePropertyChildren(ctx, p, "postgres.UpdateProperty")
	})
}

func (d *DB) savePropertyChildren(ctx context.Context, p *model.Property, op string) error {
	for _, s := range p.NearestStations {
		if _, err := d.ExecContext(ctx, `
			INSERT INTO property_stations (property_id, station_id, walk_minutes)
			VALUES ($1, $2, $3)`, p.ID, s.StationID, s.WalkMinutes); err != nil {
			if isForeignKeyViolation(err) {
				return apperr.Invalid("存在しない駅が指定されています")
			}
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	for _, img := range p.Images {
		if _, err := d.ExecContext(ctx, `
			INSERT INTO property_images (id, property_id, storage_key, display_order)
			VALUES ($1, $2, $3, $4)`, img.ID, p.ID, img.StorageKey, img.DisplayOrder); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	return nil
}

func (d *DB) ListProperties(ctx context.Context, f *model.PropertyFilter) ([]model.Property, int, error) {
	where, args := propertyFilterWhere(f)

	var total int
	if err := d.GetContext(ctx, &total, "SELECT count(*) FROM properties p"+where, args...); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListProperties: %w", err)
	}

	args = append(args, f.Pagination.Limit(), f.Pagination.Offset())
	query := fmt.Sprintf(`
		SELECT `+propertyColumns+`
		FROM properties p%s
		ORDER BY created_at DESC, id DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))

	var props []model.Property
	if err := d.SelectContext(ctx, &props, query, args...); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListProperties: %w", err)
	}

	if err := d.loadPropertyChildren(ctx, props); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListProperties: %w", err)
	}
	return props, total, nil
}

func propertyFilterWhere(f *model.PropertyFilter) (string, []any) {
	var (
		conds []string
		args  []any
	)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if f.IDs != nil {
		conds = append(conds, "p.id = ANY("+arg(pq.Array(uuidStrings(f.IDs)))+"::uuid[])")
	}
	if f.StoreID != nil {
		conds = append(conds, "p.store_id = "+arg(*f.StoreID))
	}
	if f.PublishedOnly {
		conds = append(conds, "p.published")
	}
	if f.MinRent != nil {
		conds = append(conds, "p.rent >= "+arg(*f.MinRent))
	}
	if f.MaxRent != nil {
		conds = append(conds, "p.rent <= "+arg(*f.MaxRent))
	}
	if len(f.Layouts) > 0 {
		layouts := make([]string, len(f.Layouts))
		for i, l := range f.Layouts {
			layouts[i] = string(l)
		}
		conds = append(conds, "p.layout = ANY("+arg(pq.Array(layouts))+")")
	}

	var stationConds []string
	if len(f.StationIDs) > 0 {
		stationConds = append(stationConds, "ps.station_id = ANY("+arg(pq.Array(f.StationIDs))+")")
	}
	if f.MaxWalkMinutes != nil {
		stationConds = append(stationConds, "ps.walk_minutes <= "+arg(*f.MaxWalkMinutes))
	}
	if len(stationConds) > 0 {
		conds = append(conds, "EXISTS (SELECT 1 FROM property_stations ps WHERE ps.property_id = p.id AND "+
			strings.Join(stationConds, " AND ")+")")
	}

	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func (d *DB) loadPropertyChildren(ctx context.Context, props []model.Property) error {
	if len(props) == 0 {
		return nil
	}

	ids := make([]string, len(props))
	for i := range props {
		ids[i] = props[i].ID.String()
	}

	var stations []struct {
		PropertyID uuid.UUID `db:"property_id"`
		model.NearestStation
	}
	if err := d.SelectContext(ctx, &stations, `
		SELECT property_id, station_id, walk_minutes
		FROM property_stations
		WHERE property_id = ANY($1)
		ORDER BY walk_minutes, station_id`, pq.Array(ids)); err != nil {
		return err
	}

	var images []struct {
		PropertyID uuid.UUID `db:"property_id"`
		model.PropertyImage
	}
	if err := d.SelectContext(ctx, &images, `
		SELECT id, property_id, storage_key, display_order
		FROM property_images
		WHERE property_id = ANY($1)
		ORDER BY display_order`, pq.Array(ids)); err != nil {
		return err
	}

	index := make(map[uuid.UUID]*model.Property, len(props))
	for i := range props {
		index[props[i].ID] = &props[i]
	}
	for _, s := range stations {
		p := index[s.PropertyID]
		p.NearestStations = append(p.NearestStations, s.NearestStation)
	}
	for _, img := range images {
		p := index[img.PropertyID]
		p.Images = append(p.Images, img.PropertyImage)
	}
	return nil
}

func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}
