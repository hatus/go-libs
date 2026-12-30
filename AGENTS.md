# AGENTS.md

Guidance for coding agents working in this repository.

## What this repo is

`github.com/hatus/go-libs`: Go libraries for terminal applications on macOS and
Linux, one module per folder and **no `go.mod` at the root**. No binaries.

| Module | Packages | Direct dependencies |
|---|---|---|
| `sound` | `sound` | none |
| `config` | `config`, `config/xdg` (standard library only, never imports `config`) | `go.yaml.in/yaml/v3` |
| `tui` | `tui`, `tui/canvas`, `tui/input`, `tui/runloop`, `tui/screentest` | `github.com/gdamore/tcell/v3` |

Documentation, code comments, commits and user-facing text are in Portuguese
(Brazilian); identifiers are English. Commit only when the user asks.

## Hard rules

- A module never imports another module of this repository, not even in tests.
- A module never imports an application and never reads an application's own
  environment variables. It offers the mechanism and returns errors or warnings;
  keys, texts, sounds, output, signals and persistence belong to the caller.
- No mutable exported state, no `init()` side effects. Do not start goroutines
  that a caller cannot stop. A type that is not safe for concurrent use says so
  in its doc comment.
- The exported API is a contract. Keep it small; every exported identifier has a
  doc comment. Do not break it without approval.
- `go.mod` keeps `go 1.26.0`, with no `replace`.
- A new module or an edge between modules needs the maintainer's decision
  (`CONTRIBUTING.md`).

## Code conventions

`golangci-lint run` must pass; never silence a linter without
`//nolint:<linter> // <reason>`. Tests are table-driven where it helps and use
only the standard library. Untrusted input needs a failing case.

## Commands

```bash
bash scripts/check.sh                     # every module: tidy, vet, lint, race tests, build, boundaries
bash scripts/consumer.sh <module>         # builds an outside consumer of this checkout
shellcheck scripts/*.sh
```

A single module: `cd <module> && GOWORK=off go test -race ./...`.

## Changes and releases

- One module per pull request. The pull request title becomes the commit.
- `feat(<module>)` and `fix(<module>)` only for a change visible in that
  module's contract, touching only its folder. Structure uses `refactor`, `ci`,
  `docs`, `build`, `test` or `chore`, which cut no release.
- Tags are `<module>/vX.Y.Z`, created by the release automation only; never tag
  by hand, and never edit a `CHANGELOG.md` or `.release-please-manifest.json`.
- `release.yml` keeps one release PR per module listed in
  `release-please-config.json`. A module enters that list only when its contract
  is closed. The bot's PR needs a maintainer to approve its CI run.
- `v0.x`: a breaking change bumps the minor and carries a migration note.
  Deprecate with `// Deprecated:` for at least one minor version. A bad version
  gets a `retract` and a fix release.
