package engine

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/leander/cadock/internal/caddy"
	"github.com/leander/cadock/internal/deploy"
	"github.com/leander/cadock/internal/dockerx"
	"github.com/leander/cadock/internal/secrets"
)

type Options struct {
	ConfigPath      string
	TargetName      string
	AgeIdentityPath string
	DryRun          bool
}

type Engine struct{ opts Options }

func New(opts Options) *Engine { return &Engine{opts: opts} }

func (e *Engine) Deploy(ctx context.Context) error {
	file, err := deploy.Load(e.opts.ConfigPath)
	if err != nil {
		return err
	}
	target, err := file.Target(e.opts.TargetName)
	if err != nil {
		return err
	}
	secretEnv, err := secrets.DecryptDotenv(target.Secrets.File, e.opts.AgeIdentityPath)
	if err != nil {
		return err
	}
	regPass, err := resolveSecretRef(file.Registry.Password, secretEnv)
	if err != nil {
		return fmt.Errorf("registry.password: %w", err)
	}
	auth := dockerx.RegistryAuth(file.Registry.Server, file.Registry.Username, regPass)
	for svcName, svc := range target.Services {
		for _, serverName := range svc.Servers {
			srv := target.Servers[serverName]
			if err := e.deployService(ctx, file, target, e.opts.TargetName, svcName, svc, serverName, srv, secretEnv, auth); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *Engine) deployService(ctx context.Context, file *deploy.File, target *deploy.Target, targetName, svcName string, svc deploy.Service, serverName string, srv deploy.Server, secretEnv map[string]string, auth string) error {
	fmt.Printf("==> %s/%s on %s\n", targetName, svcName, serverName)
	if e.opts.DryRun {
		fmt.Printf("dry-run: would deploy image=%s docker=%s caddy=%s\n", svc.Image, srv.DockerHost, srv.CaddyAdmin)
		return nil
	}
	d, err := dockerx.New(srv.DockerHost)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Pull(ctx, svc.Image, auth); err != nil {
		return err
	}
	activeColor, _ := e.activeColor(ctx, d, file.Name, targetName, svcName, serverName)
	color := inactive(activeColor)
	hostPort := 0
	if len(svc.Ports) == 2 {
		if color == "blue" {
			hostPort = svc.Ports[0]
		} else {
			hostPort = svc.Ports[1]
		}
	}
	name := containerName(file.Name, targetName, svcName, serverName, color)
	_ = d.RemoveIfExists(ctx, name)
	envMap, err := secrets.LoadDotenv(svc.EnvFile)
	if err != nil {
		return err
	}
	for k, v := range secretEnv {
		envMap[k] = v
	}
	mounts, err := dockerx.Mounts(svc.Volumes)
	if err != nil {
		return err
	}
	labels := map[string]string{
		"cadock.project": file.Name,
		"cadock.target":  targetName,
		"cadock.service": svcName,
		"cadock.server":  serverName,
		"cadock.color":   color,
		"cadock.active":  "false",
	}
	id, err := d.Create(ctx, dockerx.CreateSpec{Name: name, Image: svc.Image, Command: svc.Command, Env: secrets.EnvSlice(envMap), Labels: labels, ContainerPort: svc.Port, HostPort: hostPort, Mounts: mounts, HealthCmd: svc.Healthcheck.Command})
	if err != nil {
		return err
	}
	if err := d.Start(ctx, id); err != nil {
		return err
	}
	if err := e.waitHealthy(ctx, srv.Host, hostPort, svc.Healthcheck); err != nil {
		return err
	}
	if len(svc.Domains) > 0 {
		if err := caddy.New(srv.CaddyAdmin).Load(ctx, caddy.MinimalHTTPConfig("", []caddy.Route{{ID: caddy.RouteID(file.Name, targetName, svcName), Domains: svc.Domains, Upstream: caddy.Upstream("127.0.0.1", hostPort)}})); err != nil {
			return err
		}
	}
	fmt.Printf("switched %s/%s on %s to %s\n", targetName, svcName, serverName, color)
	// Best-effort old container cleanup after drain.
	time.Sleep(file.Deploy.DrainTimeout.Duration)
	oldName := containerName(file.Name, targetName, svcName, serverName, activeColor)
	if activeColor != "" {
		_ = d.RemoveIfExists(ctx, oldName)
	}
	return nil
}

func (e *Engine) activeColor(ctx context.Context, d *dockerx.Client, project, target, service, server string) (string, error) {
	cs, err := d.FindByLabels(ctx, map[string]string{"cadock.project": project, "cadock.target": target, "cadock.service": service, "cadock.server": server})
	if err != nil {
		return "", err
	}
	for _, c := range cs {
		if c.Labels["cadock.color"] == "blue" {
			return "blue", nil
		}
		if c.Labels["cadock.color"] == "green" {
			return "green", nil
		}
	}
	return "green", nil
}

func (e *Engine) waitHealthy(ctx context.Context, host string, port int, hc deploy.Healthcheck) error {
	if hc.Path == "" || port == 0 {
		return nil
	}
	url := fmt.Sprintf("http://%s:%d%s", host, port, hc.Path)
	client := &http.Client{Timeout: hc.Timeout.Duration}
	for i := 0; i < hc.Retries; i++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode >= 200 && resp.StatusCode < 400 {
			_ = resp.Body.Close()
			return nil
		}
		if resp != nil {
			_ = resp.Body.Close()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(hc.Interval.Duration):
		}
	}
	return fmt.Errorf("healthcheck failed: %s", url)
}

func inactive(c string) string {
	if c == "blue" {
		return "green"
	}
	return "blue"
}
func containerName(project, target, service, server, color string) string {
	return fmt.Sprintf("cadock-%s-%s-%s-%s-%s", project, target, service, server, color)
}
func resolveSecretRef(name string, m map[string]string) (string, error) {
	if v, ok := m[name]; ok {
		return v, nil
	}
	if v := os.Getenv(name); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("missing secret/env %s", name)
}
