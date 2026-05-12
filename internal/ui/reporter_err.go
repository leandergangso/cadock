package ui

type ReporterError struct {
	Err  error
	Code int
}

func (e *ReporterError) Error() string {
	if e.Err == nil {
		return "reported error"
	}
	return e.Err.Error()
}

func (e *ReporterError) Unwrap() error {
	return e.Err
}

func (e *ReporterError) ExitCode() int {
	if e.Code == 0 {
		return 1
	}
	return e.Code
}
