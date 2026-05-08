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
	base string
	http *http.Client
}

func New(base string) *Client {
	if base == "" {
		base = "http://localhost:2019"
	}
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) Raw(ctx context.Context, method, path string, in any, out any) error {
	return c.do(ctx, method, path, in, out)
}

func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, "/config/"+strings.TrimLeft(path, "/"), nil, out)
}

func (c *Client) Put(ctx context.Context, path string, in any) error {
	return c.do(ctx, http.MethodPut, "/config/"+strings.TrimLeft(path, "/"), in, nil)
}

func (c *Client) Post(ctx context.Context, path string, in any) error {
	return c.do(ctx, http.MethodPost, "/config/"+strings.TrimLeft(path, "/"), in, nil)
}

func (c *Client) Patch(ctx context.Context, path string, in any) error {
	return c.do(ctx, http.MethodPatch, "/config/"+strings.TrimLeft(path, "/"), in, nil)
}

func (c *Client) Load(ctx context.Context, in any) error {
	return c.do(ctx, http.MethodPost, "/load", in, nil)
}

func (c *Client) do(ctx context.Context, method, path string, in any, out any) error {
	var r io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, r)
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
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("caddy %s %s failed: %s: %s", method, path, resp.Status, strings.TrimSpace(string(b)))
	}
	if out != nil && len(b) > 0 {
		return json.Unmarshal(b, out)
	}
	return nil
}
