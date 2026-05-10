package subject

import "github.com/lpatouchas/bebahapahapa-reviews/internal/domain"

type ExternalRef struct {
	provider   Provider
	externalID string
}

func NewExternalRef(subjectType SubjectType, providerStr, externalID string) (ExternalRef, error) {
	provider, err := NewProvider(providerStr)
	if err != nil {
		return ExternalRef{}, err
	}

	if !IsProviderAllowed(subjectType, provider) {
		return ExternalRef{}, &domain.ValidationError{
			Message: "provider " + string(provider) + " is not allowed for type " + string(subjectType),
		}
	}

	candidate := sanitizeText(externalID)
	if provider == ProviderURI {
		candidate, err = CanonicalizeURL(candidate)
		if err != nil {
			return ExternalRef{}, err
		}
	}

	if candidate == "" {
		return ExternalRef{}, &domain.ValidationError{Message: "external_id is required"}
	}
	if len(candidate) > maxExternalIDLength {
		return ExternalRef{}, &domain.ValidationError{Message: "external_id must be at most 256 characters"}
	}

	return ExternalRef{
		provider:   provider,
		externalID: candidate,
	}, nil
}

func (e ExternalRef) Provider() Provider {
	return e.provider
}

func (e ExternalRef) ExternalID() string {
	return e.externalID
}
