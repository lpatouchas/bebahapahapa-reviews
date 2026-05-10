package review

import "github.com/lpatouchas/bebahapahapa-reviews/internal/domain"

type ListParams struct {
	domain.PageParams
	Category string
}
