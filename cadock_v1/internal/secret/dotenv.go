package secret

import (
	"bytes"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// LoadDotenv reads a dotenv file. Missing optional files return an empty map.
func LoadDotenv(path string, optional bool) (map[string]string, error) {
	if path == "" {
		return map[string]string{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if optional && os.IsNotExist(err) {
			return map[string]string{}, nil
		}

		return nil, err
	}

	return godotenv.Parse(bytes.NewReader(data))
}

// ParseDotenv parses dotenv bytes.
func ParseDotenv(data []byte) (map[string]string, error) {
	return godotenv.Parse(bytes.NewReader(data))
}

// FormatDotenv formats key-value pairs as dotenv content.
func FormatDotenv(values map[string]string) []byte {
	var buf bytes.Buffer

	for key, value := range values {
		buf.WriteString(key)
		buf.WriteByte('=')
		buf.WriteString(quoteDotenvValue(value))
		buf.WriteByte('\n')
	}

	return buf.Bytes()
}

func quoteDotenvValue(value string) string {
	var quoted strings.Builder
	quoted.WriteString("\"")

	for _, r := range value {
		if r == '\\' || r == '"' || r == '$' || r == '`' {
			quoted.WriteString("\\")
		}

		quoted.WriteString(string(r))
	}

	quoted.WriteString("\"")
	return quoted.String()
}
