package subject

import "github.com/lpatouchas/bebahapahapa-reviews/internal/domain"

type Attributes interface {
	subjectAttributes()
}

type PlaceAttributes struct {
	latitude  *float64
	longitude *float64
	address   string
}

func NewPlaceAttributes(latitude, longitude *float64, address string) (PlaceAttributes, error) {
	if (latitude == nil) != (longitude == nil) {
		return PlaceAttributes{}, &domain.ValidationError{Message: "latitude and longitude must both be set or both omitted"}
	}

	if latitude != nil {
		if *latitude < -90 || *latitude > 90 {
			return PlaceAttributes{}, &domain.ValidationError{Message: "latitude must be between -90 and 90"}
		}
	}
	if longitude != nil {
		if *longitude < -180 || *longitude > 180 {
			return PlaceAttributes{}, &domain.ValidationError{Message: "longitude must be between -180 and 180"}
		}
	}

	attrs := PlaceAttributes{
		address: sanitizeText(address),
	}
	if latitude != nil {
		value := *latitude
		attrs.latitude = &value
	}
	if longitude != nil {
		value := *longitude
		attrs.longitude = &value
	}

	return attrs, nil
}

func (PlaceAttributes) subjectAttributes() {}

func (p PlaceAttributes) Latitude() *float64 {
	if p.latitude == nil {
		return nil
	}
	value := *p.latitude
	return &value
}

func (p PlaceAttributes) Longitude() *float64 {
	if p.longitude == nil {
		return nil
	}
	value := *p.longitude
	return &value
}

func (p PlaceAttributes) Address() string {
	return p.address
}

type MediaAttributes struct {
	year *int
}

func NewMediaAttributes(year *int) (MediaAttributes, error) {
	if year != nil && *year < 0 {
		return MediaAttributes{}, &domain.ValidationError{Message: "year must be greater than or equal to 0"}
	}

	attrs := MediaAttributes{}
	if year != nil {
		value := *year
		attrs.year = &value
	}
	return attrs, nil
}

func (MediaAttributes) subjectAttributes() {}

func (m MediaAttributes) Year() *int {
	if m.year == nil {
		return nil
	}
	value := *m.year
	return &value
}
