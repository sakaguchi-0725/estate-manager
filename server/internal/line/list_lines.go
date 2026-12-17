package line

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/model"
)

type ListLinesInput struct {
	Page     *int
	PageSize *int
}

type ListLinesOutput struct {
	Lines     []LineOutput
	TotalSize int
}

type LineOutput struct {
	ID       int64
	Name     string
	Stations []LineStationOutput
}

type LineStationOutput struct {
	StationID   int64
	StationName string
}

func (u *UseCase) ListLines(ctx context.Context, in ListLinesInput) (ListLinesOutput, error) {
	lines, total, err := u.store.ListLines(ctx, model.NewPagination(in.Page, in.PageSize))
	if err != nil {
		return ListLinesOutput{}, err
	}

	var ids []int64
	for i := range lines {
		for _, s := range lines[i].Stations {
			ids = append(ids, s.StationID)
		}
	}
	stations, err := u.store.ListStations(ctx, ids)
	if err != nil {
		return ListLinesOutput{}, err
	}
	names := make(map[int64]string, len(stations))
	for _, s := range stations {
		names[s.ID] = s.Name
	}

	out := ListLinesOutput{Lines: make([]LineOutput, len(lines)), TotalSize: total}
	for i := range lines {
		l := &lines[i]
		ls := make([]LineStationOutput, len(l.Stations))
		for j, s := range l.Stations {
			ls[j] = LineStationOutput{StationID: s.StationID, StationName: names[s.StationID]}
		}
		out.Lines[i] = LineOutput{ID: l.ID, Name: l.Name, Stations: ls}
	}
	return out, nil
}
