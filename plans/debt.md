# Debt and follow-ups

What is known to be unfinished, untried, or wrong in what is already built: the work a plan
left over, a limit a document admits to, a `TODO` in the code. A feature the game does not
have yet is in [goals.md](./goals.md). Friction with the harness is in the struggle log
(`.agents/struggle-log/README.md`). Read this before working in an area, to see what is
already known about it, and add to it when a plan finishes with something left.

- **An item is one line that says what is wrong and where it is written down.** The topic
  document or the code stays the place that describes it. This page is the list.
- An item is removed from the code or the document by the change that fixes it, and its
  line here is deleted in the same commit. Nothing finished is listed.
- An item large enough to need a plan links to it ([README.md](./README.md)), and the plan says
  how it is fixed.

## Rooms and the mesh

- Nothing stops a body at the edge of the map: a rover driven off it, or a body that a burst carries
  through a hole in the hull, goes on over the regolith for good, and a scientist there has no
  air. Nothing returns a rover that is lost, and the body index finds a body outside the map only
  slowly. [explanation/world.md](../docs/explanation/world.md#what-is-in-it)
- A breach beside a large room of the mesh builds all of that room again: 6 ms for the wall
  between the gallery and the hub of the default map. 56% of the 3.4 MB it allocates is
  polygol's `Difference`, which `subtract` calls for each bound, and less than a room cannot be
  built, since the triangles of a room are cut from its whole outline; the graph and the lanes
  are made whole each time as well. Exact rectilinear geometry for the bounds would be a rewrite
  of `subtract`, held to what it is by the golden hashes of the mesh.
  [explanation/rooms.md](../docs/explanation/rooms.md#breaching-a-wall), and
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), row 4.

## Suspicion

What the suspicion MVP leaves open. The topic document is
[explanation/world.md](../docs/explanation/world.md#suspicion).

- The ring over a wary npc is small and faint, in placeholder colors, and was read once in a
  screenshot. `render/suspicion_render_system.go`
- The numbers of `Tuning.Suspicion` (four seconds of running, two of carrying a charge, or five and a third out of place to
  watch, six to calm, and the spread of 100 a second to a cap of 400) are chosen, not tuned by playing, and nobody has
  played it to see whether the cause of a stopped npc can be told.
- No room says who may enter it, so a body with no badge, or with the badge of a role that may not
  go there, is not suspected for being in a room that needs one; out of place is only a room that no
  stop of the role's routine is in, and a keycard names no place. [explanation/world.md](../docs/explanation/world.md#suspicion)
- A routine whose stops are not in every room walked through between them makes those rooms out of
  place for its role (`isOutOfPlace`, `Routine.LoopAt`); the freight handler's two rooms, the
  concourse and the hangar, open on each other. [explanation/world.md](../docs/explanation/world.md#decisions)
- Only the controlled body is a subject. A body the player leaves keeps the level it had as an npc
  (the first body they held has none), and an infected host left alone is seen by nobody as
  strange. [explanation/world.md](../docs/explanation/world.md#suspicion) A draft plan makes a strange
  host a subject: [hosts-the-player-is-not-holding.md](./active/hosts-the-player-is-not-holding.md).
- Spread between coworkers (`CoworkerFactor`, `CoworkerReach`) has no effect in the game while every
  npc is a scientist, and is held by a test with roles made for it. A wary npc looks the same
  whether it saw the player or a neighbor watch, so a player cannot tell which.
  [explanation/world.md](../docs/explanation/world.md#suspicion) A draft plan gives a caller a look of its
  own: [suspicious-npcs-act.md](./active/suspicious-npcs-act.md).
- The wider cone of a wary npc (`WarySightHalfAngle`) is not drawn, so a player is seen from the side by
  an npc that looks no different from a calm one but for its ring, and `WarySightHalfAngle` is
  chosen and not tuned. [explanation/world.md](../docs/explanation/world.md#suspicion)
- The mark is held by tests of its pure parts (`suspicionMarkAt`, `arcPoints`), since a render
  system needs a GL context. `render/suspicion_test.go`
- `NpcAlerted` has no sound, which waits for the playtest.
- A watcher chooses which way to back from what is within two tiles of it (`backAwayDirection` in
  `npc/watch.go`), so a room whose way out is past the subject, further than that, still corners
  it; `KeepAway`, `BackAwayFactor`, and `BackAwayProbe` are chosen and not tuned by playing.
  [explanation/navigation.md](../docs/explanation/navigation.md)

## Objects

- The worn suit, the sealed helmet, and the rack have been drawn and not looked at in a screenshot.
- Nothing asks that an npc placed in the editor has any way of dealing with the bodies in its
  way but the first. `internal/game/client/editor/tools.go`
- A scientist short of air gasps in the idle animation, a placeholder, and does nothing else about it: an npc
  does not walk to air, call out, or put on a suit. [explanation/client.md](../docs/explanation/client.md#drawing)
- The surface is drawn as the floor of the base, and the giant thing, which the default map
  uses for machinery, has a placeholder sprite of a black square with its name.
  [explanation/rooms.md](../docs/explanation/rooms.md#the-surface)
- A role is told apart by a color tint (`render/scientist_render_system.go`, `roleTint`) and by its badge, and has no uniform or sprite of its own.
- The sprites of the items are placeholders of a shape and a color each, and nobody has art.
  [explanation/editor.md](../docs/explanation/editor.md)
- The case, badge, and keycard are not placed in the default map, since an object shifts the ids
  of the entities after it and the golden hashes with them; the editor places a keycard on the
  floor only, so no npc starts with one but by `Spawn.Carries`.
  `internal/game/world/level/default_map.go`
- A keycard names no place and a role goes anywhere, until roles exist: it overrides any door of
  an air lock. [explanation/rooms.md](../docs/explanation/rooms.md#air-locks)

## Mechanics

- Infecting is *Infect* on the menu of a scientist. The first body the player holds is infected from
  the start, there is no cost to a try, and nothing but a wall, a helmet, a watcher that backs away,
  or the rover stops one ([explanation/world.md](../docs/explanation/world.md#infecting-a-scientist)). The menu was
  not looked at in the running game, and the scientist is the thing it opens on only when it is
  the nearest in reach, so one beside a door, a locker, or a rover can shadow it.

- A robot vacuum ([explanation/world.md](../docs/explanation/world.md#robots)) is set dressing: it raises no
  alarm and spreads no suspicion of the player to the humans (the owner, 2026-12-11). Its sprite and
  that of its wreck are placeholders, and it makes no sound, hurt or wrecked.
  Its snake steps along the long side of a room, as the owner drew it, which is more turns than lanes
  along it.
  Whether it should do more is the owner's to say by playing.
  The sections of the robots are decided once: a room a seal splits off later is in no section, so
  no robot cleans it, and a wrecked robot's section stays unswept.
- Poison has no source in play: spores were removed, and the `v` cheat, a breach scenario of the simulator, and a test are what make it. Nothing in the game puts poison in the air, so what its motes, its infection, and the vents that carry it are for waits for a feature that does.

- The stiffness and damping of the camera's spring (`cameraSpringOmega` and `cameraSpringDamping` in `controls/camera_follow_system.go`) are chosen, and have no file or console: how elastic it should be is the owner's to say by playing.
- The numbers of what is drawn (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`,
  the fade and the streak in `effects/dust.go`) are the client's, and have no file or console.
- The ring around a body the player can switch to, and the green of the patient item in the
  editor, are placeholders in no art style
  ([explanation/client.md](../docs/explanation/client.md#drawing)). The player's first body,
  once left, is an npc with the behavior `BehaviorReroute`, since the level places the player by a
  position alone and names no behavior for it.
- The test that holds the controls table to the keys the game reads sees `glfw.Key` names in
  a fixed list of source files, and no mouse button or wheel: a new system file in another
  package, or a new click, is not caught until it is added to the test and the table by hand.
  [explanation/client.md](../docs/explanation/client.md#menus-and-screens)
- The menus that list entries are one placeholder style of rectangles and the font, with no art
  ([explanation/client.md](../docs/explanation/client.md#menus-and-screens)); the feedback box and
  the objective panel are not in it, and the pause sprite `Icons.Pause` is drawn by nothing. The game
  ends the moment the outcome is decided, so the player does not see the last infection or death
  play out, and a map from the editor with no npc is won in its first update.
- Every living scientist is a viable host, so one sealed behind a locked door or in the rover
  still counts against a win, and poison in the air when the last infected body dies
  are not counted for a game that is not yet lost
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). Whether that is too harsh
  or too lenient is for play to say.
- Some npcs of the random scenarios of `-map default` with a crowd never arrive: 56 of 400 with
  `-random 10 -crowd 39`, most only slow (376 of 400 arrive when the scenario runs 240 s, not 60 s).
  About 24 are stalled: about 13 stand behind an arrived idle npc in a 1-wide corridor, since
  `stepAsidePoint` (`npc/step_aside.go`) keeps clear of only the longest asker and so ping-pongs
  when askers wait on both sides, and about 10 are deadlocked. Lanes hold some too: `negotiateLane`
  (`npc/lanes.go`) has no fairness, and stalled holders still count for non-firm npcs. A few are
  pinned with thousands of frames of obstacle contact and off the mesh, which is not diagnosed.
  A draft plan: [a-crowd-arrives.md](./active/a-crowd-arrives.md).
- Two npcs told to work at one thing wait on each other for the whole work timeout (60 seconds) when the second stands, as the first leaves, nearer to a doorway than to the thing: the doorway is what is in its reach, so it never asks, and walks to the place again where it began. Seen with two freight handlers sent to the receiving locker of the test map (`routine-delivery`, with a second begun at the same step). A routine whose crowd shares a stop meets it. It also reproduces with a second freight handler started on some tiles (rows 5 to 7 of column 3) in `DeliveryScenarios`: the second picks another destination while the first holds the anchor, stops about 60 units from the locker with no target, and `stores` never finishes. Clearing the destination in `work()` was not enough, and the exact link between `approach()` and `work()` is not found. [explanation/navigation.md](../docs/explanation/navigation.md) A draft plan: [a-crowd-arrives.md](./active/a-crowd-arrives.md).
- The simulator has no way to drive a rover, so there is no rover-door scenario: a driven rover
  through a bay door is a test of the world over the default map
  (`internal/game/world/systems/garage_test.go`).
- The rover door and the operated door are told by tints (shut pale blue, opening yellow), the
  switch is the sprite of its item, and a rover door has no sprites of its own for its states
  ([explanation/client.md](../docs/explanation/client.md#drawing)).
- A scenario of the simulator that does not fork leaves the charges and rovers where the npcs
  shoved them.
- The margin, the steadiness, and the cycle time of an air lock (`air.Tuning`) are chosen and
  not tuned by playing. [explanation/rooms.md](../docs/explanation/rooms.md#the-air-of-the-chamber)
- The cost of `Motes.Carry` is not measured with `cmd/scale`.
- The motes, air locks, and vents are built to work first, and not for speed: each is to be
  measured with `cmd/scale` and `engine-scale` once the features that lean on it are in, and
  brought under its row of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today) (the
  owner, 2026-12-05).
- The motes are stepped over the whole map, seen or not: 0.069 ms of the 0.090 ms update of
  the default map, 0.13 ms on 64 rooms, and 0.3 ms on 256 rooms, where the cap of 8,192
  motes of dust is reached and dust is thinner a tile than in a smaller base. Row 1 of
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today).
- A mote of poison that nobody is near is stepped as it is when it is seen, and every living
  scientist asks the grid of the motes for poison within reach on every update that there is
  any. Cheap while there are few, and linear in the scientists times the cells they touch.

## Performance

- A crowd that keeps a routine to a few shared stops costs the movement system a quarter to a third
  more time a step than one that walks to random places (3.9 ms against 3.2 ms at 768 npcs on 256
  rooms with four stops, `cmd/scale -routines`), with the same median and a 99th percentile of 27 ms
  against 14: the handlers' long walks across the base are planned when they set out together
  (`PlanWhere`, `Locate`). [explanation/profiling.md](../docs/explanation/profiling.md) A draft plan:
  [a-crowd-arrives.md](./active/a-crowd-arrives.md).

- The rates line shows a frame of 10 to 55 ms every few seconds of the default level, beside a
  median of 1.2 ms and a 99th percentile of 3 to 6 ms (`LUNAR_FEVER_START=gameplay`). It is not
  the garbage collector (17 cycles pausing 1.4 ms in 32 seconds, and `gc 0` in the seconds with a
  long frame) and not an update (the longest is 1.3 ms). The telemetry puts it in the window
  system: `poll` (`glfw.PollEvents`) has a mean of 0.03 ms and a maximum of 53 ms, and `swap` a
  mean of 1.0 ms and a maximum of 22 ms, over 20,543 frames. A rare wait there is usually the
  operating system and not the game, which is not told apart yet: the next to try is the same run
  with the window focused and the mouse still, with other work on the machine stopped, and on
  another machine.

Each item below is a row of a table in
[explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today), which has
the numbers, the command behind each, and what a fix would probably be. None is felt on the
default map with ten npcs, where an update is 0.090 ms. They are what a larger base or crowd
pays. The breach is under its own heading above.

- Keeping clear of the others is a twelfth of the update with forty npcs: an npc weighs
  some fifty velocities against every body in reach of it, which on a base this small is
  most of the crowd, and `OnMesh` looks at every triangle the npcs hand it from
  `Mesh.Within`. Row 2.
- An npc that is following the nodes it holds still finds the node it stands in on every
  update, and works out the points through them. Small when measured. Row 3.
- The base renderer compares every tile of the map on every frame to learn whether the
  bits it keeps for drawing still hold: 0.17 µs for the default map, 0.28 ms for a map of
  1024 by 1024 tiles (`BenchmarkDecoratedTileMap`). A count of the changes of a tile map
  would make it nothing, and would mean changing every test that compares tile maps with
  `assert.Equal`. [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- The flow field of a burst is worked out and sent whole on every frame of it.
  [explanation/profiling.md](../docs/explanation/profiling.md#drawing)
- The times in the profiling document are upper bounds, taken at a load average of 23 to 50
  (2026-12-07), where 5 to 6 is as quiet as this machine gets. Run W (the game in a window, 30
  seconds, the drawing section) and the Scale section are of 2026-12-05, on the default map
  before its garage and the quieter machine, and are to be taken again. Run A is of other
  scenarios than the times in its tables were taken on: random scenarios no longer start or end
  where a scientist cannot breathe, so it is 32,158 updates and not 33,508.
  [explanation/profiling.md](../docs/explanation/profiling.md#what-is-expensive-today)

## Physics

`TODO`s of the engine, none described in a document. Whether each is still wanted is the
owner's to say.

- Two npcs stall nose to nose in a 1-wide corridor in `-fixed=false -map default -random 20 -crowd 39
  -seed 3`: they meet head-on with `BlockedMs` 0, so neither step-aside nor reroute starts, then
  both fall from suffocation and lie as overlapping corpses that the simulator counts as arrived.
  Why they suffocate in a corridor of the default map is not diagnosed.
- `Body.Orient` and `Body.Rotation` are exported fields where getters would keep them from
  being written around `SetOrient`, and the engine packages have no package documents.

## Effects

What the effects of the air leave open. The topic document is
[explanation/client.md](../docs/explanation/client.md#effects).

- The numbers of the wind (`wind` and `streaks` in `effects/shaders/composite.frag.glsl`) and of
  the dust (the density, life, drift, wind, and wake in `internal/game/world/motes/motes.go`, and
  the fade and the streak in `internal/game/client/effects/dust.go`) are chosen from stills of a
  hull breach, and are not tuned in motion or by the owner. The ones in `motes.Tuning` can be
  tuned by playing ([explanation/client.md](../docs/explanation/client.md#the-debug-overlay)).
- The wind through an open door is tested in its parts (the share of the force on the tile
  across a hole, the flow field, the shader) and not watched in the running game, and an air
  lock is tested in the simulator and in tests and not played.
- Of the colors of an air lock door, green (the same pressure), violet (not), and the pale blue
  of one whose air lock is gone were seen in a screenshot, over its sprite; light violet and grey
  are held by tests of `airLockDoorColor`.
  [explanation/client.md](../docs/explanation/client.md#drawing)
- A door held open by an override has no look of its own: it is drawn as any open door, so
  nothing says the chamber was opened by a keycard.
  [explanation/rooms.md](../docs/explanation/rooms.md#air-locks)

## Play stats

What sharing play stats leaves open. The topic documents are
[explanation/releases.md](../docs/explanation/releases.md#play-stats) and
[explanation/client.md](../docs/explanation/client.md#play-stats).

- Built on the recommendations of questions the owner has not answered: no prompt at first launch;
  a random id for each run rather than one for the install; the measures of `Sample` and the frame
  times; no line when the game crashes or a frame takes over a second; a sample every 10 s of world
  time, six to a batch, and 30 days kept; the data only on the release server's disk; and
  development builds sending as released ones do.
- The game has not been played with play stats on against a server: each part is tested
  (`client/playstats`, `gameplay/stats_test.go`, `cmd/server`), and a batch the game builds is
  accepted by the server's handler, but nobody has played two minutes and read the batches back
  with `scripts/stats.sh`, stopped the server midway, or pointed the game at a server that never
  answers. `cmd/server` keeps its files in `/var/data` (`uploadDir`, `cmd/server/main.go`), so it
  does not run from a checkout on a machine without that directory.
- The screen that turns play stats on was not looked at: the screenshot tool's screens are
  offline, which keeps play stats off, so its entry opens nothing there.
  `menu/menu_play_stats.go`
