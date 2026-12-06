# Contributing to tspeak

Issues and pull requests are welcome at [ogallagher/tspeak](https://github.com/ogallagher/tspeak). Pull requests should describe the problem, the implementation, and the tests that cover the change.

AI tools may be used to help write issues and pull requests. [AGENTS.md](AGENTS.md) covers repository layout and how to write tests. For how this fork relates to TypeScript, see [Upstream](README.md#upstream).

# Instructions for Contributing Code

## Prerequisites

- Go 1.26. The repository stays on Go 1.26, the last release that supports macOS 12, so don't use Go 1.27 language features or standard library APIs.
- For editor support, gopls v0.23.0 (newer gopls releases require Go 1.27). Install it with your local toolchain so Go doesn't download a newer one: `GOTOOLCHAIN=local go install golang.org/x/tools/gopls@v0.23.0`. In VS Code, also turn off `go.toolsManagement.autoUpdate` so the Go extension doesn't replace it with the latest gopls.
- Node.js 24
- npm (the version declared by `packageManager` in `package.json`)
- Git

On Windows, enable long paths:

```bash
git config --global core.longpaths true
```

## Setup

```bash
git clone https://github.com/ogallagher/tspeak.git
cd tspeak
npm ci
```

The repository uses a Go workspace with modules in `tsc/` and `tools/`.

## Common tasks

```bash
npx hereby build         # Build the native compiler into built/local/tsc
npx hereby test          # Run compiler and language-service Go tests
npx hereby test:all      # Also run benchmarks, tools, and API tests
npx hereby test:codegen  # Run codegen tests without regenerating source outputs
npx hereby lint          # Lint both Go modules and the TypeScript package
npx hereby lint:typescript # Lint the TypeScript package using the local compiler
npx hereby generate:go   # Run the generators also exposed through go generate
npx hereby generate      # Regenerate all sources, assets, localization, and vendored files
npx hereby format        # Format Go, TypeScript, JSON, and YAML
npx hereby check:format  # Check formatting without changing files
npx hereby tidy          # Tidy both modules and synchronize go.work
```

Generation is owned by `Herebyfile.mjs`; Go directives forward to the same
`generate:*` tasks for compatibility. Use a subtask such as
`npx hereby generate:diagnostics` to run one generator group, and pass `--force`
to bypass incremental caches. `generate` includes every generator and fetches
the pinned LSP model when its local cache is missing or stale. Use
`generate:go` for the narrower scope of `go generate ./...` in the `tsc` module.
Up-to-date generators emit no status messages.

`npx hereby build` runs `generate` before compiling; a separate generation step
is not needed. The API and package build tasks share this prerequisite, and
`build:watch` runs the full incremental generation suite before every rebuild.
Each watch pass clears cached input fingerprints and runs generation in-process.
Restart the watcher after editing generator implementations. Generator-owned outputs are
excluded from watch events to avoid regeneration loops.

Package-specific commands:

```bash
npm run -w @typescript/typescript build
npm run -w @typescript/typescript test
npm run -w packages/vscode-typescript build
```

## Compiler tests

See "Compiler Features, Fixes, and Tests" in [AGENTS.md](AGENTS.md) for test format and baselines. Run a focused Go test with:

```bash
go -C ./tsc test -run='TestLocal/<test name>' ./internal/testrunner
```

## JavaScript engine tests

Some Go tests check their results against a real JavaScript engine (for example the `jsnum` and `lsconv` tests). They are skipped when the engine's binary is not found, so run them with `-v` and look for `SKIP` to be sure they ran. Each variable below is read from the environment first, then from the `.env` file at the repository root.

- `TSPEAK_JSTEST_ENGINE`: `node` (default) or `d8-speak`.
- `NODE`: path to the `node` binary. Without it, `node` is looked up on `PATH`.
- `V8_SPEAK`: path to a v8-speak checkout. d8-speak runs from `$V8_SPEAK/out/$V8_SPEAK_CONFIG/d8-speak`.
- `V8_SPEAK_CONFIG`: the build directory under `out/`, by default `<arch>.release` (for example `x64.release`).

If Node.js comes from nvm, `node` is only on `PATH` in shells that load nvm, so editors and non-interactive shells skip the node tests. From a shell where nvm is loaded, record its node in `.env`:

```bash
nvm use 24
echo "NODE=$NVM_BIN/node" >> .env
```

To run the oracle tests on d8-speak:

```bash
TSPEAK_JSTEST_ENGINE=d8-speak go -C ./tsc test -v ./internal/jsnum ./internal/ls/lsconv
```

## Before submitting a pull request

Run:

```bash
npx hereby validate --all
npx hereby tidy
git diff --exit-code
```
