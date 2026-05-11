package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

func Load(path string) (File, error) {
	var file File

	content, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	err = yaml.Unmarshal(content, &file)
	if err != nil {
		return file, err
	}

	file.ApplyDefaults()
	err = file.Validate()
	if err != nil {
		return file, err
	}

	return file, nil
}
