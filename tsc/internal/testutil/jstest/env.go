package jstest

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/microsoft/TypeScript/tsc/internal/repo"
)

// dotEnv holds the variables from the .env file at the repository root.
// A missing or unreadable file yields no variables.
var dotEnv = sync.OnceValue(func() map[string]string {
	content, err := os.ReadFile(filepath.Join(repo.RootPath(), "..", ".env"))
	if err != nil {
		return nil
	}
	return parseDotEnv(string(content))
})

// parseDotEnv parses KEY=VALUE lines. Blank lines and lines starting with # are
// skipped, a leading "export " is ignored, and one pair of matching single or
// double quotes around the value is removed.
func parseDotEnv(content string) map[string]string {
	vars := make(map[string]string)
	for line := range strings.Lines(content) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		if key != "" {
			vars[key] = value
		}
	}
	return vars
}

// getenv returns the variable from the process environment, falling back to
// the repository's .env file.
func getenv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return dotEnv()[key]
}
