package dockerx

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/docker/cli/cli/connhelper"
	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/api/types/mount"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

type Client struct{ cli *client.Client }

func New(host string) (*Client, error) {
	opts := []client.Opt{client.FromEnv, client.WithAPIVersionNegotiation()}
	if host != "" {
		if strings.HasPrefix(host, "ssh://") {
			helper, err := connhelper.GetConnectionHelper(host)
			if err != nil {
				return nil, err
			}
			transport := &http.Transport{DialContext: helper.Dialer}
			opts = append(opts, client.WithHost(helper.Host), client.WithHTTPClient(&http.Client{Transport: transport}))
		} else {
			opts = append(opts, client.WithHost(host))
		}
	}
	cli, err := client.NewClientWithOpts(opts...)
	if err != nil {
		return nil, err
	}
	return &Client{cli: cli}, nil
}
func (c *Client) Close() error { return c.cli.Close() }

func RegistryAuth(server, username, password string) string {
	b, _ := json.Marshal(types.AuthConfig{ServerAddress: server, Username: username, Password: password})
	return base64.URLEncoding.EncodeToString(b)
}

func (c *Client) Pull(ctx context.Context, image, auth string) error {
	r, err := c.cli.ImagePull(ctx, image, types.ImagePullOptions{RegistryAuth: auth})
	if err != nil {
		return err
	}
	defer r.Close()
	_, _ = io.Copy(io.Discard, r)
	return nil
}

type CreateSpec struct {
	Name          string
	Image         string
	Command       string
	Env           []string
	Labels        map[string]string
	ContainerPort int
	HostPort      int
	Mounts        []mount.Mount
	HealthCmd     string
}

func (c *Client) RemoveIfExists(ctx context.Context, name string) error {
	_ = c.cli.ContainerRemove(ctx, name, types.ContainerRemoveOptions{Force: true, RemoveVolumes: false})
	return nil
}

func (c *Client) Create(ctx context.Context, s CreateSpec) (string, error) {
	cfg := &container.Config{Image: s.Image, Env: s.Env, Labels: s.Labels}
	if s.Command != "" {
		cfg.Cmd = strings.Fields(s.Command)
	}
	if s.HealthCmd != "" {
		cfg.Healthcheck = &container.HealthConfig{Test: []string{"CMD-SHELL", s.HealthCmd}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 6}
	}
	host := &container.HostConfig{RestartPolicy: container.RestartPolicy{Name: "unless-stopped"}, Mounts: s.Mounts}
	if s.ContainerPort > 0 && s.HostPort > 0 {
		p := nat.Port(fmt.Sprintf("%d/tcp", s.ContainerPort))
		cfg.ExposedPorts = nat.PortSet{p: struct{}{}}
		host.PortBindings = nat.PortMap{p: []nat.PortBinding{{HostIP: "127.0.0.1", HostPort: fmt.Sprintf("%d", s.HostPort)}}}
	}
	resp, err := c.cli.ContainerCreate(ctx, cfg, host, &network.NetworkingConfig{}, nil, s.Name)
	if err != nil {
		return "", err
	}
	return resp.ID, nil
}
func (c *Client) Start(ctx context.Context, id string) error {
	return c.cli.ContainerStart(ctx, id, types.ContainerStartOptions{})
}
func (c *Client) Stop(ctx context.Context, id string, timeout time.Duration) error {
	t := int(timeout.Seconds())
	return c.cli.ContainerStop(ctx, id, container.StopOptions{Timeout: &t})
}

func (c *Client) FindByLabels(ctx context.Context, labels map[string]string) ([]types.Container, error) {
	f := filters.NewArgs()
	for k, v := range labels {
		f.Add("label", k+"="+v)
	}
	return c.cli.ContainerList(ctx, types.ContainerListOptions{All: true, Filters: f})
}

func Mounts(vols []string) ([]mount.Mount, error) {
	out := make([]mount.Mount, 0, len(vols))
	for _, v := range vols {
		parts := strings.Split(v, ":")
		if len(parts) < 2 || len(parts) > 3 {
			return nil, fmt.Errorf("invalid volume %q", v)
		}
		m := mount.Mount{Type: mount.TypeBind, Source: parts[0], Target: parts[1]}
		if len(parts) == 3 && parts[2] == "ro" {
			m.ReadOnly = true
		}
		out = append(out, m)
	}
	return out, nil
}
