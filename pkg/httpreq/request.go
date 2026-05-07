package httpreq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var client = &http.Client{
	Timeout: time.Second * 10,
}

func NewRequest[T any](ctx context.Context, method string, url string, body []byte, opts ...RequestOpt) (T, error) {
	return NewRequestWithContext[T](context.Background(), method, url, body, opts...)
}

func NewRequestWithContext[T any](ctx context.Context, method string, url string, body []byte, opts ...RequestOpt) (T, error) {
	var data T

	// request
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return data, err
	}
	req.Header.Set("Content-Type", "application/json")
	for _, opt := range opts {
		opt(req)
	}

	// response
	res, err := client.Do(req)
	if err != nil {
		return data, err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 || res.StatusCode < 200 {
		return data, fmt.Errorf("bad status code: %d", res.StatusCode)
	}
	err = json.NewDecoder(res.Body).Decode(&data)

	return data, err
}

type RequestOpt func(req *http.Request)

func WithAuthorization(token string) RequestOpt {
	return func(req *http.Request) {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}
}

func WithCookie(cookie *http.Cookie) RequestOpt {
	return func(req *http.Request) {
		req.AddCookie(cookie)
	}
}
