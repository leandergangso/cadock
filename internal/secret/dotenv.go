package secret

import (
	"bytes"

	"github.com/joho/godotenv"
)

// ParseDotenv parses dotenv content into key-value pairs.
func ParseDotenv(content []byte) (map[string]string, error) {
	return godotenv.Parse(bytes.NewReader(content))
}
