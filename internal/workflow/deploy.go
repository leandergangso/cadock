package workflow

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunDeploy(ctx context.Context, file config.File, configPath string, serviceName string, tag string, allowDirty bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	err := runDeploy(ctx, reporter, file, configPath, serviceName, tag, allowDirty)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

func runDeploy(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, tag string, allowDirty bool) error {
	if serviceName != "" {
		if _, ok := file.Services[serviceName]; !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}

	localRunner := run.NewLocal(reporter.Output())
	localDocker := docker.New(localRunner)
	secretFile := file.Secrets.File

	useExistingTag := strings.TrimSpace(tag) != ""
	imageTag := strings.TrimSpace(tag)
	if imageTag == "" {
		reporter.Step("Check client system")
		var missing []string
		for _, command := range []string{"git", "ssh", "docker"} {
			script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote(command))
			if _, err := localRunner.Run(ctx, "check client system", script); err != nil {
				missing = append(missing, command)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
		}
		reporter.Step("Check local docker daemon")
		if _, err := localRunner.Run(ctx, "check local docker daemon", "docker info"); err != nil {
			return err
		}

		step := reporter.Step("Check GIT state")
		result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
		if err != nil {
			return err
		}
		isDirty := strings.TrimSpace(result.Stdout) != ""
		if isDirty && !allowDirty {
			return fmt.Errorf("git worktree is dirty, stash or commit changes")
		}
		if isDirty {
			step.Warn("git worktree is dirty")
		}

		result, err = localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
		if err != nil {
			return err
		}
		imageTag = strings.TrimSpace(result.Stdout)
		if isDirty {
			imageTag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
		}

		reporter.Step("Login to registry")
		password, err := secret.Get(secretFile, file.Registry.Password)
		if err != nil {
			return err
		}
		if err := localDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
			return err
		}
	}

	selectedServices := []string{}
	if serviceName != "" {
		selectedServices = []string{serviceName}
	} else {
		selectedServices = slices.Sorted(maps.Keys(file.Services))
	}
	for _, name := range selectedServices {
		service := file.Services[name]

		if useExistingTag {
			continue
		}

		reporter.Step("Build & push image for %q", name)

		build := docker.BuildSpec{
			Registry:   file.Registry.Server,
			Image:      service.Image,
			Tag:        imageTag,
			ContextDir: service.Build.Context,
			Dockerfile: service.Build.Dockerfile,
		}
		if err := localDocker.Build(ctx, build); err != nil {
			return err
		}
		if err := localDocker.Push(ctx, file.Registry.Server, service.Image, imageTag, true); err != nil {
			return err
		}
	}

	servers := map[string]struct {
		docker docker.Docker
		caddy  caddy.Caddy
	}{}
	desiredManagedContainers := map[string]map[string]struct{}{}

	selectedServers := map[string]struct{}{}
	for _, name := range selectedServices {
		service := file.Services[name]
		for _, serverName := range service.Servers {
			selectedServers[serverName] = struct{}{}
		}
	}
	if serviceName == "" {
		for _, name := range slices.Sorted(maps.Keys(file.Accessories)) {
			accessory := file.Accessories[name]
			for _, serverName := range accessory.Servers {
				selectedServers[serverName] = struct{}{}
			}
		}
	}

	for _, serverName := range slices.Sorted(maps.Keys(selectedServers)) {
		server := file.Servers[serverName]
		reporter.Step("Verify server %q", serverName)
		sshExec := run.NewSSH(server.Host, server.User, server.Port, reporter.Output())
		sshDocker := docker.New(sshExec)
		sshCaddy := caddy.New(sshExec)
		if err := sshDocker.EnsureInstalled(ctx); err != nil {
			return fmt.Errorf("server %q docker is not deploy-ready: %w", serverName, err)
		}
		serverHasCaddy := false
		onDemandAsk := ""
		for _, name := range selectedServices {
			service := file.Services[name]
			if service.Caddy == nil || !slices.Contains(service.Servers, serverName) {
				continue
			}
			serverHasCaddy = true
			if ask := strings.TrimSpace(service.Caddy.OnDemandTLS.Ask); ask != "" {
				onDemandAsk = ask
			}
		}
		if serverHasCaddy {
			if err := sshCaddy.EnsureInstalled(ctx); err != nil {
				return fmt.Errorf("server %q caddy admin api is not deploy-ready: %w", serverName, err)
			}
			hasRoutes, err := sshCaddy.HasRoutes(ctx)
			if err != nil {
				return err
			}
			if !hasRoutes {
				if err := sshCaddy.OnDemandTLS(ctx, onDemandAsk); err != nil {
					return fmt.Errorf("server %q caddy tls automation is not deploy-ready: %w", serverName, err)
				}
			}
		}
		servers[serverName] = struct {
			docker docker.Docker
			caddy  caddy.Caddy
		}{docker: sshDocker, caddy: sshCaddy}
	}
	if serviceName == "" {
		for _, name := range slices.Sorted(maps.Keys(file.Accessories)) {
			accessory := file.Accessories[name]
			for _, serverName := range accessory.Servers {
				step := reporter.Step("Deploy accessory %q on %q", name, serverName)
				runtime := servers[serverName]
				sshDocker := runtime.docker
				if desiredManagedContainers[serverName] == nil {
					desiredManagedContainers[serverName] = map[string]struct{}{}
				}
				env := map[string]string{}
				if strings.TrimSpace(accessory.EnvFile) != "" {
					envFile := accessory.EnvFile
					if !filepath.IsAbs(envFile) {
						envFile = filepath.Join(filepath.Dir(configPath), envFile)
					}
					if _, err := os.Stat(envFile); err != nil {
						return err
					}
					values, err := godotenv.Read(envFile)
					if err != nil {
						return err
					}
					maps.Copy(env, values)
				}
				maps.Copy(env, accessory.Env)
				for _, key := range accessory.Secrets {
					value, err := secret.Get(secretFile, key)
					if err != nil {
						return err
					}
					env[key] = value
				}
				fingerprint, err := config.HashData(map[string]any{
					"image":      accessory.Image,
					"env_file":   accessory.EnvFile,
					"secrets":    accessory.Secrets,
					"entrypoint": accessory.Entrypoint,
					"command":    accessory.Command,
					"ports":      accessory.Ports,
					"env":        env,
					"volumes":    accessory.Volumes,
				})
				if err != nil {
					return err
				}

				prefix := deployContainerPrefix(file.Name, name, serverName)
				containerName := deployContainerName(file.Name, name, serverName, fingerprint[:12], 0)
				desiredManagedContainers[serverName][containerName] = struct{}{}
				containers, err := sshDocker.ContainersByPrefix(ctx, prefix)
				if err != nil {
					return err
				}
				existing := map[string]struct{}{}
				for _, existingName := range containers {
					existing[existingName] = struct{}{}
				}
				if _, ok := existing[containerName]; ok {
					running, err := sshDocker.Running(ctx, containerName)
					if err != nil {
						return err
					}
					if running {
						for _, existingName := range containers {
							if existingName == containerName {
								continue
							}
							if err := sshDocker.Remove(ctx, existingName); err != nil {
								step.Warn("could not remove old accessory %q: %v", existingName, err)
							}
						}
						continue
					}
					if err := sshDocker.Remove(ctx, containerName); err != nil {
						return err
					}
				}

				reporter.Step("Prepare accessory %q on %q", name, serverName)
				networkName := fmt.Sprintf("cadock-%s", file.Name)
				volumeOwner := fmt.Sprintf("%s-%s-%s", file.Name, name, serverName)
				if err := sshDocker.Pull(ctx, "", accessory.Image, ""); err != nil {
					return err
				}
				if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
					return err
				}
				if err := sshDocker.Create(ctx, docker.ContainerSpec{
					Name:        containerName,
					Alias:       name,
					VolumeOwner: volumeOwner,
					Image:       accessory.Image,
					Network:     networkName,
					Ports:       accessory.Ports,
					Entrypoint:  accessory.Entrypoint,
					Command:     accessory.Command,
					Env:         env,
					Volumes:     accessory.Volumes,
				}); err != nil {
					return err
				}
				if err := sshDocker.Start(ctx, containerName); err != nil {
					if err := sshDocker.Remove(ctx, containerName); err != nil {
						step.Warn("could not remove container %q: %v", containerName, err)
					}
					return err
				}

				for _, existingName := range containers {
					if existingName == containerName {
						continue
					}
					if err := sshDocker.Remove(ctx, existingName); err != nil {
						step.Warn("could not remove old accessory %q: %v", existingName, err)
					}
				}
			}
		}
	}

	for _, name := range selectedServices {
		service := file.Services[name]
		for _, serverName := range service.Servers {
			step := reporter.Step("Deploy service %q on %q", name, serverName)
			runtime := servers[serverName]
			sshDocker := runtime.docker
			sshCaddy := runtime.caddy
			if desiredManagedContainers[serverName] == nil {
				desiredManagedContainers[serverName] = map[string]struct{}{}
			}

			password, err := secret.Get(secretFile, file.Registry.Password)
			if err != nil {
				return err
			}
			if err := sshDocker.Login(ctx, file.Registry.Server, file.Registry.Username, password); err != nil {
				return err
			}

			env := map[string]string{}
			if strings.TrimSpace(service.EnvFile) != "" {
				envFile := service.EnvFile
				if !filepath.IsAbs(envFile) {
					envFile = filepath.Join(filepath.Dir(configPath), envFile)
				}
				if _, err := os.Stat(envFile); err != nil {
					return err
				}
				values, err := godotenv.Read(envFile)
				if err != nil {
					return err
				}
				maps.Copy(env, values)
			}
			maps.Copy(env, service.Env)
			for _, key := range service.Secrets {
				value, err := secret.Get(secretFile, key)
				if err != nil {
					return err
				}
				env[key] = value
			}

			port := 0
			if service.Caddy != nil {
				port = service.Caddy.UpstreamPort
			}
			fingerprint, err := config.HashData(map[string]any{
				"registry":   file.Registry.Server,
				"image":      service.Image,
				"tag":        imageTag,
				"env_file":   service.EnvFile,
				"secrets":    service.Secrets,
				"entrypoint": service.Entrypoint,
				"command":    service.Command,
				"port":       port,
				"env":        env,
				"volumes":    service.Volumes,
			})
			if err != nil {
				return err
			}

			prefix := deployContainerPrefix(file.Name, name, serverName)
			containers, err := sshDocker.ContainersByPrefix(ctx, prefix)
			if err != nil {
				return err
			}
			existing := map[string]struct{}{}
			for _, existingName := range containers {
				existing[existingName] = struct{}{}
			}
			desired := map[string]struct{}{}
			upstreams := []string{}
			created := []string{}
			networkName := fmt.Sprintf("cadock-%s", file.Name)
			pulled := false

			for replica := 1; replica <= service.Replicas; replica++ {
				containerName := deployContainerName(file.Name, name, serverName, fingerprint[:12], replica)
				desired[containerName] = struct{}{}
				desiredManagedContainers[serverName][containerName] = struct{}{}
				if _, ok := existing[containerName]; ok {
					running, err := sshDocker.Running(ctx, containerName)
					if err != nil {
						return err
					}
					if !running {
						if err := sshDocker.Remove(ctx, containerName); err != nil {
							return err
						}
						delete(existing, containerName)
					}
				}
				if _, ok := existing[containerName]; !ok {
					if !pulled {
						reporter.Step("Prepare service %q on %q", name, serverName)
						if err := sshDocker.Pull(ctx, file.Registry.Server, service.Image, imageTag); err != nil {
							return err
						}
						if err := sshDocker.EnsureNetwork(ctx, networkName); err != nil {
							return err
						}
						pulled = true
					}

					volumeOwner := fmt.Sprintf("%s-%s-%s-%d", file.Name, name, serverName, replica)
					if err := sshDocker.Create(ctx, docker.ContainerSpec{
						Name:        containerName,
						Alias:       name,
						VolumeOwner: volumeOwner,
						Registry:    file.Registry.Server,
						Image:       service.Image,
						Tag:         imageTag,
						Network:     networkName,
						Port:        port,
						Entrypoint:  service.Entrypoint,
						Command:     service.Command,
						Env:         env,
						Volumes:     service.Volumes,
					}); err != nil {
						for _, containerName := range created {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return err
					}
					if err := sshDocker.Start(ctx, containerName); err != nil {
						for _, containerName := range append(created, containerName) {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return err
					}
					created = append(created, containerName)
				}

				if service.Caddy == nil {
					continue
				}

				reporter.Step("Wait for service %q on %q", name, serverName)
				hostPort, published, err := sshDocker.ContainerHostPort(ctx, containerName, port)
				if err != nil {
					for _, containerName := range created {
						if err := sshDocker.Remove(ctx, containerName); err != nil {
							step.Warn("could not remove container %q: %v", containerName, err)
						}
					}
					return err
				}
				if !published {
					for _, containerName := range created {
						if err := sshDocker.Remove(ctx, containerName); err != nil {
							step.Warn("could not remove container %q: %v", containerName, err)
						}
					}
					return fmt.Errorf("service %q on %q did not publish port %d", name, serverName, port)
				}
				path := strings.TrimSpace(service.Caddy.Healthcheck.Path)
				if path != "" {
					healthPort, err := strconv.Atoi(hostPort)
					if err != nil {
						for _, containerName := range created {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return err
					}
					endpoint := fmt.Sprintf("http://127.0.0.1:%d%s", healthPort, path)
					interval, err := time.ParseDuration(service.Caddy.Healthcheck.Interval)
					if err != nil {
						for _, containerName := range created {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return fmt.Errorf("invalid healthcheck interval %q: %w", service.Caddy.Healthcheck.Interval, err)
					}
					timeout, err := time.ParseDuration(service.Caddy.Healthcheck.Timeout)
					if err != nil {
						for _, containerName := range created {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return fmt.Errorf("invalid healthcheck timeout %q: %w", service.Caddy.Healthcheck.Timeout, err)
					}
					if _, err := sshDocker.WaitOnHTTP(ctx, endpoint, interval, timeout, 60); err != nil {
						for _, containerName := range created {
							if err := sshDocker.Remove(ctx, containerName); err != nil {
								step.Warn("could not remove container %q: %v", containerName, err)
							}
						}
						return err
					}
				}
				upstreams = append(upstreams, "127.0.0.1:"+hostPort)
			}

			if service.Caddy != nil {
				reporter.Step("Switch traffic for %q on %q", name, serverName)
				if err := sshCaddy.EnsureRoute(ctx, service.Caddy.Domains, upstreams, service.Caddy.LoadBalancing, service.Caddy.Healthcheck); err != nil {
					for _, containerName := range created {
						if err := sshDocker.Remove(ctx, containerName); err != nil {
							step.Warn("could not remove container %q: %v", containerName, err)
						}
					}
					return err
				}
			}

			for _, existingName := range containers {
				if _, ok := desired[existingName]; ok {
					continue
				}
				if err := sshDocker.Remove(ctx, existingName); err != nil {
					step.Warn("could not remove old service %q: %v", existingName, err)
				}
			}
		}
	}

	if serviceName == "" {
		for _, serverName := range slices.Sorted(maps.Keys(selectedServers)) {
			runtime := servers[serverName]
			sshDocker := runtime.docker
			step := reporter.Step("Prune managed containers on %q", serverName)
			containers, err := sshDocker.ContainersByPrefix(ctx, deployProjectPrefix(file.Name))
			if err != nil {
				return err
			}
			desired := desiredManagedContainers[serverName]
			for _, containerName := range containers {
				if _, ok := desired[containerName]; ok {
					continue
				}
				if err := sshDocker.Remove(ctx, containerName); err != nil {
					step.Warn("could not remove stale container %q: %v", containerName, err)
				}
			}
		}
	}

	return nil
}

func deployContainerPrefix(project string, workload string, server string) string {
	return fmt.Sprintf("cadock-%s-%s-%s-", project, workload, server)
}

func deployProjectPrefix(project string) string {
	return fmt.Sprintf("cadock-%s-", project)
}

func deployContainerName(project string, workload string, server string, revision string, replica int) string {
	if replica > 0 {
		return fmt.Sprintf("cadock-%s-%s-%s-%s-%d", project, workload, server, revision, replica)
	}
	return fmt.Sprintf("cadock-%s-%s-%s-%s", project, workload, server, revision)
}
