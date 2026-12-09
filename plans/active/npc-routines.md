# Npcs have routines: a human keeps a loop of stops that a player can read and act out

For: the feature "Npcs have routines" in [goals.md](../goals.md). The owner asked for this plan
ahead of the work (2026-12-07).

**This is a draft, written ahead of the work.** It names the code as it is on `main` on
2026-12-07, which moves; it is read against the code again before its first milestone, and
changed in the commit that lands anything it names ([README.md](../README.md)). Two other drafts
were written at the same time as this one, by other agents: the space-suits plan (finished and deleted) and
plans/active/acting-naturally-and-suspicion.md (not links: they are not on this branch). This plan does not do their work and leaves
room for it ([What it offers](#what-it-offers-the-plans-drafted-beside-it)).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A human of the base keeps a routine: a loop of stops, each a place it walks to and stands at (or
works at, with `npc.Tell`) for a time, against a clock that the world keeps. Someone who runs the
simulator, or watches the default map, sees a freight handler leave the receiving locker for the
rover bay and come back on a schedule; a body that the player leaves behind, or that was sent
somewhere by a click, walks back to where its routine says it should be now; and the player can
read, from the terminal and from the world, where a body of a role is expected to be at any
moment. This is the first thing of "The Thing on a lunar base" that makes the humans' time
legible: the player who takes over a host can do what that person would be doing, and the
features that make doing otherwise cost something (suspicion, a host left alone growing strange)
have a thing to compare against.

## Context

**What an npc is today.** `npc.Create` (`internal/game/world/npc/create.go`) makes a scientist
with a `PathfindingComponent` (`pathfinding_component.go`), health, an inventory, an interaction
component, and a badge that names `world.RoleScientist` (`world/badge.go`: `Role`, `GiveBadge`,
`RoleOf`; the scientist is the only role). An npc does nothing unless it is given a `Target`:
today that is `npc.SendTo` (`npc/commands.go`), which the click calls
(`client/controls/npc_command_system.go`) and which sends **every** npc in `NpcCollection`,
infected or not, to the point clicked. `npc.Tell` (`npc/work.go`) sends one npc to the mesh point
nearest a thing and has it ask `world.Interact` once when it stands still there. It is limited by
`tellable` to `Open` and `Close` at a switch, `Put in` and `Take out` at a receiving locker, and
`Look up` at a terminal, and `Work` records `WorkWalking`, `WorkDone`, or `WorkRefused`. Nothing
in the world gives an order yet ([navigation.md](../../docs/explanation/navigation.md)). The
movement system also opens the doorways of air locks on an npc's way (`npc/doors.go`), so a
routine that crosses an air lock chamber needs nothing of its own for the doors.

**What is a body that the player left.** `world.Possess` (`world/possession.go`) moves the
player tag and `GroupNpc`; the movement system's `onPossessed` (`npc/movement_system.go`) resets
the path of both bodies. The body left is in `NpcCollection` from then on, so a system that walks
`NpcCollection` takes it over, and the body the player holds is never in it. Inventory, health,
and infection stay with the body; a component that stays with the body (a routine) would stay
too.

**There is no time in the world.** `grep` finds no clock on `World`. Systems are handed
`elapsedMs` and count their own timers down (`InteractionCooldownSystem`, `chargeSystem`'s fuse,
the infection of `infection_system.go`). The game hands a shorter `elapsedMs` while the radial
menu is open ([interaction.md](../../docs/explanation/interaction.md)); the simulator hands
`constants.StepMs` each step (`simulation.go`, `Simulation.Run`). So game time is the sum of
what the systems are handed, which is the only time the determinism rules allow (no wall clock,
no shared random source, no result that depends on map iteration order; the
`simulation_determinism` linter reports them, [AGENTS.md](../../AGENTS.md)).

**Where a routine's places are.** A routine stops at the things a map has: the receiving locker
(`world/locker.go`, on a tile; `Level.Lockers`, the default map's is at row 25, column 41 of the
concourse), the terminal (`world/terminal.go`, `Level.Terminals`), a switch, the rover bay (the
doorway of a rover door, `Level.RoverDoors`, `defaultRoverDoors` in `level/default_map.go`), or a
bare tile of floor. `Level` and `level.PlaceBase` place these and say of each that is wrong
(`Result.Problems` in the simulator). A tile is stable across a breach, which rebuilds the mesh,
and a mesh point is not, so a stop is a tile and the point is found when it is walked to
(`Mesh.ClosestPoint`, as `Tell` does).

**What the simulator can place.** `simulation.Scenario.Base` is a `level.Level` laid over the
map (`Scenario.laidOver`), but `laidOver` and `placesBase` (`simulation/scenario.go`) copy and
count air locks, switches, rover doors, surface, vents, objects, and rovers, **not `Lockers` or
`Terminals`**: a scenario cannot place a locker today. An `Actor` has a name, a start, inputs,
and a `Behavior`; no role. The runs a scenario reports and the way a feature adds a flag
(`cmd/simulate -air-lock`, `-poison`, `-infect`) are in
[profiling.md](../../docs/explanation/profiling.md).

**What the console does.** A feature that adds a state adds a command to `commandTable`
(`client/debug/command_table.go`), marked `Changes` if it changes the game (it then needs the
cheats display); `npc [infected]`, `give`, `stock`, `what` exist
([conventions.md](../../docs/reference/conventions.md#code)). A number of the world is a field of
`world.Tuning` (`world/tuning.go`), which a file, `get` and `set`, and `-tuning` reach by path.

**What a crowd costs.** An npc costs avoidance every update and a search about twice a second;
ten npcs cost 0.090 ms of an update and forty 0.138 ms on the default map
([profiling.md](../../docs/explanation/profiling.md#what-is-expensive-today)). `cmd/scale` and
`simulation/scale` build bases of up to 1,024 rooms and crowds up to 3,072 that walk to random
tiles, and the `engine-scale` and `profile-game` skills are how to read them. What grows with
a crowd is the movement of the npcs, so whatever decides *where* an npc goes must be much cheaper
than the walk, or it is felt first.

**Words of this plan.** A *stop* is a place (a tile), what is done there (stand, or an `Action`
at a thing), and how long. A *routine* is the loop of stops of a role in a level, with its
period. The *clock* is the world's count of game milliseconds. An npc's *offset* is how far into
the loop it is at clock zero, so that a crowd of one role is not all at one stop at once. The
*expected stop* of a body is the stop its role's routine has at the clock, plus its offset.

## What it offers the plans drafted beside it

Nothing here decides what is suspicious, what a suit lets a body do, or what a human does
about either; this plan gives them a thing to read and a place to hook in, and the names below
are proposals that they may rename when one lands (each plan updates the others' mentions of
the names in the commit that changes them).

- **`world.Expectation(ctx, body) (Expected, bool)`**: of any scientist with a role that has a
  routine, the player's body included, what it is expected to be doing now. `Expected` holds the
  `Role`, the `Stop` (name, tile and its middle as a point, action, and the time it starts and
  ends), the one after it, and `Distance`, how far the body is from the middle of the stop.
  `Acting naturally` reads this to say that the controlled body is out of place for the person it
  is, and by how much and for how long; `An infected host left alone grows strange` reads it to
  drift away from the stop. It does not say "suspicious": that is the other plan's.
- **`world.SuspendRoutine(ctx, npc, forMs)` and `world.RoutineSuspended`**: an npc whose routine
  is suspended is left where it is by the routine system and is not walked anywhere by it, and
  the routine resumes by itself when the time is up, or at once on `ResumeRoutine`. It is how an
  npc that is suspicious stops and watches, and how an alarm takes over, without the routine
  system knowing of either. A suspension keeps the clock running: the npc comes back to where
  the loop is now, not to where it left off.
- **A stop that needs a suit** is not in this MVP. The rack of suits stands beside an
  air lock (`level.defaultRacks`); a stop on a tile of the surface is refused by `Tell` and by the planner for a body
  that cannot go there today, and this plan leaves such a stop to the first role that needs one
  (a surveyor), after suits.
- **The role is the badge** (`world.RoleOf`), which is unchanged; the routine is found from the
  role. `Roles()` and the terminal's `RoleListing` gain the roles that routines add.

## Plan of work

The milestones, in order. The documentation is kept true as the work goes
([template.md](../template.md)). Every milestone is run with `./scripts/check.sh --short` until
the last, and a milestone that changes how an npc moves is also compared with `-random` and
`-crowd` runs of `cmd/simulate` before and after, which must not change while no npc has a
routine ([navigation.md](../../docs/explanation/navigation.md)).

1. **The world has a clock.** `world/clock.go`: `World.Clock() int64` in game milliseconds, and
   `ClockSystem`, added first in `systems.Add` (`world/systems/systems.go`) so that every system
   of an update reads one time. It counts what it is handed, and nothing else. The console gets
   `clock [ms]`: asks the time, and with a number (cheats) sets it
   (`debug/command_table.go`; the setter is a function of `world/setup.go`, like `Give`). A
   test in `world` holds that after n steps of `constants.StepMs` the clock is n steps, that two
   worlds stepped the same agree, and that a shorter `elapsedMs` (the menu slowdown) counts less.
   Checked: the test, and `-random 20 -crowd 12` text unchanged.

2. **A routine is data, and the world can say where a body should be.** `world/routine.go`:
   `Stop` (`Name`, `Tile maps.Tile`, `Action` and `Thing` kind, `DwellMs`), `Routine` (`Role`,
   `Stops`; the period is the sum of the dwells), `RoutineComponent` on the body (`OffsetMs`, and
   the cached index and next boundary so the work per update is a comparison), and `World`
   keeps the routines of the level in the order they were added (`AddRoutine`, like
   `AddLocker`), at most one for a role. `Expectation` as above. `Role` gains
   `RoleFreightHandler` after `RoleScientist` (so the scientist's value is unchanged), `Roles()`
   lists it, and `Role.Where()` is replaced by the routine's own words: `RoleListing` prints each
   role's stops by name and when, which a terminal shows, and says "anywhere" for a role with
   no routine, as it does for the scientist. `npc.Spawn` gains `Role` and `OffsetMs`;
   `npc.Create` gives the badge of the role (`GiveBadge`) and the component if the world has a
   routine for it. `level.Level` gains `Routines []world.Routine`; `PlaceBase` adds them to the
   world and `Populate` says of a stop on a tile with no floor, or one that no walk reaches
   (`Mesh.ClosestPoint` and a plan from the others), as it does of a loose vent. Pure tests: the
   expected stop at the start, in the middle, at the boundary, and across the wrap of the loop;
   an offset shifts it; a role with no routine has none; a stop on a wall tile is a problem of
   the level. Checked: those tests; the mesh hashes (`level/mesh_golden_test.go`) unchanged.

3. **One role, two standing stops, that the simulator runs.** `npc/routine_system.go`:
   `npc.NewRoutineSystem`, added in `systems.Add` after the infection system and before
   `npc.NewMovementSystem`, so that a `Target` set in an update is walked in it. Each update it
   visits `NpcCollection` in the order of the collection (checked against the
   `simulation_determinism` rules: the order is by id, and if `Entities()` is not, the system
   sorts) and for each npc with a routine does nothing unless the clock has passed the next
   boundary of its loop; then it sets `Target` to the middle of the new stop's tile, as
   `SendTo` does, and records what it set (`issued`, as `Work.anchor` does) so it can tell
   later that someone else sent the npc. A stop where an npc does not arrive in its dwell is
   left at its end: the npc is late, and is walked to the next. Numbers are a new group of
   `world.Tuning`, `Routines` (`world/routine_tuning.go`, like `npc_tuning.go`): `AtStopRadius`,
   how near the middle of a stop counts as at it, and `CheckMs`, how often an npc that is
   standing off its stop is sent back (the displaced npc of milestone 5). Simulator:
   `Scenario.Base` gains `Routines`, `laidOver` and `placesBase` gain `Routines`, `Lockers` and
   `Terminals` (which they lacked), `Actor` gains `Role` and `OffsetMs`, `Track` measures for a
   body with a routine the time it spent within `AtStopRadius` of its expected stop and how late
   it came to each, `report` prints a `routine` line, and `simulation.RoutineScenarios` are run
   by `cmd/simulate -routine` (an error with `-map`, `-breach`, `-poison`, `-infect`, and
   `-air-lock`, as those are with each other): a handler between two rooms of the test map;
   the same handler with an offset so two arrive at different times; and a stop that cannot be
   reached. Checked: the scenario prints the handler at stop 1, then 2, then 1 again, each
   within the dwell of its time, and `TestRoutineScenariosAreDeterministic` runs it twice and
   compares the text; a run without `-routine` prints what it always did.

4. **A stop can be worked at.** A stop with an `Action` and a `Thing` makes the routine system
   call `npc.Tell` instead of setting `Target` itself, and read `Work.State` (`WorkDone`,
   `WorkRefused`) for what became of it, which it keeps for the length of the dwell and does
   not repeat. The handler's loop becomes three stops of two places: take the case out at the
   receiving locker (`ActionRetrieve`), stand at the rover bay, and put it in at the locker
   (`ActionStow`), with the case in the handler's `Carries` (`npc.Spawn`). `Thing` is resolved
   to an `Interactable` once when the stop begins (`world.InteractableInReach` at the middle of
   the tile; at most one lookup per stop change, not per update), and not found is a problem of
   the level. Checked: a scenario with a locker (the placing of milestone 3) where the
   case is in the locker at the start of the run, in the handler's inventory (`world.LockerHolds`
   empty) in the middle, and back in the locker at the end of the loop; and the same with a
   second handler who finds the locker empty and is `WorkRefused`, which must not stall
   its loop. The `what` command names a case that is in a locker already.

5. **A routine yields, and comes back.** The routine system acts on an npc only when nothing
   else has a claim on it, in this order: it has fallen (`World.Fallen`): nothing; its routine
   is suspended (`SuspendRoutine`, the hook of the plans beside this one): nothing; it has a
   `Target` that the routine did not issue (a click, `npc.SendTo`, a test), or a `Work` that
   it did not start: the routine yields, and counts `Tuning.Routines.ResumeMs` from the moment
   the npc has no `Target` again; otherwise it is the routine's. A body the player leaves
   (`onPossessed` resets its path, so `Target` is nil) goes to where the loop is now, which is
   how "a body the player leaves behind goes back to its routine" is true. An npc that is
   standing off its stop and not walking (pushed, carried out by a burst, or having given up a
   target it could not reach) is sent back at most every `CheckMs`. Whether a click still sends
   uninfected humans is [open question 3](#open-questions-for-the-owner): the milestone follows
   the owner's answer, and until it is answered `SendTo` is unchanged. Checked, each as a test of
   `world/systems` on the real update (`systems_test`, `worldtest.Scene`, as `work_test.go` is):
   a click mid-stop sends the npc away and, after it has arrived and `ResumeMs`, it is walking to
   the stop that the clock now says; `Possess` out of a handler with a routine leaves a body
   that walks back; a fallen handler is not walked; a suspended handler stays put for the
   suspension and walks back after it; an npc that is blocked behind another does not lose its
   place in the loop, only time at it. And a scenario in which a carrier takes control of
   a handler's host and leaves it again, in the simulator's `-infect` shape.

6. **A player can read it.** The terminal's `RoleListing` lines say, for each role with a
   routine, the stops by name and how long each is (`Freight handler: 1 in the base: stores
   20 s, the bay 20 s, stores 20 s`), and for the one the player holds, which is of a role, the
   line says where its loop is now and for how long (`now: the bay, 12 s more`):
   `render/terminal_hud_render_system.go` already draws what the listing returns. The `what`
   command (`debug/what_command.go`) names the role and the expected stop of the scientist at
   the mouse; a new `routine` command (asks only; no cheats) says of that scientist where it
   is in its loop, whether it is suspended, and whether it yielded to an order; `npc [infected]`
   gains a role (`npc handler`). Checked: tests of `debug` for each, and a screenshot of the
   terminal beside a handler (the `screenshot` skill) read to see that a player is told where the
   loop is now and not only where it goes. **What a player can read here is the interface the
   other plans stand on, so this is where this plan stops being an invisible system.**

7. **The default map has one, and a crowd of them costs little.** `level.Default` gets the
   handler's routine and one handler placed by the locker (`defaultLockers`, the concourse), with
   two more with offsets, so that a player sees them cross over, and a stop at the rover
   bay (`defaultRoverDoors`); the editor is [open question 5](#open-questions-for-the-owner).
   For the crowd, `simulation/scale` gets a routine mode of its workload (stops on tiles of
   several rooms, offsets by the npc's number, npcs of one role in turn) and `cmd/scale
   -routines` selects it, so that the cost is measured at a size and not guessed. The baseline is
   taken first, from `-ladder crowd` without it, and this milestone records it in
   [Discoveries](#discoveries). Checked: with routines on at 768 npcs on 256 rooms, the
   `routines` span of the report (the manager names a system's span by its type) is a small
   fraction of the `npc` movement span and allocates nothing in a step (`allocs/step` of
   the report unchanged from the baseline); `-ladder crowd` with routines shows time stuck and
   blocked count growing no faster than with random targets, since a routine that sends a
   crowd to few places is where lanes and destinations (`npc/destinations.go`,
   `npc/lanes.go`) would show it. The thresholds are the first measured run's, written here
   and held by `cmd/scale`'s test, and a run that exceeds them is a finding and not a pass.
   `./scripts/check.sh` in full, with the fixed scenarios.

8. **Play it once.** With the `screenshot` skill's scripted keys and the console (`on cheats`,
   `npc handler`, `clock`, `routine`), a person plays the loop from the first host: watch a
   handler for one loop, take control of a host with the role, and try to be that person for one
   loop with nothing but the terminal and the others to go by. The questions, and the answers are
   written into [Discoveries](#discoveries): could the player say, without the console, where the
   handler would be in ten seconds? Is a loop of 60 s too long to learn, or too short to watch?
   Does a host left behind walking back look like a human or like a bug? Is the clock's being
   shared between handlers visible as a crowd (all at the bay at once)? The first thing the
   player cannot explain is fixed before another role is added, as
   [goals.md](../goals.md#a-first-shift-to-play-through) says of the first shift.

9. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched (the `Role` comments in `world/badge.go` and `terminal.go` that say routines will give
   the roles places, "Nothing in the world gives an order yet" in `navigation.md`, `Where`),
   and make each say what is now true and nothing of what was or will be.

## Validation

- `./scripts/check.sh` exits 0, including the fixed scenarios, and the mesh hashes are
  unchanged: no milestone moves the mesh.
- A run of `cmd/simulate -random 20 -crowd 12`, and of `-map default`, before the first
  milestone and after the last, prints the same text, since no npc of those has a routine. Only
  `level.Default` (milestone 7) puts handlers in the default map, and the `-map default` text
  then changes by their lines only; that diff is read and written into Discoveries.
- `cmd/simulate -routine` prints a `routine` line for each handler that shows the loop in order
  and on time, twice the same (`TestRoutineScenariosAreDeterministic`).
- `cmd/scale -routines` against its baseline: step time and allocations of the update with
  routines at 768 npcs on 256 rooms, and the stuck time of `-ladder crowd`, are read by the
  `engine-scale` skill, and the thresholds of milestone 7 hold.
- In the game: on the default map a player sees the handler cross to the bay and back; takes
  control of a host; reads the terminal for where the loop is; leaves the host and sees it walk
  back to its place; clicks to send the crowd away and sees it return, if the owner keeps that
  ([open question 3](#open-questions-for-the-owner)).
- What must not change: the frame time of a level with no routine (the cost of a body without
  one is a test of a component that is not there), `-random` and `-crowd` runs, and the order
  entities are made in, which is the order they get ids in (the routine system creates none).

## Open questions for the owner

Each has an answer this plan assumes if the owner does not give another.

1. **What is a routine?** A time-of-day schedule, or a loop? *Recommended:* a loop of stops
   against the world's clock, each npc offset into it, which is both: the clock says where the
   loop is now and the loop repeats, so the schedule has a period of a minute or two in the MVP
   (a "shift" of that length) and a longer one later is a change of numbers. A schedule keyed
   to a time of day with a drawn clock (0600, 1400) is not built: nothing in the game is
   about the hour yet.
2. **What is time?** A shared clock the world counts (`World.Clock`), or a timer each npc keeps?
   *Recommended:* the shared clock. Then "where should this body be" is a pure function of the
   role, the offset, and the clock, which the player's own body can be asked as well as an npc's
   (a per-npc timer would stop when the player held the body and make nothing to act against),
   an npc that is late arrives late and leaves on time (so lateness is visible and is a signal
   the other plans can read), and a body left behind has no state to go stale.
3. **Does the click still send everyone?** `npc.SendTo` sends every npc, infected or not. With
   routines that makes every human walk to where the player clicks, and nobody has a routine
   for a second. *Recommended:* the click orders **infected** npcs only (the fever's hosts, which
   are the bodies it commands, and the first step toward the group of bodies); humans who are
   not infected keep their routines. The cost is a change to a thing the game does today,
   and the click's use as a way to herd a crowd for a test is moved to the console
   (`send`, cheats) and the simulator, which write `Target` directly.
4. **Which role first, and how many stops?** *Recommended:* a freight handler, the role of
   [the first shift](../goals.md#a-first-shift-to-play-through): two places (the receiving locker
   and the rover bay) in three stops (take out, stand, put in), which is more than the "two stops"
   of the goal's MVP by the one stop that carries the case back, so that the locker and
   `npc.Tell` are used by the first role and not only stood beside. Milestone 3 is the
   goal's two stops as they were written, and milestone 4 the third.
5. **Are routines placed in the editor in the MVP?** Goals say a feature with something to place
   gets it in the editor, with a placeholder asset. A routine is a loop of stops with an order, which a
   tile item does not say. *Recommended:* not in the MVP: routines belong to the default level
   and the simulator's scenarios, and a map from the editor has none (its npcs stand, as they do
   today). If the owner wants it, the follow-up is an item kind for a stop with a number, which is a
   plan of its own, since a loop is the thing the editor's problems list (`editor/problems.go`)
   would have to check.
6. **When an npc is late, or pushed off its stop, where does it go?** *Recommended:* to the stop the
   clock says it is in now, never back to the one it missed. A routine that went back for what it
   missed would stand a handler at a stop that is nobody's and drift out of step with the others.
7. **Does a host that the player left behind keep a human's routine?** *Recommended:* yes, with
   nothing else changed in the MVP. It walks the loop as the person did. The plan "An infected
   host left alone grows strange" adds the drift away from it (reading `Expectation`), and this
   plan does not give an infected host its own idea of one.
8. **How does the player read it?** *Recommended:* from the others (they are the loop, in the
   world), from the badge (the role), and from a terminal, which says each role's stops and where the
   loop of the body they hold is now. No clock is drawn on the screen: a clock on the screen would
   say what to do and take the watching out of it, and a player who wants one has `clock` on
   the console. Whether a drawn "now" for the held body belongs to this plan or to `Acting naturally`
   is for that plan to say; this plan only makes the answer available (`world.Expectation`).

## Progress

- [ ] The world has a clock, and the console reads and sets it.
- [ ] A routine is data: roles, stops, `Expectation`, and the level places them.
- [ ] One role, two standing stops, and the simulator's `-routine` scenarios.
- [ ] A stop can be worked at (the locker, by `npc.Tell`).
- [ ] A routine yields to a click, to being left, to a fall, and to a suspension, and comes back.
- [ ] A player can read it: the terminal, `what`, `routine`, `npc handler`.
- [ ] The default map has handlers, and a crowd of them is measured with `cmd/scale -routines`.
- [ ] Played once, and what the player could not explain is fixed.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

What was decided that the plan did not already say, and why, newest last.

- 2026-12-07: The routine's data is per role and per level (`world.Routine`, held by the world
  and found by role), and what an npc holds is its offset. Chosen over a routine on each npc, so
  that the terminal's "where does this role go" cannot disagree with what the npcs of that role
  do, and a new npc of a role is one field and not a list of tiles.
- 2026-12-07: Stops are tiles, and the mesh point is found when the npc walks to one. Chosen over
  points, which a breach that rebuilds the mesh can leave in a wall.
- 2026-12-07: The routine system's claim on an npc is last: a fall, a suspension, and an order
  that it did not give each come before it. The world has no other owner of an npc's `Target`
  today, and another feature that wants one takes it by the same rule, so that none of them needs
  to know of the routine.

## Discoveries

What turned out to be true of the code that the plan did not expect, with what showed it.

- 2026-12-07: `simulation.Scenario.laidOver` and `placesBase` do not copy or count `Lockers`
  or `Terminals`, so a scenario cannot place a locker. Read from `simulation/scenario.go`.
- 2026-12-07: The world has no clock. `grep` of `internal/game/world` for a time that systems
  share finds none; each system counts the `elapsedMs` it is handed.
- 2026-12-07: `npc.SendTo` sends every npc, infected or not. Read from `npc/commands.go`; it is
  why [open question 3](#open-questions-for-the-owner) is asked.

## Where it went in docs

Filled in as the work lands, and finished with it.

- [ ] `docs/explanation/navigation.md`: an npc's routine is what gives it orders, and the order
  in which a routine, a click, a fall, and a suspension claim an npc.
- [ ] `docs/explanation/world.md`: the clock, and its place in the update order; roles that
  have routines; the routine and the expected stop.
- [ ] `docs/explanation/interaction.md`: the terminal lists the stops of each role and where the
  held body's loop is now; the stops that work at a locker.
- [ ] `docs/explanation/profiling.md`: `cmd/simulate -routine` and its `routine` line, `cmd/scale
  -routines`, and the cost of routines at a crowd.
- [ ] `docs/reference/scripts-and-commands.md`: the console's `clock`, `routine`, and `npc
  <role>`, and the flags of `cmd/simulate` and `cmd/scale`.
- [ ] `docs/reference/components-and-entities.md`: the routine component and the roles.
