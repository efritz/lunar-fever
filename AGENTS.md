# Lunar Fever

A top-down game written in Go on OpenGL/GLFW. Run it with `./scripts/run.sh`.

Every session loads this file, so it holds what every task needs and is capped at 6000 bytes
(`harness-lint --check budget`). The rest is in `docs` (the repository as it is: no plans, no history) and in skills.

## Building and checking

- **`./scripts/check.sh` is what a change has to pass**, and what CI runs. `--short` skips the fixed simulator scenarios. `--staged` checks the index, without another session's uncommitted work.
- **Exit 0 is the only pass.** The scripts exit 1 for findings and 2 when they could not run. A 2, or a failed command, says nothing about the tree: report it, do not read it as clean.
- **Generated files are not committed** (`assets/sounds`, `assets/atlases`): `./scripts/generate.sh` makes them; the scripts and CI run it. Run it before a bare `go build` or `go test`.
- **Anything that links GLFW needs external linking**: `go build -ldflags -linkmode=external ./cmd/lunar-fever`, and the same flag for `go test` and `go run`. It is harmless for headless packages, so pass it always.
- **In the Claude sandbox the Go build cache cannot be written.** The scripts move it; run `./scripts/go.sh test ./...` (links externally too), not bare `go`. Building `./custom-gcl`, a window that is shown, and a git checkout or rebase over `.agents/skills` need the sandbox off.
- **In a worktree, one plain command per call** (no heredocs or `&&`) after `git merge --ff-only main`: `docs/how-to/work-in-a-worktree.md`.
- **Quick checks:** `go build ./internal/...` compiles every package, no linking. Lint with `./scripts/lint.sh`, not bare `go vet`, which reports the unkeyed struct literals the lint config turns off.

## Invariants

- **The world runs without a window.** `internal/game/world`, `internal/game/maps`, and the engine core build and test with `CGO_ENABLED=0`, and `cmd/simulate` is built from them. Which package may import which is in `docs/reference/layering.md`, and lint enforces it.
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

Which package may import which is `docs/reference/layering.md`. The ones to know:

- `internal/game/world` is the base, and holds everything of the game that runs without a window: `npc` moves the npcs, `level` places everyone, `systems` is the update loop of the game and of the simulator (`simulation`, `cmd/simulate`).
- `internal/game/client` is the running game (`gameplay`, `controls`, `render`, `debug`), `internal/game/maps` the tile map and `maps/navmesh`, `internal/engine` the loop, ECS, physics, and the window.
- `dev/linters` holds the custom linters and `dev/harness-lint` the checks over documents and configuration.

## Read before you change

`docs/README.md` indexes every document; a new one needs a row there, not a line here. New? `docs/tutorials/first-change.md`.

- Tasks → `docs/how-to`; scripts, flags, env vars, keys, topics → `docs/reference`
- Packages and imports → `docs/reference/layering.md`
- The loop, ECS, physics, views, drawing → `docs/explanation/engine.md`
- Entities, the update order, levels, doors → `docs/explanation/world.md`
- Pathfinding, steering, avoidance, lanes, the mesh → `docs/explanation/navigation.md`
- Rooms, breaches, pressure, decompression → `docs/explanation/rooms.md`
- Things to work at, the radial menu → `docs/explanation/interaction.md`
- Controls, render systems, the camera, menus, client tests → `docs/explanation/client.md`
- Editor tools and map edits → `docs/explanation/editor.md`
- Telemetry, profiling → `docs/explanation/profiling.md`
- Releases, the update check, the release server → `docs/explanation/releases.md`
- Comment, naming, error, and test style → `docs/reference/conventions.md`
- Wanted and in-flight work (outside `docs`) → `plans/README.md`

## Skills

- Slow frames, allocations, PGO → `profile-game`; cost at scale → `engine-scale`
- Seeing the real game, scripted keys → `screenshot`
- A new ECS system or component → `add-a-system`
- A new custom linter, or changing one → `add-a-linter`
- Friction that keeps coming up, or changing the harness → `harness-improve`
- Player feedback → `harvest-feedback`
- A new goal or debt line → `set-goals`

## Leave it better

- **Struggled?** Write one line (at most 300 characters) to `.agents/struggle-log/$(date +%s)` saying what got in the way. `.agents/struggle-log/README.md` says when.
- **Changed how something works?** Update the document that describes it in the same commit.
- **Working from a plan?** Record progress in it as you go, and update the documents each milestone makes untrue. In the commit that finishes the work, merge what it taught into `docs` and delete the plan.

## Commits

- Commit directly to `main` in small, cohesive commits.
- Messages are one terse imperative sentence ending with a period, such as `Fix decay rate in physics component.`
