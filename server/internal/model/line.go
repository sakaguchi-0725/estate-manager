package model

type Line struct {
	ID       int64         `db:"id"`
	Name     string        `db:"name"`
	Stations []LineStation `db:"-"`
}

type LineStation struct {
	StationID    int64 `db:"station_id"`
	DisplayOrder int   `db:"display_order"`
}
