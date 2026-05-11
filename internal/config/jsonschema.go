package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/invopop/jsonschema"
)

// JSONSchema returns the generated JSON Schema for deploy.yaml.
func JSONSchema() ([]byte, error) {
	reflector := jsonschema.Reflector{
		BaseSchemaID: jsonschema.ID("https://cadock.dev/schema/deploy.schema.json"),
	}

	schema := reflector.Reflect(&File{})
	return json.MarshalIndent(schema, "", "  ")
}

// WriteJSONSchema writes the deploy.yaml JSON Schema to disk.
func WriteJSONSchema(path string) error {
	content, err := JSONSchema()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if dir != "." {
		err = os.MkdirAll(dir, 0o755)
		if err != nil {
			return err
		}
	}

	return os.WriteFile(path, append(content, '\n'), 0o644)
}
