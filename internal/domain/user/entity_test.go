package user

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewUser_success(t *testing.T) {
	now := time.Unix(1, 0).UTC()
	u, err := NewUser("john", "John@Example.com", "hash", "John Doe", now)
	require.NoError(t, err)
	require.NotEqual(t, u.ID.String(), "00000000-0000-0000-0000-000000000000")
	require.Equal(t, "john", u.Username)
	require.Equal(t, "john@example.com", u.Email)
	require.Equal(t, "hash", u.PasswordHash)
	require.Equal(t, "John Doe", u.DisplayName)
	require.Equal(t, now, u.CreatedAt)
}

func TestNewUser_validation(t *testing.T) {
	now := time.Now()
	_, err := NewUser("", "a@b.co", "h", "d", now)
	require.Error(t, err)
	_, err = NewUser("u", "", "h", "d", now)
	require.Error(t, err)
	_, err = NewUser("u", "a@b.co", "", "d", now)
	require.Error(t, err)
	_, err = NewUser("u", "a@b.co", "h", "", now)
	require.Error(t, err)
}
