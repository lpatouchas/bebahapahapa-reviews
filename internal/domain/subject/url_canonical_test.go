package subject

import (
	"errors"
	"strings"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestCanonicalizeURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     string
		want      string
		wantError string
	}{
		{
			name:      "rejects empty input",
			input:     "   ",
			wantError: "url is required",
		},
		{
			name:  "trims trailing slash",
			input: "https://www.imdb.com/title/tt0133093/",
			want:  "https://www.imdb.com/title/tt0133093",
		},
		{
			name:  "normalizes scheme and host case",
			input: "HTTPs://WWW.IMDB.COM/Title/tt0133093",
			want:  "https://www.imdb.com/Title/tt0133093",
		},
		{
			name:  "drops fragment",
			input: "https://www.imdb.com/title/tt0133093#reviews",
			want:  "https://www.imdb.com/title/tt0133093",
		},
		{
			name:  "drops tracking params",
			input: "https://example.com/path?utm_source=google&gclid=abc&fbclid=def&ref_=zzz&q=matrix",
			want:  "https://example.com/path?q=matrix",
		},
		{
			name:  "sorts remaining query params",
			input: "https://example.com/path?z=3&a=1&b=2",
			want:  "https://example.com/path?a=1&b=2&z=3",
		},
		{
			name:  "drops default http port",
			input: "http://example.com:80/path",
			want:  "http://example.com/path",
		},
		{
			name:  "drops default https port",
			input: "https://example.com:443/path",
			want:  "https://example.com/path",
		},
		{
			name:  "keeps non default port",
			input: "https://example.com:8443/path",
			want:  "https://example.com:8443/path",
		},
		{
			name:  "keeps unicode host and path",
			input: "https://BÜCHER.example/Über?b=2&a=1",
			want:  "https://b%C3%BCcher.example/%C3%9Cber?a=1&b=2",
		},
		{
			name:      "rejects non http scheme",
			input:     "ftp://example.com/file",
			wantError: "url must use http or https",
		},
		{
			name:      "rejects malformed url",
			input:     "http://%",
			wantError: "url is invalid",
		},
		{
			name:      "rejects missing host",
			input:     "https:///missing-host",
			wantError: "url is invalid",
		},
		{
			name:      "rejects over length cap",
			input:     "https://example.com/" + strings.Repeat("a", 260),
			wantError: "url must be at most 256 characters",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := CanonicalizeURL(tc.input)
			if tc.wantError == "" {
				require.NoError(t, err)
				require.Equal(t, tc.want, got)
				return
			}

			require.Error(t, err)
			var validationErr *domain.ValidationError
			require.True(t, errors.As(err, &validationErr))
			require.Equal(t, tc.wantError, validationErr.Message)
		})
	}
}
