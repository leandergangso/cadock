package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

func SignURL(baseURL string, secretKey string, expiry time.Duration) (string, error) {
	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(expiry).Unix()
	query := parsedURL.Query()
	query.Set("expiry", strconv.FormatInt(expiresAt, 10))
	parsedURL.RawQuery = query.Encode()
	signature, err := generateURLSignature(secretKey, parsedURL.String())
	if err != nil {
		return "", err
	}
	query.Set("signature", signature)
	parsedURL.RawQuery = query.Encode()
	return parsedURL.String(), nil
}

func VerifyURL(signURL string, secretKey string) error {
	parsedURL, err := url.Parse(signURL)
	if err != nil {
		return err
	}
	query := parsedURL.Query()
	signature := query.Get("signature")
	expiry := query.Get("expiry")
	if signature == "" || expiry == "" {
		return fmt.Errorf("missing signature or expiry query-param")
	}
	expiryTime, err := strconv.ParseInt(expiry, 10, 64)
	if err != nil {
		return err
	}
	if time.Now().Unix() > expiryTime {
		return fmt.Errorf("URL has expired")
	}
	query.Del("signature")
	parsedURL.RawQuery = query.Encode()
	expectedSignature, err := generateURLSignature(secretKey, parsedURL.String())
	if err != nil {
		return err
	}
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}

func generateURLSignature(secretKey, url string) (string, error) {
	h := hmac.New(sha256.New, []byte(secretKey))
	_, err := h.Write([]byte(url))
	if err != nil {
		return "", err
	}
	signature := hex.EncodeToString(h.Sum(nil))
	return signature, nil
}
