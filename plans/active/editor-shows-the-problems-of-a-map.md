# The editor shows the problems of a map

For: the feature "The editor shows the problems of a map" in [goals.md](../goals.md). The
owner asked for it, 2026-12-07, and agreed the design below.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Someone drawing a map sees what is wrong with it, as the game and the simulator would say it
at start: an air lock that is not between two doorways, a vent end with no other, a surface
item in a room with no hole, a switch with no doorway near. The editor lists them in a panel
when asked and when the map is saved, and always saves. A test of the editor holds it.

## Context

- `level.Edited` turns a map and its items into a `Level`; `level.PlaceBase`
  (`internal/game/world/level/level.go`) places a level's base in a `world.World` and returns
  its problems. The game prints them as it starts, and `cmd/simulate` prints `level: ...` lines.
- The editor (`internal/game/client/editor`) is in the game layer, which may import anything
  below it ([layering.md](../../docs/reference/layering.md#game)), so it may import
  `world/level`: `gameplay` already does. No layering rule changes.
- The editor draws a status bar and has a toolbar ([editor.md](../../docs/explanation/editor.md));
  `looseNotice` already says in the status bar how many vent ends are loose.
- `world.New` takes a navigation mesh, whose build is most of the cost of a level, and the
  checks do not read it: they read the rooms (built by `world.New` from the tile map), the
  bodies of the doors, and the air.

## Plan of work

1. **A check in `level`.** `level.Problems(level Level) []error` builds a world over the
   level's map with no mesh and no occupants, creates the bodies of the map, and runs the part
   of `PlaceBase` that finds problems, which `PlaceBase` now calls too, so that one function
   holds every placement rule. A test holds that it returns what `Populate` does for the default
   level, for maps with each kind of problem, and for a map with none. The cost is measured on
   the default map and written down.
2. **The editor asks.** The editor runs `level.Edited` and `level.Problems` on the map it is
   editing, on a key (`Cmd+K`, for check) and on save, keeps the list, and shows it in a panel
   over the map above the status bar, and a count in the status bar. Editing clears the list's
   freshness: the panel says the list is of the map before the last edit. Save is never refused
   by a problem. Tests run it without a window.
3. **Bring the documentation up to date.** Merge into `editor.md` and the pages that say the
   editor runs no check, delete the debt lines this fixes and the plan.

## Validation

`./scripts/check.sh` passes. A test of `level` and of the editor hold the problems for each
kind. A screenshot of the editor with a loose vent and a surface item in a sealed room shows the
panel.

## Progress

- [x] 2026-12-07: A check in `level`.
- [ ] The editor asks.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: the editor imports `world/level` directly: the game layer may import anything below
  it and `gameplay` does, so no rule is weakened and no route is needed.

## Discoveries

- 2026-12-07: no rule of `PlaceBase` reads the mesh, so `Problems` gives `world.New` an empty
  `navmesh.Base`. On the default level (Apple M4 Pro, `BenchmarkProblemsDefaultLevel` against
  `BenchmarkPopulateWithMeshDefaultLevel`) it costs 1.3 ms and 1.1 MB, where a world with its mesh
  costs 48 ms and 18 MB: the mesh is 96 percent of it.

## Where it went in docs

- [ ] `docs/explanation/editor.md`: the check, when it runs, and what it shows.
