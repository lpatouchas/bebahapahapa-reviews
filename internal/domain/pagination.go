package domain

import "math"

type PageParams struct {
	Page    int
	PerPage int
}

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

func NormalizePageParams(p PageParams) PageParams {
	if p.Page < 1 {
		p.Page = DefaultPage
	}
	if p.PerPage < 1 {
		p.PerPage = DefaultPerPage
	}
	if p.PerPage > MaxPerPage {
		p.PerPage = MaxPerPage
	}
	return p
}

func (p PageParams) Offset() int {
	p = NormalizePageParams(p)
	return (p.Page - 1) * p.PerPage
}

func (p PageParams) Limit() int {
	p = NormalizePageParams(p)
	return p.PerPage
}

type PagedResult[T any] struct {
	Items      []T
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
}

func NewPagedResult[T any](items []T, total int64, params PageParams) PagedResult[T] {
	params = NormalizePageParams(params)
	tp := int(math.Ceil(float64(total) / float64(params.PerPage)))
	if tp < 1 {
		tp = 1
	}
	if total == 0 {
		tp = 0
	}
	return PagedResult[T]{
		Items:      items,
		Total:      total,
		Page:       params.Page,
		PerPage:    params.PerPage,
		TotalPages: tp,
	}
}
