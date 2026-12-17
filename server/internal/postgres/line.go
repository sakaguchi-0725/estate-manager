package postgres

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

func (d *DB) ListLines(ctx context.Context, p model.Pagination) ([]model.Line, int, error) {
	var total int
	if err := d.GetContext(ctx, &total, `SELECT count(*) FROM lines`); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListLines: %w", err)
	}

	var lines []model.Line
	if err := d.SelectContext(ctx, &lines, `
		SELECT id, name
		FROM lines
		ORDER BY id
		LIMIT $1 OFFSET $2`, p.Limit(), p.Offset()); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListLines: %w", err)
	}
	if len(lines) == 0 {
		return lines, total, nil
	}

	ids := make([]int64, len(lines))
	index := make(map[int64]*model.Line, len(lines))
	for i := range lines {
		ids[i] = lines[i].ID
		index[lines[i].ID] = &lines[i]
	}

	var stations []struct {
		LineID int64 `db:"line_id"`
		model.LineStation
	}
	if err := d.SelectContext(ctx, &stations, `
		SELECT line_id, station_id, display_order
		FROM line_stations
		WHERE line_id = ANY($1)
		ORDER BY line_id, display_order`, pq.Array(ids)); err != nil {
		return nil, 0, fmt.Errorf("postgres.ListLines: %w", err)
	}
	for _, s := range stations {
		l := index[s.LineID]
		l.Stations = append(l.Stations, s.LineStation)
	}
	return lines, total, nil
}
