package postgres

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (d *DB) ListStations(ctx context.Context, ids []int64) ([]model.Station, error) {
	var stations []model.Station
	if err := d.SelectContext(ctx, &stations, `
		SELECT id, name
		FROM stations
		WHERE id = ANY($1)
		ORDER BY id`, pq.Array(ids)); err != nil {
		return nil, fmt.Errorf("postgres.ListStations: %w", err)
	}
	return stations, nil
}
