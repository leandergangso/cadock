package caddy

import (
	"context"

	"github.com/leandergangso/cadock/internal/run"
)

func (c Caddy) EnsureInstalled(ctx context.Context) error {
	script := run.LinuxSudoPrelude("Caddy install") + `
if systemctl is-enabled --quiet caddy 2>/dev/null; then
	echo "caddy.service is enabled; Cadock expects caddy-api" >&2
	exit 1
fi

$SUDO apt-get update
$SUDO apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl gpg

curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | $SUDO gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | $SUDO tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null

$SUDO chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg
$SUDO chmod o+r /etc/apt/sources.list.d/caddy-stable.list

$SUDO apt-get update
$SUDO apt-get install -y caddy

if ! $SUDO systemctl disable --now caddy >/dev/null 2>&1; then
	echo "warning: could not disable caddy service" >&2
fi

$SUDO systemctl enable caddy-api
if ! $SUDO systemctl restart caddy-api; then
	echo "warning: caddy-api restart failed; verifying service state" >&2
fi
`

	_, err := c.runner.Run(ctx, "caddy ensure installed", script)
	if err != nil {
		return err
	}

	return c.bootstrapConfig(ctx)
}
