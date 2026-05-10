package dto

type ExternalRefRequest struct {
	Provider   string `json:"provider" validate:"required"`
	ExternalID string `json:"external_id" validate:"required"`
}

type PlaceAttributesRequest struct {
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	Address   string   `json:"address,omitempty"`
}

type MediaAttributesRequest struct {
	Year *int `json:"year,omitempty"`
}

type SubjectRequest struct {
	Type        string                  `json:"type" validate:"required"`
	DisplayName string                  `json:"display_name" validate:"required,max=512"`
	Category    string                  `json:"category,omitempty" validate:"omitempty,max=256"`
	ExternalRef *ExternalRefRequest      `json:"external_ref,omitempty"`
	Place       *PlaceAttributesRequest `json:"place,omitempty"`
	Media       *MediaAttributesRequest   `json:"media,omitempty"`
}
