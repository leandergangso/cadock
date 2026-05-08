package manager

import (
	"context"
	"fmt"

	"github.com/leander/cadock/internal/deploy"
	"github.com/leander/cadock/internal/remote"
	"github.com/leander/cadock/internal/sshx"
)

type Options struct {
	ConfigPath string
	Target     string
	Service    string
	Server     string
	Tail       int
	Follow     bool
}

type Manager struct{ opts Options }

func New(opts Options) *Manager { return &Manager{opts: opts} }

func (m *Manager) Status(ctx context.Context) error {
	file, target, svc, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	r := remote.Docker{SSH: sshx.FromServer(srv)}
	labels := baseLabels(file.Name, m.opts.Target, m.opts.Service, server)
	out, err := r.Status(ctx, labels)
	if err != nil {
		return err
	}
	fmt.Print(out)
	_ = target
	_ = svc
	return nil
}

func (m *Manager) Logs(ctx context.Context) error {
	file, _, _, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	r := remote.Docker{SSH: sshx.FromServer(srv)}
	labels := baseLabels(file.Name, m.opts.Target, m.opts.Service, server)
	labels["cadock.active"] = "true"
	name, err := r.FindActiveContainer(ctx, labels)
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("no active container found for %s/%s on %s", m.opts.Target, m.opts.Service, server)
	}
	return r.Logs(ctx, name, m.opts.Tail, m.opts.Follow)
}

func (m *Manager) Restart(ctx context.Context) error {
	file, _, _, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	r := remote.Docker{SSH: sshx.FromServer(srv)}
	labels := baseLabels(file.Name, m.opts.Target, m.opts.Service, server)
	labels["cadock.active"] = "true"
	name, err := r.FindActiveContainer(ctx, labels)
	if err != nil {
		return err
	}
	if name == "" {
		return fmt.Errorf("no active container found for %s/%s on %s", m.opts.Target, m.opts.Service, server)
	}
	out, err := r.Restart(ctx, name)
	if out != "" {
		fmt.Print(out)
	}
	return err
}

func (m *Manager) resolve() (*deploy.File, *deploy.Target, deploy.Service, string, deploy.Server, error) {
	file, err := deploy.Load(m.opts.ConfigPath)
	if err != nil {
		return nil, nil, deploy.Service{}, "", deploy.Server{}, err
	}
	target, err := file.Target(m.opts.Target)
	if err != nil {
		return nil, nil, deploy.Service{}, "", deploy.Server{}, err
	}
	svc, ok := target.Services[m.opts.Service]
	if !ok {
		return nil, nil, deploy.Service{}, "", deploy.Server{}, fmt.Errorf("unknown service %q", m.opts.Service)
	}
	server := m.opts.Server
	if server == "" {
		if len(svc.Servers) != 1 {
			return nil, nil, deploy.Service{}, "", deploy.Server{}, fmt.Errorf("--server is required for service %s", m.opts.Service)
		}
		server = svc.Servers[0]
	}
	srv, ok := target.Servers[server]
	if !ok {
		return nil, nil, deploy.Service{}, "", deploy.Server{}, fmt.Errorf("unknown server %q", server)
	}
	return file, target, svc, server, srv, nil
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
