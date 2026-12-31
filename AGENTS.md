# Agent Instructions for gomake

This file provides guidance for AI agents (and human contributors) working
on the gomake codebase. It captures project-specific conventions, gotchas,
and workflows.

## Project Overview

gomake is a from-scratch implementation of a make-like build tool using Go
(similar in spirit to Mage). Write ordinary Go functions following a simple
signature and gomake discovers them as runnable targets (with docs, args,
namespaces, cross-package imports, build tags, etc.).

README.md describes the target signature, the makefile names, and the comment
tags; see also internal/parser/parser.go (tags), and especially
testdata/projects/* for realistic examples.

## Essential Commands

```shell
# Build gomake binary (project-local; do not leave ./gomake in repo root)
go build -o dist/gomake ./cmd/gomake

# Full install to GOBIN (resolves external targets + regenerates builtins).
# Set GOBIN to install elsewhere, e.g. GOBIN=$PWD/dist go run ./cmd/install
go run ./cmd/install

# Build and vet packages (libraries only)
go build ./...
go vet ./...

# Test (full suite takes ~15-25s because pkg/gomake tests perform real
# compilation and execution of generated makefiles)
go test ./...

# Lint (requires golangci-lint in PATH; config is local, see Other Notes)
golangci-lint run -c tmp/.golangci.yml ./...

# Regenerate built-in target glue (parser + builtin packages use go:generate)
go generate ./internal/parser
go generate ./internal/builtin

# Regenerate the supported GOOS/GOARCH table (run after a Go upgrade)
go generate ./internal/osarch
```

Run targeted tests when iterating:
```shell
go test ./internal/parser -run TestFoo
go test ./pkg/gomake -run 'Test_(Path|File)'
```

## Code Style and Conventions

- **Go style and tests**: the `code:style` skill; CONTRIBUTING.md lists the
  essentials. Parser output is tested with golden files (`*.gld`) under
  testdata/.
- **Subprocess env**: When building an `exec.Command` / `exec.CommandContext`
  in the runtime call graph, set `cmd.Env = env.EnvAll()` from the injected
  `ring.Environ` (thread one in as a `ring.Environ` parameter if the function
  lacks it) so a single environment stays authoritative and tests can seed it
  through a Ring. Not required for the `//go:generate` helper in
  `internal/osarch` or for test-only scaffolding. `cmd.Env` governs only the
  child's environment; the `go` binary itself is still resolved on the process
  PATH.
- **Generation & Embeds**: Parser and builtin packages embed templates and
  generate code (see //go:generate and //go:embed). Changes to the inlined
  runtime (makefile.go, target.go, helpers.go in internal/mkf) or generator
  logic usually require regenerating testdata golden files.
- **Inlined runtime**: code after the CODE MARK in those three files may use
  only symbols from the same three files and the imports in `mainTpl`
  (internal/cli/gen_main.go). Add a new import to `mainTpl` too; inline a
  helper rather than call `pkg/gomake` or another `internal/mkf` file. A
  break shows only in the `internal/cli` tests that compile a makefile.
- **Build isolation**: gomake uses out-of-source builds under a temp dir
  (GOMAKE_TMP_DIR or system tmp + random subdir). The dir is cleaned on
  success or error paths in most cases.
- **Versioning**: the Go toolchain's, not gomake's. `internal/version` reads
  `debug.ReadBuildInfo()` at run time — a module version for a published
  install, a pseudo-version with commit and `+dirty` for a build made in the
  repository. The installer stamps `xdef.VarScmRev` with `-ldflags -X` for a
  published install, which compiles from the module cache and so has no
  repository for the toolchain to read, and for a devel install with external
  targets in a repository, which builds from a temp copy of the files
  `go list -deps` names so the regenerated builtins never dirty the tree; the
  stamp is the version a probe build of `./cmd/install` from the untouched
  tree reports.

## Common Gotchas

- Symlinks in testdata must be real symlinks (git stores mode 120000).
  `pkg/gomake/testdata/file0_link.txt -> file0.txt` is required for sys tests.
  If tests fail with "no such file", create the link again with `ln -s`.
- `go mod tidy` will currently upgrade ctx42/ring and ctx42/testing beyond the
  committed pins (go.mod on disk drifts from HEAD). Be aware when diffing.
- Context keys: use typed keys. The `targetNameKey` string is deliberately
  duplicated across the inline boundary — `pkg/gomake/targetname.go`
  (`gomake.TargetName`) and `internal/mkf/makefile.go` (`Makefile.Execute`) —
  and both must use the same value.
- Temp dir leaks are possible on certain error paths in `prepare`; review any
  changes to build-dir creation/defer logic.
- The generated makefile main links none of gomake's packages (its sources are
  inlined after the CODE MARK), so a `-ldflags -X` naming one would go
  nowhere. The makefile learns the gomake version from the generated source.
- `internal/parser` speed is bound by the `go list` subprocess, about 150
  times the cost of the AST parse (`internal/parser/bench_test.go`). Local
  directories resolve in-process (`newLocalPackage`); external `go list`
  results are cached on disk only when `module.cacheable` holds (version set,
  no replace), because a replaced module's directory can change. After
  changing either path, run `go test ./... -race` twice: staleness across runs
  shows only once the cache is warm.
- `ringtest.Tester.Ring()` builds a new ring on every call, so an `EnvSet` on
  one result is lost on the next and an env-driven branch silently goes
  untested. Bind `rng := tst.Ring()` once and pass `rng` everywhere.
- Parser `go list` with empty `Files` plus a list `Error`: keep the soft skip
  for "build constraints exclude all"; do not make empty+Error always fatal.

## Architecture

`go doc ./internal/<package>` tells what each package does. What it does not:

- **Target configuration** comes solely from `ring.Meta`, never the environment.
  Built-in and external targets run in-process and read it directly. For a local
  target compiled to a subprocess, `Execute` passes the block as an internal
  `--gomake-config=<json>` argument, which the generated `main` strips and loads
  into `gomake.ConfigMetaKey` before the target runs.
- **Build `go.mod`**: the inlined runtime imports `ctx42/xflag` but user
  projects do not, so `editGoMod` injects its `require` and go.sum checksum at
  compile time, with the version gomake itself uses.
- **pkg/gomake** is the module's only public package. Keep it to the
  target-author toolkit: never re-export runtime or generator types there; put
  new machinery under `internal/`.
- **internal/builtin**: the generated `targets.go` is empty by default.
  `--help`, `--list`, and `--version` are CLI flags handled in `internal/cli`,
  not built-in targets.
- Test support lives in `internal/cli/clitest` and
  `internal/builtin/builtintest` for use by this module's tests.

Large or complex changes usually touch parser + core + gomake together because
of the codegen + runtime contract.

## Working Rules

- **CHANGELOG.md and VER**: Never create, edit, or delete them; the
  maintainer's release tooling owns both.
- **Docs site**: When a change alters anything the Hugo site describes
  (behavior, flags, commands, config, built-in targets), update the matching
  pages in `docs/content/` in the same work, alongside README.md. Keep docs
  edits separate from code edits so they commit on their own. Never edit
  generated output (`docs/public/`, `docs/resources/`).
- **AGENTS.md**: Keep this file up to date when project conventions, risky
  areas, or workflows change.

## Other Notes

- The module path is still github.com/ctx42/gomake (historical). README
  install instructions use `go run .../cmd/install@latest`.
- CI runs on GitHub Actions (`.github/workflows/`).
- The golangci-lint config stays local in the git-ignored `tmp/.golangci.yml`
  on purpose: lint with `golangci-lint run -c tmp/.golangci.yml ./...` and
  never propose committing or moving it.
- Backward compatibility is not required before v1.0.0: change or break the
  `pkg/gomake` API freely. Downstream target modules use it, so name each
  break in your report, but do not treat it as a blocker.
- `cmd/install` takes `--targets` repeatedly; `cli.MergeImports` combines the
  files (identical imports kept once, a differing version/namespace/config is
  an error naming both files). Every local `--targets` module (a
  `targets.yaml` inside a Go module) is resolved from disk via one temporary
  `GOWORK` workspace instead of `go get`, so unpublished target edits compile
  in without touching `go.mod`. The devel
  in-source build snapshots and restores the regenerated `targets.go` /
  `targets.yaml`, so the tree stays clean and the install is re-runnable.
  Snapshot restore runs on clean return (success or error) via `defer` only —
  hard interrupt (SIGINT/SIGKILL) can skip it and leave generated files dirty;
  then show the user the diff of `targets.yaml`,
  `internal/builtin/targets.go`, and `internal/builtin/data/targets_main.go_`,
  and restore them only on a yes. Signal-handler restore is a
  deliberate follow-up, not implemented.

Update this file when you learn new conventions or gotchas during work.
