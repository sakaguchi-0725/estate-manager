package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
	"github.com/sakaguchi-0725/estate-manager/server/internal/property"
)

func (d *DB) ListProperties(ctx context.Context, f *property.Filter) ([]model.Property, int, error) {
	where, args := propertyFilterWhere(f)

	var total int
	if err := d.GetContext(ctx, &total, "SELECT count(*) FROM properties p"+where, args...); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListProperties: %w", err)
	}

	args = append(args, f.Pagination.Limit(), f.Pagination.Offset())
	query := fmt.Sprintf(`
		SELECT id, store_id, name, address, rent, management_fee, deposit, key_money, layout, published, created_at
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

func propertyFilterWhere(f *property.Filter) (string, []any) {
	var (
		conds []string
		args  []any
	)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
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
