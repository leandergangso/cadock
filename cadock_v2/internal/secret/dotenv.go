package secret

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"
)

// ParseDotenv parses simple KEY=value dotenv content.
func ParseDotenv(content []byte) (map[string]string, error) {
	values := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("invalid dotenv line %d", lineNumber)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)

		values[key] = value
	}

	err := scanner.Err()
	if err != nil {
		return nil, err
	}

	return values, nil
}

// LoadDotenv reads and parses a dotenv file. Missing files return an empty map.
func LoadDotenv(path string) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}

		return nil, err
	}

	return ParseDotenv(content)
}

// FormatDotenv formats values as KEY=value lines.
func FormatDotenv(values map[string]string) []byte {
	var builder strings.Builder

	for key, value := range values {
		builder.WriteString(key)
		builder.WriteString("=")
		builder.WriteString(value)
		builder.WriteString("\n")
	}

	return []byte(builder.String())
}
