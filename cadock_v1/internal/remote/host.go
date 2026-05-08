package remote

import (
	"fmt"
	"strings"
)

// Host describes one SSH target.
type Host struct {
	Name    string
	Address string
	User    string
	Port    int
}

// Target returns the OpenSSH target string.
func (h Host) Target() string {
	target := h.Address
	if target == "" {
		target = h.Name
	}

	if h.User != "" && !strings.Contains(target, "@") {
		target = h.User + "@" + target
	}

	return target
}

// String returns a readable host identifier.
func (h Host) String() string {
	target := h.Target()
	if h.Port > 0 && h.Port != 22 {
		return fmt.Sprintf("%s:%d", target, h.Port)
	}

	return target
}
