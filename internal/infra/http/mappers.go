package httpserver

import (
	appreview "github.com/lpatouchas/bebahapahapa-reviews/internal/app/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func userToDTO(u *user.User) dto.UserResponse {
	return dto.UserResponse{
		ID: u.ID.String(), Username: u.Username, Email: u.Email, DisplayName: u.DisplayName,
	}
}

func reviewViewToDTO(v *appreview.ReviewView) dto.ReviewResponse {
	r := v.Review
	out := dto.ReviewResponse{
		ID:                  r.ID().String(),
		UserID:              r.UserID().String(),
		SubjectID:           r.SubjectID().String(),
		Rating:              r.Rating().Float64(),
		Comment:             r.Comment(),
		Metadata:            r.Metadata(),
		SubjectReviewsTotal: v.SubjectReviewsTotal,
		CreatedAt:           r.CreatedAt(),
		UpdatedAt:           r.UpdatedAt(),
	}
	if v.Subject != nil {
		out.Subject = subjectDomainToDTO(v.Subject)
	}
	return out
}

func subjectDomainToDTO(s *dsubject.Subject) *dto.SubjectResponse {
	attrs := map[string]any{}
	switch a := s.Attributes().(type) {
	case dsubject.PlaceAttributes:
		if lat := a.Latitude(); lat != nil {
			attrs["latitude"] = *lat
		}
		if lng := a.Longitude(); lng != nil {
			attrs["longitude"] = *lng
		}
		if addr := a.Address(); addr != "" {
			attrs["address"] = addr
		}
	case dsubject.MediaAttributes:
		if y := a.Year(); y != nil {
			attrs["year"] = *y
		}
	}
	out := &dto.SubjectResponse{
		ID:          s.ID().String(),
		Type:        string(s.Type()),
		DisplayName: s.DisplayName(),
		Category:    s.Category().String(),
		Attributes:  attrs,
		CreatedAt:   s.CreatedAt(),
		UpdatedAt:   s.UpdatedAt(),
	}
	if ref := s.ExternalRef(); ref != nil {
		out.ExternalRef = &dto.ExternalRefResponse{
			Provider:   string(ref.Provider()),
			ExternalID: ref.ExternalID(),
		}
	}
	if u, ok := s.ProviderURL(); ok {
		out.ProviderURL = &u
	}
	return out
}

func reviewToDTO(r *review.Review) dto.ReviewResponse {
	return reviewViewToDTO(&appreview.ReviewView{Review: r, Subject: nil, SubjectReviewsTotal: 0})
}
