package subject

import (
	"strings"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

type SubjectType string

const (
	SubjectTypePlace SubjectType = "place"
	SubjectTypeMedia SubjectType = "media"
)

func NewType(s string) (SubjectType, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &domain.ValidationError{Message: "type is required"}
	}

	t := SubjectType(s)
	switch t {
	case SubjectTypePlace, SubjectTypeMedia:
		return t, nil
	default:
		return "", &domain.ValidationError{Message: "type must be one of: place, media"}
	}
}

type Provider string

const (
	ProviderGoogleMaps Provider = "google_maps"
	ProviderURI        Provider = "uri"
)

func NewProvider(s string) (Provider, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &domain.ValidationError{Message: "provider is required"}
	}

	p := Provider(s)
	switch p {
	case ProviderGoogleMaps, ProviderURI:
		return p, nil
	default:
		return "", &domain.ValidationError{Message: "provider must be one of: google_maps, uri"}
	}
}
