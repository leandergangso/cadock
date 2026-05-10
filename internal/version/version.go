package version

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type Info struct {
	Version string
	Commit  string
	Date    string
}

// Get returns build version information.
//
// Release builds should set these values with Go linker flags.
func Get() Info {
	return Info{
		Version: version,
		Commit:  commit,
		Date:    date,
	}
}

// String returns a compact version string.
func String() string {
	info := Get()
	return info.Version
}
