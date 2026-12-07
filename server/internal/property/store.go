package property

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	ListProperties(ctx context.Context, f *Filter) ([]model.Property, int, error)
	ListStations(ctx context.Context, ids []int64) ([]model.Station, error)
}

type Filter struct {
	StationIDs     []int64
	MinRent        *int
	MaxRent        *int
	Layouts        []model.Layout
	MaxWalkMinutes *int
	PublishedOnly  bool
	Pagination     model.Pagination
}
