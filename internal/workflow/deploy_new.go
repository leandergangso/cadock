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

func RunDeployNEW(ctx context.Context, deploy *Deploy) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	err := deploy.run(ctx)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

type Deploy struct {
	Reporter   *ui.Reporter
	File       config.File
	Tag        string
	AllowDirty bool

	isDirty  bool
	imageTag string
}

func (d *Deploy) run(ctx context.Context) error {
	if d.Tag == "" {
		err := d.checkLocal(ctx)
		if err != nil {
			return err
		}
		err = d.buildpush(ctx, config.Service{})
		if err != nil {
			return err
		}
	}

	// TODO:
	// validate deploy input
	// create deploy plan
	// resolve image tag
	// if building:
	//   - prepare local machine
	//   - build and push service images
	// prepare selected servers
	// deploy selected accessories
	// deploy selected services
	// prune stale containers

	for _, server := range d.File.Servers {
		err := d.serverSetup(ctx, server)
		if err != nil {
			return err
		}
	}

	return nil
}

func (d *Deploy) checkLocal(ctx context.Context) error {
	localRunner := run.NewLocal(d.Reporter.Output())

	d.Reporter.Step("Check client system")
	var missing []string
	for _, command := range []string{"git", "ssh", "docker"} {
		script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote(command))
		_, err := localRunner.Run(ctx, "check client system", script)
		if err != nil {
			missing = append(missing, command)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
	}

	d.Reporter.Step("Check docker daemon")
	_, err := localRunner.Run(ctx, "check docker daemon", "docker info >/dev/null")
	if err != nil {
		return err
	}

	step := d.Reporter.Step("Check GIT state")
	result, err := localRunner.Run(ctx, "git is dirty", "git status --porcelain")
	if err != nil {
		return err
	}
	d.isDirty = result.StdoutText() != ""
	if d.isDirty && !d.AllowDirty {
		return fmt.Errorf("git worktree is dirty, stash or commit changes")
	}
	if d.isDirty {
		step.Warn("git worktree is dirty")
	}

	return nil
}

func (d *Deploy) buildpush(ctx context.Context, service config.Service) error {
	localRunner := run.NewLocal(d.Reporter.Output())
	localDocker := docker.New(localRunner)

	result, err := localRunner.Run(ctx, "git short SHA", "git rev-parse --short HEAD")
	if err != nil {
		return err
	}
	d.imageTag = result.StdoutText()
	if d.isDirty {
		d.imageTag += fmt.Sprintf("-dirty-%d", time.Now().Unix())
	}

	d.Reporter.Step("Login to registry")
	password, err := secret.Get(d.File.Secrets.File, d.File.Registry.Password)
	if err != nil {
		return err
	}
	err = localDocker.Login(ctx, d.File.Registry.Server, d.File.Registry.Username, password)
	if err != nil {
		return err
	}

	d.Reporter.Step("Build image %q", service.Image)
	err = localDocker.Build(ctx, docker.BuildSpec{
		Registry:   d.File.Registry.Server,
		Image:      service.Image,
		Tag:        d.imageTag,
		ContextDir: service.Build.Context,
		Dockerfile: service.Build.Dockerfile,
	})
	if err != nil {
		return err
	}

	d.Reporter.Step("Push image %q", service.Image)
	err = localDocker.Push(ctx, d.File.Registry.Server, service.Image, d.imageTag)
	if err != nil {
		return err
	}

	return nil
}

func (d *Deploy) serverSetup(ctx context.Context, server config.Server) error {
	// TODO:
	return nil
}
