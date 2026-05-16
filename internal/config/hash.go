package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func HashData(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
