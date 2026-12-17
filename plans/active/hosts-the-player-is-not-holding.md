# Hosts the player is not holding: switched between at a key, stood where left, and stranger the longer they are

**A draft, written ahead at the owner's request (2026-12-16), and not started.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `3bcab9f`. What a host does by itself when left is decided (below, under
Decisions): it stays, and resuming its duties is a later option.

For: two features of [goals.md](../goals.md), *The player controls a group of bodies* and *An
infected host left alone grows strange*, and three lines of [debt.md](../debt.md) about the same
code: *A body the player leaves walks a placeholder auto-pilot* (Mechanics), *A body that the player
leaves is an npc with the behavior `BehaviorReroute` whatever it was* (the end of the Mechanics line
of the switch ring), and *Only the controlled body is a subject* (Suspicion). Each links here.
[A first shift to play through](../goals.md#a-first-shift-to-play-through) waits on milestone 1.
Milestones 1, 2, and 4 touch neither suspicion nor steering and start when someone takes them up;
milestone 3 is built after [the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md) and before
the other plans that add rises of suspicion, since it says what each of them does to `Subject`; and
milestone 5 after its role decision, below
([goals.md](../goals.md#the-order-the-active-plans-are-built-in)).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The player keeps more than one infected body and plays them as a group. A key moves the player
from the body they hold to the next of their hosts, wherever it is, and the body left behind stands
where it was left and does not wander. A host left alone grows strange with time: the longer nobody
attends to it, the further it drifts from a person into a shuffling, staring thing, which the npcs
near it notice and grow suspicious of, and which the player puts right by coming back to it. So
leaving a host somewhere is a choice with a cost. It is seen in the game (the proposed two-body
playtest of goals.md), in world tests, and in `host-*` scenarios of the simulator.

## Context

Read [world.md](../../docs/explanation/world.md) at *The controlled body*, *Suspicion*, and
*Routines*, [client.md](../../docs/explanation/client.md) at the switch ring and the console, and
[controls.md](../../docs/reference/controls.md).

- **Switching** (`internal/game/world/possession.go`). `world.Possess(ctx, from, to)` moves the player
  tag; `CanPossess` asks that `to` is an infected, living scientist and that the player is not
  driving, and **does not ask distance**: the radial menu's *Take control* asks reach
  (`interactable.go`), and the console's `control` does not (`World.Control`, `setup.go`). The
  possession system moves a player whose body falls into the nearest host (`Successor`,
  `possession_system.go`). `EntityPossessed` is announced; the camera, the menu, and the npc movement
  system follow it.
- **The body left behind** (`npc/movement_system.go`, `onPossessed`). It joins the npcs; its
  pathfinding component is reset, or made with `BehaviorReroute` if it had none (the player's first
  body), and it is given the **auto-pilot** (`world.GiveAutopilot`, `routine.go`): a loop between its
  tile and up to three tiles of its room three tiles off, `autopilotDwellMs` (4000) at each, kept as
  `RoutineComponent.Own`. The body entered gives it up (`TakeAutopilot`). Robots keep their sweep as
  `Own` too, so `Own` stays; the auto-pilot is the placeholder the owner left open (2026-12-09).
- **What the client shows**: a ring around every host other than the held one
  (`render/switch_marker_render_system.go`), and a click orders the infected npcs
  (`controls/npc_command_system.go`, `npc.OrderTo`) while the `cheats` display is up. `q` and `r` are
  read by nothing ([controls.md](../../docs/reference/controls.md#playing)).
- **Suspicion** (`suspicion_system.go`): each npc keeps one level, of whoever the player controls
  (`Controlled()`); the signals are of that body only, a watcher's `Subject` is set to it every update,
  and an infected host the player is not holding is suspected of nothing.

Words of this plan: a **host** is an infected scientist that is up; the **held** host is the one the
player controls, and every other is **left**; **attention** is what the player gives a left host (it
is in view, near a held body, worked at, or held), and **strangeness** is a number a left host keeps
that grows without attention and falls with it; a host is **strange** from `StrangeAt`.

## Plan of work

1. **Switch at a key, and the left body stands.** `world.NextHost(ctx, from)` returns the host after
   `from` in the order of the entity ids, wrapping, that `CanPossess` allows, and false when there is
   none. `q` moves the player into it by `Possess` (`controls/host_switch_system.go`, a new system, read
   only while no panel or console holds the keys), and the controls table and
   [controls.md](../../docs/reference/controls.md) gain the line. The body left **stands where it was
   left**: `onPossessed` no longer gives the auto-pilot, and the left body keeps the behavior it had as
   an npc (the pathfinding component it had is reset and kept, and the first body is made with `BehaviorReroute`, the level having no spawn behavior for the player). It still obeys a click, and the
   routine system leaves it alone as it leaves every infected npc. `GiveAutopilot` stays, unused by the
   switch, until milestone 4 decides it. Tests in `possession_test.go` and
   `npc/possession_test.go`: `NextHost` wraps and skips a fallen or uninfected body; two hosts far
   apart switch back and forth by `NextHost` and `Possess` with no walk; the body left stands still for
   ten seconds with no order; a body left keeps `BehaviorHold` if it had it. In the game: the proposed
   playtest of goals.md (infect a second scientist from the menu, leave one at a doorway, cross the room
   with the other, press `q`): the camera goes to the first, which stood where it was left.
2. **A left host keeps its strangeness.** A `StrangeComponent` (`strange.go` of the world: `Level`, in
   thousandths of a point as suspicion is, from 0 to 1000) on each host, and a strangeness system after
   the suspicion system. Each update a left host's level rises by `DriftPerSecond` and falls by the
   largest attention it has: `InViewPerSecond` while a held body sees it (`World.Sees` with
   `Suspicion.SightReach` and the held body's cone, the world's stand-in for the camera, which it does
   not know), `NearPerSecond` while it is within `NearReach` of the held body, and a fall of `WorkedAt`
   points at once when the player chooses anything from its radial menu; the held host is at 0. A group
   `Tuning.Strangeness` (`strange_tuning.go`), all **chosen, not tuned**: `DriftPerSecond` 10 (100
   seconds alone from 0 to 1000), `InViewPerSecond` 20, `NearPerSecond` 50, `NearReach` 3 tiles,
   `WorkedAt` 500, `StrangeAt` 600 (a minute alone). The console's `strange <points>` sets it at the
   mouse (cheats) and `what` says it, by the conventions for a new state
   ([conventions.md](../../docs/reference/conventions.md#code)). Nothing acts on it yet. Tests in
   `strange_test.go`: a host alone reaches `StrangeAt` at 60 s at steps of 8, 16, and 33 ms alike; one in
   view rises by the difference; one held is 0; the menu's fall happens once.
3. **A strange host drifts, and is noticed.** From `StrangeAt` a left host with no order drifts: a
   zombie-like placeholder (`npc/drift.go`, beside `watch.go`) that shuffles at `ShuffleFactor` of a walk
   toward the nearest uninfected scientist it sees, stops `StareReach` short of it, and stands facing it;
   with none in sight it stands and turns slowly. A click still orders it, and an order ends the drift
   until the order is done. The suspicion system gains **subjects** beyond the held body: each strange
   host is one, and an npc that sees one gains `StrangePerSecond` (a signal of the table, `CauseStrange`,
   added to the alarm plan's reportable causes as taken, so a witness may raise the alarm); the signals
   of several subjects seen in one update add, as the signals of one body do today; an npc keeps one
   level as today, and
   `SuspicionComponent.Subject` becomes the body that last raised it, which a watcher watches and backs
   from (`npc/watch.go` reads `Subject` already). **This milestone owns the rule for a rise with no
   body of its own** (spread, a call, a floor, a corpse found, a tell): it leaves `Subject` as it is, or
   sets it to the held body if the npc has none, so that every plan that adds such a rise (the alarm's
   floor, the suspicious plan's call and tell, the found body's find) follows it and writes no rule of
   its own. Chosen: `ShuffleFactor` 0.5, `StareReach` 1.5 tiles,
   `StrangePerSecond` 150 (as out of place). Tests in `npc/drift_test.go` and `suspicion_strange_test.go`:
   a strange host walks to the nearest npc it sees and stops short; an npc that sees it grows wary and
   watches it, not the held body; one that sees the held body run and a strange host at once rises by
   both and watches the last; a host below `StrangeAt` is no subject; an npc raised by spread after it
   watched a strange host keeps that host as its `Subject`, and one with no `Subject` raised by spread
   takes the held body. Simulator: `host-alone` (a carrier
   and a second host left in room B with an npc; after a minute the host drifts toward the npc, which
   watches it) and `host-attended` (the same, with the carrier walking past it every 30 s: it never
   drifts), in a new `HostScenarios`, printed with each host's peak strangeness and each npc's peak
   suspicion and whom it watched.
4. **A left host stays, and the auto-pilot is gone.** The owner decided (2026-12-16) that **Stay is
   the default**: a left host stands where it was left, as in milestone 1, and nothing but an order
   moves it (strangeness drifts it from `StrangeAt`, milestone 3). `Autopilot`, `GiveAutopilot`,
   `TakeAutopilot`, `autopilotReach`, and `autopilotDwellMs` are deleted, `GiveAutopilot` being unused
   since milestone 1, and the `routine` console line no longer says "auto-pilot". Tests in
   `routine_test.go`: a host left stands still, and no component of the auto-pilot is found.
5. **Resume duties, an option the player gives a host.** Planned, after the default stands. The radial
   menu of a host in reach (`interactable.go`) gains *Resume duties* beside the default *Stay*: resume
   puts the host back on the routine of **its own role, the one its spawn gave it** (`RoutineComponent.Own`
   cleared, `Reset` to the first step), so that a host can pass as crew by itself while it drifts, and
   *Stay* takes it off again. It needs: a role to resume (a host of no role offers no *Resume duties*;
   the role is the host's own, kept from its spawn, and not read from the badge it carries, which may be
   another's: milestone 3 of [every-npc-has-a-name-and-a-look.md](./every-npc-has-a-name-and-a-look.md)
   makes a looted badge name a former holder); once *Npcs choose their routine by persona* is built, the
   routine is the one its persona picks; a state on the host saying which it is on, so that the menu
   offers the other and `what` says it, by the conventions for a new state
   ([conventions.md](../../docs/reference/conventions.md#code)); that the routine system, which leaves
   every infected npc alone, runs the routine of a host that resumed; and that a switch to the host
   (`Possess`) takes it off its duties as it takes the body. Strangeness drifts in both, so a host on
   its duties is still a clock. Tests in `routine_test.go`: a host told to resume walks its role's
   first stop; one carrying another role's badge resumes its own role and not the badge's; one told to
   stay stands; a host of no role offers no *Resume duties*. Simulator:
   `host-duties` (a freight handler infected and left on its duties keeps its loop until it is
   strange).
6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   (`Autopilot`, auto-pilot, `GiveAutopilot`, `onPossessed`, `BehaviorReroute` for the left body,
   `Controlled()` in the suspicion system, the numbers), and make each say what is now true and nothing of
   what was or will be. The summary of the game at the top of `goals.md` says that the player switches
   between hosts and that a host left alone grows strange; the two feature lines and the three debt lines
   are deleted, or cut to what is left.

## Validation

- `./scripts/go.sh test ./internal/game/world/...` holds the tests of milestones 1 to 4, and the
  controls-table test holds the new key.
- `./scripts/go.sh run ./cmd/simulate -host` (a new flag for `HostScenarios`, with
  `simulation/host_test.go` holding the same expectations): `host-alone` prints the second host strange
  at 60 s and the npc watching it; `host-attended` prints a peak strangeness below `StrangeAt` and no
  watcher.
- In the game, with `./scripts/run.sh`: the two-body playtest of goals.md, then leave a host in the hub
  for a minute in sight of a scientist and come back: the scientist watches it, and the host stands
  staring. The `screenshot` skill can hold the frames.
- **What must not change**: every scenario with one host (no left host means no strangeness and the same
  subject), the `-random` runs, the mesh hashes and entity ids (components, no entities), and the update
  of the default map within its noise. The `suspicion-*` scenarios keep their records, since their carrier
  is the only host.

## Progress

- [x] 2026-12-17: Switch at a key, and the left body stands.
- [x] 2026-12-17: A left host keeps its strangeness.
- [ ] A strange host drifts, and is noticed.
- [ ] A left host stays, and the auto-pilot is gone.
- [ ] Resume duties, an option the player gives a host.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: The first milestone is the switch at a key, and the left body standing. It is the
  playtest goals.md proposes, needs no new action of the world (`Possess` asks no distance), and
  *A first shift to play through* waits on it. The left body stands rather than walking the auto-pilot
  because the playtest asks the player to know where the other was left.
- 2026-12-16: `q` cycles through the hosts in the order of their ids, and there is no list to choose from.
  Two bodies are played before anything more is wanted (goals.md), and with two a cycle is a toggle. A
  key per host, or a click on a host, is for a larger group.
- 2026-12-16: Attention is measured in the world, from the held body, and not from the camera. The world
  runs without a window, so "in the player's view" is what the held body sees; the camera follows the
  held body, so the two are near enough for an MVP.
- 2026-12-16: Strangeness is a number apart from suspicion, on the host, and is not a level of the
  npcs. It is what the host is; suspicion is what an npc makes of it, through a signal like the others.
- 2026-12-16: A strange host is a subject, and an npc still keeps one level. Keeping a level per subject
  would answer *Only the controlled body is a subject* whole, and costs a map on every npc; one level
  whose `Subject` is the body that last raised it is enough for a watcher to face the right body, and
  [suspicious-npcs-act.md](./suspicious-npcs-act.md) builds its known hosts on these subjects.
- 2026-12-16: **Decided by the owner**: a left host **stays** where it was left, and that is the default.
  *Resume duties* is a planned possibility going forward, as milestone 5, and is not part of the
  default. This answers the debt line of 2026-12-09: the auto-pilot placeholder is deleted in
  milestone 4. Milestones 1 to 3 stand as written: a left body stands, and drifts once strange.
- 2026-12-16: **Decided by the owner**: a host that resumes its duties follows **its own spawn role**,
  not the badge it carries, and later its persona. A badge is loot that names a former holder (the names
  plan), so reading the role from it would have a host with a looted badge walk someone else's routine.
- 2026-12-16: Milestone 3 owns what a rise with no body of its own does to `Subject`, from the review of
  where the active plans meet: four plans add such rises (a floor, a call, a find, a tell) and none said
  which subject it leaves. Leaving it as it is keeps a watcher on the body it was watching.

## Discoveries

Milestone 1: `level.Populate` places the player by a position alone (`Level.Player`), so the level has no
behavior to keep for the first body, and it is made with `BehaviorReroute` when first left; a level that
wants another says it in a later change. To check before milestone 3: whether `npc/watch.go` and the
avoidance treat a watcher's `Subject` that is not the player as they treat the player (they read the
entity, so it appears they do).

### With a generated base

Switching asks no distance and the drift reads only the mesh, the bodies near a host, and `World.Sees`,
so both work on any base. A larger generated base makes strangeness matter more: hosts are left further
apart, and the walk back to one is longer than `StrangeAt` allows, so a player keeps a group close or pays
for it. `DriftPerSecond` is the number a generated difficulty curve would turn
([lore-and-districts-with-a-difficulty-curve.md](./lore-and-districts-with-a-difficulty-curve.md)), and is
in `world.Tuning` so that it can.

### With open debt and other plans

- *The ring around a body the player can switch to … are placeholders* (Mechanics): the ring is how the
  player finds a left host; a strange host may want its own look, which is for the playtest.
- [suspicious-npcs-act.md](./suspicious-npcs-act.md): its last milestone, an npc that turns on a host it
  knows is infected, waits on the subjects of milestone 3 here.
- [the-base-answers-an-alarm.md](./the-base-answers-an-alarm.md): an alarm raised for a strange host is
  answered as any other; the answerer is primed against the held body today, and against the subjects
  once milestone 3 lands, which that plan's draft is read against then. `CauseStrange` is an entry of
  that plan's reportable causes.
- [an-infected-npc-frenzies-before-it-turns.md](./an-infected-npc-frenzies-before-it-turns.md): a body
  that frenzies cannot be entered (`CanPossess`), so `NextHost` and `q` skip it; milestone 1 here is
  built first, and the frenzy's milestone 1 adds the test that `q` skips a frenzying host.

## Where it went in docs

- [ ] `docs/explanation/world.md`: in The controlled body, switching to the next host and that a left body
  stands with its behavior; a section on strangeness (how it rises and falls, the drift, the subjects of
  suspicion); in Routines, what a host does by itself; in Decisions, why a cycle, why attention from the
  held body, and why one level with a subject.
- [ ] `docs/explanation/navigation.md`: the drift as a way an npc is walked, beside watching and fleeing.
- [ ] `docs/explanation/client.md`: the host switch system, the console's `strange`, and what `what` says.
- [ ] `docs/reference/controls.md`: `q`.
- [ ] `docs/reference/components-and-entities.md`: the `StrangeComponent`.
- [ ] `docs/reference/events-and-topics.md`: `CauseStrange` among the causes of `NpcWary`.
- [ ] `docs/reference/scripts-and-commands.md`: `-host` and its scenarios.
