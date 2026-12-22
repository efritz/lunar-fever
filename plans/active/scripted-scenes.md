# Scripted scenes: a scene written as data plays out in the running world

**Draft.** Written ahead at the owner's request (through the supervisor, 2026-12-22), from the code
at `2f073c8`, and not started. It names files and functions that will move before it is built, so it
is read against the code again before its first milestone ([README.md](../README.md)).

For: *Scripted scenes*, in the table of [goals.md](../goals.md), added there for this plan, since the
work was only asked for: the owner asked for scripted scenes and the foundations they need, and
decided four things, kept here as given:

- Scenes are declarative, in data files or in Go code, and the plan recommends one (it recommends Go,
  under [Decisions](#decisions)).
- A scene is a set of actions that the normal world treats as inputs: the world plays them out
  naturally, by its own rules, and keeps running.
- Whether the player keeps control depends on the type of the scene.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A scene is written once, as a value in Go, and plays in the game, in the simulator, and in tests
alike: when its trigger happens (the game begins, the player's body enters a room, a scientist is
infected, an alarm rings, the clock reaches a time), it picks its cast and hands them its actions one
after another, as orders the world already knows how to carry out, while the world goes on around
them. A cutscene takes the player's keys and the camera until it ends or is skipped (hold space); a
beat and a prompt leave the player in control. It is seen in the game (the Patient Zero opening, a
guard finding a body, the alarm beat, a tutorial prompt), in the simulator (`cmd/simulate -scene`, and
the scene lines of its summary), in the console (`scene`), and in tests.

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
  `RoleScientist` and `RoleFreightHandler` (`badge.go`): there is no guard.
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
- **Saving.** Nothing of a game in progress is saved, and no setting is: the telemetry plan
  ([telemetry-mode.md](./telemetry-mode.md), milestone 5) adds the first settings file.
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
| The scenes of the default level | `internal/game/world/level`, as `defaultRoutines` | A level is somewhere to play and everything placed in it. |
| Lines, camera, limits on the keys, skip | `internal/game/client` (`controls`, `render`) | They read the world's scene state; the world knows nothing of a window. |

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

Each milestone leaves `./scripts/check.sh` passing and the game working. No scene plays in the game
until milestone 7, and the simulator's default output and `-random` runs never change, since the
simulator plays a scene only when a scenario or a flag asks for it.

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

2. **The scene runner, headless.** The data of [What a scene looks like](#what-a-scene-looks-like) in
   `world/scene.go`, `World.AddScene` and the state `World.Scenes` (the running scenes, each with its
   step, the elapsed ms of the step, and its cast as entities; the count each scene has played), and
   the announcements `SceneStarted`, `SceneStepped`, `SceneEnded` (with whether it was skipped) and
   `SceneLine`. A new package `world/scene` holds the system, added by `systems.Add` after the
   interaction cooldown and before the controllers: it starts a scene whose trigger has come (in this
   milestone: the start of the world, a time of the clock, and another scene's end), casts it (by
   title, identity, role and nearness, in the order of the collection, so that two worlds built alike
   cast alike; a scene that cannot fill its cast does not start), and runs its steps, giving each
   action to the world as an input: an errand or work through milestone 1, a hold through
   `InterruptRoutine`, a face through the npc's look (`npc/answer.go`), a line as state the world
   keeps for its `Ms` (`World.SceneLines`), and a camera step as state the world keeps and does not act
   on (`World.SceneCamera`). A cast member that falls, is infected (unless cast as a host), or is taken
   by a reaction ends the scene where it is, with what it was told kept: the world goes on. At most one
   cutscene runs at a time; beats and prompts run beside it and each other, but no body is in two
   scenes. `World.SceneAllows(input)` says which of the player's inputs the running scenes leave (all,
   in this milestone, since nothing reads it yet). `world/scene` goes on the **Packages** and
   **Deterministic** lines of the world layer ([layering.md](../../docs/reference/layering.md)).
   Tests (`worldtest`): a scene at the start says two lines in order at the right times of the clock,
   sends an npc on an errand and waits for it, and ends; a scene whose cast is missing does not start;
   a cast member that falls ends it; two worlds built alike announce the same scenes at the same ms.

3. **Triggers from the world.** `SceneTrigger.On` gains: a body of the cast (by default the player's)
   **entering the room of a tile** (checked each update for the scenes armed with it, by
   `Rooms.AtPoint`, so a breach that rebuilds the rooms is followed); **an infection** started or
   completed (`InfectionStarted`, `InfectionCompleted`, with the infected body for the cast); **an
   alarm** raised or answered (`AlarmRaised`, `AlarmAnswered`, with the raiser or answerer and the
   alarm's tile); **a body seen**: an npc that sees a fallen scientist (`World.Sees` against
   `World.Fallen`, for the scenes armed with it), which becomes the found-body plan's find
   ([a-found-body-unsettles-the-npcs.md](./a-found-body-unsettles-the-npcs.md), milestone 1) if that
   has landed; **a switch of body** (`EntityPossessed`); and **a time of the clock** as a phase of the
   schedule as well as an absolute time. A trigger's own body and tile are castable (`CastTriggerBody`,
   `CastTriggerTile`). A scene is `Once`, or plays again after a `CooldownMs`, and a trigger that comes
   while its scene runs is let go. The system subscribes in `Init` and keeps what it heard until its
   next update, so a trigger is acted on in order and once. Tests: one for each trigger, a `Once`
   scene that plays once for two alarms, a breach between entering and its check, and that a world
   with no scene armed spends nothing on the room and sight checks (they are not made).

4. **Scenes in the simulator and the console.** `Scenario.Scenes` plays the scenes given (and
   `Scenario.LevelScenes` the level's, which a scenario of a whole level does not do by default);
   `cmd/simulate -scene <name>` plays one scene of the default level in the scenarios that run it;
   `Scenario.SkipAtMs` skips. The `Summary` gains a line for each scene started and ended, with the ms
   and whether it was skipped, and the scripted actor that plays the player obeys
   `World.SceneAllows` as the keys will. The console gets `scene` (the running scenes, their step and
   cast), `scene list`, `scene play <name>` (cast from what is near the player), and `scene skip`. A
   test of `cmd/simulate` runs a level scenario with a test scene through `-scene` twice and holds
   that the summaries are the same, and that without the flag they are as before.

5. **Lines on the screen, and the player's keys by scene type, with a skip.** `render` gets a
   `SceneLineRenderSystem` in the overlay systems (layer 9) that draws each line of
   `World.SceneLines` over its speaker (`drawWorldLabel`, wrapped, with the speaker's name), and a
   subtitle in window space for a speaker off the screen, and a `ScenePromptRenderSystem` in the
   interface systems for a prompt's text. `World.SceneAllows` now answers by type: a cutscene allows
   none of walking, the radial menu, switching body, the inventory, and the locker panel (the body
   brakes where it stands, as under the radial menu); a beat allows all; a prompt allows all but what
   its scene narrows (`Scene.Allow`). Escape (pause), tab (the objective), `p`, and the console are
   never limited. Each system of `controls` that reads a key asks `SceneAllows` first. Holding space for
   `SkipHoldMs` (about 600 ms, a client number) during a cutscene calls `World.SkipScene`, which the
   runner does in its next update: the lines, the camera, and the waits that are left are dropped, and
   each cast member is given the **last** errand or work that was left for it, so the world ends with
   the intents of the scene and nobody is moved by hand; a hint `hold space to skip` shows while a
   cutscene runs. `controls.md` and the controls table get space. Tests (`clienttest`): in a cutscene
   the walking keys do not move the body and escape still pauses; space held skips and a tap does not;
   a beat leaves every key.

6. **The camera of a cutscene.** `cameraFollowSystem` gets a third state beside following and the
   ease after a switch: while `World.SceneCamera` names a target, it hands the camera to the director
   (`LookAt` over the step's `Ms`) and follows the target (a cast member by the spring, a tile held
   still); when the scene lets go, it eases back to the held body over `cameraSwitchMs` and follows
   again, as after a switch. A shake under way is kept. Zoom stays the player's. Tests: the camera
   goes to a cast member and back (`camera_director_test.go`, `camera_spring_test.go` style), a skip
   brings it back at once, and a screenshot of the opening's first shot
   ([screenshot](../../.agents/skills/screenshot/SKILL.md)).

7. **The example scenes.** `level.Default` and `level.Edited` get `Scenes`, written against their
   cast and triggers and not against the tiles of one map where that can be helped, so a map from the
   editor plays them too; `level.Populate` adds them (`World.AddScene`). `LUNAR_FEVER_SCENES=off`
   ([environment-variables.md](../../docs/reference/environment-variables.md)) plays none, for the
   screenshot tool and the owner. Each is tried in the game and has a simulator scenario:
   - **The Patient Zero opening** (cutscene, at the start): the camera holds on Patient Zero while
     a line or two says where they are ("Med bay. Again."), eases to the nearest scientist, who is sent
     on an errand to stand beside Patient Zero and says a line by name ("{zero}, you look awful. Get
     some rest."), and walks back to their routine as the camera returns and the keys are given back.
     About eight seconds; the world runs throughout, so the freight handler is somewhere else in the
     loop when it ends.
   - **A guard finds a body** (beat, on a body seen): the finder stops (`DoHold`), faces the body,
     says a line ("Oh no. Oh no no no."), and is sent on an errand to stand over it; the found-body
     plan's suspicion, if it has landed, and the alarm reaction do the rest, since the scene gives no
     order the world would not. The guard is any scientist until there is a guard role (an open
     question below).
   - **The alarm beat** (beat, on an alarm raised, once): the raiser shouts a line, and the answerer,
     when the answer starts, says one on the way ("On my way. Stay where you are."). It only speaks:
     the answer is the world's (`npc/answer.go`).
   - **A tutorial prompt** (prompt, at the start after the opening ends, once): "Hold E near a
     scientist to infect them", narrowing nothing, and ended by `InfectionStarted` of the player's
     body; a second, "Press Q to move into another host", ended by `EntityPossessed`.

   The first shift to play through ([goals.md](../goals.md#a-first-shift-to-play-through)) wants the
   player to watch one delivery whole before doing anything, which is a cutscene of this kind, and
   is left to that feature.

8. **What has played outlives the run.** `World.Scenes` holds only plain values (names, step indices,
   ms, entity ids, counts) and gets a `SceneRecord` that says what has played, which the client writes
   to the settings file of [telemetry-mode.md](./telemetry-mode.md) (milestone 5) as `scenes_seen`, so
   that a `Once` scene marked `OncePerPlayer` (the tutorial) is not played to a player who has seen it.
   A menu entry under the pause menu's Controls, *Show tutorial again*, clears it. This milestone
   waits for the settings file and is dropped if the owner answers that the opening and tutorial play
   every game. A whole save of a game in progress is not part of this plan; a test holds that the
   scene state is plain values (no pointer, func, or map) so that a save can write it when there is one.

9. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills (`screenshot`, `add-a-system`), `AGENTS.md`, and the comments of the code
   for what this work touched (`Scene`, `errand`, `SceneAllows`, `LUNAR_FEVER_SCENES`, space, the
   console's `scene` and `errand`, `-scene`), and make each say what is now true and nothing of what
   was or will be. Add a row to `docs/README.md` if a page is new (a new page `scenes.md` in `docs/explanation` is
   likely, linked from `AGENTS.md`'s list only if it fits the budget). The checks of
   `./scripts/harness-lint.sh` hold paths, links, and the reference pages; the rest is read.

## Validation

- **Tests** hold each milestone as it says: the errand returns an npc to the step it left; a scene
  runs its steps on the clock, casts the same in two worlds built alike, and ends where a cast member
  is lost; each trigger starts its scene once; a cutscene takes the keys and gives them back and is
  skipped by a held space; the camera goes and comes back.
- **The simulator:** with no `-scene` and no `Scenes`, every summary, the `-random` runs, and the
  mesh hashes are as they are at `2f073c8`. With `-scene` for each example scene on the default level,
  two runs print the same summary, and the scene lines show it starting and ending at the expected ms.
- **In the game** (with the screenshot tool, and by hand): a new game opens on the Patient Zero
  opening, which can be skipped and gives the keys back with the camera on the player; the tutorial
  prompt follows and ends on an infection; raising an alarm gives the alarm beat while the player
  walks on; killing a scientist where another sees it gives the guard's line. Pausing during a
  cutscene stops it, and the radial menu cannot open in one.
- **What must not change:** the objective and the outcome; the routine and suspicion scenarios; the
  frame time and the step time (a world with no scene armed does no scene work, and `engine-scale`'s
  step time for the largest base is within its noise with the default scenes armed).

## Progress

- [ ] The errand: an npc does what it is told and goes back to its routine.
- [ ] The scene runner, headless.
- [ ] Triggers from the world.
- [ ] Scenes in the simulator and the console.
- [ ] Lines on the screen, and the player's keys by scene type, with a skip.
- [ ] The camera of a cutscene.
- [ ] The example scenes.
- [ ] What has played outlives the run.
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
  player needs one, without changing the runner. Asked of the owner below.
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

## Discoveries

- 2026-12-22: **An order given during a routine's work step is taken as the step's own work.**
  `routineSystem.brokenBy` (`npc/routine_system.go`) does not count an npc as sent elsewhere while
  `path.Work.State` is `WorkWalking`, so a `Tell` from outside while the handler is on its way to the
  locker replaces the step's work and the routine waits on it as if it were its own. Milestone 1 has
  to tell the two apart. Shown by reading `brokenBy` and `work` at `2f073c8`; to be held by a test.
- 2026-12-22: **`npc.Spawn.Identity` already expects scenes** ("where a scene names its people"), so
  a scene that names a member of the crew of a level casts by identity with nothing new on the spawn.

## Where it went in docs

- [ ] `scenes.md` in `docs/explanation` (new, with a row in `docs/README.md`): what a scene is, the types,
  triggers, cast, steps, the errand, the skip, and why scenes are Go and the world keeps their state.
- [ ] `docs/explanation/world.md`: the scene system in the update order, and the scene state on the
  `World`.
- [ ] `docs/explanation/navigation.md`: the errand among what gives an npc an order, and how it
  returns to the routine.
- [ ] `docs/explanation/client.md`: the lines and the prompt drawn, the keys a scene limits, the
  skip, the camera of a cutscene, and the console's `scene` and `errand`.
- [ ] `docs/reference/controls.md`: space held to skip, and the keys a cutscene takes.
- [ ] `docs/reference/events-and-topics.md`: `SceneStarted`, `SceneStepped`, `SceneEnded`,
  `SceneLine`, and the runner as a subscriber of the triggers.
- [ ] `docs/reference/components-and-entities.md`: `Errand` of the `RoutineComponent`.
- [ ] `docs/reference/layering.md`: `world/scene` and what it may import.
- [ ] `docs/reference/environment-variables.md` and `docs/reference/scripts-and-commands.md`:
  `LUNAR_FEVER_SCENES`, `cmd/simulate -scene`.

## Open questions for the owner

- Go code for scenes, as recommended, or data files from the start (for the editor, or for players to write scenes)?
- Does the Patient Zero opening play every new game, only the first time a player starts one, or only from the main menu's New game?
- Does the tutorial show once per player (which needs the settings file of telemetry mode), once per game, or every game until turned off?
- Is the guard of the found-body scene a new role (security, with a routine of rounds), or any scientist who happens to find the body?
- Is holding space the skip, and does it skip the whole scene, or one line at a time with the scene going on?
- Can a cutscene start while the player's body is in danger (a watcher near, a room losing air), or does a cutscene wait until it is safe, or become a beat when it is not?
- Do scenes play on a map saved from the editor, and should the editor get a tool to place a scene's trigger tile?
- Are lines only text, or do they get a sound (a blip per line, a voice), and does a line heard by an npc raise suspicion (an infected host speaking oddly)?
- Should a prompt slow the world as the radial menu does, or does the world always run at speed during a scene?
- Is a save of a game in progress wanted at all, so that the scene state is written with it, or is a game always played from its start?
- Is a clock trigger an absolute time from the start of the game, a time of day of the schedule, or both?
