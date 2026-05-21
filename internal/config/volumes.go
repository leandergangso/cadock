package config

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
)

func VolumeName(project string, ownerKind string, ownerName string, target string) string {
	normalizedTarget := path.Clean(strings.TrimSpace(target))
	if normalizedTarget == "." || normalizedTarget == "/" {
		normalizedTarget = strings.TrimSpace(target)
	}

	base := strings.Join([]string{
		"cadock",
		project,
		ownerKind,
		ownerName,
		strings.TrimPrefix(normalizedTarget, "/"),
	}, "-")
	base = normalizeVolumeName(base)

	sum := sha256.Sum256([]byte(project + "\x00" + ownerKind + "\x00" + ownerName + "\x00" + normalizedTarget))
	return base + "-" + hex.EncodeToString(sum[:])[:12]
}

func normalizeVolumeName(value string) string {
	value = strings.ToLower(value)

	var builder strings.Builder
	builder.Grow(len(value))

	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}

	name := strings.Trim(builder.String(), "-.")
	if name == "" {
		return "cadock-volume"
	}
	return name
}

func resolveVolumes(project string, ownerKind string, ownerName string, volumes []*Volume) []*Volume {
	out := make([]*Volume, 0, len(volumes))
	for _, volume := range volumes {
		if volume == nil {
			out = append(out, nil)
			continue
		}
		resolved := *volume
		if resolved.Name == "" {
			resolved.Name = VolumeName(project, ownerKind, ownerName, resolved.Target)
		}
		out = append(out, &resolved)
	}
	return out
}
