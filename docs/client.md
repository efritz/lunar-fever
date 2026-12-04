# The client

The running game: the view that plays a world, the systems that read the keyboard and
mouse, what draws a frame, the camera, the debug overlay, and the menus. Read this before
adding a control, a render system, a menu, or a screen, and before writing a test of any of
them. The world it plays is in [world.md](./world.md) and what it is built on in
[engine.md](./engine.md). The radial menu is in [interaction.md](./interaction.md), the
editor in [editor.md](./editor.md), and the update check in [releases.md](./releases.md).

## The `GameContext`

`internal/game/client/context.go`. It embeds the `World` and the engine's `window.Context`,
and adds what only the running game has: the camera and its director, which displays of the
debug overlay are up, the open radial menu, and the manager of the npcs' pathfinding
components. Whether the player is driving the rover is the world's to say (`world.Driving`).

- A system of the client takes the `GameContext`. Anything that could be decided without a
  window is decided in the world and called from here, so that it is tested there.
- State of the client lives on the `GameContext` or on a system, never in a package
  variable (`package_state` linter).

## The gameplay view

`internal/game/client/gameplay/gameplay.go` builds the world from a level, an update
manager, and a render manager, and is the only place the systems of the game are listed.

- **Update** is `systems.Add` from the world with the client's controllers in the place the
  world leaves for them, and then the camera director. Every update system is in layer
  zero, so the order they are added in is the order they run in.
- **Render** is three managers and then the interface, whose layers are one list of the draw
  order, from the ground up. Systems that share a layer draw in the order they were added.
  A new render system takes the layer of what it should cover.
  - **The scene** (layers 0 to 5) is drawn into a target of its own.
  - **The distortion** is what `client/effects` draws into a second, smaller target: for each
    part of the picture of the world, how far to move it, in units of the world. The
    effects are in `newDistortionSystems`, each drawn through the camera like the scene.
  - **The composite** (`effects.Composite.Render`, in the `scene`, `distortion`, and
    `composite` telemetry spans) then draws the scene over the window, moved by the
    distortion. Where nothing was drawn into the distortion the picture is the scene to the
    byte, which is every frame of a base that nothing has breached.
  - **The overlay** (layers 6 to 10) is drawn through the camera onto the window over that
    picture, so nothing that moves the scene reaches the prompts, labels, bars, and the
    radial menu.
  - A system goes in the scene if it is something of the world that the air or a blast
    would move, and in the overlay if it is read and not seen through.
  - **An effect is in world units**, so it follows the camera, zoom, and shake, and the
    composite turns units into pixels. It writes with `BlendAdditive` into a buffer of
    floats, so that effects sum and one can push the picture the other way from another.
  - **An effect knows what happened from an event and how long ago from the time of the
    frame,** not of the world: it goes on while the radial menu slows the world.
  | Layer | Draws (0 to 5 the scene, 6 to 10 the overlay)                           |
  | ----- | ----------------------------------------------------------------------- |
  | 0     | the regolith                                                            |
  | 1     | the base, and with debug on the navigation mesh and graph               |
  | 2     | debug: the tint of each room, the flow of air                           |
  | 3     | the objects on the floor, the scientists, the rover                     |
  | 4     | the dust, then debug: colliders                                         |
  | 5     | the doors                                                               |
  | 6     | the `e` prompt                                                          |
  | 7     | debug: room labels, the graph over the rooms, the breach target, bursts |
  | 8     | debug: npc routes and paths, the force of air on bodies                 |
  | 9     | the npc health bars, the npc badges                                     |
  | 10    | the radial menu                                                         |
- The view sets the camera's matrix around the render systems. What is drawn in the world's
  space goes through the sprite batch, and the interface is drawn in window space.
- **The interface is a second manager** (`newInterfaceSystems`), drawn after the first with
  no camera, so a point it draws at is a pixel of the window. Today it holds the player's
  health and, above it, what they carry, and the objective in the top left corner with a legend of the controls under it. Something that should stay put on the screen goes there, and something that
  should stay on a body goes in a layer above.
- A view without focus closes the radial menu and does nothing else, so the game is paused
  by not being updated. The pause menu takes the focus. The objective, shown while tab is
  held, is an overlay and does not: the game goes on beneath it.
- **Slowing the game is scaling the time each system is told**, never skipping updates:
  while the radial menu is open every system still runs on every update, so no key is
  missed. The time is divided by `client.InteractionMenuSlowdown` and the remainder is
  carried, so most updates of a millisecond are then told of no time and none of it is
  lost.
- The keys the view itself reads: escape for the pause menu, tab for the objective, space to
  bring the camera to the player, `p` for the debug overlay.

## Effects

`internal/game/client/effects`. The pictures that are made by moving the picture of the
world, after it is drawn.

- **A breach sends a ring through the picture** (`Shockwaves`): it goes out from the middle
  of the wall in 700 ms (`shockwaveMs`) to three tiles, slowing, widening, and fading before
  it gets there, and moves what is under it by up to 18 units. It begins on the
  `WallBreached` event and counts its age in the time of the frame.
- **The air goes in the picture as wind** (`FlowField`, and `wind` in
  `shaders/composite.frag.glsl`), with the debug overlay or without. The force that a burst
  puts on a body at the middle of each tile of the map (`World.PressureForce`) is sent to the
  shader as a texture of two floats a tile (`flowGrid`), and the shader moves the picture
  of the world by streaks that are long along the way the air goes and short across it, which
  go along it faster where it blows harder. It is rebuilt on each frame that a burst is
  under way, zeroed once when the last ends, and costs nothing in a base that nothing has
  breached. The tile across the hole of a burst is not one that it empties, but the air goes
  out through it, so it is given 0.6 of the force at the hole (`pastHoleShare`) and the wind
  carries on through a doorway.
- The streaks are a flow map: noise taken from further back along the flow as time goes on,
  begun again each cycle, with two layers half a cycle apart faded into each other so that
  the beginning again is not seen. The numbers in `wind` and `streaks` (a cell of 70 units
  along and 11 across, 9 units of movement at the most, 0.9 to 2.5 cycles a second) were
  chosen by looking at a hull breach in the game, and are the place to start when the wind
  should be softer or louder.
- **Dust hangs in the air of every room in view** (`Dust`, a system of the scene in layer 4,
  and `dustModel`, which holds the rules and asks the world only through three functions).
  There are 2.2 motes over each floor tile of a room full of air, and each lasts about 14
  seconds, fading in and out. **A room has no record of its dust.** How much it is to have is
  worked out from its pressure when motes are made: a floor tile takes a new mote with
  probability of the square of its pressure, so a room that is half full has a quarter of the
  dust, and a mote in air under 0.02 ages eight times as fast and is gone in a moment, as
  one is that the hole in the hull has taken. So a room is seen to lose its dust as it loses
  its air and to regain it as it fills, and a room that merges with another or is split
  keeps what is in it without being told of either.
- Dust is kept only for the tiles in view and two tiles past them. A tile that comes into
  that range is filled to the density it would have had, so panning shows dust that was
  there, and a tile that leaves it loses its motes. At most 3072 are kept, which a view
  zoomed right out would otherwise pass.
- A mote the air is not carrying wanders (14 units a second of change, losing 1.2 of its
  speed each second) and comes to rest. Where a burst is going it is carried the way the air
  goes, 130 units a second for each unit of force up to 320, and drawn as a line along its
  way once it is faster than 35. **A wall holds a mote, and so does a door unless the air is
  going through it**: dust is turned back at an edge with a barrier on it, and an edge with
  none, such as a hole in the hull, lets it out.
- **Dust is disturbed.** A body that is moving faster than 20 units a second drags the motes
  round it along with it and pushes them out of its way, the more the nearer they are, as far
  from it as its own size and 34 units more (`disturb`): dust is seen to part for whoever walks
  through it and to trail behind. A breach throws the dust within four tiles of the wall
  outward, once, at up to 900 units a second at the wall and less the further (`blast`), which
  is the dust's part of the ring that goes through the picture. No speed is more than 320.
- **The cost is small**: an update of the dust of a map as large as the default one with all
  of it in view (about 1,300 motes, a wind, and a body moving among them) takes about 12
  microseconds and allocates nothing (`BenchmarkDustStep`).
- The dust is the client's. It pushes nothing and draws on `math/rand` as the camera shake
  does, so the world and the simulator do not see it. It counts time in the frames.
- The shaders are in `effects/shaders` and embedded in the package. The ring is drawn by a
  fragment shader over a square, and its parameters are the sprite's color: a color is four
  floats that reach the shader as they were given, so `r` is the radius, `g` the width, and
  `b` the strength, and none of them is held to one.
- A test of a shader draws it into a float target and reads the target back with
  `rendering.ReadPixelsFloat`, which keeps the sign that a byte cannot.

## Screenshots

`cmd/screenshot` (run it with `./scripts/screenshot.sh`) plays the real game by script and saves
what it draws as PNGs, so that something that cannot sit at a window can see the game: an agent
that has changed how something looks, a test of a whole screen, a record of how it was.
`internal/game/client/screenshot` is what it is made of.

```
./scripts/screenshot.sh -out /tmp/game.png                    # the game, after half a second
./scripts/screenshot.sh -do '300 key escape' -do '700 shot /tmp/pause.png'
./scripts/screenshot.sh -help                                 # the verbs, screens, keys, displays
```

- **A script is steps** (`-do "TIME_MS VERB ARGS"`, as many as there are): `shot PATH`,
  `key NAME [HOLD_MS]`, `press` and `release`, `type TEXT`, `mouse X,Y`, `click X,Y`, `breach
  X,Y`, and `debug NAME[,NAME...]|none`. Points are in the window (1024 by 576) and a breach
  takes the wall or door nearest its point. `-help` lists them with the keys and the displays
  of the debug overlay, which are `client.DebugDisplayNames`.
- **It begins at a screen** (`-screen`): `gameplay`, `main`, or `editor`. Everything else is
  reached as a player reaches it: escape opens the pause menu, whose third entry is the
  feedback box, tab held opens the objective, and escape in the editor opens its menu.
- **Times are milliseconds of the frames drawn since the first.** The game goes at its own
  speed, as it does for a player, so anything that moves is not the same to the pixel twice,
  and a step that depends on another (a menu has to have faded in before a key is read by it)
  is given time: 300 ms between steps is safe, and a screenshot of a menu wants 400 ms after
  it opens. A key is held for 80 ms unless a step says, and **a key pressed again while it is
  down is not a second press**, which `Script.Check` refuses before the game begins.
- **The game is the real one with three things off.** The window is not shown (`Hidden` in
  `rendering.Config`; `-visible` shows it), there is no sound, and nothing goes to the network:
  `Screens.Offline` has the feedback box say that it could not send, so no script posts to the
  release server whatever it types and enters. The default map is played (`-map saved` for
  the editor's), so a screenshot is of the same base on any machine.
- **What it saves is what a player would see**, with every pixel opaque. The window keeps an alpha
  channel that what is drawn leaves part way, which a viewer that honors it shows through.
  **A screenshot is taken by a view that moves itself above all the others** (`director`),
  so that a menu a key opened is in it.
- **A script that loses its views ends by the clock** (`-timeout`, a minute): "Main menu" in the
  pause menu replaces every view, the script's among them, and nothing else would end the
  game. Each path that was saved is printed, and the exit is 0 only if the script was done to
  its end.
- It runs inside the Claude sandbox, where a window that is not shown can be made, in about
  two seconds. Read what it saves with the file reader, which shows an image.

## Controls

`internal/game/client/controls`. Each is a system that reads input and calls into the
world, and runs as a controller ([world.md](./world.md)).

| System            | Does                                                                                      |
| ----------------- | ----------------------------------------------------------------------------------------- |
| player movement   | `w` `a` `s` `d` walk, left shift walks half again as fast, and the player faces the mouse |
| rover movement    | while the player is in the rover, `w` `s` are its throttle and `a` `d` turn its tires     |
| camera movement   | the arrow keys pan and the wheel zooms (`camera.Controller`, [engine.md](./engine.md))    |
| interaction       | pressing `e` opens the radial menu on what is in reach, and letting go chooses            |
| drop key          | `q` sets down the object picked up last, ahead of the player; not while the menu is open  |
| damage key        | `b` takes 15 of the player's 100 health, to try out a wound without finding a hazard      |
| npc command       | a left click sends the npcs to that point                                                 |

Two systems of the debug overlay run as controllers too: the `x` key that breaches, and
the one that shakes the camera when anything is breached.

**A control decides nothing that the world could**: it turns keys into a call such as
`walking.SteerBody`, and the rule about what happens is in the world, where the simulator and
the tests of the world have it too. One thing does not hold to this yet, and a change near
it is the time to move the rule:

- The time a scientist takes to get over an interaction is counted down in
  `controls/interaction_system.go`, though `world.CanInteract` reads it
  ([interaction.md](./interaction.md)).

The rover is the example to follow. `controls/rover_movement_system.go` only writes what the
keys ask onto the `world.RoverComponent` of the rover the player is driving, and brakes it
while the radial menu is open. How that drives the rover, and getting in and out of it, are
the world's ([world.md](./world.md#the-rover)).

## The camera

`internal/game/client/camera_director.go`.

- **The camera does not follow the player.** It is panned by hand, and space eases it to
  the player.
- `AddShake` keeps the larger of the shake under way and the one asked for. A shake loses
  one of its magnitude for each millisecond, so its magnitude is also how long it lasts.
  Today only a breach shakes it.
- **A shake is an offset laid over the camera and never a move of it** (`Camera.SetOffset`,
  [engine.md](./engine.md)). Each update of the director puts a new offset in place of the
  last, of at most `shakeAmplitude` (24) units along each axis at the start of a shake and
  less as it fades, and the update on which the shake ends sets it to zero. The camera is
  panned and eased beneath a shake as if there were none, and afterward shows exactly what
  it would have shown without one.
- The shake draws on `math/rand`, which the world may not: a camera shake is not part of
  the world, and nothing the simulator prints depends on it.

## Drawing

`internal/game/client/render` draws the game, `internal/game/client/maprender` the tile map
(for the game and the editor both), and `internal/game/client/debug` the overlay. The mesh
and graph of the overlay are the exception: `maprender` draws them over the base when it is
told that debug is on.

- A render system reads the world and writes nothing to it.
- **Nothing drawn from the mesh, the rooms, or a breach is kept between frames.** A breach
  replaces them, so a render system asks the world again each frame.
- Draws that share a texture are kept together, because a change of texture sends the batch
  ([engine.md](./engine.md)). Everything the game draws but the picture of the world itself
  comes from one atlas, so a change of texture is rare, and a frame of the default map is
  3 draws. The npc badges, the inventory, and the radial menu draw every square and then
  every letter, so that no letter is covered by a square beside it.
- **A system draws from `GameContext.Sprites` and loads nothing.** `client/sprites` is the one
  place that knows what a sprite is called, where a sheet is cut (`Tile(col, row)`,
  `Fixture(...)`), and which frames make an animation. It is found in the atlas once, when
  the game is made ([engine.md](./engine.md#atlases)), and a name that is wrong panics then
  and fails `sprites_test.go`. A system takes its handles in `Init` (which runs on the game's
  thread once there is a window, and never in its constructor), and where it needs a frame
  asked for by what it is, the frame says so: a scientist's frame is a texture with its pose
  and place in it (`render/scientist_animation.go`), so nothing searches a list for it. A
  new sprite is a PNG in the source tree, a line in its `pack.json`, and a field of the set.
  The menus and the editor make a set of their own from the atlas when they open.
  `GameContext.Sprites` is nil where there is no window, as in `clienttest`.
- A render system is told the time since the last frame as it passed. Slowing the game
  slows the world and not what animates it, so a sprite's frames turn over at their usual
  rate while the radial menu is open.
- An open door is not drawn, and a locked one is drawn in red. The npc badges are always
  drawn, with the overlay or without, and not for an npc that has fallen.
- **Health is always shown, with the overlay or without** (`render/health_bar.go`). A
  living npc has a small bar over it, above its badge, and the player's is a bar and a
  number in the bottom left corner of the window (`render/health_hud_render_system.go`).
  Both are green, amber under six tenths, and red under three. The fallen have no bar.
- **Text that does not change is laid out once** (`Font.Prepare`, [engine.md](./engine.md#drawing)):
  the legend of the controls and the title of the objective in `Init`, and the health number
  and the objective's progress again when they change, so that a frame lays out no text for
  the interface.
- **The objective is always shown** (`render/objective_hud_render_system.go`): what is
  asked, and under it how many npcs are alive of how many there were, in the top left
  corner of the window. The panel that tab holds up says the same in the middle of the
  window (`menu/menu_objectives.go`). Both ask the world
  ([world.md](./world.md#the-objective)), and the panel is handed the question by the
  game that opens it, since a menu has no world.
- **A legend of the controls is always shown under the objective**
  (`render/controls_hud_render_system.go`): a line for each key a player plays with and
  what it does. The lines are the list `controls` there, which says nothing to the
  systems that read the keys, so **a key that is added or changed is added or changed in
  that list too**. The keys of the debug overlay are left out.
- **An object is a square of the color of its kind** (`objectColor`), with a dark rim on
  the floor, where it turns with its body, and with the first letter of its name in the
  inventory. The inventory is a row of four slots above the player's health
  (`render/inventory_hud_render_system.go`), filled from the left in the order things were
  picked up, so the last one filled holds what `q` sets down next. There is no art for an
  object yet.
- **An armed charge blinks red** (`armedLit`, `render/object_render_system.go`): twice a
  second, and eight times a second in the last second of its fuse. The blink is worked
  out from the fuse that is left and not from the time as it passed, so it slows with the
  fuse while the radial menu is open ([world.md](./world.md#charges)).
- The images of a scientist's body have no head in them: the head is drawn over the body.
  The neck moves up the image as the body falls, so each frame of the fall has its own head
  and place for it (`fallenHead` in `render/scientist_animation.go`). A new fall animation
  needs a new table there.

## The debug overlay

The overlay is a set of displays, each shown and hidden on its own
(`client/debug_overlay.go`). `GameContext.Debug` holds which are up.

| Display     | Draws                                                                      |
| ----------- | -------------------------------------------------------------------------- |
| `collision` | the bounds and fixtures of every body                                      |
| `navmesh`   | the navigation mesh and graph                                              |
| `paths`     | each npc's waypoints and blocked spots                                     |
| `routes`    | each npc's way through the rooms, and the rooms it may not enter           |
| `graph`     | the graph of rooms and the doorways between them                           |
| `rooms`     | the tint, label, and portals of each room                                  |
| `pressure`  | the flow of air and the force on bodies during a decompression             |
| `breach`    | the wall or door under the mouse, which `x` breaches while this is up      |

A set names displays worth having up together: `all`, `pathfinding` (`navmesh`, `paths`,
`routes`, `graph`), and `decompression` (`rooms`, `pressure`, `breach`). [rooms.md](./rooms.md#seeing-it) says what each mark of the rooms
and the air means.

**The terminal the game was started in controls it**, as a panel (`debug/panel.go`): a
list of every display and set with what is shown marked, drawn in place and kept up to
date with the game, `p` included.

| Key                  | Does                                              |
| -------------------- | ------------------------------------------------- |
| up, down, `k`, `j`   | move the cursor                                   |
| space, enter         | toggle the display or set under the cursor        |
| `o`                  | show only it                                      |
| `a`, `n`             | show everything, show nothing                     |
| control-C            | end the game                                      |

- The panel needs the terminal in raw mode (`golang.org/x/term`), which `main` puts back
  with `Terminal.Close` before it prints an error or exits. Raw mode takes control-C from
  the terminal's driver, so the panel sends the interrupt itself.
- **The last line of the panel is the rate the game is going at**: updates and frames a
  second, how long a frame took, and how many times the sprite batch drew for each, written
  over itself once a second. It is told by the engine (`window.Config.OnRates`, which
  `main` points at `Terminal.Rates`) and counted for every view, menus included, and
  nothing is drawn in the window for it, so it is the true rate. Where lines are typed and
  answered, with no panel to write it on, it is not shown.
- The panel changes nothing. A key becomes one of the lines below, which the console system
  runs, and the system tells the panel what is shown after every update.
- Something else printed to the terminal while the panel is up lands in the middle of it,
  and the next draw covers part of it. What the game reports while running goes in the
  window or in a file, not on stderr.

**Where stdin or stdout is not a terminal, lines are read instead** (a pipe, an unattended
run, the Windows build, which has no console), and each is answered on stdout. A name is a
display or a set.

| Line               | Does                                                         |
| ------------------ | ------------------------------------------------------------ |
| `on <name>...`     | shows them                                                   |
| `off <name>...`    | hides them                                                   |
| `toggle <name>...` | hides them if all are shown, and shows them otherwise        |
| `<name>...`        | the same as `toggle`                                         |
| `only <name>...`   | shows them and hides every other                             |
| `list`             | every display and set, and which are shown                   |
| `help`             | the commands                                                 |

In the game, `p` hides the overlay, and shows what it last hid (everything, the first time).

- `cmd/lunar-fever/main.go` opens one `debug.Terminal` over stdin and stdout and hands it to
  every game. A goroutine reads the keys or lines, since a read blocks, and the console
  system (`debug/console.go`) takes them on the game's thread, among the controllers,
  without waiting. Nothing but that system touches what a command changes.
- A game that is not updated runs no commands: what is asked for in a menu or while paused
  is run when a game next updates, and the panel says how many are waiting. It holds
  sixteen, and drops what is asked for past that. Which displays are up belongs to one
  game, so a new game starts with none.
- A new display is a constant and a row in `client/debug_overlay.go`, and a check of
  `Debug.Shows` in what draws it. A new command is a case in `execute`.

Everything in `internal/game/client/debug` that draws or reads a key checks its display
first and costs nothing when it is off. Something worth seeing while working on a system is
added there and not printed. The one thing there that does not wait for a display is the
shake of the camera at a breach, which is part of the game and lives beside the key that
breaches.

## Menus and screens

`internal/game/client/menu`.

- `Screens` makes every view the game moves between. The menus lead to the game and the
  game opens menus, so the one value that can make each is built where the program starts
  (`cmd/lunar-fever/main.go`) and handed to both. That is what keeps the packages from
  importing each other.
- A menu is a list of entries and what each does, inside a transition, so it fades
  ([engine.md](./engine.md)). Up and down move through the entries and wrap, and enter
  chooses.

  | Menu      | Entries                                                                   | Opened by                  |
  | --------- | ------------------------------------------------------------------------- | -------------------------- |
  | main      | Download update (when there is one), Play, Tile editor, Exit              | starting the game          |
  | pause     | Resume, Main menu, Feedback, Exit. Space resumes as well; escape does not | escape in the game         |
  | editor    | Save, Cancel, Main menu. Escape closes it                                 | escape in the editor       |
  | objective | none: a panel with the objective, for as long as tab is held              | tab in the game            |
  | feedback  | none: a box to write in. Enter sends it, and escape closes it             | Feedback in the pause menu |
- **`menu.Load` replaces every view with a new one and builds it off the game's thread**, with
  a spinner turning meanwhile. What it builds may read files and compute. Whatever touches
  the window (a texture, a draw) belongs in the `Init` of the view it returns.
- A pause menu is over the game and takes its focus. It is an overlay only while it closes,
  so the game resumes as the menu fades.
- **The feedback box is a view over the pause menu** (`menu/menu_feedback.go`), and takes
  its focus, so a space typed in it resumes nothing. It reads the characters the keyboard
  typed and not keys ([engine.md](./engine.md#input-and-the-camera)), and takes the
  printable characters of ASCII, which are what the font draws, up to 1000 of them.
  Sending waits on the network, which the game's thread never does: a goroutine sends
  ([releases.md](./releases.md#feedback)), and the box reads how that went on a later
  update and says so under itself. What was sent is cleared, and what was not stays in
  the box for enter to try again. A test puts its own sender on the `Screens`, so none
  reaches the server.
- `LUNAR_FEVER_START=gameplay` starts in the game without the menu or the update check,
  for unattended runs ([profiling.md](./profiling.md)).

## Testing without a window

`internal/game/client/clienttest` builds what a test of the client needs: an engine context
that has a keyboard and a mouse and no window, a `GameContext` over a small map (and ones
over a map with a wall to breach and a map with a door to lock), and `Press`, `Release`,
and `Point` to act as the player. `Point` puts the mouse at a point of the window, which
is the same point of the world for as long as the test leaves the camera where it starts.

- A test calls a system's `Process`, or a view's `Update`, and looks at the world. It never
  calls `Init` on something that draws or renders a view, since those need a window.
- This works because the engine makes nothing on the GPU until it is first used, and
  because a system's constructor loads nothing.
- What a control does is asserted on the world (where the body went, whether the door is
  locked), and not on what would be drawn.
