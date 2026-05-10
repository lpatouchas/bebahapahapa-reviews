package sanitize

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStripTags_TableDriven(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "removes html tags",
			input: "<b>hello</b>",
			want:  "hello",
		},
		{
			name:  "keeps plain punctuation unescaped",
			input: "there's & this",
			want:  "there's & this",
		},
		{
			name:  "decodes html entities",
			input: "Tzitzikas &amp; Mermigas and there&#39;s joy",
			want:  "Tzitzikas & Mermigas and there's joy",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, StripTags(tc.input))
		})
	}
}
