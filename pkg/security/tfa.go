package security

import (
	"crypto/rand"
	"image"
	"math/big"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// GenerateTfa returns secret, url, img, backup_keys
func GenerateTfa(issuer, email string) (string, string, image.Image, []string) {
	opt := totp.GenerateOpts{
		Period:      30,
		Issuer:      issuer,
		AccountName: email,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	}
	key, err := totp.Generate(opt)
	if err != nil {
		panic("failed to generate tfa: " + err.Error())
	}
	img, err := key.Image(200, 200)
	if err != nil {
		panic("failed to get tfa image: " + err.Error())
	}
	backupKeys := RegenerateTfaBackupKeys()
	return key.Secret(), key.URL(), img, backupKeys
}

// ValidateTfa validates the passcode against the secret.
// Passcode is the user provided code.
// Secret is key stored in user table.
func ValidateTfa(passcode string, secret string) bool {
	opt := totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	}
	ok, err := totp.ValidateCustom(passcode, secret, time.Now(), opt)
	if err != nil {
		panic("failed to validate tfa")
	}
	return ok
}

// RegenerateTfaBackupKeys generates backup keys used if lost two-factor-auth access
func RegenerateTfaBackupKeys() []string {
	return generateTfaBackupKeys(9, 10)
}

func generateTfaBackupKeys(size int64, amount int) []string {
	keys := make([]string, amount)
	for range amount {
		var key strings.Builder
		for range size {
			n, err := rand.Int(rand.Reader, big.NewInt(10))
			if err != nil {
				panic("failed to rand.Int")
			}
			key.WriteString(n.String())
		}
		keys = append(keys, key.String())
	}
	return keys
}
