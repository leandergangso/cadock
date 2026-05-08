package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/leander/cadock/internal/caddy"
	"github.com/leander/cadock/internal/deploy"
	"github.com/leander/cadock/internal/remote"
	"github.com/leander/cadock/internal/secrets"
	"github.com/leander/cadock/internal/sshx"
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

	for svcName, svc := range target.Services {
		for _, serverName := range svc.Servers {
			srv, ok := target.Servers[serverName]
			if !ok {
				return fmt.Errorf("service %s references unknown server %s", svcName, serverName)
			}
			if err := e.deployService(ctx, file, target, e.opts.TargetName, svcName, svc, serverName, srv, secretEnv, regPass); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *Engine) deployService(ctx context.Context, file *deploy.File, target *deploy.Target, targetName, svcName string, svc deploy.Service, serverName string, srv deploy.Server, secretEnv map[string]string, regPass string) error {
	ssh := sshx.FromServer(srv)
	r := remote.Docker{SSH: ssh}
	fmt.Printf("==> %s/%s on %s (%s)\n", targetName, svcName, serverName, ssh.Target())
	if e.opts.DryRun {
		fmt.Printf("dry-run: would ssh=%s image=%s caddy=%s\n", ssh.Target(), svc.Image, srv.CaddyURL())
		return nil
	}

	if err := r.Login(ctx, file.Registry.Server, file.Registry.Username, regPass); err != nil {
		return err
	}
	if err := r.Pull(ctx, svc.Image); err != nil {
		return err
	}

	activeColor, err := r.FindColor(ctx, map[string]string{"cadock.project": file.Name, "cadock.target": targetName, "cadock.service": svcName, "cadock.server": serverName, "cadock.active": "true"})
	if err != nil {
		return err
	}
	color := inactive(activeColor)
	hostPort, err := portForColor(svc.Ports, color)
	if err != nil {
		return err
	}

	name := containerName(file.Name, targetName, svcName, serverName, color)
	_ = r.Remove(ctx, name)
	envMap, err := secrets.LoadDotenv(svc.EnvFile)
	if err != nil {
		return err
	}
	for k, v := range secretEnv {
		envMap[k] = v
	}

	labels := map[string]string{
		"cadock.project": file.Name,
		"cadock.target":  targetName,
		"cadock.service": svcName,
		"cadock.server":  serverName,
		"cadock.color":   color,
		"cadock.active":  "true",
	}
	_, err = r.Start(ctx, remote.ContainerSpec{Name: name, Image: svc.Image, Command: svc.Command, Env: envMap, Labels: labels, ContainerPort: svc.Port, HostPort: hostPort, Volumes: svc.Volumes, HealthCmd: svc.Healthcheck.Command})
	if err != nil {
		return err
	}
	if err := e.waitHealthy(ctx, r, name, hostPort, svc.Healthcheck); err != nil {
		return err
	}

	if len(svc.Domains) > 0 {
		cfg := caddy.BaseHTTPConfig("")
		route := caddy.Route{ID: caddy.RouteID(file.Name, targetName, svcName), Domains: svc.Domains, Upstream: caddy.Upstream("127.0.0.1", hostPort)}.JSON()
		apps := cfg["apps"].(map[string]any)
		httpApp := apps["http"].(map[string]any)
		servers := httpApp["servers"].(map[string]any)
		srv0 := servers["srv0"].(map[string]any)
		srv0["routes"] = []any{route}
		b, _ := json.Marshal(cfg)
		if err := r.LoadCaddy(ctx, srv.CaddyURL(), b); err != nil {
			return err
		}
	}
	fmt.Printf("switched %s/%s on %s to %s\n", targetName, svcName, serverName, color)
	time.Sleep(file.Deploy.DrainTimeout.Duration)
	if activeColor != "" {
		_ = r.Remove(ctx, containerName(file.Name, targetName, svcName, serverName, activeColor))
	}
	return nil
}

func (e *Engine) waitHealthy(ctx context.Context, r remote.Docker, name string, port int, hc deploy.Healthcheck) error {
	if hc.Path != "" && port > 0 {
		url := fmt.Sprintf("http://127.0.0.1:%d%s", port, hc.Path)
		for i := 0; i < hc.Retries; i++ {
			if err := r.ExecHTTP(ctx, url, hc.Timeout.String()); err == nil {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(hc.Interval.Duration):
			}
		}
		return fmt.Errorf("healthcheck failed: %s", url)
	}
	if hc.Command != "" {
		for i := 0; i < hc.Retries; i++ {
			status, _ := r.InspectHealth(ctx, name)
			if status == "healthy" || status == "running" {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(hc.Interval.Duration):
			}
		}
		return fmt.Errorf("container %s never became healthy", name)
	}
	return nil
}

func portForColor(ports []int, color string) (int, error) {
	if len(ports) == 0 {
		return 0, nil
	}
	if len(ports) != 2 {
		return 0, fmt.Errorf("ports must contain exactly two host ports for blue/green")
	}
	if color == "blue" {
		return ports[0], nil
	}
	return ports[1], nil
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
