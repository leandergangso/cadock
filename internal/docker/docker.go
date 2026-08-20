package docker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"slices"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
)

type BuildSpec struct {
	Registry   string
	Image      string
	Tag        string
	Context    string
	Dockerfile string
}

type ContainerSpec struct {
	Name            string
	VolumeNamespace string
	Registry        string
	Image           string
	Tag             string
	Network         string
	PublishPort     int
	PortMappings    []string
	Entrypoint      []string
	Command         []string
	Env             map[string]string
	Volumes         []config.Volume
}

type Docker struct {
	runner run.Runner
}

func New(runner run.Runner) Docker {
	return Docker{runner: runner}
}

func (d Docker) Build(ctx context.Context, spec BuildSpec) error {
	contextDir := spec.Context
	if contextDir == "" {
		contextDir = "."
	}
	dockerfile := spec.Dockerfile
	if dockerfile == "" {
		dockerfile = "Dockerfile"
	}
	imageRef := imageRef(spec.Registry, spec.Image, spec.Tag)
	script := fmt.Sprintf("docker build -t %s -f %s %s", run.ShellQuote(imageRef), run.ShellQuote(dockerfile), run.ShellQuote(contextDir))
	_, err := d.runner.Run(ctx, "docker build", script)
	return err
}

func (d Docker) Push(ctx context.Context, server string, image string, tag string, latest bool) error {
	fullRef := imageRef(server, image, tag)
	script := "docker push " + run.ShellQuote(fullRef)
	if latest {
		latestRef := imageRef(server, image, "latest")
		script += fmt.Sprintf("\ndocker tag %s %s\ndocker push %s",
			run.ShellQuote(fullRef),
			run.ShellQuote(latestRef),
			run.ShellQuote(latestRef),
		)
	}
	_, err := d.runner.Run(ctx, "docker push", script)
	return err
}

func (d Docker) HasManifest(ctx context.Context, registry string, image string, tag string) error {
	ref := imageRef(registry, image, tag)
	script := "docker manifest inspect " + run.ShellQuote(ref) + " >/dev/null"
	_, err := d.runner.Run(ctx, "docker manifest inspect", script)
	if err != nil {
		return fmt.Errorf("image tag %q was not found: %w", ref, err)
	}
	return nil
}

func (d Docker) Login(ctx context.Context, server string, username string, password string) error {
	if password == "" {
		return fmt.Errorf("registry password is empty")
	}
	script := fmt.Sprintf("printf '%%s' %s | docker login %s -u %s --password-stdin >/dev/null", run.ShellQuote(password), run.ShellQuote(server), run.ShellQuote(username))
	_, err := d.runner.Run(ctx, "docker login", script)
	return err
}

func (d Docker) ensureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", run.ShellQuote(name), run.ShellQuote(name))
	_, err := d.runner.Run(ctx, "docker ensure network", script)
	return err
}

func (d Docker) RemoveNetwork(ctx context.Context, projectID string) error {
	name := projectNetworkName(projectID)
	script := "docker network inspect " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker inspect network", script)
	if err != nil {
		exitErr, ok := errors.AsType[*run.ExitError](err)
		if ok {
			stderr := strings.ToLower(exitErr.Result.StderrText())
			if strings.Contains(stderr, "no such network") || strings.Contains(stderr, "not found") {
				return nil
			}
		}
		return err
	}

	_, err = d.runner.Run(ctx, "docker remove network", "docker network rm "+run.ShellQuote(name))
	return err
}

func (d Docker) RemoveProjectContainers(ctx context.Context, projectID string) error {
	containers, err := d.projectContainers(ctx, projectID)
	if err != nil {
		return err
	}
	for _, containerName := range containers {
		if err := d.Remove(ctx, containerName); err != nil {
			return err
		}
	}
	return nil
}

func (d Docker) projectContainers(ctx context.Context, projectID string) ([]string, error) {
	args := []string{"docker", "ps", "-a", "--filter", "name=^cadock-" + projectID + "-", "--format", "{{.Names}}"}
	res, err := d.runner.Run(ctx, "docker list project containers", run.ShellJoin(args))
	if err != nil {
		return nil, err
	}
	output := res.StdoutText()
	if output == "" {
		return nil, nil
	}

	lines := strings.Split(output, "\n")
	containers := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			containers = append(containers, line)
		}
	}
	return containers, nil
}

func (d Docker) PruneProjectContainers(ctx context.Context, projectID string, serverName string, file config.File) error {
	containers, err := d.projectContainers(ctx, projectID)
	if err != nil {
		return err
	}
	for _, containerName := range containers {
		keep := false
		for name, service := range file.Services {
			if !slices.Contains(service.Servers, serverName) {
				continue
			}
			if strings.HasPrefix(containerName, serviceContainerPrefix(projectID, name)) {
				keep = true
				break
			}
		}
		if !keep {
			for name, accessory := range file.Accessories {
				if !slices.Contains(accessory.Servers, serverName) {
					continue
				}
				if strings.HasPrefix(containerName, accessoryContainerPrefix(projectID, name)) {
					keep = true
					break
				}
			}
		}
		if keep {
			continue
		}
		if err := d.Remove(ctx, containerName); err != nil {
			return err
		}
	}
	return nil
}

func (d Docker) containerHostPort(ctx context.Context, name string, containerPort int) (string, error) {
	if containerPort <= 0 {
		return "", fmt.Errorf("container port is required for %q", name)
	}

	script := fmt.Sprintf("docker port %s %d/tcp", run.ShellQuote(name), containerPort)
	res, err := d.runner.Run(ctx, "docker container host port", script)
	if err != nil {
		return "", err
	}

	output := strings.TrimSpace(res.StdoutRaw)
	if output == "" {
		return "", fmt.Errorf("docker port returned no mapping for %q", name)
	}
	lines := strings.SplitSeq(output, "\n")
	for line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		_, hostPort, err := net.SplitHostPort(line)
		if err != nil {
			return "", fmt.Errorf("invalid docker port output for %q: %w", name, err)
		}
		return hostPort, nil
	}

	return "", fmt.Errorf("docker port returned no mapping for %q", name)
}

func (d Docker) create(ctx context.Context, spec ContainerSpec) error {
	args := []string{"docker", "create", "--name", spec.Name, "--restart", "unless-stopped"}
	if spec.Network != "" {
		args = append(args, "--network", spec.Network)
	}
	if spec.PublishPort > 0 {
		args = append(args, "-p", fmt.Sprintf("127.0.0.1::%d", spec.PublishPort))
	}
	for _, mapping := range spec.PortMappings {
		if mapping != "" {
			args = append(args, "-p", mapping)
		}
	}

	if len(spec.Env) > 0 {
		keys := make([]string, 0, len(spec.Env))
		for key := range spec.Env {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			args = append(args, "--env", key+"="+spec.Env[key])
		}
	}
	for _, volume := range spec.Volumes {
		volumeNamespace := spec.VolumeNamespace
		if volumeNamespace == "" {
			volumeNamespace = spec.Name
		}
		args = append(args, "--volume", volumeName(volumeNamespace, volume.Target)+":"+volume.Target)
	}
	if len(spec.Entrypoint) > 1 {
		return fmt.Errorf("entrypoint can contain at most one value for container %q", spec.Name)
	}
	if len(spec.Entrypoint) == 1 {
		args = append(args, "--entrypoint", spec.Entrypoint[0])
	}

	args = append(args, imageRef(spec.Registry, spec.Image, spec.Tag))
	args = append(args, spec.Command...)

	_, err := d.runner.Run(ctx, "docker create", run.ShellJoin(args))
	return err
}

func (d Docker) start(ctx context.Context, name string) error {
	script := "docker start " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker start", script)
	return err
}

func (d Docker) running(ctx context.Context, name string) (bool, error) {
	script := "docker inspect -f '{{.State.Status}}' " + run.ShellQuote(name)
	result, err := d.runner.Run(ctx, "docker status", script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(result.StdoutText()) == "running", nil
}

func (d Docker) waitOnHTTP(ctx context.Context, endpoint string, interval string, timeout string, attempts int) error {
	if interval == "" {
		interval = time.Second.String()
	}
	if timeout == "" {
		timeout = (5 * time.Second).String()
	}
	if attempts <= 0 {
		attempts = 60
	}

	timeoutArg := "5"
	if parsed, err := time.ParseDuration(timeout); err == nil {
		timeoutArg = strconv.FormatFloat(parsed.Seconds(), 'f', -1, 64)
	}

	script := fmt.Sprintf(`
for i in $(seq 1 %d); do
	if curl -fsS --max-time %s %s >/dev/null; then
		exit 0
	fi
	sleep %s
done

echo "healthcheck failed for %s" >&2
exit 1
`, attempts, timeoutArg, run.ShellQuote(endpoint), run.ShellQuote(interval), run.ShellQuote(endpoint))
	_, err := d.runner.Run(ctx, "docker wait healthy", script)
	return err
}

func (d Docker) Remove(ctx context.Context, name string) error {
	script := "docker rm -f " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker remove", script)
	return err
}

func (d Docker) EnsureAccessory(ctx context.Context, projectID string, name string, accessory config.Accessory, env map[string]string) error {
	if err := d.pull(ctx, "", accessory.Image, ""); err != nil {
		return err
	}
	imageID, err := d.inspectImageID(ctx, "", accessory.Image, "")
	if err != nil {
		return err
	}
	fingerprint, err := hashData(map[string]any{
		"image":      accessory.Image,
		"image_id":   imageID,
		"entrypoint": accessory.Entrypoint,
		"command":    accessory.Command,
		"ports":      accessory.Ports,
		"volumes":    accessory.Volumes,
		"env_file":   accessory.EnvFile,
		"env":        env,
	})
	if err != nil {
		return err
	}
	desiredName := accessoryContainerID(projectID, name) + "-" + fingerprint
	volumeNamespace := projectID + "-" + name
	network := projectNetworkName(projectID)
	prefix := desiredName

	existing, err := d.projectContainersWithPrefix(ctx, projectID, prefix)
	if err != nil {
		return err
	}
	kept, err := d.keepRunningContainer(ctx, desiredName, existing)
	if err != nil {
		return err
	}
	if kept {
		return d.removeContainerList(ctx, existing, desiredName)
	}
	if len(existing) > 0 {
		if err := d.removeContainerList(ctx, existing, ""); err != nil {
			return err
		}
	}

	if err := d.ensureNetwork(ctx, network); err != nil {
		return err
	}
	if err := d.create(ctx, ContainerSpec{
		Name:            desiredName,
		VolumeNamespace: volumeNamespace,
		Image:           accessory.Image,
		Network:         network,
		PortMappings:    accessory.Ports,
		Entrypoint:      accessory.Entrypoint,
		Command:         accessory.Command,
		Env:             env,
		Volumes:         accessory.Volumes,
	}); err != nil {
		return err
	}
	if err := d.start(ctx, desiredName); err != nil {
		_ = d.Remove(ctx, desiredName)
		return err
	}
	select {
	case <-ctx.Done():
		_ = d.Remove(ctx, desiredName)
		return ctx.Err()
	case <-time.After(time.Second):
	}
	running, err := d.running(ctx, desiredName)
	if err != nil {
		_ = d.Remove(ctx, desiredName)
		return err
	}
	if !running {
		_ = d.Remove(ctx, desiredName)
		return fmt.Errorf("accessory container %q is not running after start", desiredName)
	}

	current, err := d.projectContainers(ctx, projectID)
	if err != nil {
		_ = d.Remove(ctx, desiredName)
		return err
	}
	for _, containerName := range current {
		if !strings.HasPrefix(containerName, accessoryContainerPrefix(projectID, name)) {
			continue
		}
		if containerName == desiredName {
			continue
		}
		if err := d.Remove(ctx, containerName); err != nil {
			_ = d.Remove(ctx, desiredName)
			return err
		}
	}

	return nil
}

func (d Docker) EnsureService(ctx context.Context, projectID string, name string, service config.Service, registry string, tag string, upstreamPort int, healthcheck config.Healthcheck, env map[string]string) ([]string, error) {
	if err := d.pull(ctx, registry, service.Image, tag); err != nil {
		return nil, err
	}
	imageID, err := d.inspectImageID(ctx, registry, service.Image, tag)
	if err != nil {
		return nil, err
	}
	fingerprint, err := hashData(map[string]any{
		"registry":   registry,
		"image":      service.Image,
		"image_id":   imageID,
		"tag":        tag,
		"entrypoint": service.Entrypoint,
		"command":    service.Command,
		"port":       upstreamPort,
		"volumes":    service.Volumes,
		"env_file":   service.EnvFile,
		"env":        env,
	})
	if err != nil {
		return nil, err
	}
	network := projectNetworkName(projectID)
	if err := d.ensureNetwork(ctx, network); err != nil {
		return nil, err
	}

	upstreams := make([]string, 0, service.Replicas)
	keep := make(map[string]struct{}, service.Replicas)
	created := make([]string, 0, service.Replicas)

	for replica := 1; replica <= service.Replicas; replica++ {
		baseName := serviceContainerID(projectID, name, replica)
		desiredName := baseName + "-" + fingerprint
		prefix := desiredName
		existing, err := d.projectContainersWithPrefix(ctx, projectID, prefix)
		if err != nil {
			_ = d.removeContainerList(ctx, created, "")
			return nil, err
		}
		kept, err := d.keepRunningContainer(ctx, desiredName, existing)
		if err != nil {
			_ = d.removeContainerList(ctx, created, "")
			return nil, err
		}
		keep[desiredName] = struct{}{}
		if !kept {
			if err := d.create(ctx, ContainerSpec{
				Name:            desiredName,
				Registry:        registry,
				Image:           service.Image,
				Tag:             tag,
				Network:         network,
				PublishPort:     upstreamPort,
				Entrypoint:      service.Entrypoint,
				Command:         service.Command,
				Env:             env,
				VolumeNamespace: projectID + "-" + name + "-" + strconv.Itoa(replica),
				Volumes:         service.Volumes,
			}); err != nil {
				_ = d.removeContainerList(ctx, created, "")
				return nil, err
			}
			if err := d.start(ctx, desiredName); err != nil {
				_ = d.removeContainerList(ctx, created, "")
				_ = d.Remove(ctx, desiredName)
				return nil, err
			}
			select {
			case <-ctx.Done():
				_ = d.removeContainerList(ctx, created, "")
				_ = d.Remove(ctx, desiredName)
				return nil, ctx.Err()
			case <-time.After(time.Second):
			}
			running, err := d.running(ctx, desiredName)
			if err != nil {
				_ = d.removeContainerList(ctx, created, "")
				_ = d.Remove(ctx, desiredName)
				return nil, err
			}
			if !running {
				_ = d.removeContainerList(ctx, created, "")
				_ = d.Remove(ctx, desiredName)
				return nil, fmt.Errorf("service container %q is not running after start", desiredName)
			}
			created = append(created, desiredName)
		}

		if upstreamPort <= 0 {
			continue
		}

		hostPort, err := d.containerHostPort(ctx, desiredName, upstreamPort)
		if err != nil {
			_ = d.removeContainerList(ctx, created, "")
			return nil, err
		}
		if healthcheck.Path != "" {
			endpoint := "http://127.0.0.1:" + hostPort + healthcheck.Path
			if err := d.waitOnHTTP(ctx, endpoint, healthcheck.Interval, healthcheck.Timeout, 60); err != nil {
				_ = d.removeContainerList(ctx, created, "")
				return nil, err
			}
		}
		upstreams = append(upstreams, "127.0.0.1:"+hostPort)
	}

	current, err := d.projectContainers(ctx, projectID)
	if err != nil {
		_ = d.removeContainerList(ctx, created, "")
		return nil, err
	}
	for _, containerName := range current {
		if !strings.HasPrefix(containerName, serviceContainerPrefix(projectID, name)) {
			continue
		}
		if _, ok := keep[containerName]; ok {
			continue
		}
		if err := d.Remove(ctx, containerName); err != nil {
			_ = d.removeContainerList(ctx, created, "")
			return nil, err
		}
	}

	return upstreams, nil
}

func (d Docker) inspectImageID(ctx context.Context, registry string, image string, tag string) (string, error) {
	ref := imageRef(registry, image, tag)
	script := "docker image inspect -f '{{.Id}}' " + run.ShellQuote(ref)
	result, err := d.runner.Run(ctx, "docker image id", script)
	if err != nil {
		return "", err
	}
	id := result.StdoutText()
	if id == "" {
		return "", fmt.Errorf("could not inspect image id for %q", ref)
	}
	return id, nil
}

func (d Docker) pull(ctx context.Context, registry string, image string, tag string) error {
	script := "docker pull " + run.ShellQuote(imageRef(registry, image, tag))
	_, err := d.runner.Run(ctx, "docker pull", script)
	return err
}

func (d Docker) projectContainersWithPrefix(ctx context.Context, projectID string, prefix string) ([]string, error) {
	containers, err := d.projectContainers(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if len(containers) == 0 {
		return nil, nil
	}
	matching := make([]string, 0, len(containers))
	for _, name := range containers {
		if strings.HasPrefix(name, prefix) {
			matching = append(matching, name)
		}
	}
	return matching, nil
}

func (d Docker) keepRunningContainer(ctx context.Context, name string, existing []string) (bool, error) {
	if !slices.Contains(existing, name) {
		return false, nil
	}
	running, err := d.running(ctx, name)
	if err != nil {
		return false, err
	}
	if running {
		return true, nil
	}
	if err := d.Remove(ctx, name); err != nil {
		return false, err
	}
	return false, nil
}

func (d Docker) removeContainerList(ctx context.Context, names []string, keep string) error {
	for _, name := range names {
		if name == "" || name == keep {
			continue
		}
		if err := d.Remove(ctx, name); err != nil {
			return err
		}
	}
	return nil
}

func accessoryContainerID(projectID string, name string) string {
	return "cadock-" + projectID + "-accessory-" + name
}

func accessoryContainerPrefix(projectID string, name string) string {
	return accessoryContainerID(projectID, name) + "-"
}

func serviceContainerID(projectID string, name string, replica int) string {
	return "cadock-" + projectID + "-service-" + name + "-" + strconv.Itoa(replica)
}

func serviceContainerPrefix(projectID string, name string) string {
	return "cadock-" + projectID + "-service-" + name + "-"
}

func projectNetworkName(projectID string) string {
	return "cadock-" + projectID
}

func imageRef(registry string, image string, tag string) string {
	if registry == "" && tag == "" {
		return strings.TrimLeft(image, "/")
	}
	image = strings.TrimLeft(image, "/")
	if beforeDigest, _, ok := strings.Cut(image, "@"); ok {
		image = beforeDigest
	}
	parts := strings.Split(image, "/")
	if len(parts) > 1 {
		first := parts[0]
		hasRegistry := strings.Contains(first, ".") ||
			strings.Contains(first, ":") ||
			first == "localhost" ||
			first == "127.0.0.1"
		if hasRegistry {
			image = strings.Join(parts[1:], "/")
		}
	}
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		image = image[:lastColon]
	}
	if registry != "" {
		image = strings.TrimRight(registry, "/") + "/" + strings.TrimLeft(image, "/")
	}
	if tag != "" {
		image += ":" + tag
	}
	return image
}

func volumeName(volumeNamespace string, target string) string {
	normalizedTarget := path.Clean(target)
	if normalizedTarget == "." || normalizedTarget == "/" {
		normalizedTarget = target
	}

	base := strings.Join([]string{
		"cadock",
		volumeNamespace,
		strings.TrimPrefix(normalizedTarget, "/"),
	}, "-")
	base = strings.ToLower(base)

	var builder strings.Builder
	builder.Grow(len(base))

	lastDash := false
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}

	name := strings.Trim(builder.String(), "-.")
	if name == "" {
		name = "cadock-volume"
	}
	return name
}

func hashData(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:6], nil
}
