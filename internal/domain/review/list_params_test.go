package review

import (
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestListParams_embedsPagination(t *testing.T) {
	p := ListParams{
		PageParams: domain.PageParams{Page: 2, PerPage: 10},
		Category:   "cafe",
	}
	require.Equal(t, 2, p.Page)
	require.Equal(t, "cafe", p.Category)
}
