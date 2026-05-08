package engine

import "github.com/leandergangso/cadock/internal/deploy"

// DeployInput contains all inputs needed to build a deploy plan.
type DeployInput struct {
	File            deploy.File
	DeployFilePath  string
	Service         string
	Tag             string
	Dirty           bool
	NoBuild         bool
	NoPush          bool
	SkipHealthcheck bool
	Host            string
	Group           string
	Secrets         map[string]string
	RegistryPass    string
}

// BootstrapInput contains all inputs needed to build a bootstrap plan.
type BootstrapInput struct {
	File  deploy.File
	Host  string
	Group string
	Caddy string
}

// LogsInput contains all inputs needed to stream logs.
type LogsInput struct {
	File    deploy.File
	Service string
	Host    string
	Group   string
	Tail    int
	Follow  bool
}
