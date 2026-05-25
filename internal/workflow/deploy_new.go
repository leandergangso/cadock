package workflow

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/secret"
	"github.com/leandergangso/cadock/internal/ui"
)

// NOTE: this is a new development idea file, to see if an alternative appraoch to the current worklfows could be improved and made better

func RunDeployNEW(ctx context.Context, file config.File, serviceName string, tag string, allowDirty bool) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	d := deploy{
		reporter,
		file,
		serviceName,
		allowDirty,
		tag,
	}
	err := d.runDeployNEW(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type deploy struct {
	reporter    *ui.Reporter
	file        config.File
	serviceName string
	allowDirty  bool
	tag         string
}

func (d deploy) runDeployNEW(ctx context.Context) error {
	if d.serviceName != "" {
		if _, ok := d.file.Services[d.serviceName]; !ok {
			return fmt.Errorf("service %q not found", d.serviceName)
		}
	}

	if d.tag == "" {
		err := d.checkGIT(ctx)
		if err != nil {
			return err
		}
		err = d.buildpush(ctx)
		if err != nil {
			return err
		}
	}

	for _, server := range d.file.Servers {
		err := d.serverSetup(ctx, server)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d deploy) checkGIT(ctx context.Context) error {
	localRunner := run.NewLocal(d.reporter.Output())
	localDocker := docker.New(localRunner)

	d.reporter.Step("Check client system")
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
	d.reporter.Step("Check local docker daemon")
	if _, err := localRunner.Run(ctx, "check local docker daemon", "docker info"); err != nil {
		return err
	}

	step := d.reporter.Step("Check GIT state")
	result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
	if err != nil {
		return err
	}
	isDirty := strings.TrimSpace(result.Stdout) != ""
	if isDirty && !d.allowDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	if isDirty {
		step.Warn("git worktree is dirty")
	}

	result, err = localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
	if err != nil {
		return err
	}
	imageTag := result.Stdout // FIX:
	if isDirty {
		imageTag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}

	d.reporter.Step("Login to registry")
	password, err := secret.Get(d.file.Secrets.File, d.file.Registry.Password)
	if err != nil {
		return err
	}
	if err := localDocker.Login(ctx, d.file.Registry.Server, d.file.Registry.Username, password); err != nil {
		return err
	}

	return nil
}

func (d deploy) buildpush(ctx context.Context) error {
	// TODO:
	return nil
}

func (d deploy) serverSetup(ctx context.Context, server config.Server) error {
	// TODO:
	return nil
}
