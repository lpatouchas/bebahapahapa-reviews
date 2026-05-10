package domain

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidationError_Error_nilReceiver(t *testing.T) {
	var e *ValidationError
	require.Equal(t, "", e.Error())
}

func TestValidationError_Error(t *testing.T) {
	e := &ValidationError{Message: "x"}
	require.Equal(t, "x", e.Error())
}
