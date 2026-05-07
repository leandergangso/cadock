package gravatar

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// options for the `d=` query param:
// 404: do not load any image if none is associated with the email hash, instead return an HTTP 404 (File Not Found) response
// mp: (mystery-person) a simple, cartoon-style silhouetted outline of a person (does not vary by email hash)
// identicon: a geometric pattern based on an email hash
// monsterid: a generated ‘monster’ with different colors, faces, etc
// wavatar: generated faces with differing features and backgrounds
// retro: awesome generated, 8-bit arcade-style pixelated faces
// robohash: a generated robot with different colors, faces, etc
// blank: a transparent PNG image (border added to HTML below for demonstration purposes)

func MustHashEmail(email string) string {
	email, err := HashEmail(email)
	if err != nil {
		panic(err)
	}
	return email
}

func HashEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	email = strings.ToLower(email)
	hash := sha256.New()
	_, err := hash.Write([]byte(email))
	if err != nil {
		return "", err
	}
	emailHash := hash.Sum(nil)
	email = hex.EncodeToString(emailHash)
	return email, nil
}

// MustImageURL returns gravatar url that will get the email. Default size is 48 if 0 is given.
func MustImageURL(email string, size int) string {
	emailHash, err := ImageURL(email, size)
	if err != nil {
		panic(err)
	}
	return emailHash
}

// ImageURL returns gravatar url that will get the email. Default size is 48 if 0 is given.
func ImageURL(email string, size int) (string, error) {
	if size == 0 {
		size = 48
	}
	emailHash, err := HashEmail(email)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://gravatar.com/avatar/%s?s=%d&d=mp", emailHash, size), nil
}
