package http

import (
	"context"

	"github.com/sakaguchi-0725/estate-manager/server/internal/line"
)

type LineUseCase interface {
	ListLines(ctx context.Context, in line.ListLinesInput) (line.ListLinesOutput, error)
}

type LineHandler struct {
	uc LineUseCase
}

func NewLineHandler(uc LineUseCase) *LineHandler {
	return &LineHandler{uc: uc}
}

func (h *LineHandler) ListLines(ctx context.Context, req ListLinesRequestObject) (ListLinesResponseObject, error) {
	out, err := h.uc.ListLines(ctx, line.ListLinesInput{Page: req.Params.Page, PageSize: req.Params.PageSize})
	if err != nil {
		return nil, err
	}

	res := ListLines200JSONResponse{Lines: make([]Line, len(out.Lines)), TotalSize: out.TotalSize}
	for i := range out.Lines {
		l := &out.Lines[i]
		stations := make([]LineStation, len(l.Stations))
		for j, s := range l.Stations {
			stations[j] = LineStation{StationId: s.StationID, StationName: s.StationName}
		}
		res.Lines[i] = Line{Id: l.ID, Name: l.Name, Stations: stations}
	}
	return res, nil
}
