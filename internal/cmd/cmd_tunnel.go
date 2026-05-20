package cmd

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/mdp/qrterminal/v3"
	"github.com/spf13/cobra"
)

func newTunnelCmd(*globalFlags) *cobra.Command {
	var flags struct {
		sshTarget  string
		sshPort    int
		domains    []string
		localAddr  string
		remoteAddr string
	}

	cmd := &cobra.Command{
		Use:     "tunnel",
		Short:   "Expose a local app through Caddy and an SSH reverse tunnel",
		Example: "cadock tunnel --ssh vps --ssh-port 2222 --domain example.com --local 3000 --remote 8080",
		Args:    exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if flags.sshTarget == "" {
				return fmt.Errorf("ssh target is required")
			}
			if len(flags.domains) == 0 {
				return fmt.Errorf("at least one --domain is required")
			}

			localHost, localPort, err := parseEndpoint(flags.localAddr, "127.0.0.1")
			if err != nil {
				return err
			}
			remoteHost, remotePort, err := parseEndpoint(flags.remoteAddr, "127.0.0.1")
			if err != nil {
				return err
			}

			seen := map[string]struct{}{}
			normalizedDomains := make([]string, 0, len(flags.domains))
			for _, domain := range flags.domains {
				domain = strings.ToLower(strings.TrimSpace(domain))
				if domain == "" {
					continue
				}
				if _, ok := seen[domain]; ok {
					continue
				}
				seen[domain] = struct{}{}
				normalizedDomains = append(normalizedDomains, domain)
			}
			if len(normalizedDomains) == 0 {
				return fmt.Errorf("at least one --domain is required")
			}

			localTarget := net.JoinHostPort(localHost, strconv.Itoa(localPort))
			remoteTarget := net.JoinHostPort(remoteHost, strconv.Itoa(remotePort))
			publicURL := "https://" + normalizedDomains[0]

			sshRunner := run.NewSSHTarget(flags.sshTarget, flags.sshPort, func(line string) {
				ui.Line("%s", line)
			})
			sshCaddy := caddy.New(sshRunner)

			ui.Line("")
			ui.Info("Starting tunnel")
			ui.Line("  target: %s", flags.sshTarget)
			ui.Line("  domains: %s", strings.Join(normalizedDomains, ", "))
			ui.Line("  local: %s", localTarget)
			ui.Line("  upstream: %s", remoteTarget)
			if flags.sshPort > 0 {
				ui.Line("  ssh port: %d", flags.sshPort)
			}
			ui.Line("")
			ui.Info("Checking tunnel prerequisites")
			if err := sshCaddy.EnsureInstalled(cmd.Context()); err != nil {
				return err
			}

			portCheck := fmt.Sprintf(`
if ss -H -ltn %s | grep -q .; then
	echo "remote port %d is already in use" >&2
	exit 1
fi
`, run.ShellQuote(fmt.Sprintf("sport = :%d", remotePort)), remotePort)
			if _, err := sshRunner.Run(cmd.Context(), "check tunnel port", portCheck); err != nil {
				return err
			}

			ui.Info("Preparing Caddy route")
			hash, err := config.HashData(struct {
				SSHTarget string   `json:"ssh_target"`
				SSHPort   int      `json:"ssh_port"`
				Domains   []string `json:"domains"`
				Local     string   `json:"local"`
				Remote    string   `json:"remote"`
			}{
				SSHTarget: flags.sshTarget,
				SSHPort:   flags.sshPort,
				Domains:   normalizedDomains,
				Local:     localTarget,
				Remote:    remoteTarget,
			})
			if err != nil {
				return err
			}
			routeName := hash[:12]
			routeID := caddy.RouteID("tunnel", routeName)
			serverName, err := sshCaddy.HTTPServerName(cmd.Context())
			if err != nil {
				return err
			}

			if err := sshCaddy.EnsureRoute(cmd.Context(), caddy.RouteSpec{
				RouteID:   routeID,
				ProxyID:   caddy.ProxyID("tunnel", routeName),
				Domains:   normalizedDomains,
				Upstreams: []string{remoteTarget},
			}); err != nil {
				return err
			}

			ui.Info("Launching SSH tunnel")
			defer func() {
				if err := sshCaddy.DeleteRoute(context.Background(), routeID); err != nil {
					ui.Warn("could not remove tunnel route: %v", err)
				}
			}()

			ui.Line("")
			ui.Success("Tunnel ready")
			ui.Line("  public URL: %s", publicURL)
			if len(normalizedDomains) > 1 {
				ui.Line("  domains: %s", strings.Join(normalizedDomains, ", "))
			}
			ui.Line("  caddy server: %s", serverName)
			ui.Line("  caddy route: %s", routeID)
			ui.Line("  ssh target: %s", flags.sshTarget)
			ui.Line("  local app: %s", localTarget)
			ui.Line("  caddy upstream: %s", remoteTarget)
			if flags.sshPort > 0 {
				ui.Line("  reverse tunnel: ssh -p %d -N -R %s:%d:%s %s", flags.sshPort, remoteHost, remotePort, localTarget, flags.sshTarget)
			} else {
				ui.Line("  reverse tunnel: ssh -N -R %s:%d:%s %s", remoteHost, remotePort, localTarget, flags.sshTarget)
			}
			ui.Line("")

			var qr bytes.Buffer
			qrterminal.GenerateWithConfig(publicURL, qrterminal.Config{
				HalfBlocks: true,
				Level:      qrterminal.M,
				Writer:     &qr,
			})
			for line := range strings.SplitSeq(strings.TrimRight(qr.String(), "\n"), "\n") {
				ui.Line("%s", line)
			}
			ui.Line("")

			sshArgs := []string{
				"-o", "BatchMode=yes",
				"-o", "ConnectTimeout=10",
				"-o", "ExitOnForwardFailure=yes",
				"-o", "ServerAliveInterval=15",
				"-o", "ServerAliveCountMax=3",
				"-o", "StrictHostKeyChecking=accept-new",
			}
			if flags.sshPort > 0 {
				sshArgs = append(sshArgs, "-p", strconv.Itoa(flags.sshPort))
			}
			sshArgs = append(sshArgs,
				"-N",
				"-R", fmt.Sprintf("%s:%d:%s", remoteHost, remotePort, localTarget),
				flags.sshTarget,
			)

			proc, err := run.StartCommand(cmd.Context(), run.CommandSpec{
				Program: "ssh",
				Args:    sshArgs,
				Stdin:   os.Stdin,
				Output: func(line string) {
					ui.Line("%s", line)
				},
				Label:  "ssh tunnel",
				Target: flags.sshTarget,
			})
			if err != nil {
				return err
			}

			doneCh := make(chan error, 1)
			go func() {
				_, err := proc.Wait()
				doneCh <- err
			}()

			select {
			case err := <-doneCh:
				if err == nil {
					ui.Success("Tunnel exited")
				}
				return err
			case <-cmd.Context().Done():
				_, _ = fmt.Fprint(os.Stdout, "\r\033[K")
				ui.Info("Stopping tunnel")
				<-doneCh
				ui.Success("Tunnel stopped")
				return nil
			}
		},
	}

	cmd.Flags().StringVar(&flags.sshTarget, "ssh", "", "SSH target string like user@host or a host alias from ~/.ssh/config")
	cmd.Flags().IntVar(&flags.sshPort, "ssh-port", 0, "SSH port for the tunnel target")
	cmd.Flags().StringSliceVar(&flags.domains, "domain", nil, "domain to expose through Caddy")
	cmd.Flags().StringVar(&flags.localAddr, "local", "127.0.0.1:3000", "local app address or port")
	cmd.Flags().StringVar(&flags.remoteAddr, "remote", "127.0.0.1:8080", "Caddy upstream address on the VPS or port")

	return cmd
}

func parseEndpoint(value string, defaultHost string) (string, int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", 0, fmt.Errorf("value is required")
	}
	if !strings.Contains(value, ":") {
		port, err := strconv.Atoi(value)
		if err != nil {
			return "", 0, fmt.Errorf("invalid port %q", value)
		}
		return defaultHost, port, nil
	}
	host, portText, err := net.SplitHostPort(value)
	if err != nil {
		return "", 0, fmt.Errorf("invalid address %q: %w", value, err)
	}
	if host == "" {
		host = defaultHost
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return "", 0, fmt.Errorf("invalid port %q", portText)
	}
	return host, port, nil
}
