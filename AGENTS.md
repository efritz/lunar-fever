# Lunar Fever

A top-down game written in Go on OpenGL/GLFW. Run it with `./scripts/run.sh`.

Every session loads this file, so it holds what every task needs and is capped at 6000 bytes
(`harness-lint --check budget`). The rest is in `docs` and in skills.

## Building and checking

- **`./scripts/check.sh` is what a change has to pass**, and what CI runs. `--short` skips the fixed simulator scenarios. `--staged` checks the index, without another session's uncommitted work.
- **Exit 0 is the only pass.** The scripts exit 1 for findings and 2 when they could not run. A 2, or a failed command, says nothing about the tree: report it, do not read it as clean.
- **Generated files are not committed** (`assets/sounds`): `./scripts/generate.sh` makes them; the scripts and CI run it. Run it before a bare `go build` or `go test`.
- **Anything that links GLFW needs external linking**: `go build -ldflags -linkmode=external ./cmd/lunar-fever`, and the same flag for `go test` and `go run`. It is harmless for headless packages, so pass it always. Without it the link fails with Objective-C relocation errors.
- **In the Claude sandbox the Go build cache cannot be written.** The scripts move it; before a bare `go` command, `source scripts/go-env.sh`. Building `./custom-gcl`, a window that is shown, and a git checkout or rebase over `.agents/skills` need the sandbox off.
- **Quick checks:** `go build ./internal/...` compiles every package, no linking. `go test ./internal/game/world/simulation` runs the fixed simulator scenarios. Lint with `./scripts/lint.sh`, not bare `go vet`, which reports the unkeyed struct literals the lint config turns off.
- `map.dat`, the editor's map, is gitignored. Without it, or with `LUNAR_FEVER_MAP=default`, the default map is used.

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
- A number or name that two packages share (window size, simulator step, tile, collider, and wall sizes, entity names) is defined once in `internal/constants`.

## Layout

- `internal/game/world` is the base and everything in it. `world/npc` moves the npcs, `world/level` places everyone, and `world/systems` is the update loop of the game and the headless simulator (`world/simulation`, `cmd/simulate`).
- `internal/game/client` is the running game: `client/gameplay` the view, `client/controls` input, `client/render` drawing, `client/debug` the overlay.
- `internal/game/maps` is the tile map. `maps/navmesh` is the navigation mesh built from it and path planning over it.
- `internal/common` is math and geometry that know nothing of the game.
- `internal/engine` is the engine: `core` (`ecs`, `physics`, `telemetry`, the loop) needs no window; `window` (`rendering`, `input`, `camera`, `view`) does.
- `dev/linters` holds the custom linters and `dev/harness-lint` the checks over documents and configuration.

## Read before you change

`docs/README.md` lists every document. A new one needs a row there, not a line here.

- Packages and imports → `docs/layering.md`
- The loop, ECS, physics, views, drawing → `docs/engine.md`
- Entities, the update order, levels, doors → `docs/world.md`
- Pathfinding, steering, avoidance, lanes, the mesh → `docs/navigation.md`
- Rooms, breaches, pressure, decompression → `docs/rooms.md`
- Things to work at, the radial menu → `docs/interaction.md`
- Controls, render systems, the camera, menus, client tests → `docs/client.md`
- Editor tools and map edits → `docs/editor.md`
- Telemetry, profiling, the simulator's flags → `docs/profiling.md`
- Releases, the update check, the release server → `docs/releases.md`
- Comment, naming, error, and test style → `docs/conventions.md`
- Planned, in-flight, and finished work → `docs/plans/README.md`

## Skills

- Slow frames, hitches, allocations, PGO → `profile-game`
- Seeing the real game, scripted keys → `screenshot`
- A new ECS system or component → `add-a-system`
- A new custom linter, or changing one → `add-a-linter`
- The same friction keeps coming up, or the harness itself needs changing → `harness-improve`
- Player feedback on the server → `harvest-feedback`
- A new goal or debt line → `set-goals`

## Leave it better

- **Struggled?** Write one line (at most 300 characters) to `.agents/struggle-log/$(date +%s)` saying what got in the way. `.agents/struggle-log/README.md` says when.
- **Changed how something works?** Update the document that describes it in the same commit. Comments say why the code is the way it is, not how it got there.
- **Working from a plan?** Record progress and decisions in it, in the commit that does the work.

## Commits

- Commit directly to `main` in small, cohesive commits.
- Messages are one terse imperative sentence ending with a period, such as `Fix decay rate in physics component.`
