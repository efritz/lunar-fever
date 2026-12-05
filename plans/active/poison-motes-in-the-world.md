# Motes are a system of the world, and poison infects

For: "Motes are one system of the world, and poison is a mote that infects" in
[goals.md](../goals.md). The first of seven plans, in the owner's order.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Poison hangs in the air of the base, moves with it, and infects any scientist it reaches. In
the simulator a scenario that releases poison in a room prints how many were infected, and the
same seed gives the same count every time. In the game a debug key releases poison where the
mouse is, and an infected scientist is drawn differently from the others. Dust, which is
drawn today by the client alone, comes from the same system.

## Context

Written ahead, on 2026-12-05, at the owner's request, when [README.md](../README.md) says a
plan is written when its work starts. Read the code again before the first milestone: names
below are from the docs and a skim, not from a build.

- **Dust is the client's today.** `Dust`, `dustModel`, and `dustAir` in
  `internal/game/client/effects/dust.go` and `dust_system.go` hold the rules (carried by a
  burst, held by a wall and let through a door the air is going through, wander, disturbed by
  moving bodies, a spawn rate from the pressure of the room under it) and draw on `math/rand`.
  The world and the simulator do not see it ([client.md](../../docs/explanation/client.md#effects)).
- **The world is deterministic** and builds without a window: no wall clock, no shared random
  source, no dependence on map iteration order (`simulation_determinism` linter,
  [AGENTS.md](../../AGENTS.md)). A mote that infects has to live in the world and use a source
  of randomness the world owns and seeds.
- **A concern whose logic needs nothing of the `World` is a package beneath it** that does not
  import `world`, as `internal/game/world/air` does ([world.md](../../docs/explanation/world.md#the-world)).
  The motes go in a package of that sort, and the `World` embeds it.
- The air a mote asks of the world is `World.RoomState` (pressure), `World.PressureForce`
  (where a burst takes it), and the tile map for what stops it ([rooms.md](../../docs/explanation/rooms.md#decompression)).
- **There is no infection in the world yet.** A scientist has a health component, an
  inventory, and for an npc a pathfinding component, and no state for being infected
  ([components and entities](../../docs/reference/components-and-entities.md#entities)).
- **Words.** *Infected* is a state of a scientist: a member of the hive mind. This plan defines
  it, and plans 4 to 7 build on it. *Poison* is the kind of mote that infects. *Dust* is the
  kind that does nothing.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **The infected state.** An `InfectedComponent` on a scientist, `world.Infect(ctx, entity)`
   (which refuses the dead and the infected already), `World.Infected(entity)`, and an
   `EntityInfected` event on a topic like the others
   ([events and topics](../../docs/reference/events-and-topics.md)). An infected npc does
   what it did before: nothing of its own yet. The scientist render system draws an infected
   body with a tint, a placeholder. Tests in the world's package.
2. **The mote model, headless.** A package beneath `world` (the name is the work's to pick)
   holding the motes in slices by index, each with a kind (dust or poison), position,
   velocity, age and life, and the rules of the dust model that need nothing of a window:
   carried by the force at its point, held by a wall, let through a door the air is going
   through, wander, damping. The air is asked through the same three functions `dustAir`
   has. It takes its `*rand.Rand` from its caller. A test per rule, moved from `dust_test.go`.
3. **The world owns it.** `World` holds the motes and a source seeded when the world is made
   (look at how `cmd/simulate` and `world.New` take their seeds, and add the seed to the one
   place both go through). A `motes` system joins the model to the world, in the update after
   decompression, so the force on a body and the force on a mote come from the same update.
   Spawning dust from pressure moves here too. Dust goes everywhere on the map and not only
   in view, which is more than the client kept: **it is built to work first**, as the owner
   said, and its cost is a line of [debt.md](../debt.md#mechanics).
4. **The client draws the world's motes.** `Dust` stops making and moving motes and draws
   what the world holds, dust as before and poison in a color of its own. What the client
   adds that the world does not need (the fade of the draw, the lines for fast motes) stays.
   The disturbance of moving bodies moves to the model with its tests, since it changes where a
   mote is. It finds the motes near a body through a grid of the motes and not by measuring
   every body against every mote with a square root for each pair, as the client does today,
   and the model reads the air of a room once for each room and not for each mote on each
   frame. The `dust` constants of `effects` move with it.
5. **The dust is tuned in motion.** The numbers of the dust were chosen by looking at stills of
   a hull breach and have never been tuned in motion or by the owner. With the model in the
   world, run the game and the owner changes the constants of density, life, drift, wind, and
   the wake until the dust looks right, and the numbers are written into the document.
6. **Poison is made and infects.** `world.Emit(ctx, kind, point, count)` makes motes, and a
   debug key (beside `x` and `b`, [client.md](../../docs/explanation/client.md)) releases a
   puff of poison at the mouse. A system finds, with a grid of the motes, each living
   uninfected scientist within reach of a poison mote, infects them, and uses the mote up.
   Nothing is placed in a map, so the editor is not touched by this plan.
7. **The simulator.** A scenario releases poison in one room of the default map, with a
   breach in some runs, and prints how many were infected and when. `-random` and `-crowd`
   runs with no poison release none and must print what they printed.
8. **Cost.** Run `cmd/scale` and the `engine-scale` skill with and without the motes, record
   the numbers in [profiling.md](../../docs/explanation/profiling.md), and put what is too
   slow in [debt.md](../debt.md#mechanics) as a line each.
9. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: each rule of the model, `Infect`, the poison system (a body in reach is infected, one
  out of reach, a dead one, and one already infected are not), and that a scenario run twice
  with one seed prints the same.
- `./scripts/check.sh`, including the `simulation_determinism` and `package_state` linters.
- The simulator's poison scenario infects the scientists of the room it is released in and no
  others, and one with a breach carries it out through the hole.
- In the game, the owner watches the dust and says the numbers are right.
- In the game: release poison with the key in a room and watch it drift and infect the npcs
  near it, then breach the room and watch it go out with the air.
- What must not change: the simulator's output with no poison, the mesh hashes, and an update
  with no motes making work.

## Progress

- [x] 2026-12-05: The infected state.
- [x] 2026-12-05: The mote model, headless.
- [x] 2026-12-05: The world owns it.
- [x] 2026-12-05: The client draws the world's motes.
- [x] 2026-12-05: Dropped: the dust is tuned in motion. It is the owner's to do in the running game, which a session without them cannot, so it is a line of debt.md (Effects).
- [x] 2026-12-05: Poison is made and infects.
- [x] 2026-12-05: The simulator.
- [x] 2026-12-05: Cost.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: Dust and poison are one model in the world, and dust goes everywhere on the map.
  The owner asked for a shared system and for the cost to come later. Chosen over dust that
  stays in the client over the same model, which is cheaper and which vents (plan 3) could
  not carry through the world's graph. If the cost of the first run is a plain
  problem, this is the one to look at again.
- 2026-12-05: The package is `internal/game/world/motes`, and the `World` holds it in a named
  field (`World.Motes`) and does not embed it, as it does `air.Air`: the type's methods (`Step`,
  `Emit`, `Remove`, `Count`) are too general to be promoted onto the `World`. The kinds are
  `motes.Dust` and `motes.Poison`.
- 2026-12-05: The tuning of the dust in motion is dropped from this plan and left in
  [debt.md](../debt.md#effects), where the numbers are named. The numbers are the ones the
  client had, so what the owner sees is what they saw. The validation line that has them watch
  the dust is not done here.
- 2026-12-05: A mote of poison is used up by the scientist it infects. Chosen over a dose that
  thins, which is more to decide for no effect in the MVP.
- 2026-12-05: The way to get poison in this plan is a debug key. The player's own sources are
  plans 5 and 6.

## Discoveries

- 2026-12-05: Cost, from `cmd/scale` ladders of this code and of the commit before the plan
  (same digests, so the npcs do the same), at a load of about 12: the motes add 0.008 ms a
  step at 4 rooms, 0.027 at 16, 0.15 at 64, and 0.31 at 256, where dust reaches its cap of
  8,192 (443, 1,707, 6,779, and 8,183 motes), which is 20 to 40 ns a mote and does not depend
  on the crowd. On the default map the update is 0.018 ms with ten npcs against 0.006 and
  0.048 with forty against 0.031, the motes being 0.013 of it. They allocate nothing a step.

- 2026-12-05: The simulator's world is shared by every scenario that has no breach, so poison
  left in it would infect the next scenario's npcs. A scenario with a release gets a world of
  its own, as one with a breach does (`Simulation.Run`), seeded by `Scenario.Seed`. The wall stub
  of room A of the test map holds poison as it holds dust: a puff on one side of it does not
  reach a scientist on the other, so the scenarios put the puff in the open. With 70 units a
  second of speed a puff did not reliably reach a scientist a tile away, so `Emit` gives 100.
- 2026-12-05: The simulator prints the same with no poison as before the motes (the text of
  `-random 6 -crowd 10 -mixed -map default` and of `-breach`, checked against the commit
  before this plan), since the motes draw on a source of their own and push no body.

- 2026-12-05: A mote made at rest hardly moves: its wander is a few units a second, so a puff
  left a scientist a tile away alone for its whole life. `Emit` gives each mote a random
  velocity of up to 100 units a second along each axis, which damping turns into a spread of
  some tens of units. A scientist who walks through a puff is not sure to be infected either:
  the wake pushes the motes aside as it drags them, and under a burst a walker is blown ahead
  of the poison. Both are as designed here.

- 2026-12-05: The air of a room is asked once for each room, which needs the model to know
  which room a point is in, so `motes.Atmosphere` is `Room`, `Pressure(room)`, `Force`, and
  `CanCross` and not the three functions of `dustAir`. The disturbance and the grid are in the
  world's motes system and the `motes` package; `motes.BenchmarkStep` (a body moving among
  1,666 motes) is 20 µs and allocates nothing, against 12 µs for the client's step.
- 2026-12-05: The motes are stepped with the world, so the radial menu, which slows the world,
  slows them too. The client's dust counted time in frames to go on drifting. Left as it is.

- 2026-12-05: `world.New` has twenty callers, most of them tests, so the seed is an option
  (`world.WithSeed`, default `world.DefaultSeed`) and not a parameter. `systems.NewWorld`,
  which the simulator and the tests go through, passes the options on.

- 2026-12-05: `dustModel` kept a view and filled tiles as the camera reached them, which a
  model of the whole map has no use for. `motes.Motes` fills every tile on its first step
  instead, and spawns dust at random tiles of the whole map. The tests that were of the view
  (leaving and coming into it) have no counterpart; the rest moved with the rules, and the
  disturbance and the fade stay in the client until milestone 4.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the infected state and the motes, in the world.
- [ ] `docs/explanation/client.md`: the effects section, dust as a drawing of the world's motes.
- [ ] `docs/explanation/rooms.md`: what carries a mote.
- [ ] `docs/explanation/profiling.md`: the numbers of the motes.
- [ ] `docs/reference/components-and-entities.md`, `docs/reference/events-and-topics.md`: the
      component and the event.
