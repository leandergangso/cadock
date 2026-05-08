package deploy

import (
	"encoding/json"
	"github.com/invopop/jsonschema"
)

func Generate() ([]byte, error) {
	r := jsonschema.Reflector{AllowAdditionalProperties: false, DoNotReference: false}
	s := r.Reflect(&File{})
	s.ID = jsonschema.ID("https://cploy.dev/schemas/deploy.schema.json")
	s.Title = "cploy deploy.yaml"
	s.Description = "Schema for Caddy-native Docker deployments with age secrets."
	return json.MarshalIndent(s, "", "  ")
}
