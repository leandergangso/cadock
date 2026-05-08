package manager

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/remote"
	"github.com/leandergangso/cadock/internal/sshx"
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
	file, _, _, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	docker := remote.Docker{SSH: sshx.FromServer(srv)}
	labels := baseLabels(file.Name, m.opts.Target, m.opts.Service, server)
	out, err := docker.Status(ctx, labels)
	if err != nil {
		return err
	}
	fmt.Print(out)
	state, _ := docker.ReadState(ctx, remoteStatePath(file.Name, m.opts.Target, srv))
	active := state.ServiceState(m.opts.Service, server)
	if active.ActiveContainer != "" {
		fmt.Printf("\nactive: %s slot=%s image=%s updated=%s\n", active.ActiveContainer, active.ActiveSlot, active.Image, active.UpdatedAt)
	}
	return nil
}

func (m *Manager) Logs(ctx context.Context) error {
	file, _, _, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	docker := remote.Docker{SSH: sshx.FromServer(srv)}
	state, err := docker.ReadState(ctx, remoteStatePath(file.Name, m.opts.Target, srv))
	if err != nil {
		return err
	}
	active := state.ServiceState(m.opts.Service, server)
	if active.ActiveContainer == "" {
		return fmt.Errorf("no active container found for %s/%s on %s", m.opts.Target, m.opts.Service, server)
	}
	return docker.Logs(ctx, active.ActiveContainer, m.opts.Tail, m.opts.Follow)
}

func (m *Manager) Restart(ctx context.Context) error {
	file, _, _, server, srv, err := m.resolve()
	if err != nil {
		return err
	}
	docker := remote.Docker{SSH: sshx.FromServer(srv)}
	state, err := docker.ReadState(ctx, remoteStatePath(file.Name, m.opts.Target, srv))
	if err != nil {
		return err
	}
	active := state.ServiceState(m.opts.Service, server)
	if active.ActiveContainer == "" {
		return fmt.Errorf("no active container found for %s/%s on %s", m.opts.Target, m.opts.Service, server)
	}
	out, err := docker.Restart(ctx, active.ActiveContainer)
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

func remoteStatePath(project, target string, srv deploy.Server) string {
	workdir := srv.Workdir
	if workdir == "" {
		workdir = "/opt/" + project
	}
	return workdir + "/.cadock/state-" + target + ".json"
}
