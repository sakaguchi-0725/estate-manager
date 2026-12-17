package line

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type Store interface {
	ListLines(ctx context.Context, p model.Pagination) ([]model.Line, int, error)
	ListStations(ctx context.Context, ids []int64) ([]model.Station, error)
}

type UseCase struct {
	store Store
}

func New(s Store) *UseCase {
	return &UseCase{store: s}
}
