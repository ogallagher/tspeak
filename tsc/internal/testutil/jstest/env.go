package jstest

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/joho/godotenv"
	"github.com/microsoft/TypeScript/tsc/internal/repo"
)

// dotEnv holds the variables from the .env file at the repository root.
// A missing or unreadable file yields no variables.
var dotEnv = sync.OnceValue(func() map[string]string {
	vars, err := godotenv.Read(filepath.Join(repo.RootPath(), "..", ".env"))
	if err != nil {
		return nil
	}
	return vars
})

// getenv returns the variable from the process environment, falling back to
// the repository's .env file.
func getenv(key string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return dotEnv()[key]
}
