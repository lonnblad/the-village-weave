# the-village-weave

A cozy settlement puzzle game written in Go with [Ebitengine](https://ebitengine.org/), built with Bazel.

## Layout

- `cmd/game` – Ebitengine front end (input → commands, draws state)
- `internal/core` – pure game rules and state; no rendering imports

## Prerequisites

- [Bazelisk](https://github.com/bazelbuild/bazelisk) (`go install github.com/bazelbuild/bazelisk@latest`); it picks the Bazel version from `.bazelversion`

## Common commands

```bash
bazelisk run //cmd/game                  # run the game
bazelisk test //...                      # run all tests
bazelisk build --config=wasm //cmd/game  # WebAssembly build
bazelisk run //:gazelle                  # regenerate BUILD files after adding packages/imports
bazelisk mod tidy                        # sync MODULE.bazel after changing go.mod
```

After adding a Go dependency: `go get <module>`, `go mod tidy`, then `bazelisk mod tidy` and `bazelisk run //:gazelle`.
