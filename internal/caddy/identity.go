package caddy

import (
	"strings"

	"github.com/leandergangso/cadock/internal/config"
)

func ProjectID(file config.File) (string, error) {
	return config.ProjectIdentity(file)
}

func RouteID(projectID string, kind string, name string) string {
	if projectID == "" && kind == "" {
		return name
	}
	return "cadock-" + projectID + "-" + kind + "-" + name
}

func RoutePrefix(projectID string) string {
	return "cadock-" + strings.TrimSpace(projectID) + "-"
}
