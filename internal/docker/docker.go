package docker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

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
	Name         string
	VolumeOwner  string
	Registry     string
	Image        string
	Tag          string
	Labels       map[string]string
	Network      string
	PublishPort  int
	PortMappings []string
	Entrypoint   []string
	Command      []string
	Env          map[string]string
	Volumes      []config.Volume
}

func New(runner run.Runner) Docker {
	return Docker{runner}
}

type Docker struct {
	runner run.Runner
}

type ManagedProject struct {
	projectID string
}

func NewManagedProject(projectID string) ManagedProject {
	return ManagedProject{projectID: projectID}
}

func (m ManagedProject) NetworkName() string {
	return "cadock-" + m.projectID
}

type AccessoryPlan struct {
	BaseLabels      map[string]string
	CurrentLabels   map[string]string
	DesiredName     string
	ReplacementName string
	VolumeOwner     string
	NetworkName     string
}

type ServicePlan struct {
	BaseLabels  map[string]string
	NetworkName string
	projectID   string
	serviceName string
	fingerprint string
	imageID     string
}

type ServiceReplicaPlan struct {
	CurrentLabels map[string]string
	DesiredName   string
	VolumeOwner   string
}

func (m ManagedProject) BaseLabels() map[string]string {
	return map[string]string{
		"cadock-managed": "true",
		"cadock-project": m.projectID,
	}
}

func (m ManagedProject) Accessory(name string, fingerprint string, imageID string, serverName string) AccessoryPlan {
	fingerprint = m.Fingerprint(fingerprint)
	imageID = m.ImageID(imageID)
	baseLabels := m.BaseLabels()
	currentLabels := cloneLabels(baseLabels)
	currentLabels["cadock-kind"] = "accessory"
	currentLabels["cadock-name"] = name
	currentLabels["cadock-fingerprint"] = fingerprint
	currentLabels["cadock-image"] = imageID

	desiredName := "cadock-" + m.projectID + "-accessory-" + name
	return AccessoryPlan{
		BaseLabels:      baseLabels,
		CurrentLabels:   currentLabels,
		DesiredName:     desiredName,
		ReplacementName: desiredName + "-" + fingerprint + "-" + imageID,
		VolumeOwner:     m.projectID + "-" + name + "-" + serverName,
		NetworkName:     m.NetworkName(),
	}
}

func (m ManagedProject) Service(name string, fingerprint string, imageID string) ServicePlan {
	fingerprint = m.Fingerprint(fingerprint)
	imageID = m.ImageID(imageID)
	return ServicePlan{
		BaseLabels:  m.BaseLabels(),
		NetworkName: m.NetworkName(),
		projectID:   m.projectID,
		serviceName: name,
		fingerprint: fingerprint,
		imageID:     imageID,
	}
}

func (m ManagedProject) Fingerprint(value string) string {
	if len(value) > 12 {
		return value[:12]
	}
	return value
}

func (m ManagedProject) ImageID(value string) string {
	value = strings.TrimPrefix(value, "sha256:")
	if len(value) > 12 {
		return value[:12]
	}
	return value
}

func (p ServicePlan) Replica(serverName string, replica int) ServiceReplicaPlan {
	labels := cloneLabels(p.BaseLabels)
	labels["cadock-kind"] = "service"
	labels["cadock-name"] = p.serviceName
	labels["cadock-replica"] = strconv.Itoa(replica)
	labels["cadock-fingerprint"] = p.fingerprint
	labels["cadock-image"] = p.imageID

	return ServiceReplicaPlan{
		CurrentLabels: labels,
		DesiredName: "cadock-" + p.projectID + "-service-" + p.serviceName + "-" + strings.Join([]string{
			strconv.Itoa(replica),
			p.fingerprint,
			p.imageID,
		}, "-"),
		VolumeOwner: p.projectID + "-" + p.serviceName + "-" + serverName + "-" + strconv.Itoa(replica),
	}
}

func cloneLabels(labels map[string]string) map[string]string {
	out := make(map[string]string, len(labels))
	for key, value := range labels {
		out[key] = value
	}
	return out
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

func (d Docker) Pull(ctx context.Context, registry string, image string, tag string) error {
	script := "docker pull " + run.ShellQuote(imageRef(registry, image, tag))
	_, err := d.runner.Run(ctx, "docker pull", script)
	return err
}

func (d Docker) InspectImageID(ctx context.Context, registry string, image string, tag string) (string, error) {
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

func (d Docker) EnsureNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 || docker network create %s", run.ShellQuote(name), run.ShellQuote(name))
	_, err := d.runner.Run(ctx, "docker ensure network", script)
	return err
}

func (d Docker) RemoveNetwork(ctx context.Context, name string) error {
	script := fmt.Sprintf("docker network inspect %s >/dev/null 2>&1 && docker network rm %s >/dev/null 2>&1 || true", run.ShellQuote(name), run.ShellQuote(name))
	_, err := d.runner.Run(ctx, "docker remove network", script)
	return err
}

func (d Docker) ContainerHostPort(ctx context.Context, name string, containerPort int) (string, bool, error) {
	if containerPort <= 0 {
		return "", false, fmt.Errorf("container port is required for %q", name)
	}

	script := fmt.Sprintf(`
for i in $(seq 1 20); do
	output="$(docker port %s %d/tcp 2>/dev/null || true)"
	if [ -n "$output" ]; then
		printf '%%s\n' "$output"
		exit 0
	fi
	sleep 0.1
done
exit 0
`, run.ShellQuote(name), containerPort)
	res, err := d.runner.Run(ctx, "docker container host port", script)
	if err != nil {
		return "", false, err
	}

	output := strings.TrimSpace(res.StdoutRaw)
	if output == "" {
		return "", false, nil
	}
	lines := strings.SplitSeq(output, "\n")
	for line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		_, hostPort, err := net.SplitHostPort(line)
		if err != nil {
			return "", false, fmt.Errorf("invalid docker port output for %q: %w", name, err)
		}
		return hostPort, true, nil
	}

	return "", false, nil
}

func (d Docker) ContainersByLabels(ctx context.Context, labels map[string]string) ([]string, error) {
	args := []string{"docker", "ps", "-a"}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := labels[key]
		if value == "" {
			args = append(args, "--filter", "label="+key)
			continue
		}
		args = append(args, "--filter", "label="+key+"="+value)
	}
	args = append(args, "--format", "{{.Names}}")

	res, err := d.runner.Run(ctx, "docker list containers", run.ShellJoin(args))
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

func (d Docker) Create(ctx context.Context, spec ContainerSpec) error {
	args := []string{"docker", "create", "--name", spec.Name, "--restart", "unless-stopped"}

	if len(spec.Labels) > 0 {
		keys := make([]string, 0, len(spec.Labels))
		for key := range spec.Labels {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			args = append(args, "--label", key+"="+spec.Labels[key])
		}
	}
	if spec.Network != "" {
		args = append(args, "--network", spec.Network)
	}
	if spec.PublishPort > 0 {
		mapping := fmt.Sprintf("127.0.0.1::%d", spec.PublishPort)
		args = append(args, "-p", mapping)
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
		volumeNameOwner := spec.VolumeOwner
		if volumeNameOwner == "" {
			volumeNameOwner = spec.Name
		}
		args = append(args, "--volume", volumeName(volumeNameOwner, volume.Target)+":"+volume.Target)
	}
	if len(spec.Entrypoint) > 1 {
		return fmt.Errorf("entrypoint can contain at most one value for container %q", spec.Name)
	}
	if len(spec.Entrypoint) == 1 {
		args = append(args, "--entrypoint", spec.Entrypoint[0])
	}

	args = append(args, imageRef(spec.Registry, spec.Image, spec.Tag))
	args = append(args, spec.Command...)

	script := run.ShellJoin(args)
	_, err := d.runner.Run(ctx, "docker create", script)
	return err
}

func (d Docker) Start(ctx context.Context, name string) error {
	script := "docker start " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker start", script)
	return err
}

func (d Docker) Rename(ctx context.Context, oldName string, newName string) error {
	script := "docker rename " + run.ShellQuote(oldName) + " " + run.ShellQuote(newName)
	_, err := d.runner.Run(ctx, "docker rename", script)
	return err
}

func (d Docker) Running(ctx context.Context, name string) (bool, error) {
	script := "docker inspect -f '{{.State.Running}}' " + run.ShellQuote(name)
	result, err := d.runner.Run(ctx, "docker running", script)
	if err != nil {
		return false, err
	}
	return result.StdoutText() == "true", nil
}

func (d Docker) Remove(ctx context.Context, name string) error {
	script := "docker rm -f " + run.ShellQuote(name)
	_, err := d.runner.Run(ctx, "docker remove", script)
	return err
}

func (d Docker) WaitOnHTTP(ctx context.Context, endpoint string, interval time.Duration, timeout time.Duration, attempts int) error {
	if interval <= 0 {
		interval = time.Second
	}
	if timeout <= 0 {
		timeout = time.Second * 5
	}
	if attempts <= 0 {
		attempts = 60
	}

	timeoutSeconds := max(int(timeout.Seconds()), 1)

	script := fmt.Sprintf(`
for i in $(seq 1 %d); do
	if curl -fsS --max-time %d %s >/dev/null; then
		exit 0
	fi
	sleep %s
done

echo "healthcheck failed for %s" >&2
exit 1
`, attempts, timeoutSeconds, run.ShellQuote(endpoint), run.ShellQuote(interval.String()), run.ShellQuote(endpoint))
	_, err := d.runner.Run(ctx, "docker wait healthy", script)
	return err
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

func volumeName(containerName string, target string) string {
	normalizedTarget := path.Clean(target)
	if normalizedTarget == "." || normalizedTarget == "/" {
		normalizedTarget = target
	}

	base := strings.Join([]string{
		"cadock",
		containerName,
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

	sum := sha256.Sum256([]byte(containerName + "\x00" + normalizedTarget))
	return name + "-" + hex.EncodeToString(sum[:])[:12]
}
