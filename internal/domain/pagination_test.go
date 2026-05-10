package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizePageParams(t *testing.T) {
	p := NormalizePageParams(PageParams{Page: 0, PerPage: 0})
	require.Equal(t, DefaultPage, p.Page)
	require.Equal(t, DefaultPerPage, p.PerPage)

	p = NormalizePageParams(PageParams{Page: 2, PerPage: 200})
	require.Equal(t, MaxPerPage, p.PerPage)
}

func TestPageParams_OffsetLimit(t *testing.T) {
	p := PageParams{Page: 3, PerPage: 10}
	require.Equal(t, 20, p.Offset())
	require.Equal(t, 10, p.Limit())
}

func TestNewPagedResult(t *testing.T) {
	items := []string{"a", "b"}
	r := NewPagedResult(items, 45, PageParams{Page: 2, PerPage: 20})
	require.Len(t, r.Items, 2)
	require.Equal(t, int64(45), r.Total)
	require.Equal(t, 2, r.Page)
	require.Equal(t, 20, r.PerPage)
	require.Equal(t, 3, r.TotalPages)

	r0 := NewPagedResult([]string{}, 0, PageParams{Page: 1, PerPage: 20})
	require.Equal(t, 0, r0.TotalPages)
}
