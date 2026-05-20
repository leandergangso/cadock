package docker

import (
	"fmt"
	"path"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
)

func FullImage(server string, image string, tag string) string {
	image = config.ResolveImage(image)
	full := path.Join(server, image)
	if tag == "" {
		return full
	}
	return full + ":" + tag
}

func ServiceContainerName(project string, service string, server string, generation string, replica int) string {
	return strings.Join([]string{"cadock", project, service, server, generation, fmt.Sprintf("%d", replica)}, "-")
}

func ServiceContainerPrefix(project string, service string, server string) string {
	return strings.Join([]string{"cadock", project, service, server}, "-") + "-"
}

func AccessoryContainerName(project string, accessory string, server string) string {
	return strings.Join([]string{"cadock", project, accessory, server}, "-")
}

func AccessoryContainerPrefix(project string, accessory string, server string) string {
	return AccessoryContainerName(project, accessory, server) + "-"
}
