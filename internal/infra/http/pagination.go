package httpserver

import (
	"net/http"
	"strconv"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func pageParamsFromRequest(r *http.Request) domain.PageParams {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	per, _ := strconv.Atoi(q.Get("per_page"))
	return domain.NormalizePageParams(domain.PageParams{Page: page, PerPage: per})
}

func paginatedResponse[T any, R any](res domain.PagedResult[T], mapItem func(*T) R) dto.PaginatedResponse[R] {
	items := make([]R, 0, len(res.Items))
	for i := range res.Items {
		items = append(items, mapItem(&res.Items[i]))
	}
	return dto.PaginatedResponse[R]{
		Items:      items,
		Total:      res.Total,
		Page:       res.Page,
		PerPage:    res.PerPage,
		TotalPages: res.TotalPages,
	}
}
