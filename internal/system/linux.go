package system

import (
	"context"
	"strconv"
	"strings"
)

func (s System) CanSudoWithoutPassword(ctx context.Context) (bool, error) {
	res, err := s.runner.Run(ctx, "system sudo without password", `sudo -n true ps >/dev/null`)
	if err != nil {
		return false, err
	}
	return res.OK(), nil
}

func (s System) Whoami(ctx context.Context) (string, error) {
	res, err := s.runner.Run(ctx, "system whoami", "whoami")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (s System) IsRoot(ctx context.Context) (bool, error) {
	script := `
if [ "$(id -u)" -eq 0 ]; then
	echo "true"
fi
echo "false"
`
	res, err := s.runner.Run(ctx, "system is root", script)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(res.Stdout) == "true", nil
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
	res, err := s.runner.Run(ctx, "system distro ID", script)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (s System) InitSystem(ctx context.Context) (string, error) {
	res, err := s.runner.Run(ctx, "system init system", `ps -p 1 -o comm=`)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (s System) DiskUsagePercentage(ctx context.Context) (int, error) {
	res, err := s.runner.Run(ctx, "system disk usage", `df -h / | awk 'NR==2 {print $5}'`)
	if err != nil {
		return 0, err
	}
	out := strings.TrimSpace(res.Stdout)
	usage, err := strconv.Atoi(out[:len(out)-1])
	if err != nil {
		return 0, err
	}
	return usage, nil
}

func (s System) MemUsagePercentage(ctx context.Context) (int, error) {
	res, err := s.runner.Run(ctx, "system mem usage", `free | awk '/Mem:/ {printf "%.0f%%\n", ($2-$7)/$2 * 100}'`)
	if err != nil {
		return 0, err
	}
	out := strings.TrimSpace(res.Stdout)
	usage, err := strconv.Atoi(out[:len(out)-1])
	if err != nil {
		return 0, err
	}
	return usage, nil
}
