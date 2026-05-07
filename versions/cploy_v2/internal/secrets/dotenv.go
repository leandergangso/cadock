package secrets

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

func LoadDotenv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseDotenv(data)
}

func ParseDotenv(data []byte) (map[string]string, error) {
	values := map[string]string{}
	s := bufio.NewScanner(bytes.NewReader(data))
	lineNo := 0
	for s.Scan() {
		lineNo++
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("invalid dotenv line %d", lineNo)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"")
		value = strings.Trim(value, "'")
		values[key] = value
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func ResolveSensitive(name string, decrypted map[string]string) (string, error) {
	if value, ok := decrypted[name]; ok {
		return value, nil
	}
	if value := os.Getenv(name); value != "" {
		return value, nil
	}
	return "", fmt.Errorf("missing sensitive value %q in encrypted secrets or environment", name)
}
