package schema

import (
	"encoding/json"

	"github.com/invopop/jsonschema"
	"github.com/leander/caddydeploy/internal/config"
)

func Generate() ([]byte, error) {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference: false,
	}
	s := reflector.Reflect(&config.Config{})
	s.ID = jsonschema.ID("https://example.com/caddydeploy.schema.json")
	s.Title = "caddydeploy deploy.yaml"
	return json.MarshalIndent(s, "", "  ")
}
