# Scripted scenes: a scene written as data plays out in the running world

**In progress** (milestones 1 to 3 being built, 2026-12-22). Written ahead at the owner's request (through the supervisor, 2026-12-22), from the code
at `2f073c8`, and not started. It names files and functions that will move before it is built, so it
is read against the code again before its first milestone ([README.md](../README.md)). The owner
answered its eleven open questions on 2026-12-23: the answers are under [Decisions](#decisions), and
the milestones below were changed and put in a new order to match (what moved is under
[Decisions](#decisions) too).

For: *Scripted scenes*, in the table of [goals.md](../goals.md), added there for this plan, since the
work was only asked for: the owner asked for scripted scenes and the foundations they need, and
decided three things, kept here as given:

- Scenes are declarative (the owner then chose Go code, under [Decisions](#decisions)).
- A scene is a set of actions that the normal world treats as inputs: the world plays them out
  naturally, by its own rules, and keeps running.
- Whether the player keeps control depends on the type of the scene.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scene is written once, as a value in Go, and plays in the game, in the simulator, and in tests
alike: when its trigger happens (a new game begins, the player's body enters a room, and later a
scientist is infected, an alarm rings, a body is seen), it picks its cast and hands them its actions
one after another, as orders the world already knows how to carry out, while the world goes on around
them. A cutscene waits until the situation is calm, then takes the player's keys and the camera until
it ends or is skipped from the pause menu; a beat and a prompt leave the player in control, and a
prompt may lock the doors while the tutorial runs. Lines are text. It is seen first in the game as the
Patient Zero opening on *New game*, directly followed by the tutorial, and as a scene that plays when
the player enters a room; later as a guard finding a body and the alarm beat. It is seen in the
simulator (`cmd/simulate -scene`, and the scene lines of its summary), in the console (`scene`), and
in tests. Scenes play on a specific map, the default level, and are not saved.

## Context

Words of this plan's own:

- A **scene** is a named, declarative script: a type, a trigger, a cast, and steps.
- A **step** is one action of a scene (say a line, send an npc somewhere, move the camera, wait) and
  what the scene waits for before the next.
- The **cast** is the bodies a scene acts on, each bound to a name of the scene (`"finder"`,
  `"zero"`) when it starts: by title, by identity, by role and nearness, or by what the trigger was
  about (the npc that raised the alarm, the body that was found).
- An **errand** is an order given to an npc from outside its routine that the routine waits out and
  then picks up at the step it was at. It is new: today an order from outside breaks the routine,
  which starts again from its head.
- The **scene type** says what the player keeps: a **cutscene** takes the keys (but pause, the
  objective, and the console) and may move the camera, and can be skipped; a **beat** leaves the
  player in control and does not move the camera; a **prompt** leaves the player in control, may
  narrow what they can do, and waits on what they do.

What there is today, which the scenes stand on and do not replace:

- **The world's update** is `systems.Add` (`internal/game/world/systems/systems.go`), which the game
  and the simulator both build: the clock first, then physics, then the **controllers** (the
  player's keys in the game, `gameplay.newUpdateSystems`; the scripted actors in the simulator), then
  infection, suspicion, robots, routines, npc movement, and the outcome last. Read
  [world.md](../../docs/explanation/world.md) for the update order.
- **The clock** (`internal/game/world/clock.go`) is the one time a result may depend on. It counts
  less while the radial menu slows the world and not at all under the pause menu
  (`gameplay.Update`), so a scene timed on it slows and stops with the world.
- **Npc orders.** `npc.Tell` and `npc.TellAtSlot` (`internal/game/world/npc/work.go`) send an npc to
  work at a thing (a switch, a locker, a terminal, an alarm, a crate, a rover); `npc.SendTo` and
  `npc.OrderTo` (`commands.go`) set a target point; `world.InterruptRoutine` and `ResumeRoutine`
  (`internal/game/world/routine.go`) hold a routine off for a time. The routine system
  (`npc/routine_system.go`) treats an order it did not give as breaking its loop (`brokenBy`), waits
  `Tuning.Routines.ResumeMs` once the npc has no target, and **resets to the head of the loop**. An
  infected, fallen, or watching npc, and a fleeing robot, is skipped by the routine.
- **Reactions** (`npc/reaction.go`): a wary npc takes the first row of `reactions` it takes (today
  only raising the nearest alarm, by `Tell`), and the alarm is answered by a nearby npc
  (`npc/answer.go`, the `AnswerComponent`). The world announces each on its topics
  (`internal/game/world/world.go`; [events-and-topics.md](../../docs/reference/events-and-topics.md)):
  `NpcWary`, `NpcReacted`, `AlarmRaised`, `AlarmAnswered`, `InfectionStarted`,
  `InfectionCompleted`, `EntityPossessed`, `EntityDied`, `GameWon`, `GameLost`.
- **Rooms.** `World.Rooms.AtPoint` gives the room of a point. Room ids are not stable (a breach
  builds the partition again and ids are not reused), and rooms have no names: a stop of a routine
  names a **tile** (`world.Stop.Tile`) for the same reason, and so does a scene.
- **Who is who.** `world.IdentityComponent` (`identity.go`) holds a name and a title;
  `TitlePatientZero` is the player's first body, and `world.PatientZero` and `TitledName` say it.
  `npc.Spawn.Identity` already says it is "where a scene names its people". The roles are
  `RoleScientist` and `RoleFreightHandler` (`badge.go`): there is no guard, and the found-body scene
  gets a new role for one (see [Decisions](#decisions)).
- **What the world counts.** `World.Hosts` and `World.Outcome` (`objective.go`, `outcome.go`);
  `World.Alarms` (`alarm.go`); `World.Sees` and `ClearBetween` (`sight.go`); `World.Fallen`.
- **The camera** is the client's. `client.CameraDirector` (`internal/game/client/camera_director.go`)
  eases the camera to a point (`LookAt`) and shakes it; `controls.cameraFollowSystem`
  (`controls/camera_follow_system.go`) keeps it on the held body by a spring, and hands it to the
  director for `cameraSwitchMs` after a switch of body. Nothing else moves it.
- **The player's keys** are read by the systems of `internal/game/client/controls`
  (`player_movement_system.go`, `interaction_system.go`, `host_switch_system.go`,
  `inventory_drag_system.go`, `locker_panel_system.go`, `camera_movement_system.go`), and escape, tab,
  and `p` by `gameplay.Update` ([controls.md](../../docs/reference/controls.md)). Space is read by no
  system while playing. The radial menu already stops the player's walking keys while it is open,
  which is the shape a limit takes.
- **Words on the screen.** `render/world_label.go` draws a label over a point of the world
  (`drawWorldLabel`); the objective, inventory, and terminal are drawn in window space by the
  interface systems (`gameplay.newInterfaceSystems`). Nothing draws a line of speech. The timed
  conversation ([timed-conversation.md](./timed-conversation.md)) is a stub that will want one.
- **The simulator** (`cmd/simulate`, `internal/game/world/simulation`) runs `Scenario`s
  (`scenario.go`), written in Go, whose actors follow timed `Input`s (`actor.go`); a scripted body is
  steered as the player is. It prints a `Summary` that runs are compared by, and the `-random` runs
  and the mesh hashes must not change.
- **Saving.** Nothing of a game in progress is saved, and the owner does not want it yet, so no scene
  state is saved. The settings file (`settings.json`, which telemetry mode added) is not used by
  scenes.
- **The objective and outcome.** A scene changes neither: it is presentation and orders, and the game
  is won and lost as it is today.

Read first: [world.md](../../docs/explanation/world.md) (entities, the update order, suspicion),
[navigation.md](../../docs/explanation/navigation.md) (what gives an npc an order),
[client.md](../../docs/explanation/client.md) (controls, the camera, the console, client tests),
[layering.md](../../docs/reference/layering.md), and
[conventions.md](../../docs/reference/conventions.md).

### Where a scene lives

| Piece | Where | Why there |
| ----- | ----- | --------- |
| `world.Scene`, `SceneStep`, `SceneTrigger`, `SceneCast` (the data) | a new file `scene.go` in `internal/game/world` | As `world.Routine` is data in `world` that a level holds and a system of `npc` walks. |
| `World.Scenes` (the state: what is running, its step, its cast, what has played) | the `World` | `package_state`; plain values, so a save can write them later and the client and console can read them. |
| The runner: triggers, cast, steps, skip | a new package `world/scene` (in `internal/game/world`), added by `systems.Add` before the controllers | It gives npc orders, so it imports `npc`, which `world` may not; before the controllers, so the limit on the keys holds in the update it is set. |
| The errand | `npc` (`work.go`, `routine_system.go`) and `world.RoutineComponent` | It is a kind of npc order. |
| The scenes of the default level | `internal/game/world/level`, as `defaultRoutines` | A level is somewhere to play and everything placed in it. Scenes are written against that map's tiles (the owner's decision); the edited map plays none. |
| Lines, camera, limits on the keys, the slow of a prompt, the pause menu's skip | `internal/game/client` (`controls`, `render`, `gameplay`, the pause menu) | They read the world's scene state; the world knows nothing of a window. |

### What a scene looks like

A sketch of the shape, not of the names, which the first milestone settles:

```go
world.Scene{
	Name:    "alarm-beat",
	Type:    world.SceneBeat,
	Trigger: world.SceneTrigger{On: world.OnAlarmRaised},
	Once:    true,
	Cast: []world.SceneCast{
		{Name: "raiser", By: world.CastTriggerBody},
		{Name: "near", By: world.CastNearestOfRole, Role: world.RoleScientist, To: "raiser"},
	},
	Steps: []world.SceneStep{
		{Do: world.DoSay, Who: "raiser", Text: "Something's wrong in here!", Ms: 2500},
		{Do: world.DoFace, Who: "near", At: "raiser", Ms: 1500},
		{Do: world.DoSay, Who: "near", Text: "{raiser}? What is it?", Ms: 2000},
	},
}
```

A step's `Do` is one of: `DoSay` (a line over the speaker, for `Ms` of the clock), `DoErrand` (walk
to a tile or beside a cast member, stand `Ms`), `DoWork` (an errand that is a `Tell` at a thing),
`DoFace` (turn to a cast member or point for `Ms`), `DoHold` (`InterruptRoutine` for `Ms`), `DoCamera`
(a cutscene's camera to a cast member or tile, eased over `Ms`, and held until the next camera step or
the end), `DoPrompt` (a prompt's text in window space), `DoWait` (`Ms`, or until a cast member's
errand is done, or until a trigger), and `DoEnd`. Each waits for the step to be done (`Wait: true`) or
goes straight on. A scene's text says a cast member's name with `{name}`, filled from `TitledName`.

## Plan of work

Each milestone leaves `./scripts/check.sh` passing and the game working. **Milestones 1 to 6 are the
first delivery: the room trigger, the Patient Zero opening on New game, and the tutorial after it.**
No scene plays in the game until milestone 6, and the simulator's default output and `-random` runs
never change, since the simulator plays a scene only when a scenario or a flag asks for it.

*What moved (2026-12-23, after the owner's answers).* The room trigger came out of the triggers
milestone and is now milestone 3, ahead of everything but the runner. The camera, the lines, and the
keys came ahead of the simulator and the console, which are now milestone 7, so the opening can be
seen in the game before it is anywhere else. The example scenes were split: the opening and the
tutorial are milestone 6, and the guard and the alarm beat wait for the other triggers and the new
role (milestones 8 and 9). The clock trigger, the persistence milestone (`scenes_seen` in the
settings file), and the plan to play scenes on editor maps are gone.
New: the calm rule (milestone 2), the skip in the pause menu (milestone 4) and the doors the tutorial locks (revision of 2026-12-24),
and the guard's role (milestone 9).

1. **The errand: an npc does what it is told and goes back to its routine.** `npc.SendOnErrand(ctx,
   npc, point, dwellMs)` and an `Errand` flag on `npc.Work` (for `Tell` as an errand) give an order
   that the routine system waits out instead of breaking on: `RoutineComponent.Errand` holds the loop
   (as `InterruptedMs` does), and when the npc has arrived and stood the dwell, or the order was
   refused, or `Tuning.Routines.GiveUpMs` has passed, the routine goes on **at the step it was at**,
   begun afresh, and not from the head. An npc that becomes wary, watching, infected, or fallen drops
   the errand, as it drops a routine today; a reaction (the alarm) and an answer replace it as they
   replace any order. `brokenBy` is changed so that an errand given during a work step is not taken
   as the step's own work (see [Discoveries](#discoveries)). The console gets `errand <npc> <tile>`.
   Tests (`worldtest`, the default level's freight handler): sent away mid-loop it walks there, stands,
   and comes back to the step it left; made wary on the way it drops it; an errand to a place it
   cannot reach is refused at once and the routine goes on; a click (`OrderTo`) still breaks and
   resets as today. The routine scenarios of the simulator do not change.

2. **The scene runner, headless, with the calm rule.** The data of [What a scene
   looks like](#what-a-scene-looks-like) in `world/scene.go`, `World.AddScene` and the state
   `World.Scenes` (the running scenes, each with its step, the elapsed ms of the step, and its cast as
   entities; the count each scene has played), and the announcements `SceneStarted`, `SceneStepped`,
   `SceneEnded` (with whether it was skipped) and `SceneLine`. A new package `world/scene` holds the
   system, added by `systems.Add` after the interaction cooldown and before the controllers: it starts
   a scene whose trigger has come (in this milestone: a new game, which is the first update of a world
   that was given its scenes to play at the start, and another scene's end), casts it (by title,
   identity, role and nearness, in the order of the collection, so that two worlds built alike cast
   alike; a scene that cannot fill its cast does not start), and runs its steps, giving each action to
   the world as an input: an errand or work through milestone 1, a hold through `InterruptRoutine`, a
   face through the npc's look (`npc/answer.go`), a line as state the world keeps for its `Ms`
   (`World.SceneLines`, text only), and a camera step as state the world keeps and does not act on
   (`World.SceneCamera`). A cast member that falls, is infected (unless cast as a host), or is taken
   by a reaction ends the scene where it is, with what it was told kept: the world goes on. At most
   one cutscene runs at a time; beats and prompts run beside it and each other, but no body is in two
   scenes. `World.SceneAllows(input)` says which of the player's inputs the running scenes leave (all,
   in this milestone, since nothing reads it yet).

   **A cutscene waits for calm.** A cutscene whose trigger has come is *pending* and starts in the
   first update in which `World.Calm()` holds; a beat and a prompt do not wait. A first rule, to be
   tuned (see [Open questions](#open-questions-for-the-owner)): the world is calm when **no npc is
   watching the player's body** (the `Watching` state of `npc`), **no alarm is raised**
   (`World.Alarms`), and **no room is losing air** (a room whose pressure is falling, `rooms.md`).
   `World.Calm()` is a pure function of the world, and a test builds each of the three and holds
   that the cutscene does not start until it ends, then starts at that update. `world/scene` goes on
   the **Packages** and **Deterministic** lines of the world layer
   ([layering.md](../../docs/reference/layering.md)). Tests (`worldtest`): a scene at the start says
   two lines in order at the right times of the clock, sends an npc on an errand and waits for it, and
   ends; a scene whose cast is missing does not start; a cast member that falls ends it; two worlds
   built alike announce the same scenes at the same ms.

3. **The room trigger.** `SceneTrigger.On` gains a body of the cast (by default the player's)
   **entering the room of a tile**, checked each update for the scenes armed with it, by
   `Rooms.AtPoint`, so a breach that rebuilds the rooms is followed. It is the first trigger of the
   world and the only one before milestone 8; the clock trigger is not built (the owner: it waits). A
   trigger's own body and tile are castable (`CastTriggerBody`, `CastTriggerTile`). A scene is `Once`,
   or plays again after a `CooldownMs`, and a trigger that comes while its scene runs is let go. A
   cutscene so triggered waits for calm and starts when it holds, if the body is still in the room
   (an entry that is over by then is not played). Tests: entering the room starts the scene once; a
   `Once` scene plays once for two entries; leaving before calm drops it; a breach between entering
   and its check; and that a world with no scene armed spends nothing on the room check.

4. **Lines on the screen, the player's keys by scene type, the slow of a prompt, and a skip from the
   pause menu.** `render` gets a `SceneLineRenderSystem` in the overlay systems (layer 9) that draws
   each line of `World.SceneLines` over its speaker (`drawWorldLabel`, wrapped, with the speaker's
   name), and a subtitle in window space for a speaker off the screen, and a `ScenePromptRenderSystem`
   in the interface systems for a prompt's text. `World.SceneAllows` now answers by type: a cutscene
   allows none of walking, the radial menu, switching body, the inventory, and the locker panel (the
   body brakes where it stands, as under the radial menu); a beat allows all; a prompt allows all but
   what its scene narrows (`Scene.Allow`). Escape (pause), tab (the objective), `p`, and the console
   are never limited. Each system of `controls` that reads a key asks `SceneAllows` first. **A prompt
   slows the world as the radial menu does:** `World.SceneSlows()` is true while a prompt is shown,
   and `gameplay.Update` counts the clock by `client.InteractionMenuSlowdown` for it as for the
   radial menu (`gameplay.go`), so the same number serves both. **The skip is a pause menu option:**
   while a cutscene runs, the pause menu offers *Skip scene* beside *Resume*; choosing it calls
   `World.SkipScene`, which the runner does in its next update: the lines, the camera, and the waits
   that are left are dropped, and each cast member is given the **last** errand or work that was left
   for it, so the world ends with the intents of the scene and nobody is moved by hand, and the game
   comes back from the pause. Space is not read for a skip, and no hint of a held key shows; the hint
   is `Esc to skip` while a cutscene runs. Skipping a cutscene does not skip a prompt that follows it.
   `controls.md` and the pause menu's page say it. Tests (`clienttest`): in a cutscene the walking keys
   do not move the body and escape still pauses; *Skip scene* ends the cutscene and *Resume* does not;
   a beat leaves every key; a prompt counts the clock slowed and the clock goes at speed once it ends.

5. **The camera of a cutscene.** `cameraFollowSystem` gets a third state beside following and the
   ease after a switch: while `World.SceneCamera` names a target, it hands the camera to the director
   (`LookAt` over the step's `Ms`) and follows the target (a cast member by the spring, a tile held
   still); when the scene lets go, it eases back to the held body over `cameraSwitchMs` and follows
   again, as after a switch. A shake under way is kept. Zoom stays the player's. Tests: the camera
   goes to a cast member and back (`camera_director_test.go`, `camera_spring_test.go` style), a skip
   brings it back at once, and a screenshot of the opening's first shot
   ([screenshot](../../.agents/skills/screenshot/SKILL.md)).

6. **The Patient Zero opening and the tutorial, on New game.** `level.Default` gets `Scenes`, written
   against the tiles and the cast of that map (the owner: scenes play on a specific map; the edited
   map plays none, and the editor gets no tool for scenes); `level.Populate` adds them
   (`World.AddScene`) **only when the game's New game from the main menu asks for them**, so the
   simulator, tests, and every other way of building a world play none unless asked. `LUNAR_FEVER_SCENES=off`
   ([environment-variables.md](../../docs/reference/environment-variables.md)) plays none, for the
   screenshot tool and the owner. Each is tried in the game and, from milestone 7, has a simulator
   scenario:
   - **The Patient Zero opening** (cutscene, on a new game, skippable from the pause menu): the camera
     holds on Patient Zero while a line or two says where they are ("Med bay. Again."), eases to the
     nearest scientist, who is sent on an errand to stand beside Patient Zero and says a line by name
     ("{zero}, you look awful. Get some rest."), and walks back to their routine as the camera returns
     and the keys are given back. About eight seconds; the world runs throughout, so the freight
     handler is somewhere else in the loop when it ends. It waits for calm, which a new game is.
   - **The tutorial** (prompts, **directly after the opening ends or is skipped**, every new game): "Hold
     E near a scientist to infect them", narrowing nothing, narrowing nothing but locking every door from the first prompt
     until the second is done (revision of 2026-12-24; they are given back by `DoUnlockDoors`, or at
     once if the pause menu skips the tutorial), and ended by `InfectionStarted` of the player's body; a second, "Press Q to move into another
     host", ended by `EntityPossessed`. It plays now, with nothing remembering that it has played.
   - **A scene on entering a room** (beat or cutscene, `Once`): the first use of milestone 3 in the
     game, in the room the owner picks (an open question below).

   The first shift to play through ([goals.md](../goals.md#a-first-shift-to-play-through)) wants the
   player to watch one delivery whole before doing anything, which is a cutscene of this kind, and
   is left to that feature.

7. **Scenes in the simulator and the console.** `Scenario.Scenes` plays the scenes given (and
   `Scenario.LevelScenes` the level's, which a scenario of a whole level does not do by default);
   `cmd/simulate -scene <name>` plays one scene of the default level in the scenarios that run it;
   `Scenario.SkipAtMs` skips. The `Summary` gains a line for each scene started and ended, with the ms
   and whether it was skipped, and the scripted actor that plays the player obeys
   `World.SceneAllows` as the keys do. The console gets `scene` (the running scenes, their step and
   cast), `scene list`, `scene play <name>` (cast from what is near the player), and `scene skip`. A
   test of `cmd/simulate` runs a level scenario with a test scene through `-scene` twice and holds
   that the summaries are the same, and that without the flag they are as before.

8. **The other triggers.** `SceneTrigger.On` gains **an infection** started or completed
   (`InfectionStarted`, `InfectionCompleted`, with the infected body for the cast); **an alarm**
   raised or answered (`AlarmRaised`, `AlarmAnswered`, with the raiser or answerer and the alarm's
   tile); **a body seen**: an npc that sees a fallen scientist (`World.Sees` against `World.Fallen`,
   for the scenes armed with it), which becomes the found-body plan's find
   ([a-found-body-unsettles-the-npcs.md](./a-found-body-unsettles-the-npcs.md), milestone 1) if that
   has landed; and **a switch of body** (`EntityPossessed`). The system subscribes in `Init` and keeps
   what it heard until its next update, so a trigger is acted on in order and once. Tests: one for
   each trigger, and a `Once` scene that plays once for two alarms. These are later work: nothing of
   milestones 1 to 7 waits on them. A clock trigger (an absolute time, or a phase of the schedule) is
   not in this plan.

9. **The guard, and the scenes that need the other triggers.** A new role, `RoleGuard` (`badge.go`),
   with a new routine of **rounds** (`defaultRoutines`: stops along the corridors, as the other
   routines are written, walked by the routine system with errands going back to the round at the step
   it was at), a spawn of one or more guards in `level.Default`, and their badge and look. Scenes:
   - **A guard finds a body** (beat, on a body seen): the finder, cast as the nearest guard, stops
     (`DoHold`), faces the body, says a line ("Oh no. Oh no no no."), and is sent on an errand to
     stand over it; the found-body plan's suspicion, if it has landed, and the alarm reaction do
     the rest, since the scene gives no order the world would not.
   - **The alarm beat** (beat, on an alarm raised, once): the raiser shouts a line, and the answerer,
     when the answer starts, says one on the way ("On my way. Stay where you are."). It only speaks:
     the answer is the world's (`npc/answer.go`).

   Tests: a guard walks its rounds for a full loop of the simulator and returns from an errand to the
   round it left; the two scenes start once, by their triggers, and say their lines. The routine and
   suspicion scenarios change only by the guards a level places, which is held by running them on a
   level with none.

10. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
    search `docs`, the skills (`screenshot`, `add-a-system`), `AGENTS.md`, and the comments of the code
    for what this work touched (`Scene`, `errand`, `SceneAllows`, `LUNAR_FEVER_SCENES`, the pause
    menu's skip, the console's `scene` and `errand`, `-scene`, `RoleGuard`), and make each say what is
    now true and nothing of what was or will be. Add a row to `docs/README.md` if a page is new (a new
    page `scenes.md` in `docs/explanation` is likely, linked from `AGENTS.md`'s list only if it fits
    the budget). The checks of `./scripts/harness-lint.sh` hold paths, links, and the reference
    pages; the rest is read. The page can be written at the end of milestone 6 for what has landed.

## Validation

- **Tests** hold each milestone as it says: the errand returns an npc to the step it left; a scene
  runs its steps on the clock, casts the same in two worlds built alike, and ends where a cast member
  is lost; a cutscene waits for calm; each trigger starts its scene once; a cutscene takes the keys
  and gives them back and is skipped from the pause menu; the tutorial locks the doors and a skip gives them back; the camera goes
  and comes back.
- **The simulator:** with no `-scene` and no `Scenes`, every summary, the `-random` runs, and the
  mesh hashes are as they are at `2f073c8`. With `-scene` for each example scene on the default level,
  two runs print the same summary, and the scene lines show it starting and ending at the expected ms.
- **In the game** (with the screenshot tool, and by hand): *New game* from the main menu opens on the
  Patient Zero opening, which can be skipped from the pause menu and gives the keys back with the
  camera on the player; the tutorial prompts follow it directly, keep the doors locked while shown, and end
  on an infection and a switch of body; entering the chosen room plays its scene once. After
  milestones 8 and 9: raising an alarm gives the alarm beat while the player walks on; killing a
  scientist where a guard sees it gives the guard's line. Pausing during a cutscene stops it, and the
  radial menu cannot open in one. A game that is not begun from *New game* plays no scene.
- **What must not change:** the objective and the outcome; the routine and suspicion scenarios; the
  frame time and the step time (a world with no scene armed does no scene work, and `engine-scale`'s
  step time for the largest base is within its noise with the default scenes armed).

## Progress

- [x] 2026-12-22: 1. The errand: an npc does what it is told and goes back to its routine.
  `npc/errand.go` (`SendOnErrand`, `TellOnErrand`, `ErrandOf`), the hold and restart in
  `routine_system.go`, the console's `errand <row> <col> [ms]`, and the tests in
  `systems/errand_test.go` and the console's. navigation.md, world.md, client.md, and
  components-and-entities.md say it.
- [x] 2026-12-22: 2. The scene runner, headless, with the calm rule.
  The scene data and state in `world/scene.go` (`Scene`, `SceneState` on `World.Scenes`,
  `World.Calm`, the four scene topics), the system in `world/scene` (after the interaction
  cooldown, before the controllers), `npc.FaceOnErrand` and `AimErrand`, and the tests in
  `world/scene/system_test.go`. world.md, navigation.md, layering.md, and events-and-topics.md say it.
- [x] 2026-12-22: 3. The room trigger.
  `OnRoomEntered` with `SceneTrigger.Body` and `Tile`, the watches in `SceneState.Rooms`, the
  pending entry's `SceneTriggered`, `CastTriggerBody` and `CastTriggerTile`, and the tests in
  `world/scene/system_test.go`. world.md says it.
- [x] 2026-12-22: 4. Lines on the screen, the player's keys by scene type, the slow of a prompt, and a skip from the pause menu.
  `Scene.Allow`, `SceneLine.Held`, `World.SceneAllows`, `SceneSlows`, `SceneSkippable`, and
  `SkipScene` in `world/scene.go`, the skip in `world/scene/system.go`, the keys in the controls, the
  slow and the pause menu's *Skip scene* in `gameplay.go` and `menu_pause.go`, the drawing in
  `render/scene_line_render_system.go`, and the tests in `world/scene/skip_test.go`,
  `gameplay/scene_test.go`, and `render/scene_line_test.go`. world.md, client.md, and controls.md say it.
- [x] 2026-12-22: 5. The camera of a cutscene.
  The follow system (`controls/camera_follow_system.go`) hands the camera to `World.SceneCamera`
  and back, and the tests are in `gameplay/scene_test.go`. client.md says it.
- [x] 2026-12-22: 6. The Patient Zero opening and the tutorial, on New game.
  The scenes of the default level in `level/default_scenes.go` (the opening, the two tutorial
  prompts, and the ward's beat), `Level.Scenes` and `PlayScenes` in `level/level.go`, the wait
  `Until` a deed of the player and `{name.first}` in `world/scene.go` and `world/scene/system.go`,
  `Screens.NewGame` and `gameplay.New(..., newGame)` with `LUNAR_FEVER_SCENES`, the screenshot
  tool's `-screen newgame`, and the tests in `systems/default_scenes_test.go` and
  `gameplay/scene_test.go`. Seen in the game by screenshot: the opening, the skip, and the first
  prompt. world.md, client.md, environment-variables.md, and screenshot-tool.md say it.
- [ ] 7. Scenes in the simulator and the console.
- [ ] 8. The other triggers.
- [ ] 9. The guard, and the scenes that need the other triggers.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-22: **Scenes are written in Go, as values of plain data types** (`world.Scene` and its
  steps), not in data files. The owner left the choice to the plan. Go was chosen because everything
  of a level that is authored by hand is Go today (`level.Default`, `defaultRoutines`, the simulator's
  `Scenario`s), so a scene can name a role, a title, a tile, or a tuning value by its constant and the
  compiler and the linters check it; no file is read where a player runs the game, so nothing is
  shipped, found, or parsed, and a broken scene fails the build and not a launch; and a test builds a
  scene as a literal. A data file was considered, as the tuning file is (`world/tuning`), and would
  let a scene be changed without a build and be made by the editor; since the types are plain data
  (enums, strings, numbers, tiles), a reader of JSON into them can be added when the editor or a
  player needs one, without changing the runner. Confirmed by the owner on 2026-12-23 (below).
- 2026-12-22: **The world keeps the state of a scene, and the runner is a system in the world layer.**
  Scenes run headless, in the simulator and in tests, and are deterministic; so the camera and the
  lines are state the world keeps and the client reads, and the world never touches a camera or a
  key. Considered: a runner in the client, which the simulator could not run.
- 2026-12-22: **A scene's npc actions are errands, which go back to the routine at the step it was
  at**, and not orders that break the routine and reset it to its head. The owner asked for an action
  that does not break the routine. The reset stays for the click and the answer, which are not part
  of the day of the npc.
- 2026-12-22: **The world is not paused by any scene.** A cutscene takes the keys and the camera, and
  the world goes on (the owner's decision that the world keeps running). The pause menu stops a scene
  as it stops the world, since the scene runs on the clock.
- 2026-12-22: **A skip gives each cast member the last order left for it** and drops the rest, so the
  world after a skip has what the scene meant to set going and nobody is moved by hand. Considered:
  dropping every order (an npc then stands where the skip found it, mid-errand) and teleporting each
  to where the scene would leave it (which is not an input the world plays out).
- 2026-12-22: **The simulator plays a scene only when asked**, so the summaries that runs are compared
  by do not change when the default level gains scenes.

The owner answered the eleven open questions the draft ended with on 2026-12-23. Their words are
quoted, and what each changed in the plan follows:

- 2026-12-23: **Scenes are Go code, not data files.** *"Scenes are Go code, not data files."* The
  recommendation stands; no reader of JSON is planned.
- 2026-12-23: **Scenes play on a specific map, and the editor gets no scene tool yet.** *"Scenes play
  on a specific map, most likely; the editor tool is not wanted yet."* The scenes are written against
  `level.Default`, and `level.Edited` plays none (milestone 6); the draft's wish to write against
  cast and triggers rather than tiles, so that an edited map plays them, is dropped.
- 2026-12-23: **The first trigger is entering a particular room; the clock trigger waits, and the other
  triggers are later work.** *"The first trigger is entering a particular room; the clock trigger waits,
  and the other triggers stay as later work."* The room trigger is milestone 3; infection, alarm, body
  seen, and switch of body are milestone 8, after the first delivery; the clock trigger is not in the
  plan.
- 2026-12-23: **The Patient Zero opening plays on New game from the main menu, and it is skippable.**
  *"The Patient Zero opening plays on New game from the main menu, and it is skippable."* Only that
  way of starting a world is given the scenes (milestone 6).
- 2026-12-23: **The tutorial plays right now, directly after the opening.** *"The tutorial plays right
  now, directly after the Patient Zero opening."* Every new game, with no memory of having played;
  so the settings-file milestone (`scenes_seen`, *Show tutorial again*) is dropped.
- 2026-12-23: **A cutscene waits until the situation is not chaotic, and starts then.** *"A cutscene
  waits until the situation is not chaotic, and starts then."* Made testable as `World.Calm()` (milestone
  2): **calm when no npc is watching the player's body, no alarm is raised, and no room is losing air.**
  The rule is a first one, to be tuned; a beat and a prompt do not wait.
- 2026-12-23: **Skip is a pause menu option: skip or resume, not holding space.** *"Skip is a pause menu
  option: skip or resume, not holding space."* Space is not read; the pause menu shows *Skip scene*
  while a cutscene runs (milestone 4). A skip skips the whole cutscene, not a line.
- 2026-12-23 (withdrawn 2026-12-24, see the progress notes): **A prompt slows the world, as the radial menu does.** *"A prompt slows the world, as
  the radial menu does."* It counts the clock by `client.InteractionMenuSlowdown` while it is shown
  (milestone 4). A cutscene and a beat do not slow it.
- 2026-12-23: **Lines are text only for now.** *"Lines are text only for now; sound and other features
  are later."* No sound, and no suspicion from a line heard: not in the plan.
- 2026-12-23: **The guard of the found-body scene is a new role, with new routines (rounds).** *"The
  guard of the found-body scene is a new role, with new routines (rounds)."* `RoleGuard` and a round
  are milestone 9, so the found-body scene comes after the first delivery.
- 2026-12-23: **Saving a game in progress is not wanted yet, so scene state is not saved.** *"Saving a
  game in progress is not wanted yet, so scene state is not saved."* The plain-values test of the
  scene state is dropped with the persistence milestone.
- 2026-12-22 (milestone 1): **The errand lives on the `PathfindingComponent` and is kept by the movement
  system; the routine holds only a flag** (`RoutineComponent.Errand`). The plan put it on the
  `RoutineComponent`, but scientists of the scientist's role have no routine component, and the
  opening sends the nearest scientist on one; so the errand is an npc order beside `Work`, which any
  npc runs, and the routine waits while `path.Errand.Active()` and begins its step afresh
  (`RoutineComponent.Restart`) when it is over. The give-up (`Tuning.Routines.GiveUpMs`) counts the
  walk only, so a long dwell is stood out. An errand given while the loop is broken clears the break:
  it is an order the routine waits out.
- 2026-12-22 (milestone 1): **The console's errand is `errand <row> <col> [ms]`** for the scientist at
  the mouse, as every other command picks its npc, with a dwell of two seconds when no time is given.
- 2026-12-22 (milestone 2): **The calm rule is the plan's three conditions, with no start-anyway
  timeout.** No npc's suspicion is `Watching` with the controlled body as its subject, no alarm is
  `Raised`, and `World.Bursts` is empty (a burst is air leaving a room through a hole or an open door;
  a door's burst ends when the pressures even out). A cutscene in a base that is never calm waits
  indefinitely; a timeout can be added when a level shows the need.
- 2026-12-22 (milestone 2): **A face step is an errand that stands and turns** (`npc.FaceOnErrand`,
  kept pointed at a moving cast member by `AimErrand`), not the answer's look, so the routine waits it
  out as it waits out any errand.
- 2026-12-22 (milestone 2): **A cast member is lost** when it falls, is infected after it was cast,
  reacts (`NpcReacted`), or answers an alarm; an errand of the scene that is dropped breaks it too. A
  member infected before casting may be cast (the opening's Patient Zero is).
- 2026-12-22 (milestone 2): **A scene that follows another starts in the update after the one it
  follows ends**, so the end's handlers have run first. Lines already shown outlive a broken scene and
  run their time out. `World.SceneAllows` allows every input until milestone 4 gives it the types.
- 2026-12-22 (milestone 3): **Entering is crossing in: in the room this update and not in it the
  update before, for the same body.** A body first looked at inside the room (the player who starts
  there) and a body the player switches into inside it have not entered. Each armed scene keeps what
  it saw (`RoomWatch`) on the world with the rest of the scene state, and the room of the tile is
  looked up afresh each update, so a breach is followed; the room tile's being the outside never
  counts as a room.
- 2026-12-22 (milestone 3): **The trigger's body is found as a cast member is** (`SceneTrigger.Body`
  is a `SceneCast`, by default `CastPlayer`), and **the trigger's tile is a cast member that is a
  place** (`CastTriggerTile`): a step may name it as `At` (a face, an errand beside it, the camera),
  and `CastNearestOfRole` may measure from it, but it is no step's `Who`.
- 2026-12-22 (milestone 3): **A pending scene of the room trigger is dropped as soon as its body is out
  of the room**, checked each update while it waits and not only when the world turns calm; a later
  entry triggers it again.
- 2026-12-22 (milestone 3): **The first room-trigger scene is left to milestone 6, in the plan's shape**
  (a `Once` beat or cutscene on entering a room of `level.Default`). Milestone 3 builds and tests the
  trigger on the test map; which room is still the owner's open question below.
- 2026-12-22 (milestone 4): **A prompt lists the inputs it leaves** (`Scene.Allow`; nil leaves all),
  a cutscene takes them all, and a beat none. In a cutscene the player's body brakes and does not
  turn to the mouse, the rover brakes, and the radial menu, a slot panel, and a drag close.
- 2026-12-22 (milestone 4): **A line or prompt with no `Ms` is held until its scene ends**
  (`SceneLine.Held`), so a tutorial prompt stays up until the event its scene waits for.
- 2026-12-22 (milestone 4): **The world slows while a prompt's line is shown**, by the radial menu's
  factor, and not for the whole of a prompt scene. Withdrawn on 2026-12-24 (next entry).
- 2026-12-24: **The tutorial locks the doors instead of slowing the world** (the owner's playtest).
  `World.SceneSlows` and the slow in `gameplay.Update` are gone. `DoLockDoors` and `DoUnlockDoors`
  steps lock every unlocked door and give back those and no others (`SceneState.LockedDoors`); the
  first prompt locks, the second unlocks when the player has switched bodies. A prompt marked
  `Scene.Skippable` (both tutorial prompts) is skipped from the pause menu as a cutscene is: it ends
  `Skipped` with the doors given back, and a scene that follows with `SceneTrigger.UnlessSkipped`
  (the second prompt) does not start. Skipping the opening still plays the tutorial. Escape resumes
  from the pause menu (one update late, so the game does not read the same press and pause again),
  as space does; the feedback box closes the same way.
- 2026-12-22 (milestone 4): **A skip gives each member of the cast the last errand or work of the
  steps it was not yet given**, ends the scene `Skipped`, and drops its lines and camera at once; the
  scenes that follow trigger in the next update as after any end. A line off the screen is a subtitle.
- 2026-12-22 (milestone 5): **The camera of a cutscene is the follow system's third state**, beside
  following and easing after a switch: each camera step is eased to by the director and then
  followed (a body by the spring, a tile held still); the end eases back over the switch's 600 ms,
  and a skip is back at once.
- 2026-12-22 (milestone 6): **Only the main menu's Play plays the scenes of a level**
  (`Screens.NewGame` sets `Level.PlayScenes`). *Play again* from the end menu,
  `LUNAR_FEVER_START=gameplay`, the screenshot tool's `gameplay` screen, the simulator, and tests play
  none, and `LUNAR_FEVER_SCENES=off` turns them off; the screenshot tool's `newgame` screen plays them.
- 2026-12-22 (milestone 6): **A wait can last until a deed of the player** (`SceneStep.Until`:
  `UntilInfects`, the player's body begins an infection; `UntilPossesses`, a host switch), counting
  only what happens after the step is given. The tutorial is two prompt scenes, the second following
  the first, so each held prompt goes when its own scene ends.
- 2026-12-22 (milestone 6): **Text may name a member of the cast by first name** (`{name.first}`).
  The opening's first line is "Operations hub. My head is splitting.", not "Med bay. Again.", because
  the player's body starts in the operations hub.
- 2026-12-22 (milestone 6): **The first scene of the room trigger is the medbay's ward** (tile 31,21,
  rows 28–35, columns 19–23 of the default level): a `Once` beat in which the scientist nearest the
  ward turns to whoever entered and says "Back again, {patient.first}? Sit down, I'll find you a
  bed." The ward was chosen because the opening calls the player unwell, and a beat leaves the keys
  with the player on a room they will walk into early. This answers the open question.
- 2026-12-23: **The milestones were reordered** so that the first six deliver the room trigger, the
  opening, and the tutorial; what moved is written at the head of [Plan of work](#plan-of-work).

## Discoveries

- 2026-12-22: **An order given during a routine's work step is taken as the step's own work.**
  `routineSystem.brokenBy` (`npc/routine_system.go`) does not count an npc as sent elsewhere while
  `path.Work.State` is `WorkWalking`, so a `Tell` from outside while the handler is on its way to the
  locker replaces the step's work and the routine waits on it as if it were its own. Milestone 1 has
  to tell the two apart. Shown by reading `brokenBy` and `work` at `2f073c8`; to be held by a test.
- 2026-12-22: **`npc.Spawn.Identity` already expects scenes** ("where a scene names its people"), so
  a scene that names a member of the crew of a level casts by identity with nothing new on the spawn.

## Where it went in docs

The errand (milestone 1) is in navigation.md, world.md (routines), client.md (the console's
`errand`), and components-and-entities.md. The runner and the calm rule (milestone 2) are in
world.md (*Scenes*, and the update order), navigation.md (the face errand), layering.md
(`world/scene`), and events-and-topics.md (the four scene topics). The room trigger (milestone 3)
is in world.md (*Scenes*). The lines, keys, slow, and skip (milestone 4) are in world.md, client.md,
and controls.md; the cutscene camera (milestone 5) in client.md; the level's scenes, New game, and
`LUNAR_FEVER_SCENES` (milestone 6) in world.md, client.md, environment-variables.md, and
screenshot-tool.md. The boxes below are ticked when the whole of each is in.

- [ ] `scenes.md` in `docs/explanation` (new, with a row in `docs/README.md`): what a scene is, the types,
  triggers, cast, steps, the errand, the calm rule, the skip, the slow of a prompt, the guard's rounds, and why scenes are Go and the world keeps their state.
- [ ] `docs/explanation/world.md`: the scene system in the update order, and the scene state on the
  `World`.
- [ ] `docs/explanation/navigation.md`: the errand among what gives an npc an order, and how it
  returns to the routine.
- [ ] `docs/explanation/client.md`: the lines and the prompt drawn, the keys a scene limits, the
  skip, the camera of a cutscene, and the console's `scene` and `errand`.
- [ ] `docs/reference/controls.md` and the pause menu's page: the pause menu's *Skip scene*, and the keys a cutscene takes.
- [ ] `docs/reference/events-and-topics.md`: `SceneStarted`, `SceneStepped`, `SceneEnded`,
  `SceneLine`, and the runner as a subscriber of the triggers.
- [ ] `docs/reference/components-and-entities.md`: `Errand` of the `RoutineComponent`.
- [ ] `docs/reference/layering.md`: `world/scene` and what it may import.
- [ ] `docs/reference/environment-variables.md` and `docs/reference/scripts-and-commands.md`:
  `LUNAR_FEVER_SCENES`, `cmd/simulate -scene`.

## Open questions for the owner

- The exact rule of calm: are the three conditions (no npc watching the player's body, no alarm, no room losing air) the right ones? Milestone 2 built them with no timeout (see Decisions); tune when the opening plays.
- What are the guard's rounds: which corridors and stops, how many guards, and does a guard also watch for the player's body as a scientist does?
