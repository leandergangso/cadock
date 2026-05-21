package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/docker"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
)

func RunRollback(ctx context.Context, file config.File, configPath string, serviceName string, tag string) error {
	reporter := ui.NewReporter()
	defer reporter.Close()

	err := runRollback(ctx, reporter, file, configPath, serviceName, tag)
	if err != nil {
		return reporter.Failed(err)
	}
	return nil
}

func runRollback(ctx context.Context, reporter *ui.Reporter, file config.File, configPath string, serviceName string, tag string) error {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return fmt.Errorf("tag is required")
	}
	if serviceName != "" {
		if _, ok := file.Services[serviceName]; !ok {
			return fmt.Errorf("service %q not found", serviceName)
		}
	}

	localRunner := run.NewLocal(reporter.Output())

	reporter.Step("Check client system")
	script := fmt.Sprintf("command -v %s >/dev/null", run.ShellQuote("ssh"))
	if _, err := localRunner.Run(ctx, "check client system", script); err != nil {
		return fmt.Errorf("missing required commands: ssh")
	}

	builtImages := map[string]string{}
	for _, name := range sortedKeys(file.Services) {
		service := file.Services[name]
		if serviceName != "" && serviceName != name {
			continue
		}
		if service.Image == "" {
			return fmt.Errorf("services.%s.image is required", name)
		}
		image := config.ResolveImage(service.Image)
		builtImages[name] = docker.FullImage(file.Registry.Server, image, tag)
	}

	return runRelease(ctx, reporter, file, configPath, serviceName, builtImages)
}
