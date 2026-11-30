# Lunar Fever

A top-down game written in Go on OpenGL/GLFW. Run it with `./scripts/run.sh`.

This file is loaded into every session, so it holds only what every task needs and is capped
at 6000 bytes (`harness-lint --check budget`). The rest is in `docs`, which each say when to
read them, and in skills.

## Building and checking

- **`./scripts/check.sh` is what a change has to pass**, and what CI runs (`.github/workflows/check.yml`): harness-lint, build, lint, and tests. `--short` skips the fixed simulator scenarios (about ten seconds). `./scripts/lint.sh` and `./scripts/harness-lint.sh` run alone.
- **Exit 0 is the only pass.** The scripts exit 1 when they found something and 2 when they could not run. A 2, or a failed command, says nothing about the tree: report it, do not read it as clean.
- **Anything that links GLFW needs external linking**: `go build -ldflags -linkmode=external ./cmd/lunar-fever`, and the same flag for `go test` and `go run`. It is harmless for headless packages, so pass it always. Without it the link fails with Objective-C relocation errors.
- **In the Claude sandbox the default Go build cache cannot be written.** The scripts move it (`scripts/go-env.sh`); before a bare `go` command, `source scripts/go-env.sh`. Building `./custom-gcl` the first time and opening a window need the sandbox off.
- `go build ./internal/...` compiles every package without linking and is the quick check.
- `go test ./internal/game/world/simulation` runs every fixed simulator scenario; `-short` skips them. Use `./scripts/lint.sh` and not bare `go vet`, which also reports the unkeyed struct literals that the lint configuration turns off.
- `map.dat` is the local map written by the editor and is gitignored. Without it the game uses the default map in `internal/game/world/level/default_map.go`. `LUNAR_FEVER_MAP=default ./scripts/run.sh` uses the default map even when `map.dat` exists.

## Invariants

- **The world runs without a window.** `internal/game/world`, `internal/game/maps`, and the engine core build and test with `CGO_ENABLED=0`, and `cmd/simulate` is built from them. Which package may import which is in `docs/layering.md`, and lint enforces it. A new package goes in a layer there.
- **The world is deterministic.** No wall clock, no shared random source, no result that depends on map iteration order. The `simulation_determinism` linter reports these.
- **State lives on the `World`, the `GameContext`, or a system**, never in a package variable (`package_state` linter).
- **A telemetry span that is started is ended on every path** (`telemetry_span_end`), and is named by a lower_snake_case constant (`telemetry_span_name`).
- **A `//nolint` names its linter and says why.** Suppress only when the reason is true of that line. A linter that is wrong goes in the struggle log.

## Conventions

- World coordinates are in pixels with y pointing down. A tile is 64 units.
- Sprites face up at zero rotation, so a body facing direction `d` has orientation `atan2(d.Y, d.X) + π/2`.
- Velocities are in units per millisecond. The physics system damps linear velocity every step, so a body steered toward a speed settles below it.
- A number or name that two packages share (window size, update step, tile, collider, and wall sizes, entity names) is defined once in `internal/constants`. Bodies and the mesh inset (`maps/navmesh`) are both built from the sizes there.
- Pressing `p` in gameplay toggles the debug overlay: colliders, rooms, the navigation mesh and graph, and each npc's path. There, `x` breaches the wall under the mouse.
- A change to npc movement is checked by running `cmd/simulate` with `-random` and `-crowd` before and after and comparing the text.

## Layout

- `internal/game/world` is the base and everything in it. `world/npc` moves the npcs, `world/level` places everyone, and `world/systems` is the update loop of the game and the headless simulator (`world/simulation`, `cmd/simulate`).
- `internal/game/client` is the running game: `client/gameplay` the view, `client/controls` input, `client/render` drawing, `client/debug` the overlay. Its `GameContext` embeds the world and the engine context.
- `internal/game/maps` is the tile map. `maps/navmesh` is the navigation mesh built from it and path planning over it. Drawing a map is `client/maprender`.
- `internal/common` is math and geometry that know nothing of the game, and `internal/constants` the values shared across packages.
- `internal/engine` is the engine, told what it needs of the game in a `window.Config`: `core` (`ecs`, `physics`, `telemetry`, the loop) needs no window; `window` (`rendering`, `input`, `camera`, `view`) does.
- `dev/linters` holds the custom linters and `dev/harness-lint` the checks over documents and configuration.

## Read before you change

- Pathfinding, steering, avoidance, lanes, the mesh → `docs/navigation.md`
- Rooms, breaches, pressure, decompression → `docs/rooms.md`
- Telemetry, profiling environment variables, the simulator's flags → `docs/profiling.md`
- Editor tools and map edits → `docs/editor.md`
- Packages and imports → `docs/layering.md`

## Skills

- Slow frames, hitches, allocations, PGO → `profile-game`
- A new ECS system or component → `add-a-system`
- A new custom linter, or changing one → `add-a-linter`
- The same friction keeps coming up, or the harness itself needs changing → `harness-improve`

## Leave it better

- **Struggled?** Write one line (at most 300 characters) to `.agents/struggle-log/$(date +%s)` saying what got in the way. `.agents/struggle-log/README.md` says when. Recurring entries become checks through `harness-improve`.
- **Changed how something works?** Update the document that describes it in the same commit. Comments say why the code is the way it is, not how it got there.

## Commits

- Commit directly to `main` in small, cohesive commits.
- Messages are one terse imperative sentence ending with a period, such as `Fix decay rate in physics component.`
