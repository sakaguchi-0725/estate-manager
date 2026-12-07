package model

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Pagination struct {
	Page     int
	PageSize int
}

func NewPagination(page, pageSize *int) Pagination {
	p := Pagination{Page: 1, PageSize: DefaultPageSize}
	if page != nil && *page > 0 {
		p.Page = *page
	}
	if pageSize != nil && *pageSize > 0 {
		p.PageSize = min(*pageSize, MaxPageSize)
	}
	return p
}

func (p Pagination) Limit() int {
	return p.PageSize
}

func (p Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}
