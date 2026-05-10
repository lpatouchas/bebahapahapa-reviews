package httpserver

import (
	"strings"
	"time"

	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

type subjectFactory struct{}

func (subjectFactory) DomainSubjectFromDTO(in *dto.SubjectRequest, now time.Time) (*dsubject.Subject, error) {
	if in == nil {
		return nil, &domain.ValidationError{Message: "subject is required"}
	}
	typ, err := dsubject.NewType(in.Type)
	if err != nil {
		return nil, err
	}
	switch typ {
	case dsubject.SubjectTypePlace:
		if in.Media != nil {
			return nil, &domain.ValidationError{Message: "media attributes are not allowed for place subjects"}
		}
	case dsubject.SubjectTypeMedia:
		if in.Place != nil {
			return nil, &domain.ValidationError{Message: "place attributes are not allowed for media subjects"}
		}
	}
	cat, err := dsubject.NewCategory(in.Category)
	if err != nil {
		return nil, err
	}
	attrs, err := dtoPlaceMediaToDomainAttrs(typ, in)
	if err != nil {
		return nil, err
	}
	b := dsubject.NewBuilder().Type(typ).DisplayName(strings.TrimSpace(in.DisplayName)).Category(cat).Attributes(attrs)
	if in.ExternalRef != nil {
		ref, err := dsubject.NewExternalRef(typ, in.ExternalRef.Provider, in.ExternalRef.ExternalID)
		if err != nil {
			return nil, err
		}
		b = b.ExternalRef(&ref)
	}
	return b.Build(now)
}

func dtoPlaceMediaToDomainAttrs(typ dsubject.SubjectType, in *dto.SubjectRequest) (dsubject.Attributes, error) {
	switch typ {
	case dsubject.SubjectTypePlace:
		if in.Place == nil {
			return dsubject.NewPlaceAttributes(nil, nil, "")
		}
		return dsubject.NewPlaceAttributes(in.Place.Latitude, in.Place.Longitude, in.Place.Address)
	case dsubject.SubjectTypeMedia:
		if in.Media == nil {
			return dsubject.NewMediaAttributes(nil)
		}
		return dsubject.NewMediaAttributes(in.Media.Year)
	default:
		return nil, &domain.ValidationError{Message: "type is invalid"}
	}
}

func (subjectFactory) SubjectInputFromDTO(in *dto.SubjectRequest) (appsubject.SubjectInput, error) {
	sub, err := (subjectFactory{}).DomainSubjectFromDTO(in, time.Now().UTC())
	if err != nil {
		return appsubject.SubjectInput{}, err
	}
	return subjectDomainToAppInput(sub), nil
}

func subjectDomainToAppInput(s *dsubject.Subject) appsubject.SubjectInput {
	out := appsubject.SubjectInput{
		Type:        string(s.Type()),
		DisplayName: s.DisplayName(),
		Category:    s.Category().String(),
	}
	if ref := s.ExternalRef(); ref != nil {
		out.ExternalRef = &appsubject.ExternalRefInput{
			Provider:   string(ref.Provider()),
			ExternalID: ref.ExternalID(),
		}
	}
	switch a := s.Attributes().(type) {
	case dsubject.PlaceAttributes:
		out.Place = &appsubject.PlaceAttributesInput{
			Latitude:  a.Latitude(),
			Longitude: a.Longitude(),
			Address:   a.Address(),
		}
	case dsubject.MediaAttributes:
		out.Media = &appsubject.MediaAttributesInput{Year: a.Year()}
	}
	return out
}
