package deploy

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Load reads, decodes, normalizes, and validates a deploy file.
func Load(path string) (File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return File{}, err
	}

	var file File
	err = yaml.Unmarshal(data, &file)
	if err != nil {
		return File{}, err
	}

	Normalize(&file)
	err = Validate(file)
	if err != nil {
		return File{}, err
	}

	return file, nil
}
