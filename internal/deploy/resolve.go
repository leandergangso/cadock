package deploy

import "strings"

// ResolveImage applies registry and tag defaults to an image name.
func ResolveImage(registry Registry, image string, tag string) string {
	resolved := image

	if registry.Server != "" && !hasRegistryHost(resolved) {
		resolved = strings.TrimSuffix(registry.Server, "/") + "/" + strings.TrimPrefix(resolved, "/")
	}

	if tag != "" {
		resolved = stripTag(resolved) + ":" + tag
		return resolved
	}

	if hasTag(resolved) {
		return resolved
	}

	return resolved + ":latest"
}

func hasRegistryHost(image string) bool {
	parts := strings.Split(image, "/")
	if len(parts) < 2 {
		return false
	}

	first := parts[0]
	return strings.Contains(first, ".") || strings.Contains(first, ":") || first == "localhost"
}

func hasTag(image string) bool {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	return lastColon > lastSlash
}

func stripTag(image string) string {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[:lastColon]
	}

	return image
}
