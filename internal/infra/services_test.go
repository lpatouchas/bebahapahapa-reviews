package infra

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunMigrations_invalidSource(t *testing.T) {
	err := RunMigrations("file:///does-not-exist-12345", "postgres://localhost:1/x?sslmode=disable")
	require.Error(t, err)
}
