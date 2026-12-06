This repository contains the tspeak compiler and language server.

tspeak is a fork of TypeScript; see the "Upstream" section of README.md for how upstream relates to this repo.
Inherited identifiers such as the Go module path (`github.com/microsoft/TypeScript/tsc`) are code, not documentation; leave them unless asked to rename them.

The source directories of interest that we have are:

- `tsc/internal` - Contains the compiler and language server code.
- `packages/vscode-typescript` - Contains the VS Code extension.
- `packages/typescript` - Contains the JavaScript API and npm package sources.
- `tools` - Contains repository tools, generators, and pipelines.

Most compiler development takes place in `tsc/internal`, and most behaviors can be tested via compiler tests.

Most development on the codebase is in Go.
Standard Go commands and practices apply, but we primarily use a tool called `hereby` to build, run tests, and other tasks.
See CONTRIBUTING.md for prerequisites, setup, common tasks, and pre-PR checks, or run `npx hereby --tasks` to see all available commands.

If you are writing or testing TS API features (eg, code in packages/typescript/src/api/async/api.ts), additionally, you need to run
```sh
npx hereby validate --api # Also run the TypeScript API tests
```
instead. API tests are not run by `npx hereby validate` without `--api`.

## Go Concurrency Tests

Prefer `testing/synctest` over wall-clock sleeps, polling loops, or `time.After` watchdogs in in-memory concurrency tests.
Create the test's goroutines, channels, timers, and mocks inside `synctest.Test`, and use `synctest.Wait()` before asserting that work remains blocked.
Use the bubble's fake clock when testing deadlines or timer behavior; do not rely on elapsed wall time to distinguish slow execution from a deadlock.
Keep real-time waits where tests depend on external processes, real network I/O, or OS file-watcher events that synctest cannot control.

## Compiler Features, Fixes, and Tests

When fixing a bug or implementing a new feature, at least one minimal test case should always be added in advance to verify the fix.
This project primarily uses snapshot/baseline/golden tests rather than unit tests.
New compiler tests are written in `.ts`/`.tsx` files in the directory `tsc/testdata/tests/cases/compiler/`, and are written in the following format:

**Note:** Issues with editor features cannot be tested with compiler tests in `tsc/testdata/tests/cases/`. Editor functionality requires integration testing with the language server.

```ts
// @target: esnext
// @module: preserve
// @moduleResolution: bundler
// @strict: true
// @checkJs: true

// @filename: fileA.ts

export interface Person {
    name: string;
    age: number;
}

// @filename: fileB.js

/** @import { Person } from "./fileA" */

/**
* @param {Person} person
*/
function greet(person) {
    console.log(`Hello, ${person.name}!`);
}
```

Tests don't always need the above `@option`s specified, but they are common to specify or modify.
Tests can be run with multiple settings for a given option by using a comma-separated list (e.g. `@option: settingA,settingB`).
`@filename` is only required when a test has multiple files, or when writing a test for a single JavaScript file (where `allowJs` or `checkJs` is enabled).

When tests are run, they will produce output files in the `tsc/testdata/baselines/local` directory.
**Test failures are fine** if they are just differences in output files.
The new outputs can be diffed against `tsc/testdata/baselines/reference` to see if the output has changed.

Running

```sh
npx hereby baseline-accept
```

will update the baselines/snapshots, and `git diff` can be used to see what has changed.

It is ideal to implement features and fixes in the following order, and commit code after each step:

1. Write a minimal test case, or test cases, that demonstrate the bug or feature.   
1. Run the tests to ensure it fails (for a bug) or passes (for a feature). Then accept generated baselines (not applicable in the case of a crash).
1. Implement the fix or feature.
1. Run the tests again to ensure everything is working correctly. Accept the baselines.

It is fine to implement more and more of a feature across commits, but be sure to update baselines every time so that reviewers can measure progress.

# Other Instructions

- Write Go that compiles with Go 1.26 (see "Prerequisites" in CONTRIBUTING.md). In particular, do not use generic methods (type parameters on methods) or promoted fields of embedded structs as keys in struct literals.
- Do not add or change existing dependencies unless asked to.
- Do not remove any debug assertions or panic calls. Existing assertions are never too strict or incorrect.
- Do not use the `timeout` command when running tests or other commands, unless specifically debugging a hanging issue. Commands should be run directly without timeout wrappers in normal operation.
- Do not summarize new changes in any markdown files in the repo. Specifically:
  - `tsc/CHANGES.md` is a historical artifact for the 6.0 to 7.0 migration, not a live document.
  - `CONTRIBUTING.md` only documents high-level build tool instructions, not their implementation details.
