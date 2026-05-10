package subject

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
)

type ProviderRule struct {
	Provider    Provider
	URLTemplate string
}

var providerRegistry = map[SubjectType][]ProviderRule{
	SubjectTypePlace: {
		{
			Provider:    ProviderGoogleMaps,
			URLTemplate: "https://www.google.com/maps/?api=1&query={lat},{lng}&query_place_id=%s",
		},
	},
	SubjectTypeMedia: {
		{
			Provider:    ProviderURI,
			URLTemplate: "%s",
		},
	},
}

func ProviderRulesForType(subjectType SubjectType) []ProviderRule {
	rules := providerRegistry[subjectType]
	copied := make([]ProviderRule, len(rules))
	copy(copied, rules)
	return copied
}

func IsProviderAllowed(subjectType SubjectType, provider Provider) bool {
	for _, rule := range providerRegistry[subjectType] {
		if rule.Provider == provider {
			return true
		}
	}

	return false
}

func RenderProviderURL(subjectType SubjectType, externalRef ExternalRef, attrs Attributes) (string, error) {
	rule, ok := providerRule(subjectType, externalRef.Provider())
	if !ok {
		return "", &domain.ValidationError{
			Message: "provider " + string(externalRef.Provider()) + " is not allowed for type " + string(subjectType),
		}
	}

	rendered := fmt.Sprintf(rule.URLTemplate, externalRef.ExternalID())
	if !strings.Contains(rendered, "{lat}") && !strings.Contains(rendered, "{lng}") {
		return rendered, nil
	}

	placeAttrs, ok := attrs.(PlaceAttributes)
	if !ok {
		if ptr, isPtr := attrs.(*PlaceAttributes); isPtr && ptr != nil {
			placeAttrs = *ptr
			ok = true
		}
	}
	if !ok {
		return "", &domain.ValidationError{Message: "place attributes are required for place provider URL"}
	}
	lat := placeAttrs.Latitude()
	lng := placeAttrs.Longitude()
	if lat == nil || lng == nil {
		return "", &domain.ValidationError{Message: "latitude and longitude are required for place provider URL"}
	}

	latValue := strconv.FormatFloat(*lat, 'f', -1, 64)
	lngValue := strconv.FormatFloat(*lng, 'f', -1, 64)

	rendered = strings.ReplaceAll(rendered, "{lat}", latValue)
	rendered = strings.ReplaceAll(rendered, "{lng}", lngValue)

	return rendered, nil
}

func providerRule(subjectType SubjectType, provider Provider) (ProviderRule, bool) {
	for _, rule := range providerRegistry[subjectType] {
		if rule.Provider == provider {
			return rule, true
		}
	}

	return ProviderRule{}, false
}
