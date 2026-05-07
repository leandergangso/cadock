package remote

import (
	"context"
	"encoding/json"
	"strings"
)

type State struct {
	Version  int                                `json:"version"`
	Services map[string]map[string]ServiceState `json:"services"`
}

type ServiceState struct {
	ActiveContainer string `json:"active_container"`
	ActiveSlot      string `json:"active_slot"`
	Generation      string `json:"generation"`
	Image           string `json:"image"`
	Upstream        string `json:"upstream,omitempty"`
	UpdatedAt       string `json:"updated_at"`
}

func (d Docker) ReadState(ctx context.Context, path string) (State, error) {
	out, err := d.SSH.Run(ctx, "cat "+sh(path)+" 2>/dev/null || true")
	if err != nil {
		return State{}, err
	}
	st := State{Version: 1, Services: map[string]map[string]ServiceState{}}
	if strings.TrimSpace(out) == "" {
		return st, nil
	}
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		return State{}, err
	}
	if st.Services == nil {
		st.Services = map[string]map[string]ServiceState{}
	}
	return st, nil
}

func (d Docker) WriteState(ctx context.Context, path string, st State) error {
	if st.Version == 0 {
		st.Version = 1
	}
	if st.Services == nil {
		st.Services = map[string]map[string]ServiceState{}
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	_, err = d.SSH.CopyReader(ctx, strings.NewReader(string(b)+"\n"), path, "0644")
	return err
}

func (s State) ServiceState(service, server string) ServiceState {
	if s.Services == nil || s.Services[service] == nil {
		return ServiceState{}
	}
	return s.Services[service][server]
}

func (s *State) SetServiceState(service, server string, state ServiceState) {
	if s.Services == nil {
		s.Services = map[string]map[string]ServiceState{}
	}
	if s.Services[service] == nil {
		s.Services[service] = map[string]ServiceState{}
	}
	s.Services[service][server] = state
}
