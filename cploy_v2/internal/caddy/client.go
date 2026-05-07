// Package caddy contains the tiny Caddy Admin API client used by deploy orchestration.
package caddy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:2019"
	}
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) Load(ctx context.Context, cfg any) error {
	return c.doJSON(ctx, http.MethodPost, "/load", cfg, nil)
}

func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.doJSON(ctx, http.MethodGet, "/config/"+strings.TrimLeft(path, "/"), nil, out)
}

func (c *Client) Put(ctx context.Context, path string, body any) error {
	return c.doJSON(ctx, http.MethodPut, "/config/"+strings.TrimLeft(path, "/"), body, nil)
}

func (c *Client) Patch(ctx context.Context, path string, body any) error {
	return c.doJSON(ctx, http.MethodPatch, "/config/"+strings.TrimLeft(path, "/"), body, nil)
}

func (c *Client) Adapt(ctx context.Context, adapter string, body []byte) ([]byte, error) {
	url := c.baseURL + "/adapt"
	if adapter != "" {
		url += "?adapter=" + adapter
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("caddy adapt failed: %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	return data, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("caddy api %s %s failed: %s: %s", method, path, resp.Status, strings.TrimSpace(string(data)))
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}
