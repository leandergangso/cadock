package workflow

import (
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/docker"
)

func sortContainers(containers []docker.ContainerInfo) {
	sort.SliceStable(containers, func(i, j int) bool {
		return strings.Compare(containers[i].Name, containers[j].Name) < 0
	})
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
