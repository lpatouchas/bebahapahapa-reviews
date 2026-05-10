package app

import (
	"testing"
	"time"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/require"
)

func TestNewServices(t *testing.T) {
	s := NewServices(&user.MockRepository{}, &review.MockRepository{}, &subject.MockRepository{}, "01234567890123456789012345678901", time.Hour)
	require.NotNil(t, s.Auth)
	require.NotNil(t, s.User)
	require.NotNil(t, s.Review)
	require.NotNil(t, s.ReviewViews)
	require.NotNil(t, s.Subject)
}
