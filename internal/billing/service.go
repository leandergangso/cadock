package billing

import (
	"app/internal/repo"
	"app/internal/mailer"
)

func New(pxRepo *repo.Postgres, mailer *mailer.Mailer) *Service {
	billing, err := NewPaddle()
	if err != nil {
		panic(err)
	}
	return &Service{
		repo:    pxRepo,
		mailer:  mailer,
		billing: billing,
	}
}

type Service struct {
	repo    *repo.Postgres
	mailer  *mailer.Mailer
	billing *PaddleBilling
}
