package engine

// DeployFlags are CLI flags used by Deploy. They are kept concrete to avoid duplicate request types.
type DeployFlags struct {
	File            string
	Service         string
	Tag             string
	Dirty           bool
	NoBuild         bool
	NoPush          bool
	Host            string
	Group           string
	SkipHealthcheck bool
}

// BootstrapFlags are CLI flags used by Bootstrap.
type BootstrapFlags struct {
	File  string
	Host  string
	Group string
	Caddy string
}

// DemoPlanFlags are CLI flags used by the demo plan.
type DemoPlanFlags struct {
	FailAt string
	Warn   bool
}
