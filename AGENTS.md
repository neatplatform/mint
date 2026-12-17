# AGENTS.md

Guidance for AI coding agents working in this repository.

## Purpose

Mint is a collection of small, **unopinionated** Go libraries for building **reliable**, **scalable**, and **observable** services.
It packages up the code every Go service ends up writing again: config management, observability, HTTP helpers, graceful shutdown, and so forth.

The core design principles:

  - **Small and focused**: each package solves one problem.
  - **Independent**: packages can be imported on their own. Do not add dependencies between packages unless they are clearly needed.
  - **Unopinionated**: no framework, no lock-in. Do not make assumptions about the consumer's stack.
  - **Easy to use, hard to misuse**: keep public APIs minimal and stable, with sensible defaults.

## Repository Structure

This is a **library** repository. There is no `main` application. Executables exist only under `examples/` directories.
It is a single Go module (`go.mod` at the root) with one top-level directory per package.

Each package usually has:

  - `README.md`: an overview and a *Quick Start* with runnable snippets.
  - `<package>.go`: holds the package doc comment (`// Package <name> ...`) and the main API.
  - `*_test.go`: unit tests next to the code they test.
  - `example_test.go`: `Example*` functions, which show up on pkg.go.dev.
  - `examples/`: optional standalone `main` programs, often with a `Makefile` to run them.

## Development

Before finishing a change, make sure the code is formatted and all checks pass:

```bash
gofmt -l .  # should print nothing
go vet ./...
go test -race ./...
```

Examples under `examples/` are `main` packages and must keep compiling (`go build ./...`).
Do not edit generated `*.pb.go` files. Regenerate them with `make proto` in `telemetry/grpc/examples/`.

## Coding Conventions

  - **Standard Go style.** Every exported identifier has a doc comment. Use `[Identifier]` doc links where they help.
  - **Sensible defaults.** A package should work without configuration.
  - **Keep `internal/` internal.** Code that is not part of the public API goes under `internal/`.
  - **Dependencies.** Avoid adding new third-party modules. If one is needed, keep it scoped to the package that uses it.
  - **Avoid Windows-reserved names.** Do not use `aux`, `con`, `nul`, `prn`, `com1–com9`, or `lpt1–lpt9` as a file or directory name,
    regardless of case or extension (e.g., `aux.go`, `AUX.md`, `con.txt`).
    Windows reserves these names, and Go's module tooling (`golang.org/x/mod/module.CheckFilePath`) rejects them on all platforms,
    preventing the module from being downloaded or imported.

## Testing Conventions

  - Use `github.com/stretchr/testify/assert` for assertions.
  - Prefer **table-driven tests** (`tests := []struct{ name string; ... }{...}` with `t.Run(tc.name, ...)`).

## Documentation

When you add, remove, or rename a package, or change its public behavior, update:

  1. The package's `README.md`.
  2. The package list in `docs/index.md`.
  3. The top-level `README.md`, if the summary of what Mint offers changes.
