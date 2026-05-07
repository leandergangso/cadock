package schema

import (
	"encoding/json"

	"github.com/invopop/jsonschema"
	"github.com/leander/cploy/internal/deploy"
)

func Generate() ([]byte, error) {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            false,
	}
	s := reflector.Reflect(&deploy.File{})
	s.ID = jsonschema.ID("https://cploy.dev/schemas/deploy.schema.json")
	s.Title = "cploy deploy.yaml"
	s.Description = "Caddy-native Docker deployment configuration."
	return json.MarshalIndent(s, "", "  ")
}
