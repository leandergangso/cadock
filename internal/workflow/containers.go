package workflow

import (
	"sort"
	"strings"

	"github.com/leandergangso/cadock/internal/docker"
)

func sortContainers(containers []docker.ContainerInfo) {
	sort.SliceStable(containers, func(i, j int) bool {
		return strings.Compare(containers[i].Name, containers[j].Name) > 0
	})
}
