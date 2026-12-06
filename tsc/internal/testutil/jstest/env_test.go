package jstest

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestParseDotEnv(t *testing.T) {
	t.Parallel()
	got := parseDotEnv(`# comment
V8_SPEAK="/path/to/v8-speak"

export V8_SPEAK_CONFIG = 'x64.debug'
EMPTY=
NO_EQUALS
INNER="a=b"
`)
	assert.DeepEqual(t, got, map[string]string{
		"V8_SPEAK":        "/path/to/v8-speak",
		"V8_SPEAK_CONFIG": "x64.debug",
		"EMPTY":           "",
		"INNER":           "a=b",
	})
}
