package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const defaultGracePeriod = time.Second * 5

// CommandSpec describes a local command or remote process to launch.
type CommandSpec struct {
	Program      string
	Args         []string
	Stdin        io.Reader
	Output       OutputFn
	Label        string
	Target       string
	CancelSignal os.Signal
}

// Process wraps a started command and captures its output and exit status.
type Process struct {
	cmd          *exec.Cmd
	target       string
	label        string
	ctx          context.Context
	stdout       *streamWriter
	stderr       *streamWriter
	done         chan processOutcome
	finished     chan struct{}
	cancelSignal os.Signal
}

type processOutcome struct {
	result Result
	err    error
}

// StartCommand starts an OS command and streams stdout/stderr to the provided output function.
func StartCommand(ctx context.Context, spec CommandSpec) (*Process, error) {
	if spec.Program == "" {
		return nil, fmt.Errorf("program is required")
	}
	if spec.Target == "" {
		spec.Target = spec.Program
	}
	if spec.CancelSignal == nil {
		spec.CancelSignal = syscall.SIGTERM
	}

	cmd := exec.Command(spec.Program, spec.Args...)
	cmd.Stdin = spec.Stdin

	stdout := newStreamWriter(spec.Output)
	stderr := newStreamWriter(spec.Output)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	p := &Process{
		cmd:          cmd,
		target:       spec.Target,
		label:        spec.Label,
		ctx:          ctx,
		stdout:       stdout,
		stderr:       stderr,
		done:         make(chan processOutcome, 1),
		finished:     make(chan struct{}),
		cancelSignal: spec.CancelSignal,
	}

	go p.watchContext()
	go func() {
		p.done <- p.wait()
	}()

	return p, nil
}

// Wait blocks until the process exits and returns the captured result.
func (p *Process) Wait() (Result, error) {
	outcome := <-p.done
	return outcome.result, outcome.err
}

// Signal forwards a signal to the underlying process.
func (p *Process) Signal(sig os.Signal) error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Signal(sig)
}

// Kill terminates the underlying process immediately.
func (p *Process) Kill() error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}

func (p *Process) watchContext() {
	select {
	case <-p.ctx.Done():
		_ = p.Signal(p.cancelSignal)
		timer := time.NewTimer(defaultGracePeriod)
		defer timer.Stop()
		select {
		case <-timer.C:
			_ = p.Kill()
		case <-p.finished:
		}
	case <-p.finished:
	}
}

func (p *Process) wait() processOutcome {
	defer close(p.finished)
	waitErr := p.cmd.Wait()
	p.stdout.Flush()
	p.stderr.Flush()

	result := Result{
		Target:   p.target,
		Label:    p.label,
		Stdout:   p.stdout.Text(),
		Stderr:   p.stderr.Text(),
		ExitCode: exitCode(waitErr),
	}

	if p.ctx.Err() != nil {
		if errors.Is(p.ctx.Err(), context.Canceled) {
			return processOutcome{result: result, err: fmt.Errorf("interrupted")}
		}
		return processOutcome{result: result, err: p.ctx.Err()}
	}

	if waitErr != nil {
		return processOutcome{result: result, err: &ExitError{Result: result, Err: waitErr}}
	}

	return processOutcome{result: result}
}
