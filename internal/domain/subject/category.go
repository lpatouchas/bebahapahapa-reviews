package subject

import (
	"html"
	"regexp"
	"strings"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

const (
	maxCategoryLength   = 256
	maxExternalIDLength = 256
	maxCanonicalURLSize = 256
)

type Category string

var htmlTagPattern = regexp.MustCompile(`</?[A-Za-z][^>]*>`)

func NewCategory(raw string) (Category, error) {
	value := sanitizeText(raw)
	if value == "" {
		return Category(""), nil
	}

	if len(value) > maxCategoryLength {
		return "", &domain.ValidationError{Message: "category must be at most 256 characters"}
	}

	return Category(value), nil
}

func (c Category) String() string {
	return string(c)
}

func sanitizeText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	withoutTags := htmlTagPattern.ReplaceAllString(trimmed, "")
	return strings.TrimSpace(html.UnescapeString(withoutTags))
}
