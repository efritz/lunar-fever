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
works at, with `npc.Tell`) for a time, and then the next, round again. A routine has no time of
day in it: an npc takes its next step when the next step is possible, and a step that cannot be
taken yet is waited for or given up, never run late. Routines nest, so that a routine of phases
(day, night) is chosen by the world's clock and each phase holds a loop of its own: that is how
a crowd is coordinated, and how a day and a night are made, with no more than a loop of loops.
Someone who runs the simulator, or watches the default map, sees a freight handler leave the
receiving locker for the rover bay and come back; an npc that is interrupted (a click, a fall,
a suspicion) breaks off its loop for a while and then tries to reset it from its head; and the
player can read, from the terminal and from the world, which step of its loop a body of a role is
at. This is the first thing of "The Thing on a lunar base" that makes the humans' behavior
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
at a thing), and how long it is stood at after arriving. A *routine* is a loop of *steps*, each
a stop or another routine (nested), with no time of its own. A routine that nests others is a
*schedule*: each of its steps is a *phase*, a routine that holds for a span of the world's
clock, and the schedule's own loop is the clock's. The *clock* is the world's count of game
milliseconds, and only a schedule reads it. An npc's *cursor* is which step it is at, in each
level of nesting. An *interrupt* breaks an npc's loop off for a while, and the *reset* that
follows puts its cursor back at the head of the routine that is current. The *expected step* of
a body is the step its cursor is at.

## What it offers the plans drafted beside it

Nothing here decides what is suspicious, what a suit lets a body do, or what a human does
about either; this plan gives them a thing to read and a place to hook in, and the names below
are proposals that they may rename when one lands (each plan updates the others' mentions of
the names in the commit that changes them).

- **`world.Expectation(ctx, body) (Expected, bool)`**: of any scientist with a role that has a
  routine, the player's body included, what it is expected to be doing now. `Expected` holds the
  `Role`, the `Stop` (name, tile and its middle as a point, action), the one after it, and
  `Distance`, how far the body is from the middle of the stop. The cursor of the body the player
  holds advances as the player does the step (it arrives, it works, it stands its dwell), so the
  answer to "what would this person be doing" is the step they are on and not a time.
  `Acting naturally` reads this to say that the controlled body is out of place for the person it
  is, and by how much; `An infected host left alone grows strange` reads it to drift away from
  the stop. It does not say "suspicious": that is the other plan's.
- **`world.InterruptRoutine(ctx, npc, forMs)` and `world.RoutineInterrupted`**: an npc whose
  routine is interrupted is left where it is by the routine system and is not walked anywhere by
  it. When the time is up, or at once on `ResumeRoutine`, the routine resets: the cursor goes to
  the head of the current routine and the npc goes on from there. It is how an npc that is
  suspicious stops and watches, and how an alarm takes over, without the routine system knowing
  of either.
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

2. **A routine is data, and the world can say what a body is at.** `world/routine.go`:
   `Stop` (`Name`, `Tile maps.Tile`, `Action` and `Thing` kind, `DwellMs`), `Step` (a `Stop`, or a
   nested `Routine` with the `SpanMs` of the clock it holds for, which only a phase of a
   schedule has), `Routine` (`Role`, `Steps`; no period), `RoutineComponent` on the body (the
   `Cursor`, one index for each level of nesting, and the time the npc has been at its step), and
   `World` keeps the routines of the level in the order they were added (`AddRoutine`, like
   `AddLocker`), at most one for a role. `Expectation` as above. `Role` gains
   `RoleFreightHandler` after `RoleScientist` (so the scientist's value is unchanged), `Roles()`
   lists it, and `Role.Where()` is replaced by the routine's own words: `RoleListing` prints each
   role's steps by name, which a terminal shows, and says "anywhere" for a role with no routine,
   as it does for the scientist. `npc.Spawn` gains `Role` and `StartStep` (where in the loop it
   begins, so that a crowd of one role is not all at one stop); `npc.Create` gives the badge of
   the role (`GiveBadge`) and the component if the world has a routine for it. `level.Level`
   gains `Routines []world.Routine`; `PlaceBase` adds them to the world and `Populate` says of a
   stop on a tile with no floor, as it does of a loose vent. A stop that no walk reaches is not
   known without the mesh, which the editor's check builds none of: it is given up at run time
   (milestone 3). Pure tests: the cursor at the start, after a step,
   across the wrap of the loop; a nested routine's cursor is two indexes; a role with no routine
   has none; a stop on a wall tile is a problem of the level. Checked: those tests; the mesh
   hashes (`level/mesh_golden_test.go`) unchanged.

3. **One role, two standing stops, that the simulator runs.** `npc/routine_system.go`:
   `npc.NewRoutineSystem`, added in `systems.Add` after the infection system and before
   `npc.NewMovementSystem`, so that a `Target` set in an update is walked in it. Each update it
   visits `NpcCollection` in the order of the collection (checked against the
   `simulation_determinism` rules: the order is by id, and if `Entities()` is not, the system
   sorts) and for each npc with a routine does one thing: a step in progress goes on (it walks
   to the stop, and once within `AtStopRadius` of its middle counts the dwell down); a step that
   is done moves the cursor to the next; a step that is not possible (a stop no walk reaches, a
   refusal) is tried again every `RetryMs` and given up, so the cursor goes on, after
   `GiveUpMs`. An npc is never late: nothing but its own steps move the cursor. When it moves
   to a step, the system sets `Target` to the middle of the new stop's tile, as `SendTo` does,
   and records what it set (`issued`, as `Work.anchor` does) so it can tell later that someone
   else sent the npc. Numbers are a new group of `world.Tuning`, `Routines`
   (`world/routine_tuning.go`, like `npc_tuning.go`): `AtStopRadius`, how near the middle of a
   stop counts as at it, `RetryMs`, and `GiveUpMs`. Simulator: `Scenario.Base` gains `Routines`,
   `laidOver` and `placesBase` gain `Routines`, `Lockers` and `Terminals` (which they lacked),
   `Actor` gains `Role` and `StartStep`, `Track` measures for a body with a routine the steps it
   completed and the time each took, `report` prints a `routine` line, and
   `simulation.RoutineScenarios` are run by `cmd/simulate -routine` (an error with `-map`,
   `-breach`, `-poison`, `-infect`, and `-air-lock`, as those are with each other): a handler
   between two rooms of the test map; the same handler with a start step so two are at different
   stops; and a stop that cannot be reached, which is given up. Checked: the scenario prints the
   handler at stop 1, then 2, then 1 again, and `TestRoutineScenariosAreDeterministic` runs it
   twice and compares the text; a run without `-routine` prints what it always did.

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

5. **A routine is interrupted, and resets.** The routine system acts on an npc only when
   nothing else has a claim on it, in this order: it has fallen (`World.Fallen`): nothing; its
   routine is interrupted (`InterruptRoutine`, the hook of the plans beside this one): nothing;
   it has a `Target` that the routine did not issue (a click, `npc.SendTo`, a test), or a `Work`
   that it did not start: the loop is broken, and `Tuning.Routines.ResumeMs` is counted from the
   moment the npc has no `Target` again; otherwise it is the routine's. When the interruption
   ends, the routine **resets**: the cursor goes to the head of the current routine and the npc
   goes on from there, however far it had got. It does not go back to the step it was at, and
   it is not "late" for any. Which routine an npc resets to, and whether an interruption brings
   an interrupt routine of its own (a persona deciding), is
   [not built](#left-for-later): the reset goes to the head. An npc that is standing off its
   stop and not walking (pushed, carried out by a burst, or having given up a target it could
   not reach) is not interrupted: its step is not done, and the walk starts again by the retry
   rule of milestone 3. A click orders **infected** npcs only (the owner's answer to question 3);
   `SendTo` changes to that in this milestone, and the use of it to herd a crowd for a test moves
   to the console (`send`, cheats) and the simulator, which write `Target` directly. A body the
   player leaves is not given the human's loop: it is given the auto-pilot
   ([question 7](#open-questions-for-the-owner)), a routine of its own, in milestone 6. Checked,
   each as a test of `world/systems` on the real update (`systems_test`, `worldtest.Scene`, as
   `work_test.go` is): a click mid-stop sends an infected npc away and, after it has arrived and
   `ResumeMs`, it is walking to the head of its loop; a click does not send an uninfected one;
   a fallen handler is not walked; an interrupted handler stays put for the interruption and
   resets after it; an npc that is blocked behind another does not skip a step, only takes
   longer at it.

6. **Routines nest, and a body that is left has an auto-pilot.** A schedule is a routine whose
   steps are phases: each holds a routine for `SpanMs` of the clock, and the schedule repeats when
   its phases are done. The routine system finds each npc's current phase from the clock (so that
   a crowd changes phase together, and this is the one use of the clock), and an npc whose phase
   changes is reset to the head of the new phase's routine, as an interrupted npc is. The
   default level gets one only when a role needs it; the milestone is held by a test with a day
   phase and a night phase of two stops each, over a clock set by the console. The **auto-pilot**
   is a routine that any infected body that the player leaves is given (`onPossessed` in
   `npc/movement_system.go`), so that it does not stand where it was left: a placeholder loop
   (a few tiles of the room it is in, in turn) that is a routine like any other, so what a
   body does by itself is changed by changing data. What it should do is
   [question 7](#open-questions-for-the-owner), left open. Checked: the two tests, a scenario of
   `-infect` in which a carrier leaves a host and the host walks, and that a body the player
   holds has no auto-pilot.

7. **A player can read it.** The terminal's `RoleListing` lines say, for each role with a
   routine, the steps by name (`Freight handler: stores, the bay, stores`), and for the one the
   player holds, which is of a role, the line says which step it is at and what is next (`now:
   the bay; then: stores`): `render/terminal_hud_render_system.go` already draws what the
   listing returns. The `what` command (`debug/what_command.go`) names the role and the expected
   step of the scientist at the mouse; a new `routine` command (asks only; no cheats) says of
   that scientist where it is in its loop, whether it is interrupted, and whether it has broken
   off for an order; `npc [infected]` gains a role (`npc handler`). Checked: tests of `debug` for
   each, and a screenshot of the terminal beside a handler (the `screenshot` skill) read to see
   that a player is told where the loop is now and not only where it goes. **What a player can
   read here is the interface the other plans stand on, so this is where this plan stops being an
   invisible system.**

8. **The default map has one, and a crowd of them costs little.** `level.Default` gets the
   handler's routine and one handler placed by the locker (`defaultLockers`, the concourse), with
   two more at other start steps, so that a player sees them cross over, and a stop at the rover
   bay (`defaultRoverDoors`); the editor is [open question 5](#open-questions-for-the-owner).
   For the crowd, `simulation/scale` gets a routine mode of its workload (stops on tiles of
   several rooms, start steps by the npc's number, npcs of one role in turn) and `cmd/scale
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

9. **Play it once.** With the `screenshot` skill's scripted keys and the console (`on cheats`,
   `npc handler`, `clock`, `routine`), a person plays the loop from the first host: watch a
   handler for one loop, take control of a host with the role, and try to be that person for one
   loop with nothing but the terminal and the others to go by. The questions, and the answers are
   written into [Discoveries](#discoveries): could the player say, without the console, where the
   handler would be in ten seconds? Is a loop of 60 s too long to learn, or too short to watch?
   Does a host left behind walking back look like a human or like a bug? Is the clock's being
   shared between handlers visible as a crowd (all at the bay at once)? The first thing the
   player cannot explain is fixed before another role is added, as
   [goals.md](../goals.md#a-first-shift-to-play-through) says of the first shift.

10. **Bring the documentation up to date.** Read every page named under *Where it went in docs*,
   and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work
   touched (the `Role` comments in `world/badge.go` and `terminal.go` that say routines will give
   the roles places, "Nothing in the world gives an order yet" in `navigation.md`, `Where`),
   and make each say what is now true and nothing of what was or will be.

## Validation

- `./scripts/check.sh` exits 0, including the fixed scenarios, and the mesh hashes are
  unchanged: no milestone moves the mesh.
- A run of `cmd/simulate -random 20 -crowd 12`, and of `-map default`, before the first
  milestone and after the last, prints the same text, since no npc of those has a routine. Only
  `level.Default` (milestone 8) puts handlers in the default map, and the `-map default` text
  then changes by their lines only; that diff is read and written into Discoveries.
- `cmd/simulate -routine` prints a `routine` line for each handler that shows the loop in order
  and on time, twice the same (`TestRoutineScenariosAreDeterministic`).
- `cmd/scale -routines` against its baseline: step time and allocations of the update with
  routines at 768 npcs on 256 rooms, and the stuck time of `-ladder crowd`, are read by the
  `engine-scale` skill, and the thresholds of milestone 8 hold.
- In the game: on the default map a player sees the handler cross to the bay and back; takes
  control of a host; reads the terminal for where the loop is; leaves the host and sees it walk
  back to its place; clicks to send the crowd away and sees it return, if the owner keeps that
  ([open question 3](#open-questions-for-the-owner)).
- What must not change: the frame time of a level with no routine (the cost of a body without
  one is a test of a component that is not there), `-random` and `-crowd` runs, and the order
  entities are made in, which is the order they get ids in (the routine system creates none).

## Open questions for the owner

Answered by the owner on 2026-12-09, in the words below, except the seventh, which is open.

1. **What is a routine?** *Answered:* a contextless loop of stops, and routines nest, so that a
   day and a night are made simply: a routine of phases, each a loop. There is no time of day in
   a loop, and no drawn clock.
2. **What is time?** *Answered:* a shared clock the world counts (`World.Clock`). It is good for
   coordinating: a schedule reads it to choose a phase, and nothing else does.
3. **Does the click still send everyone?** *Answered:* no. The click orders infected npcs only,
   and humans keep their routines. The herding of a crowd for a test moves to the console and
   the simulator (milestone 5).
4. **Which role first, and how many stops?** *Answered:* a freight handler, the receiving locker
   and the rover bay in three stops (take out, stand, put in).
5. **Are routines placed in the editor?** *Answered:* no, code only for the time being.
6. **When an npc is late, or pushed off its stop, where does it go?** *Answered:* it is not
   late. A routine is a cycle of action, and the next step is taken when it is possible. There is
   a simple interrupt that breaks the cycle for a while, and then the routine tries to reset
   (milestone 5). Interrupts and the choice of routine are for later
   ([Left for later](#left-for-later)).
7. **Does a host that the player left behind keep a human's routine?** *Answered:* not today.
   It does need some auto-pilot routine, so that it does not just stand there, and what that is
   **is left open**: milestone 6 gives it a placeholder loop that is data like any routine, to
   be changed when the owner comes back to it.
8. **How does the player read it?** *Answered:* from the others, from the badge, and from the
   terminal, for now. No clock is drawn; `clock` is on the console.

## Left for later

*Stated* (the owner, 2026-12-09), and not built by this plan; it is made so that none of it needs
the plan to change shape:

- **An npc may take a different routine, or invoke an interrupt routine, by its persona**: its
  rank, its role, and some random attributes. A routine is data found by role today, with the
  cursor on the body, so that the choice of routine is one more lookup (from the persona) and the
  reset after an interruption can go to the head of a routine that is not the one it left. An
  interrupt routine is a routine (a short loop that an interruption starts, and after which the
  reset follows) and is not a special case of the system.
- **The auto-pilot of a body the player left** (question 7), and what an infected host does
  when left alone, which is "An infected host left alone grows strange".

## Progress

- [x] 2026-12-09: The world has a clock, and the console reads and sets it.
- [x] 2026-12-09: A routine is data: roles, steps, `Expectation`, and the level places them.
- [x] 2026-12-09: One role, two standing stops, and the simulator's `-routine` scenarios.
- [x] 2026-12-09: A stop can be worked at (the locker, by `npc.Tell`).
- [x] 2026-12-09: A routine is interrupted by a click, a fall, or a suspicion, and resets; the click orders infected npcs only.
- [x] 2026-12-09: Routines nest into phases by the clock, and a body that is left has an auto-pilot.
- [x] 2026-12-09: A player can read it: the terminal, `what`, `routine`, `npc handler`. Not looked at in a screenshot.
- [x] 2026-12-09: The default map has handlers, and a crowd of them is measured with `cmd/scale -routines`.
- [ ] Played once, and what the player could not explain is fixed.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-09: **The default map's handlers are two of its concourse npcs, with a role, and the
  routine goes to the hangar and not to a bay.** Added npcs would shift every id and the golden
  hashes with them, and a rover bay is on the surface, where a body with no suit has no air (the
  plan's own note on stops that need a suit). The second handler's behavior is `Reroute` where it was
  `Hold`, since a `Hold` npc does not give way, which a loop through a crowd needs.

- 2026-12-09: **The held body's cursor goes on by standing at the stop, not by doing the step.**
  The routine system has no way to know that the player did the work of a stop, and reading
  every action the player takes would tie it to the interaction system. Standing at the stop for the
  dwell is what a person that was watched would be seen to do; a later feature that wants the work
  read (suspicion's out-of-role) can ask for it.

- 2026-12-09: **The auto-pilot is a routine on the body (`RoutineComponent.Own`), found before the
  routine of its role** (`World.RoutineFor`), so that what a body does by itself is data, and the
  owner's answer to question 7 is a change of what `world.Autopilot` returns. A routine holds
  phases or stops and not both, so that the clock has one meaning at each level.

- 2026-12-09: **`npc.SendTo` is unchanged, and the click calls a new `npc.OrderTo` that sends the
  infected only.** Seventeen tests and the console herd a crowd with `SendTo`, and the click is a
  cheat, which the owner's answer to question 3 changes. The console gets `send` for what the click
  did.

- 2026-12-09: **The routine system leaves infected npcs alone** (and fallen and watching ones). An
  infected npc is one the fever commands, which the click orders, and the auto-pilot of milestone
  6 is what it does with no order, so a human's loop is not run by a body that the player has
  taken or left. Chosen with question 7 left open: when the owner decides what a left body does,
  this is the one condition to change.
- 2026-12-09: A scenario of the simulator may set the tuning of the world it runs on
  (`Scenario.Tune`), which puts it on a world of its own, so that the unreachable-stop scenario
  gives a step up after six seconds and not two minutes.

What was decided that the plan did not already say, and why, newest last.

- 2026-12-07: The routine's data is per role and per level (`world.Routine`, held by the world
  and found by role), and what an npc holds is its cursor. Chosen over a routine on each npc, so
  that the terminal's "where does this role go" cannot disagree with what the npcs of that role
  do, and a new npc of a role is one field and not a list of tiles.
- 2026-12-07: Stops are tiles, and the mesh point is found when the npc walks to one. Chosen over
  points, which a breach that rebuilds the mesh can leave in a wall.
- 2026-12-07: The routine system's claim on an npc is last: a fall, a suspension, and an order
  that it did not give each come before it. The world has no other owner of an npc's `Target`
  today, and another feature that wants one takes it by the same rule, so that none of them needs
  to know of the routine.

- 2026-12-09: **A routine is a cycle with a cursor, and not a function of the clock.** The owner
  said so (questions 1 and 6): an npc takes its next step when it is possible, nothing is late,
  and an interruption is followed by a reset to the head of the loop. This replaces the plan of
  2026-12-07, where "where a body should be" was a pure function of the role, an offset, and the
  clock. The clock is kept, and only a schedule's phases read it. Consequences: `Expectation` is
  the body's current step, which for the body the player holds advances as the player does the
  step; the offset is a start step; a stop that cannot be taken is retried and then given up, and
  does not stall the loop (`RetryMs`, `GiveUpMs`, chosen, and for the owner to change).
- 2026-12-09: **A suspension is an interruption.** `SuspendRoutine` of the draft is
  `InterruptRoutine`, and the resume is the reset of the loop and not a return to where the npc
  left off, so that one rule serves a click, a fall, a suspicion, and an alarm.

## Discoveries

- 2026-12-09: **Two handlers stood at the hangar for the whole of a run.** Played, they never left
  it. A task by kind that found nothing to take was refused with no walk, so a handler with no case
  ran refused steps and the loop's one walk (to the hangar) in place; the other, which had the case,
  stopped 64 units short of the hangar stop (outside `AtStopRadius`, 48) because the first stood on
  it, and waited for `GiveUpMs`. The unit tests had been run with one handler at a time, and the
  default level's test counted steps and not places. Fixed: a task by kind is walked to like any
  stop and told at the place, and an npc settles for where it is after `SettleRetries` sendings with no
  nearer to go. `TestTheHandlersOfTheDefaultLevelGoRoundTheirLoop` now holds that each handler goes
  between the hangar and the concourse again and again.

- 2026-12-09: The routine system allocated once an npc in each update, since `RoleOf` reads the badge
  through `Inventory.Carried()`, which makes a slice. The component holds the role it was made with
  (`RoutineComponent.KnownRole`). Found by `testing.AllocsPerRun` on the system, 12 for 12 npcs.
- 2026-12-09: With every npc of a crowd on one of four routines, the movement system costs a third
  more and allocates five times the bytes ([profiling.md](../../docs/explanation/profiling.md)); the
  routine system is 0.025 ms at 768 npcs. The thresholds of the plan are those: the span of the
  routine system is under 1% of a step and allocates nothing, which `cmd/scale`'s tests hold.

- 2026-12-09: A locker told `Put in` with no object named puts in what the npc picked up last
  (`stowFirst`), which for a handler that carries nothing but its badge is the badge: it was
  stowed, the npc had no role, and the routine system never saw it again. A task by kind
  (`Task.ByKind`) names the object (`TellAtSlot`) and is refused with no walk if there is none.
- 2026-12-09: Two npcs told to work at the same thing can wait out the whole work timeout when the
  second one's nearest thing is a doorway and not the locker (`InteractableInReachOf`, and the
  `work` of the movement system walks to the place again). Not fixed here: a line of the debt, and
  the default map's handlers (milestone 8) are placed so that they do not share a stop at once.

- 2026-12-09: The movement system clears a `Target` only when it ends a walk, so an npc that is
  given a target under its feet keeps it for good. The routine system does not send an npc that is
  within `Steering.ArrivalRadius` of the middle of its stop (`routineSystem.send`), and the
  scenario `routine-loop` begins its handler on its stop to hold that.

- 2026-12-09: Npcs are made (`PlaceOccupants`) before the routines of a level are placed
  (`PlaceBase`), so `npc.Create` cannot look a routine up: an npc of a role other than the
  scientist's holds the component from the start and its routine is found by role when asked for.
  Read from `level.Populate`.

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
