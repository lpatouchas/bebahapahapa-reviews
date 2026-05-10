package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewPool_invalidURL(t *testing.T) {
	_, err := NewPool(context.Background(), "not-a-url")
	require.Error(t, err)
}
