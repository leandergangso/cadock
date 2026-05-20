package cmd

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/leandergangso/cadock/internal/caddy"
	"github.com/leandergangso/cadock/internal/config"
	"github.com/leandergangso/cadock/internal/run"
	"github.com/leandergangso/cadock/internal/ui"
	"github.com/mdp/qrterminal/v3"
	"github.com/spf13/cobra"
)

func newTunnelCmd(*globalFlags) *cobra.Command {
	var sshTarget string
	var domains []string
	var localAddr string
	var remoteAddr string

	cmd := &cobra.Command{
		Use:     "tunnel",
		Short:   "Expose a local app through Caddy and an SSH reverse tunnel",
		Example: "cadock tunnel --ssh vps --domain example.com --local 3000 --remote 8080",
		Args:    exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if sshTarget == "" {
				return fmt.Errorf("ssh target is required")
			}
			if len(domains) == 0 {
				return fmt.Errorf("at least one --domain is required")
			}

			localHost, localPort, err := parseEndpoint(localAddr, "127.0.0.1")
			if err != nil {
				return err
			}
			remoteHost, remotePort, err := parseEndpoint(remoteAddr, "127.0.0.1")
			if err != nil {
				return err
			}

			seen := map[string]struct{}{}
			normalizedDomains := make([]string, 0, len(domains))
			for _, domain := range domains {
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

			sshRunner := run.NewSSHTarget(sshTarget, func(line string) {
				ui.Line("%s", line)
			})
			sshCaddy := caddy.New(sshRunner)

			ui.Line("")
			ui.Info("Starting tunnel")
			if err := sshCaddy.EnsureInstalled(cmd.Context()); err != nil {
				return err
			}

			portCheck := fmt.Sprintf(`if ss -H -ltn %s | grep -q .; then
	echo "remote port %d is already in use" >&2
	exit 1
fi
`, run.ShellQuote(fmt.Sprintf("sport = :%d", remotePort)), remotePort)
			if _, err := sshRunner.Run(cmd.Context(), "check tunnel port", portCheck); err != nil {
				return err
			}

			hash, err := config.HashData(struct {
				SSHTarget string   `json:"ssh_target"`
				Domains   []string `json:"domains"`
				Local     string   `json:"local"`
				Remote    string   `json:"remote"`
			}{
				SSHTarget: sshTarget,
				Domains:   normalizedDomains,
				Local:     localTarget,
				Remote:    remoteTarget,
			})
			if err != nil {
				return err
			}
			routeName := "tunnel-" + hash[:12]
			routeID := caddy.RouteID("tunnel", routeName)
			proxyID := caddy.ProxyID("tunnel", routeName)

			if err := sshCaddy.EnsureRoute(cmd.Context(), caddy.RouteSpec{
				RouteID:   routeID,
				ProxyID:   proxyID,
				Domains:   normalizedDomains,
				Upstreams: []string{remoteTarget},
			}); err != nil {
				return err
			}
			if err := sshCaddy.PatchUpstream(cmd.Context(), proxyID, remoteTarget); err != nil {
				if deleteErr := sshCaddy.DeleteRoute(cmd.Context(), routeID); deleteErr != nil {
					ui.Warn("could not remove tunnel route during setup cleanup: %v", deleteErr)
				}
				return err
			}

			defer func() {
				if err := sshCaddy.DeleteRoute(cmd.Context(), routeID); err != nil {
					ui.Warn("could not remove tunnel route: %v", err)
				}
			}()

			ui.Line("")
			ui.Success("Tunnel ready")
			ui.Line("  public URL: %s", publicURL)
			if len(normalizedDomains) > 1 {
				ui.Line("  domains: %s", strings.Join(normalizedDomains, ", "))
			}
			ui.Line("  ssh target: %s", sshTarget)
			ui.Line("  local app: %s", localTarget)
			ui.Line("  caddy upstream: %s", remoteTarget)
			ui.Line("  reverse tunnel: ssh -N -R %s:%d:%s %s", remoteHost, remotePort, localTarget, sshTarget)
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
				"-N",
				"-R", fmt.Sprintf("%s:%d:%s", remoteHost, remotePort, localTarget),
				sshTarget,
			}

			proc := exec.CommandContext(cmd.Context(), "ssh", sshArgs...)
			proc.Stdin = os.Stdin

			stdout, err := proc.StdoutPipe()
			if err != nil {
				return err
			}
			stderr, err := proc.StderrPipe()
			if err != nil {
				return err
			}

			signalCh := make(chan os.Signal, 1)
			signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
			defer signal.Stop(signalCh)

			var streams sync.WaitGroup
			stream := func(r io.Reader) {
				defer streams.Done()
				scanner := bufio.NewScanner(r)
				for scanner.Scan() {
					ui.Line("%s", scanner.Text())
				}
			}

			if err := proc.Start(); err != nil {
				_ = stdout.Close()
				_ = stderr.Close()
				return err
			}

			doneCh := make(chan error, 1)
			go func() {
				doneCh <- proc.Wait()
			}()
			streams.Add(2)
			go stream(stdout)
			go stream(stderr)

			select {
			case err := <-doneCh:
				if err != nil {
					streams.Wait()
					return err
				}
				streams.Wait()
				ui.Success("Tunnel exited")
				return nil
			case sig := <-signalCh:
				ui.Info("Stopping tunnel after %s", sig)
				if proc.Process != nil {
					_ = proc.Process.Signal(sig)
				}
				<-doneCh
				streams.Wait()
				ui.Success("Tunnel stopped")
				return nil
			case <-cmd.Context().Done():
				ui.Info("Stopping tunnel")
				if proc.Process != nil {
					_ = proc.Process.Signal(syscall.SIGTERM)
				}
				<-doneCh
				streams.Wait()
				ui.Success("Tunnel stopped")
				return nil
			}
		},
	}

	cmd.Flags().StringVar(&sshTarget, "ssh", "", "SSH target string like user@host or a host alias from ~/.ssh/config")
	cmd.Flags().StringSliceVar(&domains, "domain", nil, "domain to expose through Caddy")
	cmd.Flags().StringVar(&localAddr, "local", "127.0.0.1:3000", "local app address or port")
	cmd.Flags().StringVar(&remoteAddr, "remote", "127.0.0.1:8080", "Caddy upstream address on the VPS or port")

	_ = cmd.MarkFlagRequired("ssh")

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
