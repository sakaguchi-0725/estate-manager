package model

type Line struct {
	ID       int64
	Name     string
	Stations []LineStation
}

type LineStation struct {
	StationID    int64
	DisplayOrder int
}
