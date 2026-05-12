package system

import (
	"context"
	"fmt"
	"strings"

	"github.com/leandergangso/cadock/internal/run"
)

// Require verifies that all commands exist on the runner target.
//
// It uses `command -v`, so it works locally and over SSH through run.Runner.
func (s System) Require(ctx context.Context, commands []string, opts ...run.Option) error {
	if len(commands) == 0 {
		return fmt.Errorf("at least one command is required")
	}

	var missing []string
	for _, command := range commands {
		command = strings.TrimSpace(command)
		if command == "" {
			return fmt.Errorf("command name cannot be empty")
		}

		script := fmt.Sprintf("command -v %s >/dev/null", command)
		_, err := s.runner.Run(ctx, "system require", script)
		if err != nil {
			missing = append(missing, command)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required commands: %s", strings.Join(missing, ", "))
	}

	return nil
}
