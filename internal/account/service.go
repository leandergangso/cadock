package account

import (
	"app/internal/config"
	"app/internal/mailer"
	"app/internal/repo"
	"app/internal/repo/queries"
	"app/pkg/emailtpl"
	"app/pkg/emailutils"
	"app/pkg/sqlerr"
	"app/pkg/uid"

	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"net/netip"
	"strings"
	"time"
)

// NOTE: support 2FA eventually - google authenticator or any user choice - security.GenerateTfa()

var (
	ErrInvalidEmail       = errors.New("email address is invalid")
	ErrInvalidCode        = errors.New("code is invalid")
	ErrForbiddenWorkspace = errors.New("forbidden workspace")
	ErrExpiredSession     = errors.New("token has expired")
)

func New(pxRepo *repo.Postgres, mailer *mailer.Mailer) *Service {
	return &Service{
		repo:   pxRepo,
		mailer: mailer,
	}
}

type Service struct {
	repo   *repo.Postgres
	mailer *mailer.Mailer
}

func (s *Service) CreateAndSendMagicCode(ctx context.Context, email string) (string, error) {
	err := emailutils.VerifyEmail(email)
	if err != nil {
		return "", errors.Join(err, ErrInvalidEmail)
	}
	code := generate6DigitCode()
	expiresAt := time.Now().Add(time.Minute * 15)
	magicID := uid.NewPrefix("magic")
	err = s.repo.AddMagicCode(ctx, queries.AddMagicCodeParams{
		ID:        magicID,
		Email:     email,
		Code:      code,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		slog.ErrorContext(ctx, "createing magic code", slog.String("error", err.Error()))
		return "", err
	}
	textBody, htmlBody, err := emailtpl.GetGeneralEmail(emailtpl.GeneralMailBody{
		AppName: config.App.Name,
		Title:   "Magic code",
		Messages: []string{
			"Hei",
			fmt.Sprintf("Your authentication code is: '%v' (valid until: %v)", code, expiresAt),
			"If you did not request this code, you can safely ignore this email.",
		},
	})
	if err != nil {
		slog.ErrorContext(ctx, "get general email template", slog.String("error", err.Error()))
		return "", err
	}
	from := s.mailer.FormatAddr(config.App.SenderName, config.App.SenderFrom)
	err = s.mailer.SendEmail(ctx, mailer.EmailDetails{
		From:    from,
		To:      []string{email},
		ReplyTo: from,
		Subject: "subject",
		Text:    textBody,
		Html:    htmlBody,
	})
	if err != nil {
		slog.ErrorContext(ctx, "sending email", slog.String("error", err.Error()))
		return "", err
	}
	return magicID, nil
}

type ValidateMagicCodeCommand struct {
	MagicID     string
	Code        string
	IpAddress   netip.Addr
	UserAgent   string
	CountryCode string
}

func (s *Service) ValidateMagicCode(ctx context.Context, cmd ValidateMagicCodeCommand) (string, error) {
	_ = s.repo.DeleteExpiredMagicCodes(ctx) // cleanup
	magic, err := s.repo.FindMagicCode(ctx, cmd.MagicID)
	if err != nil {
		slog.Error("find magic code", slog.String("error", err.Error()))
		return "", err
	}
	if magic.ExpiresAt.Before(time.Now()) || magic.Code != cmd.Code {
		return "", ErrInvalidCode
	}
	var userID string
	user, err := s.repo.FindUserByEmail(ctx, magic.Email)
	if err != nil {
		err = sqlerr.WrapPgError(err)
		if !errors.Is(err, sqlerr.ErrNoRows) {
			slog.Error("find user by email", slog.String("error", err.Error()))
			return "", err
		}
		now := time.Now()
		tx, err := s.repo.Begin(ctx)
		if err != nil {
			slog.Error("start sql transaction", slog.String("error", err.Error()))
			return "", err
		}
		defer tx.Rollback(ctx)
		txQuery := s.repo.WithTx(tx)
		userID = uid.NewPrefix("user")
		err = txQuery.AddUser(ctx, queries.AddUserParams{
			ID:        userID,
			Email:     magic.Email,
			CreatedAt: now,
		})
		if err != nil {
			slog.Error("add new user", slog.String("error", err.Error()))
			return "", err
		}
		workspaceID := uid.NewPrefix("workspace")
		err = txQuery.AddWorkspace(ctx, queries.AddWorkspaceParams{
			ID:        workspaceID,
			Name:      strings.Split(magic.Email, "@")[0],
			CreatedAt: now,
		})
		if err != nil {
			slog.Error("add new worksapce", slog.String("error", err.Error()))
			return "", err
		}
		err = txQuery.AddMember(ctx, queries.AddMemberParams{
			WorkspaceID: workspaceID,
			UserID:      userID,
			Role:        "owner", // FIX: use consts/enum
			UpdatedAt:   now,
			CreatedAt:   now,
		})
		if err != nil {
			slog.Error("add new member", slog.String("error", err.Error()))
			return "", err
		}
		err = tx.Commit(ctx)
		if err != nil {
			slog.Error("commit sql transaction", slog.String("error", err.Error()))
			return "", err
		}
	} else {
		userID = user.ID
	}
	now := time.Now()
	sessID := uid.NewPrefix("sess")
	err = s.repo.AddSession(ctx, queries.AddSessionParams{
		ID:          sessID,
		UserID:      userID,
		CountryCode: cmd.CountryCode,
		IpAddress:   cmd.IpAddress,
		UserAgent:   cmd.UserAgent,
		LastUsedAt:  now,
		ExpiresAt:   now.Add(time.Hour * 24 * 8),
		CreatedAt:   now,
	})
	if err != nil {
		slog.Error("add new session", slog.String("error", err.Error()))
		return "", err
	}
	return sessID, nil
}

func (s *Service) ValidateSession(ctx context.Context, sessID string) (*queries.Session, error) {
	sess, err := s.repo.Queries.FindSession(ctx, sessID)
	if err != nil {
		return nil, err
	}
	if sess.ExpiresAt.Before(time.Now()) {
		return nil, ErrExpiredSession
	}
	_ = s.repo.SetSessionLastUsedAt(ctx, queries.SetSessionLastUsedAtParams{
		ID:         sessID,
		LastUsedAt: time.Now(),
	})
	return sess, nil
}

func (s *Service) ValidateWorkspace(ctx context.Context, userID string, workspaceID string) error {
	if workspaceID == "" {
		return nil // no-op
	}
	members, err := s.repo.Queries.FindMembers(ctx, userID)
	if err != nil {
		return err
	}
	for _, member := range members {
		if member.WorkspaceID == workspaceID {
			return nil // found, OK
		}
	}
	return ErrForbiddenWorkspace
}

//func (s *Service) RefreshSession(ctx context.Context, sessID, refreshToken string) error {
//	sess, err := s.repo.FindSession(ctx, sessID)
//	if err != nil {
//		return err
//	}
//	if sess.ExpiresAt.Before(time.Now()) {
//		s.repo.FindSession(ctx, refreshToken)
//		return ErrExpiredToken
//	}
//	return s.repo.DeleteSession(ctx, sessID)
//}

func (s *Service) DeleteSession(ctx context.Context, sessID string) error {
	return s.repo.DeleteSession(ctx, sessID)
}

func generate6DigitCode() string {
	// Generate number between 100000 and 999999
	code := 100000 + rand.Intn(900000)
	// Return as zero-padded string (always 6 digits)
	return fmt.Sprintf("%06d", code)
}
