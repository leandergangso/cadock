package remotenew

import (
	"fmt"
	"strings"
)

type Host struct {
	Name string
	Host string
	User string
	Port int
}

func (h Host) Target() string {
	target := h.Host
	if target == "" {
		target = h.Name
	}

	if h.User != "" && !strings.Contains(target, "@") {
		target = h.User + "@" + target
	}

	return target
}

func (h Host) String() string {
	target := h.Target()

	if h.Port > 0 && h.Port != 22 {
		return fmt.Sprintf("%s:%d", target, h.Port)
	}

	return target
}
