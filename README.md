# the-village-weave

A cozy settlement puzzle game written in Go with [Ebitengine](https://ebitengine.org/), built with Bazel.

## Layout

A monorepo with one Go module, grouped by product. Each product gets a
top-level directory; only what a binary actually imports ends up in it.

- `game/` – the game client
  - `cmd/game` – entry point; opens the window
  - `cmd/playtest` – a bot plays the game headless, to test the rules over a long game
  - `internal/ui` – Ebitengine front end: menu and board screens, tile art (input → commands, draws state)
  - `internal/core` – pure game rules and state (hex grid, tiles, board); no rendering imports

Future products (e.g. `server/`, `tools/`) get their own top-level
directories. Code under `<product>/internal/` can only be used by that
product (enforced by Go and by the Bazel visibility Gazelle generates), so a
`shared/` directory is for code more than one product needs.

## Playing

- **Choose a card**: click it, or press its number (1–4). Choosing it again puts it back.
- **Place a tile**: click a free spot next to the land. Hovering shows a preview, including how neighboring tiles of the same type join up.
- **Move around**: drag with the right or middle mouse button, or use WASD / arrow keys.
- **Zoom**: scroll wheel.
- **Esc**: put the card back, or return to the menu.
- **Fullscreen**: the game starts fullscreen; F11 switches to a window and back.
- **Screenshot**: press F12 or click the camera button (top right). Images are saved to `screenshots/` in the repo (git-ignored) when run with `bazel run`.

## Prerequisites

- [Bazelisk](https://github.com/bazelbuild/bazelisk) (`go install github.com/bazelbuild/bazelisk@latest`); it picks the Bazel version from `.bazelversion`

## Common commands

```bash
bazelisk run //game/cmd/game                  # run the game
bazelisk run //game/cmd/playtest -- -seed 2 -rounds 100 -save saves  # bot playtest, saved to load or replay
bazelisk test //...                           # run all tests
bazelisk build --config=wasm //game/cmd/game  # WebAssembly build
bazelisk run //:gazelle                       # regenerate BUILD files after adding packages/imports
bazelisk mod tidy                             # sync MODULE.bazel after changing go.mod
```

After adding a Go dependency: `go get <module>`, `go mod tidy`, then `bazelisk mod tidy` and `bazelisk run //:gazelle`.
