package subject

import (
	"net/url"
	"strings"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

func CanonicalizeURL(raw string) (string, error) {
	input := strings.TrimSpace(raw)
	if input == "" {
		return "", &domain.ValidationError{Message: "url is required"}
	}

	parsed, err := url.Parse(input)
	if err != nil || parsed.Host == "" {
		return "", &domain.ValidationError{Message: "url is invalid"}
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", &domain.ValidationError{Message: "url must use http or https"}
	}

	values := parsed.Query()
	clean := make(url.Values, len(values))
	for key, rawValues := range values {
		if isTrackingQueryParam(key) {
			continue
		}
		clean[key] = rawValues
	}

	path := strings.TrimSuffix(parsed.Path, "/")
	host := strings.ToLower(parsed.Hostname())
	if port := parsed.Port(); port != "" && !isDefaultPort(scheme, port) {
		host += ":" + port
	}

	normalized := &url.URL{
		Scheme:   scheme,
		Host:     host,
		Path:     path,
		RawQuery: clean.Encode(),
	}

	canonical := normalized.String()
	if len(canonical) > maxCanonicalURLSize {
		return "", &domain.ValidationError{Message: "url must be at most 256 characters"}
	}

	return canonical, nil
}

func isTrackingQueryParam(key string) bool {
	normalized := strings.ToLower(key)
	if strings.HasPrefix(normalized, "utm_") {
		return true
	}
	if normalized == "fbclid" || normalized == "gclid" {
		return true
	}

	return strings.HasPrefix(normalized, "ref_")
}

func isDefaultPort(scheme, port string) bool {
	return (scheme == "http" && port == "80") || (scheme == "https" && port == "443")
}
