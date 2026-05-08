package schema

import (
	"encoding/json"

	"github.com/invopop/jsonschema"
	"github.com/leander/cadock/internal/deploy"
)

func Generate() ([]byte, error) {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            false,
	}
	s := reflector.Reflect(&deploy.File{})
	s.ID = jsonschema.ID("https://cadock.dev/schemas/deploy.schema.json")
	s.Title = "cadock deploy.yaml"
	s.Description = "Caddy-native Docker deployment configuration."
	return json.MarshalIndent(s, "", "  ")
}
