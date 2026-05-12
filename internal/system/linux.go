package system

import (
	"context"
	"strconv"

	"github.com/leandergangso/cadock/internal/run"
)

func (s System) CanSudoWithoutPassword(ctx context.Context) (bool, error) {
	res, err := s.runner.Run(ctx, `sudo -n /usr/bin/docker ps >/dev/null`)
	if err != nil {
		return false, err
	}
	return res.OK(), nil
}

func (s System) Whoami(ctx context.Context) (string, error) {
	res, err := s.runner.Run(ctx, "whoami")
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (s System) IsRoot(ctx context.Context) (bool, error) {
	script := `
if [ "$(id -u)" -eq 0 ]; then
	echo "true"
fi
echo "false"
`
	res, err := s.runner.Run(ctx, script)
	if err != nil {
		return false, err
	}
	return res.Stdout == "true", nil
}

func (s System) DistroID(ctx context.Context) (string, error) {
	script := `
if [ -f /etc/os-release ]; then
	. /etc/os-release
	echo "$ID"
else
	echo "Unknown distro"
fi
`
	res, err := s.runner.Run(ctx, script, run.WithLabel("distry ID"))
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (s System) InitSystem(ctx context.Context) (string, error) {
	res, err := s.runner.Run(ctx, `ps -p 1 -o comm=`)
	if err != nil {
		return "", err
	}
	return res.Stdout, nil
}

func (s System) DiskUsagePercentage(ctx context.Context) (int, error) {
	res, err := s.runner.Run(ctx, `df -h / | awk 'NR==2 {print $5}'`)
	if err != nil {
		return 0, err
	}
	usage, err := strconv.Atoi(res.Stdout[:len(res.Stdout)-1])
	if err != nil {
		return 0, err
	}
	return usage, nil
}

func (s System) MemUsagePercentage(ctx context.Context) (int, error) {
	res, err := s.runner.Run(ctx, `free | awk '/Mem:/ {printf "%.0f%%\n", ($2-$7)/$2 * 100}'`)
	if err != nil {
		return 0, err
	}
	usage, err := strconv.Atoi(res.Stdout[:len(res.Stdout)-1])
	if err != nil {
		return 0, err
	}
	return usage, nil
}
