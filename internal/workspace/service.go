package workspace

import (
	"app/internal/billing"
	"app/internal/mailer"
	"app/internal/repo"
	"app/internal/repo/queries"
	"context"
	"time"
)

func New(pxRepo *repo.Postgres, billing *billing.Service, mailer *mailer.Mailer) *Service {
	return &Service{
		repo: pxRepo,
	}
}

type Service struct {
	repo    *repo.Postgres
	billing *billing.PolarBilling
	mailer  *mailer.Mailer
}

// ValidateBearerToken validates the bearer token and returns the scoped WorkspaceID
func (s *Service) ValidateBearerToken(ctx context.Context, token string) (string, error) {
	tx, err := s.repo.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	q := s.repo.WithTx(tx)
	t, err := q.FindToken(ctx, token)
	if err != nil {
		return "", err
	}
	now := time.Now()
	err = q.UpdateTokenLastUsedAt(ctx, queries.UpdateTokenLastUsedAtParams{
		ID:         t.ID,
		LastUsedAt: &now,
	})
	if err != nil {
		return "", err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return "", err
	}
	return t.WorkspaceID, nil
}
