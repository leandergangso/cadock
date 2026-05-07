package security

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"math"
	"strconv"
	"strings"
	"time"
)

type TotpAlgorithm = string

// Totp algorithms
const (
	SHA1   TotpAlgorithm = "SHA1"
	SHA256 TotpAlgorithm = "SHA256"
	SHA512 TotpAlgorithm = "SHA512"
)

// TOTP represents Time-based one time code
type TOTP struct {
	Digits    int    // OTP digit count (default: 6)
	Algorithm string // OTP Algorithm ("SHA1" or "SHA256" or "SHA512") (default: SHA256)
	Period    int64  // Period for which OTP is valid (seconds) (default: 30)
}

// Generate TOTC code and returns OTP as string and any error encountered.
func (totp *TOTP) Generate(secret string) (string, int64, error) {
	if secret == "" {
		return "", 0, fmt.Errorf("no secret key provided")
	}
	if totp.Digits == 0 {
		totp.Digits = 6
	}
	if totp.Algorithm == "" {
		totp.Algorithm = SHA256
	}
	if totp.Period == 0 {
		totp.Period = 30
	}
	unixTime := time.Now().Unix()
	counter := unixTime / totp.Period
	code, err := generateTOTP(secret, counter, totp.Digits, totp.Algorithm)
	return code, unixTime, err
}

// Generate TOTP code and returns OTP as string and any error encountered.
func (totp *TOTP) Validate(secret, code string, unixCreated int64) bool {
	unixNow := time.Now().Unix()
	if (unixNow - unixCreated) > totp.Period {
		return false
	}
	counter := unixCreated / totp.Period
	codeCheck, err := generateTOTP(secret, counter, totp.Digits, totp.Algorithm)
	if err != nil {
		return false
	}
	return codeCheck == code
}

// The main generate function that generates TOTP/HOTP code.
func generateTOTP(base32Key string, counter int64, digits int, algo TotpAlgorithm) (string, error) {
	var hmacinit hash.Hash
	counterbytes := make([]byte, 8)
	binary.BigEndian.PutUint64(counterbytes, uint64(counter)) //convert counter to byte array

	secretKey, err := base32.StdEncoding.DecodeString(base32Key) //decode base32 secret to byte array
	if err != nil {
		return "", fmt.Errorf("bad secret key")
	}

	switch strings.ToUpper(algo) {
	case SHA1:
		hmacinit = hmac.New(sha1.New, secretKey)
	case SHA256:
		hmacinit = hmac.New(sha256.New, secretKey)
	case SHA512:
		hmacinit = hmac.New(sha512.New, secretKey)
	default:
		return "", fmt.Errorf("invalid algorithm. Please use any one of SHA1/SHA256/SHA512")
	}

	_, err = hmacinit.Write(counterbytes)
	if err != nil {
		return "", fmt.Errorf("unable to compute HMAC")
	}
	hash := hmacinit.Sum(nil)
	offset := hash[len(hash)-1] & 0xF
	hash = hash[offset : offset+4]

	hash[0] = hash[0] & 0x7F
	decimal := binary.BigEndian.Uint32(hash)
	otp := decimal % uint32(math.Pow10(digits))
	result := strconv.Itoa(int(otp))
	for len(result) != digits {
		result = "0" + result
	}
	return result, nil
}
