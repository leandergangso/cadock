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
				e.log.Summary(os.Stderr)
				return err
			}
		}
	}
	return nil
}

func (e *Engine) deployService(ctx context.Context, file *deploy.File, target *deploy.Target, targetName, svcName string, svc deploy.Service, serverName string, srv deploy.Server, secretEnv map[string]string, regPass string) error {
	ssh := sshx.FromServer(srv)
	docker := remote.Docker{SSH: ssh}
	labels := baseLabels(file.Name, targetName, svcName, serverName)

	e.log.Info("deploying", "target", targetName, "service", svcName, "server", serverName, "host", ssh.Target())
	if e.opts.DryRun {
		e.log.Info("dry-run", "image", svc.Image, "caddy", srv.CaddyURL())
		return nil
	}

	step := e.log.Step(fmt.Sprintf("%s/%s on %s: docker login", targetName, svcName, serverName))
	out, err := docker.Login(ctx, file.Registry.Server, file.Registry.Username, regPass)
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 30)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: pull image", targetName, svcName, serverName))
	out, err = docker.Pull(ctx, svc.Image)
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 40)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	statePath := remoteStatePath(file.Name, targetName, srv)
	step = e.log.Step(fmt.Sprintf("%s/%s on %s: read deploy state", targetName, svcName, serverName))
	state, err := docker.ReadState(ctx, statePath)
	if err != nil {
		step.Fail(err)
		return err
	}
	active := state.ServiceState(svcName, serverName)
	activeColor := active.ActiveSlot
	newColor := inactive(activeColor)
	hostPort, err := portForColor(svc.Ports, newColor)
	if err != nil {
		step.Fail(err)
		return err
	}
	step.Done()

	name := containerName(file.Name, targetName, svcName, serverName, newColor)
	_ = docker.Remove(ctx, name)

	envMap, err := secrets.LoadDotenv(svc.EnvFile)
	if err != nil {
		return err
	}
	for k, v := range secretEnv {
		envMap[k] = v
	}

	generation := time.Now().UTC().Format("20060102150405")
	newLabels := baseLabels(file.Name, targetName, svcName, serverName)
	newLabels["cadock.slot"] = newColor
	newLabels["cadock.generation"] = generation
	newLabels["cadock.image"] = svc.Image

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: start %s slot", targetName, svcName, serverName, newColor))
	out, err = docker.Start(ctx, remote.ContainerSpec{Name: name, Image: svc.Image, Command: svc.Command, Env: envMap, Labels: newLabels, ContainerPort: svc.Port, HostPort: hostPort, Volumes: svc.Volumes, HealthCmd: svc.Healthcheck.Command})
	if err != nil {
		step.Fail(err)
		e.log.TailOnFailure(out, 40)
		return err
	}
	e.log.CommandOutput(out)
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: wait healthy", targetName, svcName, serverName))
	if err := e.waitHealthy(ctx, docker, name, hostPort, svc.Healthcheck); err != nil {
		step.Fail(err)
		return err
	}
	step.Done()

	if len(svc.Domains) > 0 {
		step = e.log.Step(fmt.Sprintf("%s/%s on %s: switch Caddy upstream", targetName, svcName, serverName))
		if err := e.switchCaddy(ctx, docker, srv, file.Name, targetName, svcName, svc.Domains, hostPort); err != nil {
			step.Fail(err)
			return err
		}
		step.Done()
	}

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: write deploy state", targetName, svcName, serverName))
	upstream := ""
	if hostPort > 0 {
		upstream = caddy.Upstream("127.0.0.1", hostPort)
	}
	state.SetServiceState(svcName, serverName, remote.ServiceState{
		ActiveContainer: name,
		ActiveSlot:      newColor,
		Generation:      generation,
		Image:           svc.Image,
		Upstream:        upstream,
		UpdatedAt:       time.Now().UTC().Format(time.RFC3339),
	})
	if err := docker.WriteState(ctx, statePath, state); err != nil {
		step.Fail(err)
		return err
	}
	step.Done()

	step = e.log.Step(fmt.Sprintf("%s/%s on %s: drain old slot", targetName, svcName, serverName))
	time.Sleep(file.Deploy.DrainTimeout.Duration)
	if active.ActiveContainer != "" && file.Deploy.Retain == 0 {
		_ = docker.Remove(ctx, active.ActiveContainer)
	}
	step.Done()

	if file.Deploy.Retain > 0 {
		step = e.log.Step(fmt.Sprintf("%s/%s on %s: cleanup retained containers", targetName, svcName, serverName))
		if err := docker.PruneByGeneration(ctx, labels, name, file.Deploy.Retain); err != nil {
			step.Warn(fmt.Sprintf("cleanup failed: %v", err))
		}
		step.Done()
	}

	return nil
}

func (e *Engine) switchCaddy(ctx context.Context, docker remote.Docker, srv deploy.Server, project, targetName, svcName string, domains []string, hostPort int) error {
	admin := srv.CaddyURL()
	upstream := caddy.Upstream("127.0.0.1", hostPort)
	route := caddy.NewRoute(project, targetName, svcName, domains, upstream)

	if _, err := docker.CaddyRequest(ctx, "GET", admin, "/id/"+route.RouteID, nil); err != nil {
		if _, err := docker.CaddyRequest(ctx, "POST", admin, "/config/apps/http/servers/srv0/routes", caddy.RouteJSON(route)); err != nil {
			if _, loadErr := docker.CaddyRequest(ctx, "POST", admin, "/load", caddy.BaseHTTPConfigJSON("")); loadErr != nil {
				return fmt.Errorf("create caddy base config: %w", loadErr)
			}
			if _, err := docker.CaddyRequest(ctx, "POST", admin, "/config/apps/http/servers/srv0/routes", caddy.RouteJSON(route)); err != nil {
				return err
			}
		}
		return nil
	}

	// Existing route: refresh route shape/domains, then patch the owned reverse_proxy
	// upstream list using Caddy's @id path. This avoids a full Caddy config rewrite.
	if _, err := docker.CaddyRequest(ctx, "PATCH", admin, "/id/"+route.RouteID, caddy.RouteJSON(route)); err != nil {
		return err
	}
	_, err := docker.CaddyRequest(ctx, "PATCH", admin, "/id/"+route.ProxyID+"/upstreams", caddy.UpstreamsJSON(upstream))
	return err
}

func (e *Engine) waitHealthy(ctx context.Context, docker remote.Docker, name string, port int, hc deploy.Healthcheck) error {
	if hc.Path != "" && port > 0 {
		url := fmt.Sprintf("http://127.0.0.1:%d%s", port, hc.Path)
		for i := 0; i < hc.Retries; i++ {
			if err := docker.ExecHTTP(ctx, url, hc.Timeout.String()); err == nil {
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
			status, _ := docker.InspectHealth(ctx, name)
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

func remoteStatePath(project, target string, srv deploy.Server) string {
	workdir := srv.Workdir
	if workdir == "" {
		workdir = "/opt/" + project
	}
	return workdir + "/.cadock/state-" + target + ".json"
}

func resolveSecretRef(s string, v map[string]string) (string, error) {
	// TODO:
	return "", fmt.Errorf("ops not implememntned")
}
