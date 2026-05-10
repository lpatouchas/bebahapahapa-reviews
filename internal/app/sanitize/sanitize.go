package sanitize

import (
	"html"

	"github.com/microcosm-cc/bluemonday"
)

var strict = bluemonday.StrictPolicy()

func StripTags(s string) string {
	// bluemonday returns HTML-safe output, so unescape entities after tag stripping
	// to keep plain text in storage/DTOs while still dropping markup.
	return html.UnescapeString(strict.Sanitize(s))
}
