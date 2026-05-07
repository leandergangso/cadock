package jsonutils

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrEncodeResponse = errors.New("bad response encodeing")
	ErrDecodeRequest  = errors.New("bad request decoding")
)

// EncodeResponse encodes T into the response body as JSON.
func EncodeResponse[T any](w http.ResponseWriter, r *http.Request, status int, v T) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		return fmt.Errorf("%w: %w", err, ErrEncodeResponse)
	}
	return nil
}

// DecodeRequest decodes request body into struct T.
func DecodeRequest[T any](r *http.Request) (T, error) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		return v, fmt.Errorf("%w: %w", err, ErrDecodeRequest)
	}
	return v, nil
}
