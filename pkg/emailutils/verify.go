package emailutils

import (
	"errors"

	emailverifier "github.com/AfterShip/email-verifier"
)

var (
	ErrInvalidFormat   = errors.New("email format is invalid")
	ErrDisposableEmail = errors.New("email is disposable")
)

var verifier = emailverifier.NewVerifier().EnableAutoUpdateDisposable()

func init() {
	verifier.AddDisposableDomains([]string{
		"vaseity.com",
		"edmondventures.com",
	})
}

func VerifyEmail(email string) error {
	syntax := verifier.ParseAddress(email)
	if !syntax.Valid {
		return ErrInvalidFormat
	}
	if verifier.IsDisposable(syntax.Domain) {
		return ErrDisposableEmail
	}
	return nil
}
