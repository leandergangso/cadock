package config

const (
	DefaultCadockDir      = ".cadock"
	DefaultDeployPath     = "deploy.yaml"
	DefaultSchemaPath     = ".cadock/schema.json"
	DefaultGitignorePath  = ".cadock/.gitignore"
	DefaultSecretsFile    = ".cadock/secrets.env.age"
	DefaultRecipientsFile = ".cadock/recipients.txt"
)

var allowedLoadBalancingPolicies = map[string]struct{}{
	"random":         {},
	"first":          {},
	"round_robin":    {},
	"least_conn":     {},
	"ip_hash":        {},
	"client_ip_hash": {},
}
