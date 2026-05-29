package config

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func (f File) ReadEnvFile(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}
	if !filepath.IsAbs(path) && f.BaseDir != "" {
		path = filepath.Join(f.BaseDir, path)
	}
	path = filepath.Clean(path)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return godotenv.Parse(bytes.NewReader(content))
}
