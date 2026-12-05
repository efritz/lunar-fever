# The body the player controls infects a scientist near it

For: "Direct infection" in [goals.md](../goals.md). The fifth of seven plans, in the owner's
order. It stands on the infected state of the world ([the infected state](../../docs/explanation/world.md#infection), which plan 1 made) and on the
[controlled body](../../docs/explanation/world.md#the-controlled-body).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Stand near a scientist who is not infected, and after a moment they are, with a placeholder
animation drawn between the two while it happens. In a test, a controlled body beside an
npc infects it after the time that is set, and one that walks away in time does not.

## Context

Written ahead, on 2026-12-05, at the owner's request. Read the code again before starting.

- `world.Infect` and the `InfectedComponent` are plan 1's. The controlled body is the one
  with the `player` tag, which plan 4 moves.
- **Nothing in the world takes time that a body is near another today** except the charge's
  fuse (`internal/game/world/charge_system.go`), which counts down by the time each update is
  told and so runs slowly under the radial menu ([world.md](../../docs/explanation/world.md#charges)).
  The infecting does the same.
- **Events** are heard inside whatever announced them, and the client's sound cues are the
  subscribers ([audio.md](../../docs/explanation/audio.md)). Sound is not part of this plan,
  and the events are the place it will go.
- **Drawing** a line between two bodies is a render system of the client
  (`internal/game/client/render`), like the health bars.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **The system.** An `InfectionSystem` in `internal/game/world`, after the controllers and
   before the npcs, so that what the player did this update is what it sees. Each update:
   the controlled body, if it is alive and infected, looks for the nearest living scientist
   who is not infected within `InfectionReach` (a tile and a half to start with, in
   `internal/constants` if the client draws from it), where nothing that collides is between
   them. It keeps one target and the time spent on it, and starts again when the target
   changes. `InfectionMs` is the time it takes; the target is infected when it is reached.
   The time is the update's, so it is tested at any rate.
2. **What it announces.** `InfectionStarted` (source, target) and `InfectionCompleted`, and a
   target that goes out of reach announces nothing and loses its time.
3. **The picture.** A render system draws a line from the controlled body to its target that
   brightens as the time fills, with a pulse at the target. A placeholder, drawn from
   `World` state the system keeps and the client reads.
4. **Dead hosts and driven ones.** A dead scientist is not infected, and neither is one
   driving the rover (their body collides with nothing, and they are not in reach).
5. **The simulator** has no player, so a scenario places an infected body that is marked as
   the carrier, and runs the system on it, so that the count of infected after a run is
   something a test and the simulator both see.
6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: the time (at two update lengths, one result), the reach, a wall between the two, a
  target that walks off, a dead target, a second target nearer.
- In the game: stand beside an npc and watch the line fill and the npc change.
- What must not change: a world with no infected body does no work.

## Progress

- [x] 2026-12-05: The system.
- [x] 2026-12-05: What it announces.
- [x] 2026-12-05: The picture.
- [x] 2026-12-05: Dead hosts and driven ones.
- [x] 2026-12-05: The simulator.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: Infection is by being near and not by a key. The goal says "caused by being near
  the carrier". If it infects the npc the player meant to leave for later, a key is the
  second thing to try.
- 2026-12-05: The system keeps its state on the `World` (`Infecting()`), not on the system,
  since the client's picture reads it and a system is not reachable from the client. The
  reach and time are in `internal/game/world`, not `internal/constants`: the client reads
  neither, only the progress.
- 2026-12-05: The simulator marks the carrier by giving a scripted actor the `player` tag
  and infecting it (`Actor.Carrier`), so the system needs no second notion of a carrier.
  Scenarios with a carrier get a world of their own, since the infected main npc would
  carry into the next run. Run with `cmd/simulate -infect`.
- 2026-12-05: Only the controlled body infects. Other infected bodies do nothing of their
  own yet.

## Discoveries

- 2026-12-05: Nothing in the code could say whether a line between two bodies is clear, so
  the system asks the body index for the bodies in the bounds of the line and tests the
  static ones (not scientists, not objects) with the new `math.Rect.IntersectsSegment`.
- 2026-12-05: The simulator stops a run once every actor is idle for 300 ms, which is
  before an infection of 3000 ms could finish, so an infection under way has to count as
  not settled.

## Where it went in docs

- [ ] `docs/explanation/world.md`: infection by being near.
- [ ] `docs/explanation/client.md`: the picture of it.
- [ ] `docs/reference/events-and-topics.md`: the two events.
