package run

import (
	"bufio"
	"errors"
	"io"
	"os/exec"
	"strings"
	"syscall"
)

type streamResult struct {
	text string
	err  error
}

func streamReader(reader io.Reader, output OutputFn) (string, error) {
	var sb strings.Builder

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		sb.WriteString(line)
		sb.WriteByte('\n')
		if output != nil {
			output(line)
		}
	}

	err := scanner.Err()
	if err != nil {
		return sb.String(), err
	}
	return sb.String(), nil
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	ok := errors.As(err, &exitErr)
	if ok {
		status, statusOK := exitErr.Sys().(syscall.WaitStatus)
		if statusOK {
			return status.ExitStatus()
		}
	}
	return 1
}
