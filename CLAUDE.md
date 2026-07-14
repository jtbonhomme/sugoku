# CLAUDE.md

Guidance for AI agents (and humans) working in this repository.

## What this is

`sugoku` is a Sudoku puzzle solver and generator written in Go, using a
**backtracking** algorithm. It ships three executables and an optional
graphical display built on the [Ebitengine](https://ebitengine.org) 2D game
engine.

## Layout

```
cmd/
  solver/    Graphical solver: animates backtracking in a window (Ebiten).
  game/      Graphical grid viewer with hover/interaction (no auto-solve).
  headless/  CLI-only solver/generator; prints result to stdout, no window.
internal/
  sudoku/    Core domain: the 9x9 Grid, cell values, candidates, validation.
  solver/    SolveWithBacktracking + candidate-filling helpers.
  game/      Ebiten Game type: game.go (setup/loop), update.go (input), draw.go (render).
  text/      Text rendering helpers for the graphical display.
  fonts/     Embedded Roboto.ttf font.
_examples/   Sample grids as JSON (9x9 arrays of ints, 0 = empty cell).
```

Dependency direction: `cmd/*` → `internal/game`, `internal/solver` →
`internal/sudoku`. The `sudoku` package has no internal dependencies and is the
place to start reading.

## Core concepts

- **Grid** (`internal/sudoku/sudoku.go`) is the single source of truth:
  - `values [9][9]byte` — cell values, `0` means empty.
  - `candidates [9][9][9]byte` — per-cell possible values, used to animate/aid solving.
  - `Dim` is the constant `9`; use it, don't hardcode `9`.
  - Grids are built with `New()` (empty) or `NewFromFile(path)` (from JSON).
- **Backtracking** (`internal/solver/backtracking.go`): `SolveWithBacktracking`
  recurses cell-by-cell (position `0..80`), trying values that are
  `MissingInRow/Column/Block`. Candidate order is **shuffled** (`rand`), so the
  solver both *solves* an existing grid and *generates* a random full grid when
  started from an empty one (that's what `headless` on `empty.json` does).
- **Speed** parameter is a `time.Sleep` in milliseconds per step, used to make
  the graphical animation watchable.

## Common commands

```sh
# Build / test everything
go build ./...
go test ./...            # only internal/sudoku has tests today

# Run the animated solver (window)
go run cmd/solver/main.go -f _examples/not-unique-solution.json -s 3

# Generate/solve headlessly, print to stdout
go run cmd/headless/main.go                     # generates from empty grid
go run cmd/headless/main.go -f _examples/unique-solution.json

# Grid viewer
go run cmd/game/main.go -f _examples/unique-solution.json
```

Flags: `-f` grid file, `-s` speed (ms/step), `-n` disable candidate display
(solver only). Press `ESC` to quit the graphical windows.

## Conventions

- Standard Go layout; `go fmt` before committing. Go version: see `go.mod` (1.21.5).
- Existing code comments are partly in **French** — match the surrounding
  language when editing a file, but new top-level docs can be English.
- Puzzle files are JSON: a 9-element array of 9-element integer arrays,
  unmarshalled directly into `Grid.values`. `0` = empty.
- Grid mutation goes through methods (`Write`, `SetCandidate`, `ResetCandidates`);
  `Write` auto-resets that cell's candidates. Keep that invariant.

## Testing

Tests live in `internal/sudoku/sudoku_test.go` and cover grid validation
(`IsComplete`, `IsRowComplete`, `IsColComplete`, `IsBlockComplete`) against
known-good and known-bad grids. When adding solver/grid logic, add table-driven
tests here. The `game`/`text`/`fonts` packages are UI/asset code and are
currently untested.

## Gotchas

- The graphical binaries require a display and CGO-linked graphics libraries via
  Ebiten; use `cmd/headless` for CI, scripting, or headless environments.
- `solver` and `game` coordinate window startup with a `sync.WaitGroup` — the
  solver goroutine waits until the game window is ready before solving.
- Because candidate order is shuffled, the solver is non-deterministic: a
  "not-unique" grid may resolve to different valid solutions across runs.
