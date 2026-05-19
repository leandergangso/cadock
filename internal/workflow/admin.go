package workflow

import (
	"context"
	"fmt"
	"os"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
)

func (w workflow) DockerPS(ctx context.Context, configPath string, serverFilter string, all bool) error {
	return w.forEachServer(ctx, configPath, serverFilter, func(serverName string, exec run.Runner) error {
		out, err := docker.New(exec).PS(ctx, all)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "[%s]\n%s", serverName, out)
		return nil
	})
}

func (w workflow) DockerImages(ctx context.Context, configPath string, serverFilter string) error {
	return w.forEachServer(ctx, configPath, serverFilter, func(serverName string, exec run.Runner) error {
		out, err := docker.New(exec).Images(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "[%s]\n%s", serverName, out)
		return nil
	})
}

func (w workflow) CaddyStatus(ctx context.Context, configPath string, serverFilter string) error {
	return w.forEachServer(ctx, configPath, serverFilter, func(serverName string, exec run.Runner) error {
		if err := caddy.New(exec).Status(ctx); err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "%s\tok\n", serverName)
		return nil
	})
}

func (w workflow) CaddyRoutes(ctx context.Context, configPath string, serverFilter string) error {
	return w.forEachServer(ctx, configPath, serverFilter, func(serverName string, exec run.Runner) error {
		out, err := caddy.New(exec).Routes(ctx)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stdout, "[%s]\n%s\n", serverName, out)
		return nil
	})
}

func (w workflow) forEachServer(ctx context.Context, configPath string, serverFilter string, fn func(string, run.Runner) error) error {
	file, err := config.Load(configPath)
	if err != nil {
		return err
	}
	for serverName, server := range file.Servers {
		if serverFilter != "" && serverName != serverFilter {
			continue
		}
		exec := run.NewSSH(server.Host, server.User, server.Port, nil)
		if err := fn(serverName, exec); err != nil {
			return err
		}
	}
	if serverFilter != "" {
		if _, ok := file.Servers[serverFilter]; !ok {
			return fmt.Errorf("server %q not found", serverFilter)
		}
	}
	return nil
}
