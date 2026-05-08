package remotenew

import "fmt"

type Result struct {
	Host     string
	Name     string
	Stdout   string
	Stderr   string
	ExitCode int
}

func (r Result) OK() bool {
	return r.ExitCode == 0
}

type ExitError struct {
	Result Result
	Err    error
}

func (e *ExitError) Error() string {
	if e.Result.Name != "" {
		return fmt.Sprintf("%s failed on %s with exit code %d", e.Result.Name, e.Result.Host, e.Result.ExitCode)
	}

	return fmt.Sprintf("remote command failed on %s with exit code %d", e.Result.Host, e.Result.ExitCode)
}

func (e *ExitError) Unwrap() error {
	return e.Err
}
