package system

import (
	"context"

	"github.com/leandergangso/cadock/internal/run"
)

// BootstrapDocker installs Docker when missing and verifies Docker access.
func BootstrapDocker(ctx context.Context, runner run.Runner, opts ...run.Option) error {
	script := `
if ! command -v docker >/dev/null 2>&1; then
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y docker.io
    sudo systemctl enable --now docker
  else
    echo "unsupported distribution: install Docker manually" >&2
    exit 1
  fi
fi

docker version >/dev/null
`

	_, err := runner.Run(ctx, script, append([]run.Option{run.WithName("Bootstrap Docker")}, opts...)...)
	return err
}

// BootstrapCaddy installs Caddy when missing and enables caddy-api.
func BootstrapCaddy(ctx context.Context, runner run.Runner, opts ...run.Option) error {
	script := `
if ! command -v caddy >/dev/null 2>&1; then
  if command -v apt-get >/dev/null 2>&1; then
    sudo apt-get update
    sudo apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
    sudo apt-get update
    sudo apt-get install -y caddy
  else
    echo "unsupported distribution: install Caddy manually" >&2
    exit 1
  fi
fi

sudo systemctl disable --now caddy >/dev/null 2>&1 || true
sudo systemctl enable --now caddy-api
curl -fsS http://127.0.0.1:2019/config/ >/dev/null
`

	_, err := runner.Run(ctx, script, append([]run.Option{run.WithName("Bootstrap Caddy")}, opts...)...)
	return err
}
