package config

import "strings"

func ResolveImage(image string) string {
	image = strings.TrimSpace(image)
	image = strings.TrimLeft(image, "/")

	image = stripDigest(image)
	image = stripRegistryHost(image)
	image = stripTag(image)

	return image
}

func stripRegistryHost(image string) string {
	parts := strings.Split(image, "/")
	if len(parts) < 2 {
		return image
	}
	if hasRegistryHost(parts[0]) {
		return strings.Join(parts[1:], "/")
	}
	return image
}

func hasRegistryHost(first string) bool {
	return strings.Contains(first, ".") ||
		strings.Contains(first, ":") ||
		first == "localhost" ||
		first == "127.0.0.1"
}

func stripTag(image string) string {
	lastSlash := strings.LastIndex(image, "/")
	lastColon := strings.LastIndex(image, ":")
	if lastColon > lastSlash {
		return image[:lastColon]
	}
	return image
}

func stripDigest(image string) string {
	before, _, ok := strings.Cut(image, "@")
	if ok {
		return before
	}
	return image
}
