package engine

import (
	"fmt"

	"github.com/leandergangso/cadock/internal/deploy"
	"github.com/leandergangso/cadock/internal/remote"
)

// SelectHosts resolves host and group command filters.
func SelectHosts(file deploy.File, selectors []string, hostFilter string, groupFilter string) ([]remote.Host, error) {
	if hostFilter != "" {
		return []remote.Host{{Name: hostFilter, Address: hostFilter}}, nil
	}

	if groupFilter != "" {
		_, ok := file.Servers[groupFilter] // FIX: server variable not used
		if !ok {
			return nil, fmt.Errorf("server group %q not found", groupFilter)
		}

		return deploy.ResolveHosts(file, []string{groupFilter})
	}

	return deploy.ResolveHosts(file, selectors)
}
