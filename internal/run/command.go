package run

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync/atomic"
	"syscall"
	"time"
)

const defaultGracePeriod = time.Second * 5

type CommandSpec struct {
	Program      string
	Args         []string
	Stdin        io.Reader
	Output       OutputFn
	Label        string
	Target       string
	CancelSignal os.Signal
}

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
	canceled     atomic.Bool
}

type processOutcome struct {
	result Result
	err    error
}

func StartCommand(ctx context.Context, spec CommandSpec) (*Process, error) {
	if spec.Program == "" {
		return nil, fmt.Errorf("program is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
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

func (p *Process) Wait() (Result, error) {
	if p == nil {
		return Result{}, fmt.Errorf("process is nil")
	}
	outcome := <-p.done
	return outcome.result, outcome.err
}

func (p *Process) Signal(sig os.Signal) error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Signal(sig)
}

func (p *Process) Kill() error {
	if p == nil || p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	return p.cmd.Process.Kill()
}

func (p *Process) watchContext() {
	if p == nil || p.ctx == nil {
		return
	}
	select {
	case <-p.finished:
		return
	case <-p.ctx.Done():
		p.canceled.Store(true)
		_ = p.Signal(p.cancelSignal)
		timer := time.NewTimer(defaultGracePeriod)
		defer timer.Stop()
		select {
		case <-p.finished:
			return
		case <-timer.C:
			_ = p.Kill()
		}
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

	if waitErr == nil {
		return processOutcome{result: result}
	}

	if p.canceled.Load() {
		if ctxErr := p.ctx.Err(); ctxErr != nil {
			if errors.Is(ctxErr, context.Canceled) {
				return processOutcome{result: result, err: fmt.Errorf("interrupted")}
			}
			return processOutcome{result: result, err: ctxErr}
		}
		return processOutcome{result: result, err: fmt.Errorf("interrupted")}
	}

	if waitErr != nil {
		return processOutcome{result: result, err: &ExitError{Result: result, Err: waitErr}}
	}

	return processOutcome{result: result}
}
