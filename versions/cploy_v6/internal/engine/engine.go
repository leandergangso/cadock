package engine

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/leander/cadock/internal/caddy"
	"github.com/leander/cadock/internal/deploy"
	"github.com/leander/cadock/internal/remote"
	"github.com/leander/cadock/internal/secrets"
	"github.com/leander/cadock/internal/sshx"
	"github.com/leander/cadock/internal/ui"
)

type Options struct {
	ConfigPath      string
	TargetName      string
	AgeIdentityPath string
	DryRun          bool
	Verbose         bool
	Logger          *ui.Logger
}

type Engine struct {
	opts Options
	log  *ui.Logger
}

func New(opts Options) *Engine {
	l := opts.Logger
	if l == nil {
		l = ui.NewLogger(opts.Verbose)
	}
	return &Engine{opts: opts, log: l}
}

func (e *Engine) Deploy(ctx context.Context) error {
	file, err := deploy.Load(e.opts.ConfigPath)
	if err != nil {
		return err
	}
	target, err := file.Target(e.opts.TargetName)
	if err != nil {
		return err
	}
	e.log.Target(e.opts.TargetName)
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
	e.log.Info("deploying", "target", targetName, "service", svcName, "server", serverName, "host", ssh.Target())
	if e.opts.DryRun {
		e.log.Info("dry-run", "image", svc.Image, "caddy", srv.CaddyURL())
		return nil
	}

	step := e.log.Step(fmt.Sprintf("%s/%s on %s: docker login", targetName, svcName, serverName))
	out, err := r.Login(ctx, file.Registry.Server, file.Registry.Username, regPass)
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 30)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: pull image", targetName, svcName, serverName))
	out, err = r.Pull(ctx, svc.Image)
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 40)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: discover active slot", targetName, svcName, serverName))
	activeLabels := baseLabels(file.Name, targetName, svcName, serverName)
	activeLabels["cadock.active"] = "true"
	activeColor, err := r.FindColor(ctx, activeLabels)
	if err != nil {
		step.Fail(err)
		return err
	}
	color := inactive(activeColor)
	hostPort, err := portForColor(svc.Ports, color)
	if err != nil {
		step.Fail(err)
		return err
	}
	step.Done()

	name := containerName(file.Name, targetName, svcName, serverName, color)
	_ = r.Remove(ctx, name)
	envMap, err := secrets.LoadDotenv(svc.EnvFile)
	if err != nil {
		return err
	}
	for k, v := range secretEnv {
		envMap[k] = v
	}

	labels := baseLabels(file.Name, targetName, svcName, serverName)
	labels["cadock.color"] = color
	labels["cadock.active"] = "true"
	labels["cadock.image"] = svc.Image

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: start %s slot", targetName, svcName, serverName, color))
	out, err = r.Start(ctx, remote.ContainerSpec{Name: name, Image: svc.Image, Command: svc.Command, Env: envMap, Labels: labels, ContainerPort: svc.Port, HostPort: hostPort, Volumes: svc.Volumes, HealthCmd: svc.Healthcheck.Command})
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 40)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: wait healthy", targetName, svcName, serverName))
	if err := e.waitHealthy(ctx, r, name, hostPort, svc.Healthcheck); err != nil {
		step.Fail(err)
		return err
	}
	step.Done()

	if len(svc.Domains) > 0 {
		step = e.log.Step(fmt.Sprintf("%s/%s on %s: switch Caddy upstream", targetName, svcName, serverName))
		if err := e.switchCaddy(ctx, r, srv, file.Name, targetName, svcName, svc.Domains, hostPort); err != nil {
			step.Fail(err)
			return err
		}
		step.Done()
	}

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: drain old slot", targetName, svcName, serverName))
	time.Sleep(file.Deploy.DrainTimeout.Duration)
	if activeColor != "" {
		_ = r.Remove(ctx, containerName(file.Name, targetName, svcName, serverName, activeColor))
	}
	step.Done()
	return nil
}

func (e *Engine) switchCaddy(ctx context.Context, r remote.Docker, srv deploy.Server, project, targetName, svcName string, domains []string, hostPort int) error {
	admin := srv.CaddyURL()
	upstream := caddy.Upstream("127.0.0.1", hostPort)
	route := caddy.NewRoute(project, targetName, svcName, domains, upstream)

	// Use Caddy's /id/<id> API whenever possible. First deploy has no route yet,
	// so create it under the known server path. Later deploys patch only the owned
	// proxy object's upstreams at /id/<proxy-id>/upstreams.
	if _, err := r.CaddyRequest(ctx, "GET", admin, "/id/"+route.RouteID, nil); err != nil {
		if _, err := r.CaddyRequest(ctx, "POST", admin, "/config/apps/http/servers/srv0/routes", caddy.RouteJSON(route)); err != nil {
			// If the VPS has a blank Caddy config, bootstrap the minimal base config and retry.
			if _, loadErr := r.CaddyRequest(ctx, "POST", admin, "/load", caddy.BaseHTTPConfigJSON("")); loadErr != nil {
				return fmt.Errorf("create caddy base config: %w", loadErr)
			}
			if _, err := r.CaddyRequest(ctx, "POST", admin, "/config/apps/http/servers/srv0/routes", caddy.RouteJSON(route)); err != nil {
				return err
			}
		}
		return nil
	}
	// Keep domains/route shape fresh, then patch only the reverse_proxy upstreams.
	if _, err := r.CaddyRequest(ctx, "PATCH", admin, "/id/"+route.RouteID, caddy.RouteJSON(route)); err != nil {
		return err
	}
	_, err := r.CaddyRequest(ctx, "PATCH", admin, "/id/"+route.ProxyID+"/upstreams", caddy.UpstreamsJSON(upstream))
	return err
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

func baseLabels(project, target, service, server string) map[string]string {
	return map[string]string{
		"cadock.managed": "true",
		"cadock.project": project,
		"cadock.target":  target,
		"cadock.service": service,
		"cadock.server":  server,
	}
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
