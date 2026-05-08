package deploy

import "strings"

// ResolveImage returns a fully qualified image name.
func (file File) ResolveImage(image string, tag string) string {
	resolved := image

	if file.Registry.Server != "" && !hasRegistry(resolved) {
		resolved = strings.TrimSuffix(file.Registry.Server, "/") + "/" + resolved
	}

	if tag != "" {
		resolved = withoutTag(resolved) + ":" + tag
		return resolved
	}

	if hasTag(resolved) {
		return resolved
	}

	return resolved + ":latest"
}

func hasRegistry(image string) bool {
	first := strings.Split(image, "/")[0]
	return strings.Contains(first, ".") || strings.Contains(first, ":") || first == "localhost"
}

func hasTag(image string) bool {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	return lastColon > lastSlash
}

func withoutTag(image string) string {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[:lastColon]
	}

	return image
}
