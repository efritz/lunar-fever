# Acting naturally, and suspicion: an npc that watches a body acting out of place

For: the feature "Acting naturally, and suspicion" in [goals.md](../goals.md). The owner asked
for this plan ahead of the work (2026-12-07), together with a read of the rows that wait for
it: "Suspicion makes infecting harder", "The base answers", "The humans can kill the player's
bodies", and "An infected host left alone grows strange". Those are named below as what this
plan unblocks, and are not built here.

**This is a draft, written ahead** ([README.md](../README.md#what-gets-a-plan)). It names code
as it is on `main` on 2026-12-07, and is read against the code again before its first
milestone. Two other drafts were written at the same time and are not repeated here: the one
for npc routines, which says what a role does through a shift and so what "in role" means, and
the one for space suits, which changes what a body breathes and so what another body can see
and catch. What this plan needs of the first and offers both is under
[What is shared with the other drafts](#what-is-shared-with-the-other-drafts).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scientist who is not infected keeps a suspicion of the body the player controls. It rises
when the npc sees that body do something no scientist does (run, carry a charge, and be seen
infecting), falls when the npc sees nothing wrong, and when it is high the npc stops where it
is and watches the body, turned toward it. The player sees this without a number: a mark above
the npc's head that grows, and an npc that stands and turns. A tester can raise it and read it
from the console, and the simulator runs the same rules without a window, so the same scenario
gives the same suspicions every time.

The smallest version that can be played is **one subject (the body the player controls), two
signals (running, and carrying a charge), a number each npc keeps, a mark that shows it, and a
watch**. It shows whether the mechanic is fun by asking one question of a playtest: does the
player learn to walk past the humans, and can they tell why a human stopped? Nothing in this
plan punishes the player for being seen. That is the row "Suspicion makes infecting harder",
and it is built on what lands here.

## Context

Read first: [AGENTS.md](../../AGENTS.md), [world.md](../../docs/explanation/world.md)
(Infection, The controlled body, The objective, The update), [navigation.md](../../docs/explanation/navigation.md),
[interaction.md](../../docs/explanation/interaction.md), [conventions.md](../../docs/reference/conventions.md)
(Code, Tests), [events and topics](../../docs/reference/events-and-topics.md), and
[the debug overlay and console](../../docs/explanation/client.md#the-debug-overlay).

**How an npc is made and moved today.** An npc is a scientist (`constants.KindScientist`) in
the group `constants.GroupNpc`; `npc.Create` (`internal/game/world/npc/create.go`) makes it
with a `PathfindingComponent`. The npc movement system (`npc/movement_system.go`) runs once
for each npc in `World.NpcCollection` in the order of the collection, and `move` takes an npc
through one update: `chooseDestination`, `chooseGoal`, `planRoute`, then steering
(`npc/npc_update.go`). A fallen scientist is the one early branch in `move` (`layToRest`). An
npc has no purpose of its own: it goes where `npc.SendTo` or `npc.Tell` (`npc/commands.go`,
`npc/work.go`) last told it, and a body the player leaves is reset by `onPossessed`. What it
does about the bodies in its way is its `Behavior` (`npc/behavior.go`, a row of
`traitsByBehavior`). `world` is below `npc` and cannot import it ([layering.md](../../docs/reference/layering.md)),
so whatever the npc movement system reads of suspicion lives in `internal/game/world`.

**Infection, and what it already knows of sight.** `infectionSystem`
(`internal/game/world/infection_system.go`) runs after the controllers and before the npcs. It
looks at the controlled body only (`World.Controlled`), chooses the nearest scientist that
`CanInfect` within `InfectionReach` (96 units), asks `clearBetween` whether a wall, a shut
door, or a fixture stands between the two middles (a `BodyIndex.Query` over the bounds of the
segment, `IntersectsSegment`), and counts `Tuning.Body.InfectionMs` (3000) of the time the
updates are told. `World.Infecting()` says what is under way; `InfectionStarted` and
`InfectionCompleted` announce it. `clearBetween` is where sight starts
([goals.md](../goals.md#what-is-shared)); it is a method of the infection system's own scratch
fields, so milestone 2 lifts it to a form the suspicion system can call.

**Who is the subject.** `World.Controlled()` is the one body with `TagPlayer`. A switch
(`world.Possess`, `EntityPossessed`) moves the tag, so a suspicion that is kept of a body would
stay with the body and not the player. This plan keeps what an npc suspects as *a level that
the npc holds, of whoever is controlled* (decision below): a switch changes the subject and the
levels stay, which is also why a switch is a way to shake a watcher off, and why a body the
player left behind is not itself suspected.

**What a body shows.** Four things are readable of a body today, none of them a role:
its speed (`physics.Body.LinearVelocity`; a walking body settles at two thirds of
`constants.WalkSpeed`, 0.35 units per millisecond, and held left shift scales the direction by
1.5 in `controls/player_movement_system.go`, so it settles at the full `WalkSpeed`); its
inventory (`world/inventory.go`; `ObjectCharge` is carried like any object); where it is
(`Rooms.AtPoint`, and `World.NodeLocked` for doors); and its badge (`RoleOf`,
`HasKeycard`, `world/badge.go`). `RoleOf` answers `RoleScientist` for every npc today: no role
differs from another until routines give some. An infected body is drawn in a green tint
(`client/render/scientist_render_system.go`), which is what the **player** sees; nothing in the
world has an npc read that tint, and this plan keeps it so: a human learns that a body is
infected by seeing it infect, not by its color.

**Determinism and cost.** The world is deterministic (AGENTS.md): no wall clock, no shared
random source, no result that depends on map iteration order. Suspicion has no randomness at
all. It is kept as integers, from the milliseconds each update is told, and walked in the
order of `World.ScientistCollection`. One subject and N observers is O(N) distance checks for
each update, and the costly step (the line through the bodies of the static things) runs only
for an observer within sight range and in front of the subject's view of it; a milestone
measures it on the default level with `engine-scale`.

**Where numbers, states, and commands go.** A number is a field of a group of `world.Tuning`
(`internal/game/world/tuning.go`) in the commit that adds it; a state adds an entry to
`commandTable` (`internal/game/client/debug/command_table.go`) that calls a function of the
world, marked `Changes` ([conventions.md](../../docs/reference/conventions.md#code)); a
component is the struct, the `XComponentType`, and a typed manager that is a field of
`World` (`world.go`); a system is added in one place, `systems.Add`
(`internal/game/world/systems/systems.go`).

**Words of this plan.** *Suspicion* is a number from 0 to 1000 (a thousandth is a "point")
that an npc keeps. *Wary* is suspicion at or above `WaryAt`, which shows a mark. *Watching*
is suspicion at or above `WatchAt` (with a gap to leave it at `CalmAt`, so that it does not
flicker); a watching npc stands still and faces the subject. A *signal* is one reason the
subject raises suspicion, with a rate in points per second. A *witness* is an observer that
can see the subject: within `SightReach`, in front of it (within `SightHalfAngle` of the way it
faces), with no wall between.

## Plan of work

Each milestone leaves `./scripts/check.sh` passing and ends with a check that can fail.

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so
the commit that finishes a milestone also changes every page of `docs` that the milestone
makes untrue. What a page says of work that is not built yet is nothing.

1. **The number, the state, and the console.** Add `SuspicionTuning` as `Tuning.Suspicion` in
   `internal/game/world/tuning.go` (its own file `suspicion_tuning.go`, as `npc_tuning.go` is):
   `WaryAt`, `WatchAt`, `CalmAt` (points), `SightReach` (units), `SightHalfAngle` (radians),
   `RunningSpeed` (units per millisecond, between a walk and a run), `RunningPerSecond`,
   `ChargePerSecond`, and `FallPerSecond` (points per second), each with a comment that gives
   its unit. Add `SuspicionComponent` (a level, in thousandths of a point so that a rate in
   points per second times the milliseconds of an update is exact, and `Watching`, the
   subject, or the zero entity) with its type and a manager on `World`, given to every
   scientist that is not the player's body when it is made (`npc.Create`, `CreatePlayer` for the
   first body gives none; a switch leaves a body that was made as an npc). Add
   `world.Suspicion(ctx, e)`, `world.SetSuspicion(ctx, e, points)` (clamps, refuses an entity
   with no component), and `world.Watching(ctx, e)`. Console: `what` prints the suspicion of the
   scientist at the mouse, and a new entry `suspect <points>` sets it (`Changes`). Checks: a
   test in `internal/game/world` that the component is on a made npc, that `SetSuspicion`
   clamps to 0 and 1000, and that a table of values of `Tuning.Suspicion` is read by
   `get suspicion` and changed by `set` (`debug/tuning_commands_test.go` shows how); the
   test that `help` lists every entry fails until `suspect` has its line. Nothing changes in a
   run, so the simulator's output is the same: `./scripts/check.sh` before and after, and
   `cmd/simulate` `-random 20 -crowd 10` are byte-identical.
2. **Sight, lifted out of infection.** Lift `clearBetween` and `visitBetween` out of
   `infectionSystem` into a `sight` helper of the world (a new `sight.go` in package world) that
   both systems call: `World.Sees(observer, subject)` with the range and the cone of the
   tuning, and the same rule for what blocks (a static body that is not a scientist or an
   object). The infection system keeps its behavior exactly; it calls the helper with no cone
   and its own reach. Checks: every test of `infection_system` and
   `simulation/infection_test.go` passes unchanged (the check that nothing moved), and a new
   table test of `Sees` over a small map: in the open, behind a wall, behind a shut door (not
   behind an open one), behind a fixture, behind a fallen scientist, at the edge of the range,
   and behind the observer's back.
3. **The two signals, and the fall.** Add `suspicionSystem` (a new `suspicion_system.go` in package world),
   added in `systems.Add` after `NewInfectionSystem` and before `npc.NewMovementSystem`, so
   that the npcs see in the same update what the player did. For each uninfected scientist
   that is up and is an npc, in the order of `ScientistCollection`, it asks whether it is a
   witness of the controlled body (`Sees`); a witness gains `RunningPerSecond` while the
   subject's speed is above `RunningSpeed`, and `ChargePerSecond` while the subject carries a
   `ObjectCharge` (a scan of the inventory, at most `InventoryCapacity` (4) items); a body
   that is not witnessed, or is witnessed doing neither, falls at `FallPerSecond`. A
   scientist that is infected, fallen, or the player's has none of it. It keeps no state of its
   own: the levels are on the components. `Watching` is set when the level reaches `WatchAt`
   and cleared when it falls to `CalmAt`. It announces `NpcAlerted{Observer, Subject}` once when
   an npc begins to watch (add the topic to `World`, and to
   [events and topics](../../docs/reference/events-and-topics.md)); nothing subscribes yet but
   milestone 5's test. Checks, in `suspicion_system_test.go` beside it over
   `worldtest.Scene` (advance in whole `constants.StepMs`): a body that walks past a witness
   raises nothing; one that runs raises at `RunningPerSecond` and no faster (the level after
   one second is exact); one that runs behind a wall raises nothing; the level falls to 0 at
   `FallPerSecond` after the subject stops; the same run twice gives the same levels
   (determinism is tested by running twice); a step of 8 ms and a step of 16 ms reach the same
   level at the same time; and a world with no player does no work (the simulator's).
4. **Scenarios in the simulator.** The scripted body of `simulation.Actor` walks at the
   settled walking speed (`walking.SteerBody` with a unit direction). Add `Actor.Run`, which
   steers it with the direction scaled by 1.5 as the shift key does, and
   `Actor.Carries []world.ObjectKind` that puts those objects in its inventory; a `Carrier`
   scripted body is the controlled body, as the infection scenarios already make it. Add
   `SuspicionScenarios()` (`simulation/suspicion.go`) and a flag `-suspicion` of
   `cmd/simulate` beside `-infect`, `-breach`, `-poison`, `-air-lock` (not with `-map`, and
   refused with the others as those are), running on the built-in test map: *walks past*,
   *runs past*, *carries a charge past*, *runs behind a wall*, and *runs past two npcs, one of
   which looks away*. `Result` and the printed summary gain, for each run, each npc's peak
   level and the time it began to watch, if it did. Checks: a test for each scenario that
   holds the peak and the time to watch (a walk stays at 0; a run reaches `WatchAt` after
   `(WatchAt)/RunningPerSecond` seconds, within one step); the scenarios are the same on every
   run and leave the simulation as it was, as `TestInfectionScenariosAreTheSameOnEveryRunAndLeaveTheSimulationAsItWas`
   holds for infection; and the runs without `-suspicion` print what they did before.
5. **A watching npc stops and turns.** In `npc/npc_update.go` `move` (the way `Fallen` is its
   early branch), an npc for which `world.Watching` is set drops its target and waypoints,
   brakes (`walking.BrakeBody`), and turns toward the subject at the steering's maximum turn
   rate; its order is kept in `PathfindingComponent` (`Target` and `Work` are not cleared, only
   not followed) so that it goes on to where it was going once it is calm, and
   `layToRest` is not used since that forgets the order. An npc told to work at a thing
   (`WorkWalking`) pauses it. It does not step aside for askers: a watching npc is a body in the
   way, like any standing one. A watching npc for which the subject is gone (the player
   switched, the subject fell) calms at `FallPerSecond`. Checks, in `npc/watch_test.go`: an
   npc sent across a room stops once its suspicion is set to `WatchAt` (`SetSuspicion`) and
   stands with its orient toward the subject within a turn's tolerance; it goes on to its
   target when set to 0, and arrives; a watching npc that was working at a locker does the
   work when calm; and the `-random 20 -crowd 10` runs, where nobody is suspicious, are
   byte-identical (the movement system's cost with the early test is unchanged:
   `engine-scale` before and after). The movement of one npc through an update is allocation-free
   today; a benchmark holds that this step allocates nothing.
6. **The player can see it, with no number.** A new render system
   `client/render/suspicion_render_system.go` (listed with the other render systems in
   `gameplay.go`), which draws, for each npc at or above `WaryAt`, a mark above its head: a
   ring that fills with the level (the way `beamAt` is a pure function of progress in
   `render/infection_render_system.go`, tested without a window), pale when wary and bright
   when watching, and a short line from the npc along the way it faces when it watches. No
   text, and no mark below `WaryAt`, so a base of calm npcs draws nothing. Placeholder art
   only, as for every new feature. The numbers stay in the debug overlay: a `suspicion` display
   of the overlay (`debug_overlay.go`) draws the level beside each npc, as the npc overlay
   does behaviors. Checks: a table test of the pure function (nothing below `WaryAt`, the
   fill, the two colors); a render-system test over a context that has nothing else (as
   `render/infection_test.go`); the `screenshot` skill, one run, to read: the mark of one npc
   at `suspect 400`, at `suspect 800`, and at 0, and the whole of the default level at rest
   for a mark that should not be there.
7. **A witness of the act.** Infection is the third signal and the one the rows below wait for.
   An observer that is a witness of the controlled body *while `World.Infecting()` is true*,
   and is not the target, gains `InfectingPerSecond` (new tuning). The target is left out: it is being
   infected, and an infected npc is no observer from then on. `NpcAlerted` gains `Cause`
   (`CauseRunning`, `CauseCharge`, `CauseInfecting`), the signal that raised the most in the
   update that crossed `WatchAt`: a later plan (the answer, the spread) asks which. Checks: a
   scenario *infects with a witness* (a carrier that stands beside an npc with a second npc
   three tiles away in the open) whose witness is watching before the infection completes at
   `Tuning.Body.InfectionMs`, and a variant behind a wall in which it is not; and
   the `-infect` scenarios print what they printed before (the signal needs a witness, and
   those have none).
8. **It spreads to the near.** Only a watching npc spreads: each update, an npc that is
   watching raises every uninfected, up, non-watching scientist within `SpreadReach` that can
   see it (`Sees`), by `SpreadPerSecond`, and capped below `WatchAt` by a spread alone (so a
   crowd of suspicious npcs cannot make one another watch with nobody having seen anything;
   the cap is `SpreadCap`). The sum is worked out from the levels at the start of the update
   into a scratch slice and applied after, so that the result does not depend on the order of
   the scientists (and the tie rule is the order of the collection). Coworkers (the same
   `RoleOf`) spread to each other at `CoworkerFactor` times the rate, at a longer reach; that
   is one comparison of roles and has an effect only once routines give two roles, so its
   check uses badges made by `GiveBadge` with a `Role` added in the test. Checks: three npcs
   in a row of which one is made to watch; the near one rises at the rate and not past the
   cap, the far one does not, one behind a wall does not; swapping the order the scientists
   were made in gives the same levels; and a benchmark with 200 npcs of which 10 watch, to
   hold the cost to a number (`engine-scale` reports it; the claim to hold is that the step
   time of a calm crowd does not grow).
9. **A wary npc sees in a wider cone.** *Decided with the owner, 2026-12-09.* An npc at or
   above `WaryAt` is alert, and looks around: it sees within `WarySightHalfAngle` (new tuning,
   about 140 degrees) and not `SightHalfAngle`, in both the sight of the subject and the sight of a
   watcher (milestone 8). It is one choice of the half-angle by the level in the suspicion system,
   and `World.Sees` already takes it. The cost is more `Sees` calls for a wary npc, and the
   cone is not drawn, so the player learns it from the ring (wary sees more). It is built after
   milestone 8 and not with it, so that spread is tuned against one cone first. Checks: a table
   test that a body at 120 degrees to the side is seen by an npc at `WaryAt` and not by one
   below it, that a watcher is seen by a wary npc from that side, and the simulator's
   `walks`, `runs`, `charge`, and `hidden` scenarios do not change (`looks-away` does: the npc turned
   away, wary by spread, catches the run from the side); a debt line says that the cone is not
   shown, which is true now and is struck if the playtest can tell why an npc saw.
10. **Out of role (routines are built: [world.md](../../docs/explanation/world.md#routines)).** The signal the goal is named for: a body
   that is not doing what its role does, or is not where its role goes. `world.Expectation` says what
   the role of a body is doing (the stop its cursor is at, and the one after it), and the freight
   handler is a second role to compare with the scientist; it is written as one
   more row of the table of signals once routines gives two things: what a role is expected to
   be at (a stop and a time) and where it goes, and a badge in the inventory of the body. It
   is listed so that the table of signals in milestone 3 is made a table (a slice of
   `signal` values each with a name, a test `func(ctx, observer, subject) bool`, and a rate),
   and not an `if` for each, and so that the draft for routines can say what it adds. When it
   lands, the rows are: a body whose badge names a role that is not at this place at this
   time, and a body with no badge in a room that needs one. Its checks are a scenario for
   each, written with the roles that routines defines.
11. **Bring the documentation up to date.** Read every page named under *Where it went in
    docs*, and search `docs`, the skills (`engine-scale`, `screenshot`), `AGENTS.md`, and
    the comments of the code for what this work touched (a name, a path, a command, a
    number), and make each say what is now true and nothing of what was or will be.

## Validation

- `./scripts/check.sh` passes at every milestone, and `./scripts/harness-lint.sh --check plans`
  passes for this plan.
- **The simulator.** `./scripts/go.sh run ./cmd/simulate -suspicion` prints, for each of the
  five scenarios of milestone 4 and the witness scenarios of 7, the peak suspicion and the
  time to begin watching. The walk stays at 0. Run twice, it prints the same lines. Without the
  flag, and with `-random 20 -crowd 10`, `-infect`, `-breach`, `-poison`, and `-air-lock`, every
  line is what it was before the plan (compare the printed output of the commit before
  milestone 1 with that of each milestone, run from a second worktree).
- **The console, in the game** (`./scripts/run.sh`, backtick, `on cheats`): `suspect 1000` on an
  npc makes it stop and turn toward the player and show a bright mark; `suspect 0` sends it on;
  `what` on it says its level; `get suspicion` lists the numbers and `set suspicion.<number> n`
  changes one as the game runs. Run in front of an npc with shift held and the mark of that npc
  grows over a few seconds and the npc stops (at the default `RunningPerSecond` of about 250,
  four seconds of running in its sight); release the shift and walk away, and it goes on.
- **The playtest** that this plan exists for: with no console, a player who has never read
  these numbers is asked, after three minutes on the default level with the npcs sent about:
  why did that npc stop? Whether they can answer (it saw me run) is the check on milestone
  6, and the first answer they cannot give is the cue to fix the mark before the next row is
  built. A second run is with two infected bodies, one left in view of an npc (the switch is
  the way to shake a watcher: the levels stay but nothing raises them).
- **What must not change**: the mesh hashes (`navmesh/golden_test.go`,
  `level/mesh_golden_test.go`: nothing here touches the mesh); the `-random` and `-crowd`
  runs, since nobody is suspicious without a player; the frame time of a calm base, which the
  `engine-scale` skill measures at the sizes it does, before milestone 3 and after milestone 8
  (the new system is O(scientists), and the sight query is made only for an observer within
  `SightReach` in front of the subject).

## Progress

- [x] 2026-12-09: The number, the state, and the console.
- [x] 2026-12-09: Sight, lifted out of infection.
- [x] 2026-12-09: The two signals, and the fall.
- [x] 2026-12-09: Scenarios in the simulator.
- [x] 2026-12-09: A watching npc stops and turns.
- [x] 2026-12-09: The player can see it, with no number.
- [x] 2026-12-09: A witness of the act.
- [x] 2026-12-09: It spreads to the near.
- [x] 2026-12-09: A wary npc sees in a wider cone.
- [ ] Out of role (routines are built: `world.Expectation`).
- [x] 2026-12-09: Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07: **Suspicion is held by the observer, of whoever is controlled; it is not a
  property of a body.** Goals says an npc keeps it, and a number on the body would travel with
  the body through a switch, so that the player's trick of becoming another body would be
  shown as a body that is suspected and not a watcher who is. Considered: a level on each
  (observer, subject) pair, which costs memory in the square of the crowd and is what "knows
  this host is infected" will need (the later row keeps a set of known hosts on the observer;
  that is a small set, not a pair of every scientist).
- 2026-12-07: **The MVP subject is the controlled body only.** The infected npcs the player
  left behind act as they did, so there is nothing for an npc to notice of them until "An
  infected host left alone grows strange" gives them something. This also makes the cost
  O(observers) and not O(observers x bodies).
- 2026-12-07: **Integers, in the order of the collection, no random.** The world is
  deterministic (AGENTS.md); a float that is a sum of rates over a variable step is not exact
  between a step of 8 and one of 16 ms, and a thousandth of a point per millisecond is.
- 2026-12-07: **The first reaction is to stop and watch, and nothing else.** An npc that
  runs, calls, or fights on a first sighting would make being seen a punishment before the
  player has learned what is seen. A watcher that stands is also easier to infect (it does not
  walk away): that is a known flaw of this milestone and is not fixed here, since keeping its
  distance is the row "Suspicion makes infecting harder", whose first sentence is the answer to
  it. The playtest of this plan is of whether the player can read what they did, not of
  whether it costs.
- 2026-12-07: **The world's rule for infection stays out of suspicion.** `CanInfect` is not
  changed here, and infection by being near is not read by an npc except as the third signal
  (milestone 7), so that every check of the infection scenarios continues to hold.
- 2026-12-07: **Stealth and force both stay valid.** Nothing here refuses an action to a seen
  body, and the levels fall on their own; the player who does not care loses a few seconds of
  watchers, and the one who cares loses none. The answers of the base (an alarm, a lock, a
  weapon) are what will make force cost something, one of them at a time, so that neither way
  is made the only one that works.
- 2026-12-07: **The humans learn that a body is infected by watching it infect, not by its
  tint.** The green is for the player to read what the world is.

- 2026-12-09: **Spread replaces the fall, and sight comes before spread.** Decided with the owner.
  Each update an npc not watching does one of three things, in this order: it rises from what it
  sees the subject do; else, if it sees a watcher within `SpreadReach`, it rises by
  `SpreadPerSecond` while below `SpreadCap` and holds where it is at or above it, with no fall; else
  it falls. With the fall applied beside spread, a spread under `FallPerSecond` would do
  nothing and the tuning number would not mean what it says. An npc alerted after its own sighting
  and a spread is alerted for the sighting, since spread is not a signal.
- 2026-12-09: **A signal is a function of the subject alone** (`shown(ctx, subject)`), not of
  observer and subject as milestone 10 wrote it, so that the signals are worked out once for
  an update and the look through the walls is made only if one is shown. A signal that needs the
  observer (a body out of place for what *this* npc knows) is added with a second kind of row.
- 2026-12-09: **Running counts for a body that is not at the wheel of the rover and not carried
  by a burst of air** (`World.Swept`), which is the plan's first open question taken at its
  recommended answer. The other open questions were taken at their recommended answers too.

- 2026-12-09: **The ring is the only render test without a window.** The render systems draw
  through a sprite batch that needs a GL context, so the mark is held by tests of its pure parts
  (`suspicionMarkAt`, `arcPoints`) and was read once in the `screenshot` tool: a pale partial ring
  at `suspect 500` (it had fallen to about 420 by the shot), a bright ring with a line along the
  way the npc faces at `suspect 900`, and the npc turned to the player.

## Open questions for the owner

1. **Is "running" a signal that the world can read, or only a speed?** There is no run action:
   shift scales the direction, and the world sees a speed above `RunningSpeed`. A rover drives
   at a higher speed, and a body carried by a burst of air is faster still. *Recommended:* a
   speed above `RunningSpeed` counts only for a body that is on its own feet (not driving, not
   `Swept`), which is one condition in the signal's test, and the later "space suits" draft
   decides whether a sealed suit changes what is seen of speed.
2. **Does every npc see the whole of the room, or only in front of it?** I recommend a cone of
   `SightHalfAngle` of 100 degrees and a reach of 5 tiles, so that standing behind an npc is a
   way to be unseen (stealth is a thing you can do, not a number you wait for), and a base with
   no cone would mean any npc in the room sees the whole of it. The cost is that an npc
   must turn to see, which the routine's walk gives it for free.
3. **What does an npc do about a charge that nobody holds?** An armed charge on the floor, and
   a breach, are things no body does: they are not the subject's signals but the room's. The
   MVP ignores both (a breach is loud enough already: `WallBreached`). *Recommended:* leave
   them to "The base answers", which is where a human reacts to the base and not to a body.
4. **Does a body in a place it may not be count as the second signal at once, using doors?**
   Goals names "a body at the wrong door". Today a door's lock is a state of the door, not of a
   role, and `HasKeycard` is the only check. *Recommended:* wait for the routines draft (what
   room a role goes to) and the badge terminal, and put it in milestone 10, not before.
5. **When an npc is wary, does it say so to the player in any other way than the mark?** Sound
   is cheap (`client/sound/cue_system.go` already subscribes to topics) and a short cue on
   `NpcAlerted` would help a player who is not looking. *Recommended:* no sound in the MVP; add
   the cue after the playtest if players ask where the watcher is, since a sound will also hide
   a mark that is too faint.
6. **May the first playtest be of a watcher that does nothing to the player?** The row
   "Suspicion makes infecting harder" is the cost, and a watcher that stands where it is makes
   infection *easier* in the meantime (see the decisions). *Recommended:* yes, play it so, and
   use the playtest only to ask whether the cause is clear; if the owner would rather a watcher
   that steps back out of `InfectionReach`, that is one more milestone here (a goal for the
   watch, `Target` set to a point out of reach, in `move`), and that row then starts from it.
7. **What is the first number to tune against?** *Recommended:* a calm npc raised to
   `WatchAt` by four seconds of running in its sight, and by a charge carried past in two
   (carrying a charge is rarer than running and says more), falls back in six, so that a
   player who runs across a room in front of one npc is noticed and one who runs through three
   rooms with nobody in view is not. These go in as `DefaultSuspicionTuning` and are changed by
   play, with `set`.
8. **Who owns the table of signals?** It is a slice of values in one file, and the routines
   draft adds its rows (an out-of-role row for each kind of mistake). *Recommended:* this plan
   owns the table and the system, and the routines draft owns the rows that read a routine, so
   the two drafts agree on one function: `func(ctx *World, observer, subject entity.Entity) (points int)`.

## What is shared with the other drafts

**From the routines, which are built** (`world.Expectation`, `world.InterruptRoutine`, and the held body's cursor: [world.md](../../docs/explanation/world.md#routines)), **I needed**, as small as a function the world can call:

- **What the subject's role expects now.** One read-only call, in `internal/game/world`
  (not in `npc`, which `world` cannot import): for a body with a badge, the places and the
  hours of its role, so that "out of place" is `!Expected(role, room, now)`. Without it, this
  plan has only the two signals that need no role.
- **A routine that yields to a watcher.** A watching npc does not follow a stop, and does not
  lose its place in the loop: `world.Watching(ctx, npc)` is true, the routine pauses its clock
  and starts it again when it is false. Where a routine sets a target, it asks first. (The
  stop of an order is the `Target` and `Work` of the `PathfindingComponent`, which milestone 5
  keeps and does not clear.)
- **What the player's body can read of its own routine.** The player is not told what its
  host would do next; they read it from the others and from the badge (the row "A host is
  read from what it carries"). For a playtest of this plan alone, a console line `what` that
  prints the role of the scientist at the mouse is enough.

**I offer the routines draft** `world.Watching`, the `NpcAlerted` topic with a `Cause`, the
table of signals (a row is one function), `Sees` (sight with a cone), and the console
`suspect`. The routines draft can set a routine's own table row (a body at the wrong stop) and
needs nothing in `npc` of this plan except that a watcher is held.

**From the space suits draft I need** nothing to start. The question to settle between the two
is *what a sealed helmet hides*: this plan reads `Infecting` for the third signal, which is
independent of the helmet; whether a sealed host is seen to infect, or may infect at all
through a helmet, is that draft's table (it says infection does not cross the helmet), and
`Infecting` is false when it is refused, so the signal follows. **I offer** that a suit is a
thing carried that a signal can read in the same way as a charge (a body carrying a charge or
in a suit on the airless surface is in a room it is allowed to be in and doing what its role
does): the routine of a surveyor will say whether a suit is out of place, and this plan makes
no rule for it.

**What this unblocks**, and does not build: "Suspicion makes infecting harder" (a watcher keeps
its distance, `CanInfect` asks the observers; the witness of the act tells those near it, which
is `NpcAlerted` with `CauseInfecting` and milestone 8's spread), "The base answers" (an alarm
is a response to an `NpcAlerted` whose `Cause` is not running), "The humans can kill the
player's bodies" (an armed security role turns on a body that a watcher has seen infect),
"An infected host left alone grows strange" (strangeness is a signal for an infected npc as a
subject: a second subject, which is what the one-subject design here is to be widened to), and
"A first shift to play through" (its witness is milestone 7).

## Discoveries

- 2026-12-09: `clearBetween` counted a door that is open as a wall: the door opener turns off its
  collisions (`CollisionsDisabled`) and the body stays static, which the check did not read. Sight
  skips a body with its collisions off, so a body is seen through an open doorway, and infection
  through one as well. The tests of infection and the infection scenarios do not change.
- 2026-12-09: With `cmd/scale -player` (a running player that the npcs see), `suspicionSystem` is 0.001
  to 0.006 ms a step at 16 to 256 rooms, 0.2% to 0.5% of it, and the same without the player: the
  sight query is made for few npcs. Recorded in `explanation/profiling.md`.

## Where it went in docs

- [x] `docs/explanation/world.md`: a section on suspicion (what it is, the signals, the
  system's place in the update, the watch), a line in the order of the update, and the
  decisions that end the page.
- [x] `docs/explanation/navigation.md`: a watching npc stops and turns, and keeps its order.
- [x] `docs/reference/events-and-topics.md`: the `NpcAlerted` topic, with its cause.
- [x] `docs/reference/components-and-entities.md`: the suspicion component.
- [x] `docs/explanation/client.md`: the mark and the `suspicion` display, and the commands
  `suspect` and `what`'s new line, in the debug overlay.
- [x] `docs/reference/scripts-and-commands.md`: the `-suspicion` flag of `cmd/simulate`.
- [x] `docs/explanation/profiling.md`: the cost of the system, as measured at the sizes
  `engine-scale` runs.
