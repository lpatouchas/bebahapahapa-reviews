package dto

import "time"

type ExternalRefResponse struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
}

type SubjectResponse struct {
	ID            string                 `json:"id"`
	Type          string                 `json:"type"`
	DisplayName   string                 `json:"display_name"`
	Category      string                 `json:"category"`
	ExternalRef   *ExternalRefResponse   `json:"external_ref,omitempty"`
	Attributes    map[string]any         `json:"attributes"`
	ProviderURL   *string                `json:"provider_url,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}
