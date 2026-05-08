package engine

import (
	"context"
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/remote"
	"github.com/leandergangso/cadock/internal/system"
)

// BootstrapPlans builds one bootstrap plan per selected host.
func (e *Engine) BootstrapPlans(ctx context.Context, input BootstrapInput) ([]plan.Plan, error) {
	_ = ctx

	hosts, err := bootstrapHosts(input)
	if err != nil {
		return nil, err
	}

	plans := make([]plan.Plan, 0, len(hosts))

	for _, host := range hosts {
		installCaddy := shouldInstallCaddy(input.File, host, input.Caddy)
		plans = append(plans, system.BootstrapPlan(host, installCaddy))
	}

	return plans, nil
}

func bootstrapHosts(input BootstrapInput) ([]remote.Host, error) {
	if input.Host != "" {
		return []remote.Host{{Name: input.Host, Address: input.Host}}, nil
	}

	if input.Group != "" {
		return deploy.ResolveHosts(input.File, []string{input.Group})
	}

	var hosts []remote.Host
	for group := range input.File.Servers {
		resolved, err := deploy.ResolveHosts(input.File, []string{group})
		if err != nil {
			return nil, err
		}

		hosts = append(hosts, resolved...)
	}

	if len(hosts) == 0 {
		return nil, fmt.Errorf("no hosts found")
	}

	return hosts, nil
}

func shouldInstallCaddy(file deploy.File, host remote.Host, mode string) bool {
	if mode == "true" {
		return true
	}

	if mode == "false" {
		return false
	}

	for _, service := range file.Services {
		if len(service.Caddy.Domains) == 0 {
			continue
		}

		hosts, err := deploy.ResolveHosts(file, service.Hosts)
		if err != nil {
			continue
		}

		for _, candidate := range hosts {
			if candidate.String() == host.String() {
				return true
			}
		}
	}

	return false
}
