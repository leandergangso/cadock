package schema

import (
	"encoding/json"
	"github.com/invopop/jsonschema"
	"github.com/leandergangso/cploy/internal/deploy"
)

func Generate() ([]byte, error) {
	r := jsonschema.Reflector{AllowAdditionalProperties: false, DoNotReference: false}
	s := r.Reflect(&deploy.File{})
	s.ID = jsonschema.ID("https://cploy.dev/schemas/deploy.schema.json")
	s.Title = "cploy deploy.yaml"
	s.Description = "Schema for Caddy-native Docker deployments with age secrets."
	return json.MarshalIndent(s, "", "  ")
}
