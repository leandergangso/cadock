package system

import (
	"context"

	"github.com/leandergangso/cadock/internal/plan"
	"github.com/leandergangso/cadock/internal/remote"
)

// BootstrapPlan creates the plan used to prepare a VPS for Cadock.
func BootstrapPlan(host remote.Host, installCaddy bool) plan.Plan {
	runner := remote.NewSSHRunner(host)
	name := "Bootstrap " + host.String()
	p := plan.New(name)

	p.Add(plan.NewStep("install-docker", "Install Docker", func(ctx context.Context, exec *plan.Execution) error {
		return InstallDocker(ctx, runner)
	}))

	if installCaddy {
		p.Add(plan.NewStep("install-caddy", "Install Caddy", func(ctx context.Context, exec *plan.Execution) error {
			return InstallCaddy(ctx, runner)
		}))

		p.Add(plan.NewStep("configure-caddy-api", "Configure Caddy API", func(ctx context.Context, exec *plan.Execution) error {
			return ConfigureCaddyAPI(ctx, runner)
		}))
	}

	p.Add(plan.NewStep("verify-docker", "Verify Docker", func(ctx context.Context, exec *plan.Execution) error {
		return VerifyDocker(ctx, runner)
	}))

	if installCaddy {
		p.Add(plan.NewStep("verify-caddy", "Verify Caddy", func(ctx context.Context, exec *plan.Execution) error {
			return VerifyCaddy(ctx, runner)
		}))
	}

	return p
}

// InstallDocker installs Docker using the official convenience script when Docker is missing.
func InstallDocker(ctx context.Context, runner remote.Runner) error {
	script := `
if command -v docker >/dev/null 2>&1; then
  exit 0
fi
curl -fsSL https://get.docker.com | sh
`
	_, err := runner.Run(ctx, script, remote.WithName("Install Docker"))
	return err
}

// InstallCaddy installs Caddy when it is missing.
func InstallCaddy(ctx context.Context, runner remote.Runner) error {
	script := `
if command -v caddy >/dev/null 2>&1; then
  exit 0
fi
sudo apt-get update
sudo apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
sudo apt-get update
sudo apt-get install -y caddy
`
	_, err := runner.Run(ctx, script, remote.WithName("Install Caddy"))
	return err
}

// ConfigureCaddyAPI enables Caddy's API service and loads a minimal JSON config.
func ConfigureCaddyAPI(ctx context.Context, runner remote.Runner) error {
	script := `
sudo systemctl disable --now caddy >/dev/null 2>&1 || true
sudo systemctl enable --now caddy-api
cat <<'JSON' | curl -fsS -X POST http://127.0.0.1:2019/load -H 'Content-Type: application/json' --data-binary @-
{
  "apps": {
    "http": {
      "servers": {
        "srv0": {
          "listen": [":80", ":443"],
          "routes": []
        }
      }
    }
  }
}
JSON
`
	_, err := runner.Run(ctx, script, remote.WithName("Configure Caddy API"))
	return err
}

// VerifyDocker checks whether Docker can run without sudo.
func VerifyDocker(ctx context.Context, runner remote.Runner) error {
	_, err := runner.Run(ctx, "docker ps >/dev/null", remote.WithName("Verify Docker"))
	return err
}

// VerifyCaddy checks whether Caddy's Admin API is reachable locally.
func VerifyCaddy(ctx context.Context, runner remote.Runner) error {
	_, err := runner.Run(ctx, "curl -fsS http://127.0.0.1:2019/config/ >/dev/null", remote.WithName("Verify Caddy"))
	return err
}
