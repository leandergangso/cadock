package deploy

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/invopop/jsonschema"
)

// WriteJSONSchema writes the deploy.yaml JSON Schema to disk.
func WriteJSONSchema(path string) error {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            false,
	}

	schema := reflector.Reflect(&File{})

	content, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil && filepath.Dir(path) != "." {
		return err
	}

	return os.WriteFile(path, content, 0o644)
}
