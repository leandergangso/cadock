package secrets

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ParseDotenv(data []byte) (map[string]string, error) {
	out := map[string]string{}
	s := bufio.NewScanner(strings.NewReader(string(data)))
	line := 0
	for s.Scan() {
		line++
		raw := strings.TrimSpace(s.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		k, v, ok := strings.Cut(raw, "=")
		if !ok {
			return nil, fmt.Errorf("dotenv line %d: expected KEY=value", line)
		}
		k = strings.TrimSpace(k)
		if k == "" {
			return nil, fmt.Errorf("dotenv line %d: empty key", line)
		}
		out[k] = unquote(strings.TrimSpace(v))
	}
	return out, s.Err()
}

func LoadDotenv(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseDotenv(b)
}

func unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

func EnvSlice(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	return out
}
