package app

import (
	"time"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/auth"
	appreview "github.com/lpatouchas/bebahapahapa-reviews/internal/app/review"
	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	appuser "github.com/lpatouchas/bebahapahapa-reviews/internal/app/user"
	domainreview "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	domainsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	domainuser "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
)

type Services struct {
	Auth        auth.Service
	User        appuser.Service
	Review      appreview.Service
	ReviewViews appreview.ViewService
	Subject     appsubject.Service
}

func NewServices(users domainuser.Repository, reviews domainreview.Repository, subjects domainsubject.Repository, jwtSecret string, jwtTTL time.Duration) Services {
	subjSvc := appsubject.NewService(subjects)
	return Services{
		Auth:        auth.NewService(users, jwtSecret, jwtTTL),
		User:        appuser.NewService(users),
		Review:      appreview.NewService(reviews, subjSvc),
		ReviewViews: appreview.NewViewService(reviews, subjects),
		Subject:     subjSvc,
	}
}
