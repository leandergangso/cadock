package deploy

import (
	"encoding/json"
	"os"

	"github.com/invopop/jsonschema"
)

// Schema returns the JSON schema for deploy.yaml.
func Schema() ([]byte, error) {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
	}

	schema := reflector.Reflect(&File{})
	return json.MarshalIndent(schema, "", "  ")
}

// WriteSchema writes the JSON schema to a file.
func WriteSchema(path string) error {
	data, err := Schema()
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}
