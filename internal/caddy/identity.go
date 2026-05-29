package caddy

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"

	"github.com/leandergangso/cadock/internal/config"
)

func ProjectKey(file config.File) string {
	name := strings.ToLower(strings.TrimSpace(file.Name))
	if name == "" {
		name = "default"
	}

	var builder strings.Builder
	lastDash := false
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
			lastDash = false
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		case r == '-' || r == '_' || r == '.':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	slug := strings.Trim(builder.String(), "-.")
	if slug == "" {
		slug = "default"
	}

	baseDir := strings.TrimSpace(file.BaseDir)
	if baseDir == "" {
		baseDir = "."
	} else {
		baseDir = filepath.Clean(baseDir)
	}

	sum := sha256.Sum256([]byte(file.Name + "\x00" + baseDir))
	return slug + "-" + hex.EncodeToString(sum[:])[:8]
}

func RouteID(file config.File, kind string, name string) string {
	if file.Name == "" && kind == "" {
		return name
	}
	return "cadock-" + ProjectKey(file) + "-" + kind + "-" + name
}

func RoutePrefix(file config.File) string {
	return "cadock-" + ProjectKey(file) + "-"
}
