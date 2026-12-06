// Package jstest runs JavaScript oracle scripts for tests on a selectable engine.
//
// TSPEAK_JSTEST_ENGINE picks the engine: "node" (the default) or "d8-speak".
// node is run from $NODE when it is set, otherwise from PATH. d8-speak is run from $V8_SPEAK/out/$V8_SPEAK_CONFIG/d8-speak, where
// V8_SPEAK_CONFIG defaults to "<arch>.release", for example "x64.release".
// Each variable is read from the process environment first, then from the
// .env file at the repository root.
//
// A script is an ES module that default-exports a single function. Scripts
// must not use engine-specific APIs; to read files they import readText
// (UTF-8 decoded string) and readBytes (Uint8Array) from "./host.mjs".
package jstest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/json"
	"github.com/microsoft/TypeScript/tsc/internal/repo"
	"github.com/microsoft/TypeScript/tsc/internal/tspath"
)

// Engine names a JavaScript engine that runs test scripts.
type Engine string

const (
	EngineNode    Engine = "node"
	EngineD8Speak Engine = "d8-speak"
)

const (
	engineEnvVar   = "TSPEAK_JSTEST_ENGINE"
	nodeEnvVar     = "NODE"
	v8SpeakEnvVar  = "V8_SPEAK"
	v8ConfigEnvVar = "V8_SPEAK_CONFIG"
)

type engine struct {
	name Engine
	// exe is the engine binary, or "" when it was not found.
	exe string
	// missing says why exe was not found.
	missing string
	// host is the source of host.mjs, which gives scripts file access.
	host string
	// loader returns the source of the entry module. It imports script.mjs,
	// calls its default export with prefix and then the command line
	// arguments, and writes the JSON of the awaited result to stdout.
	// tsSrc is the path of typescript.js to provide as `ts`, or "".
	loader func(tsSrc string, prefix string) string
	// command returns the arguments that run loaderPath with args.
	command func(loaderPath string, args []string) []string
}

const nodeHost = `import fs from "node:fs";
export function readText(path) { return fs.readFileSync(path, "utf8"); }
export function readBytes(path) { return new Uint8Array(fs.readFileSync(path)); }
`

const d8Host = `export function readText(path) { return read(path); }
export function readBytes(path) { return new Uint8Array(readbuffer(path)); }
`

func nodeEngine() *engine {
	e := &engine{
		name: EngineNode,
		host: nodeHost,
		loader: func(tsSrc string, prefix string) string {
			var b strings.Builder
			b.WriteString("import script from \"./script.mjs\";\n")
			if tsSrc != "" {
				fmt.Fprintf(&b, "import * as ts from %s;\n", jsString(fileURL(tsSrc)))
			}
			fmt.Fprintf(&b, "process.stdout.write(JSON.stringify(await script(%s...process.argv.slice(2))));\n", prefix)
			return b.String()
		},
		command: func(loaderPath string, args []string) []string {
			return append([]string{loaderPath}, args...)
		},
	}
	if node := getenv(nodeEnvVar); node != "" {
		if exe, err := exec.LookPath(node); err == nil {
			e.exe = exe
		} else {
			e.missing = fmt.Sprintf("Node.js not found at %s=%s", nodeEnvVar, node)
		}
	} else if exe, err := exec.LookPath("node"); err == nil {
		e.exe = exe
	} else {
		e.missing = fmt.Sprintf("Node.js not found on PATH; set %s to the node binary", nodeEnvVar)
	}
	return e
}

func d8SpeakEngine() *engine {
	e := &engine{
		name: EngineD8Speak,
		host: d8Host,
		loader: func(tsSrc string, prefix string) string {
			var b strings.Builder
			b.WriteString("import script from \"./script.mjs\";\n")
			if tsSrc != "" {
				// typescript.js is not an ES module; as a classic script it defines a global ts.
				fmt.Fprintf(&b, "load(%s);\nconst ts = globalThis.ts;\n", jsString(tsSrc))
			}
			fmt.Fprintf(&b, "write(JSON.stringify(await script(%s...arguments)));\n", prefix)
			return b.String()
		},
		command: func(loaderPath string, args []string) []string {
			return append([]string{"--module", loaderPath, "--"}, args...)
		},
	}
	root := getenv(v8SpeakEnvVar)
	if root == "" {
		e.missing = fmt.Sprintf("d8-speak not found: %s is not set", v8SpeakEnvVar)
		return e
	}
	config := getenv(v8ConfigEnvVar)
	if config == "" {
		config = v8Arch() + ".release"
	}
	exe := filepath.Join(root, "out", config, "d8-speak")
	if info, err := os.Stat(exe); err != nil || info.IsDir() {
		e.missing = "d8-speak not found at " + exe
		return e
	}
	e.exe = exe
	return e
}

// v8Arch returns V8's name for the host architecture, as used in out/<arch>.<mode>.
func v8Arch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x64"
	case "386":
		return "ia32"
	default:
		return runtime.GOARCH
	}
}

var getEngine = sync.OnceValues(func() (*engine, error) {
	switch name := Engine(getenv(engineEnvVar)); name {
	case "", EngineNode:
		return nodeEngine(), nil
	case EngineD8Speak:
		return d8SpeakEngine(), nil
	default:
		return nil, fmt.Errorf("unknown %s %q: use %q or %q", engineEnvVar, name, EngineNode, EngineD8Speak)
	}
})

// SkipIfNoEngine skips the test when the selected engine's binary is not found.
func SkipIfNoEngine(t testing.TB) {
	t.Helper()
	if e := mustEngine(t); e.exe == "" {
		t.Skip(e.missing)
	}
}

// EvalScript imports a script that default-exports a single function, calls it
// with the provided arguments on the selected engine, and unmarshals the
// JSON-stringified awaited return value into T.
func EvalScript[T any](t testing.TB, script string, dir string, args ...string) (result T, err error) {
	t.Helper()
	e := mustEngine(t)
	return evalScript[T](t, e, script, e.loader("", ""), dir, args...)
}

// EvalScriptWithTS is like EvalScript, but provides the TypeScript library to
// the script as the first argument.
func EvalScriptWithTS[T any](t testing.TB, script string, dir string, args ...string) (result T, err error) {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	e := mustEngine(t)
	tsSrc := filepath.Join(repo.RootPath(), "..", "node_modules", "typescript", "lib", "typescript.js")
	return evalScript[T](t, e, script, e.loader(tsSrc, "ts, "), dir, args...)
}

func mustEngine(t testing.TB) *engine {
	t.Helper()
	e, err := getEngine()
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func evalScript[T any](t testing.TB, e *engine, script string, loader string, dir string, args ...string) (result T, err error) {
	t.Helper()
	if e.exe == "" {
		t.Fatal(e.missing)
	}
	files := []struct{ name, content string }{
		{"script.mjs", script},
		{"host.mjs", e.host},
		{"loader.mjs", loader},
	}
	for _, f := range files {
		if err = os.WriteFile(filepath.Join(dir, f.name), []byte(f.content), 0o644); err != nil {
			return result, err
		}
	}

	execCmd := exec.Command(e.exe, e.command(filepath.Join(dir, "loader.mjs"), args)...)
	execCmd.Dir = dir
	output, err := execCmd.CombinedOutput()
	if err != nil {
		return result, fmt.Errorf("failed to run %s: %w\n%s", e.name, err, output)
	}

	if err = json.Unmarshal(output, &result); err != nil {
		return result, fmt.Errorf("failed to unmarshal JSON output of %s: %w\n%s", e.name, err, output)
	}

	return result, nil
}

func fileURL(path string) string {
	path = tspath.NormalizePath(path)
	if path[0] == '/' {
		return "file://" + path
	}
	return "file:///" + path
}

// jsString returns s as a JavaScript string literal.
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}
