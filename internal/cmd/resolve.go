package cmd

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/ui"
)

func resolveTarget(args []string, flagValue string) (string, *deploy.File, error) {
	file, err := deploy.Load(deployFile)
	if err != nil {
		return "", nil, err
	}
	if flagValue != "" {
		if _, err := file.Target(flagValue); err != nil {
			return "", nil, err
		}
		return flagValue, file, nil
	}
	if len(args) > 0 && args[0] != "" {
		if _, err := file.Target(args[0]); err != nil {
			return "", nil, err
		}
		return args[0], file, nil
	}
	selected, err := ui.Select("Choose target", file.TargetNames())
	if err != nil {
		return "", nil, err
	}
	return selected, file, nil
}

func resolveService(target *deploy.Target, args []string, offset int, flagValue string) (string, error) {
	if flagValue != "" {
		if _, ok := target.Services[flagValue]; !ok {
			return "", fmt.Errorf("unknown service %q", flagValue)
		}
		return flagValue, nil
	}
	if len(args) > offset && args[offset] != "" {
		if _, ok := target.Services[args[offset]]; !ok {
			return "", fmt.Errorf("unknown service %q", args[offset])
		}
		return args[offset], nil
	}
	return ui.Select("Choose service", target.ServiceNames())
}

func resolveServer(target *deploy.Target, svc deploy.Service, flagValue string) (string, error) {
	if flagValue != "" {
		if _, ok := target.Servers[flagValue]; !ok {
			return "", fmt.Errorf("unknown server %q", flagValue)
		}
		return flagValue, nil
	}
	return ui.Select("Choose server", svc.Servers)
}
