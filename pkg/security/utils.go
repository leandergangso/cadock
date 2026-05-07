package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// Hmac signs data with secret key for signed URLs (tamper-proof)
func Hmac(secret, data string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// HmacVerify checks if signature matches data (constant-time)
func HmacVerify(secret, data, signature string) bool {
	expectedMAC := Hmac(secret, data)
	macBytes, _ := hex.DecodeString(signature)
	expectedBytes, _ := hex.DecodeString(expectedMAC)
	return subtle.ConstantTimeCompare(macBytes, expectedBytes) == 1
}

// Hash creates fixed digest of email for stateless comparison (one-way)
func Hash(data string) string {
	h := sha256.New()
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
