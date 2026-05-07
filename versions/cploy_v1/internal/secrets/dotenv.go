package secrets

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
)

func ParseDotenv(data []byte) (map[string]string, error) {
	result := map[string]string{}
	s := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for s.Scan() {
		lineNo++
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		key, value, ok := strings.Cut(line, "=")
		if !ok { return nil, fmt.Errorf("invalid dotenv line %d", lineNo) }
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"")
		value = strings.Trim(value, "'")
		result[key] = value
	}
	if err := s.Err(); err != nil { return nil, err }
	return result, nil
}

func ResolveSecret(ref string, secretValues map[string]string) (string, bool) {
	if v, ok := secretValues[ref]; ok { return v, true }
	return "", false
}
