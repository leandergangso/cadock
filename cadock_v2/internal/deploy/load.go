package deploy

import (
	"os"

	"github.com/goccy/go-yaml"
)

// Load reads, normalizes, and validates a deploy file.
func Load(path string) (File, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}

	var file File

	err = yaml.Unmarshal(content, &file)
	if err != nil {
		return File{}, err
	}

	file.ApplyDefaults()

	err = file.Validate()
	if err != nil {
		return File{}, err
	}

	return file, nil
}
