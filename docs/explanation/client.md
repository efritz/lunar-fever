# The client

**Kind:** explanation

The running game: the view that plays a world, the systems that read the keyboard and
mouse, what draws a frame, the camera, the debug overlay, and the menus. Read this before
adding a control, a render system, a menu, or a screen, and before writing a test of any of
them. The world it plays is in [world.md](./world.md) and what it is built on in
[engine.md](./engine.md). The radial menu is in [interaction.md](./interaction.md), the
editor in [editor.md](./editor.md), and the update check in [releases.md](./releases.md).

## The `GameContext`

`internal/game/client/context.go`. It embeds the `World` and the engine's `window.Context`,
and adds what only the running game has: the camera and its director, which displays of the
debug overlay are up, the open radial menu, the open panel of a locker's slots, and the manager of the npcs' pathfinding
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
  - **The scene** (layers 0 to 5) is drawn into a target of its own while an effect is
    moving the picture, and over the window itself while none is.
  - **The distortion** is what `client/effects` draws into a second, smaller target: for each
    part of the picture of the world, how far to move it, in units of the world. The
    effects are in `newDistortionSystems`, each drawn through the camera like the scene.
  - **The composite** (`effects.Composite.Render`, in the `scene`, `distortion`, and
    `composite` telemetry spans) then draws the scene over the window, moved by the
    distortion. Where nothing was drawn into the distortion the picture is the scene to the
    byte, so a frame in which no ring is going out (`Shockwaves.Active`) and no wind blows
    (no burst, and a flow field that holds nothing, `FlowField.Quiet`) is the systems of the
    scene drawn over the window and nothing else: no scene target, no distortion buffer, and
    no pass. That is every frame of a base that nothing has breached. The frame after the
    last burst ends is still the full pass, as are those of the second after it in which the wind dies away.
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
  | 2     | the grates of the vents, the switches of the doorways, then debug: the tint of each room, the flow of air |
  | 3     | the objects on the floor, the scientists, the rover                     |
  | 4     | the dust, then debug: colliders                                         |
  | 5     | the doors                                                               |
  | 6     | the `e` prompt                                                          |
  | 7     | debug: room labels, the graph over the rooms, the breach target, bursts |
  | 8     | debug: npc routes and paths, the force of air on bodies                 |
  | 9     | the npc health bars and badges (one system, one pass over the npcs), the ring around a body the player can switch to, and the ring of what an npc suspects |
  | 10    | the radial menu                                                         |
- The view sets the camera's matrix around the render systems. What is drawn in the world's
  space goes through the sprite batch, and the interface is drawn in window space.
- **The interface is a second manager** (`newInterfaceSystems`), drawn after the first with
  no camera, so a point it draws at is a pixel of the window. Today it holds the player's
  health and, above it, what they carry, and the objective in the top left corner, over which the panel of a locker's slots is drawn while it is open. The controls are not drawn over the game: they are a panel of the pause menu. Something that should stay put on the screen goes there, and something that
  should stay on a body goes in a layer above.
- A view without focus closes the radial menu and does nothing else, so the game is paused
  by not being updated. The pause menu takes the focus. The objective, shown while tab is
  held, is an overlay and does not: the game goes on beneath it.
- **Slowing the game is scaling the time each system is told**, never skipping updates:
  while the radial menu is open every system still runs on every update, so no key is
  missed. The time is divided by `client.InteractionMenuSlowdown` and the remainder is
  carried, so most updates of a millisecond are then told of no time and none of it is
  lost.
- The keys the view itself reads: escape for the pause menu (not while the locker panel is up, which
  escape shuts; the pause menu takes escape too, to resume, one update late so that the game does
  not read the same press), tab for the objective, `p` for the debug overlay.

## Effects

`internal/game/client/effects`. The pictures that are made by moving the picture of the
world, after it is drawn.

- **A charge that goes off, and a breach, send a ring through the picture** (`Shockwaves`):
  it goes out from where the charge lay, or from the middle of a wall breached by anything
  else, in 700 ms (`shockwaveMs`) to three tiles, slowing, widening, and fading before
  it gets there, and moves what is under it by up to 18 units. It begins on the
  `ChargeDetonated` or `WallBreached` event and counts its age in the time of the frame. A
  breach within a tile of a ring that has only just begun is the charge's, and gives no second.
- **The air goes in the picture as gusts of flecks** (`Gusts`, a system of the scene in
  layer 4, and `flowGrid`), with the debug overlay or without. Nothing is drawn of the air
  itself, so that only the flow is implied. The force that a burst puts on a body at the middle of
  each tile of the map (`World.PressureForce`) is worked out into a grid of two floats a tile,
  and while a burst is under way a gust begins every tenth of a second or so (`gustIntervalSec`),
  **more often and with faster flecks while the blast is strong**: the interval is divided by
  `gustRate`, the greatest force on the grid (`flowGrid.peak`) over `gustFullForce` (2), from a
  quarter to three, and the speed of the air is the square root of the force over the same,
  up to 1.5 times 650. The blast of a burst begins at 8 and is nearly gone in a second
  ([rooms.md](./rooms.md#decompression)), so the gusts come thick and fast and then thin out
  and stop (no gust begins where the force is under `gustFlowMin`) as the force falls, while the
  flecks already there are carried on for their life:
  8 to 16 light white flecks in a cloud on a tile picked at random where the force is at least
  `gustFlowMin`. Each fleck is carried by the grid under it, coming to the speed of the air
  (up to 650 units a second, and in a blast up to a half more) and going on, slowing, if it leaves it, drawn as a short line
  stretched along its way (`gustStretchSec`), fading in and out over its life of about 0.9 second,
  which carries it well past the hole. They use a random source of their own and are made from the
  pressure without changing it.
- The grid is rebuilt on each frame that a burst is under way, and when the last ends (a door shut,
  a hole sealed) it is eased to zero in a straight line over `windDecaySec` (1 second): no new gust
  begins, and the flecks there are fade with it. The tiles past the hole of a burst are not ones
  that it empties, but the air goes out through them, so the seven after the hole
  (`pastHoleReach`) are given 0.6 of the force at the hole, falling in a line to nothing
  (`pastHoleShare`). A base that nothing has breached costs nothing.
- **The dust is a drawing of the world's motes** (`Dust`, a system of the scene in layer 4).
  What the motes are, where they come from, how the air carries them, how a wall holds them,
  and how a body that walks stirs them is the world's ([world.md](./world.md#motes),
  [rooms.md](./rooms.md#what-carries-a-mote)): the client makes and moves nothing, and draws
  those of `World.Motes` that are in view. Dust is a dark speck (`dustColor`) and poison a
  green one (`poisonColor`), drawn at a size of 2 to 5 units. A mote that is going faster
  than 35 units a second is drawn as a line along its way, as far as it goes in 35
  milliseconds.
- **What the draw adds is a fade**: a mote is faint as it begins and as it ends (1.2 and 2.5
  seconds, `dustFadeInSec` and `dustFadeOutSec`), fainter the lighter its `Shade` is,
  and thinner as the air it hangs in is, so a room is seen to lose its dust as it loses its
  air. The darkest mote in full air has 0.85 of its color (`dustAlpha`). Poison is
  drawn stronger than dust of the same shade (a shade of 0.6 to 1).
- Motes go as the world does, so while the radial menu slows the world they are slowed with
  it. The game gives its world a seed from the shared random source
  (`world.WithSeed(rand.Int63())` in `NewGameContext`), as the camera shake draws on it, so
  the motes are not the same twice.
- The shaders are in `effects/shaders` and embedded in the package. The ring is drawn by a
  fragment shader over a square, and its parameters are the sprite's color: a color is four
  floats that reach the shader as they were given, so `r` is the radius, `g` the width, and
  `b` the strength, and none of them is held to one.
- A test of a shader draws it into a float target and reads the target back with
  `rendering.ReadPixelsFloat`, which keeps the sign that a byte cannot.

## Screenshots

The game can be played by script, with its window hidden, so that something that cannot sit
at a window sees what is drawn. It is the real client with the window, the sound, and the
network turned off, and a view that puts itself above the others takes the picture
(`internal/game/client/screenshot`). What the tool accepts is in
[the screenshot tool](../reference/screenshot-tool.md), and taking one is
[a how-to guide](../how-to/take-a-screenshot.md).

## Controls

`internal/game/client/controls`. Each is a system that reads input and calls into the
world, and runs as a controller ([world.md](./world.md)).

The systems are player movement, rover movement, camera movement (the wheel zooms, through `camera.Controller.Zoom`,
[engine.md](./engine.md)), camera follow (keeps the camera on the player, and eases it to a body the player switches
into first), interaction, the locker panel (below, under Drawing), the damage key (which, while the `cheats` display is up, exists to try out
a wound without finding a hazard), the poison key (which, with the same display up, releases poison at the mouse), and
the npc command (the click that sends the npcs to a point, which, with the `cheats` display up, exists to try out how they move). The key each reads is listed in
[controls](../reference/controls.md).

Two systems of the debug overlay run as controllers too: the `x` key that breaches, and
the one that shakes the camera when anything is breached or a charge goes off.

**A control decides nothing that the world could**: it turns keys into a call such as
`walking.SteerBody`, and the rule about what happens is in the world, where the simulator and
the tests of the world have it too.

**A scene limits the keys** by `World.SceneAllows` ([world.md](./world.md)): while a cutscene runs
the player's body brakes and does not turn to the mouse, the rover brakes, the radial menu, a slot
panel, and a drag close, and `q` does nothing; a prompt takes the inputs it does not list; escape
always opens the pause menu, which has Skip scene while a cutscene or the tutorial runs. A prompt
does not slow the world.

The rover is the example to follow. `controls/rover_movement_system.go` only writes what the
keys ask onto the `world.RoverComponent` of the rover the player is driving, and brakes it
while the radial menu is open. How that drives the rover, and getting in and out of it, are
the world's ([world.md](./world.md#the-rover)).

## The camera

`internal/game/client/camera_director.go`.

- **The camera follows the player.** On every update the camera follow system
  (`controls/camera_follow_system.go`) moves the middle of the view toward the middle of the
  body the player holds **by a spring** (`cameraSpring`: stiffness `cameraSpringOmega` of 14 radians a
  second, damping `cameraSpringDamping` of 0.55, worked out in steps of at most 8 ms), so it is a little
  elastic: a body at its full walking speed is a little under a half a tile ahead of the middle of the
  view, and one that stops is overshot by an eighth of that, once. The first update after the spring
  begins, and a body further than ten tiles from the middle of the view, are jumped to. Nothing pans
  it: the arrow keys and the space bar do nothing to it, and only the wheel
  zooms. When the player moves into another body it hears `EntityPossessed` and has the
  director ease the camera to that body over 600 milliseconds, and does not follow until the
  ease is over, when the spring begins again at the body, at rest.
- **A cutscene can hold the camera** (`World.SceneCamera`, [world.md](./world.md)): the follow system
  has the director ease the camera to each camera step's body or tile over the step's time, and then
  follows the body by the spring, or holds still on the tile. When the scene lets it go, the camera
  eases back to the held body over 600 milliseconds as after a switch, and a scene that was skipped
  gives it back at once. The shake and the zoom are the player's throughout.
- **`q` moves the player into the next host** (`controls/host_switch_system.go`): it asks
  `world.NextHost` for the infected scientist after the held body and `Possess`es it, wherever it
  is, so the camera eases to it and the body left stands where it was left. It does nothing with
  one host, and while a radial menu, a slot panel, or a drag is up.
- `AddShake` keeps the larger of the shake under way and the one asked for. A shake loses
  one of its magnitude for each millisecond, so its magnitude is also how long it lasts.
  Today only a breach and a charge that goes off shake it.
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
  place that knows what a sprite is called, which file is a tile (`Tiles`) or a
  fixture (`Fixture(name)`), and which frames make an animation. It is found in the atlas once, when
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
- **A scene's lines are text** (`render/scene_line_render_system.go`). A line whose speaker is on
  the screen is drawn over the speaker, wrapped, under the speaker's name (an overlay); one whose
  speaker is off the screen is a subtitle at the bottom of the window, after the name. A prompt is
  drawn in a plate at the top of the window, and "Esc to skip" in the corner while a cutscene or the tutorial runs
  (both on the interface layer).
- **A robot vacuum is drawn as the sprite of its item** (`render/robot_render_system.go`,
  `world/item/robot`, a round body with a sensor at its front), a pixel wider than its collider and
  turned as its body is, with the scientists. Being an npc, it has the badge of its behavior and its
  bar of health over it, and the ring of suspicion, which it always shows ([world.md](./world.md#robots)).
  **A robot that has been destroyed is drawn as its wreck** (`Sprites.RobotWreck`,
  `world/robot_wreck`, a placeholder of its body broken in three pieces pushed apart, 40 pixels
  across, drawn at a unit a pixel and turned as it was); `robotLookOf` says which, and is what is
  tested. A wreck has no badge, bar, or ring, as a fallen scientist has none, and a robot makes no
  sound when it is hurt or wrecked.
- An open door is not drawn, and a locked one is drawn in red, one an air lock keeps shut for someone at it in amber
  ([rooms.md](./rooms.md#air-locks)), and one that is operated (its doorway has a switch, or it is an air lock door)
  in pale blue, so that it is told from a door that opens for whoever is near. **An air lock door is drawn with a
  sprite of its own** (`Sprites.AirLockDoor`, 64 by 8, framed and striped toward a seam), across a strip 10 units
  thick centered on its edge (`airLockDoorBounds`), where an ordinary door's two bodies cover 6, so that it is told
  from an ordinary door at a glance, while its air lock is one and after a breach has ended it
  (`World.IsAirLockDoor`). It is how thick it looks and not how thick it is: its bodies are those of any door, which
  the navigation mesh is inset from. The colors here are laid over it as over any door. A shut door of an air lock
  is in the color of its air instead (`airLockDoorColor`, from `World.AirLockDoorAir`): green where the chamber and
  the room beside it are at one pressure, violet where they are not, light violet while the chamber is being brought
  to one, grey while there is no pressure to read. Amber comes first: it is set while the player is at a door of an
  air lock that the rules would not open, which is why `Open` is grey. A door held open, by hand or by a keycard, is not drawn. The switch of a doorway
  is drawn on its tile as the sprite of its item (`render/switch_render_system.go`). A rover door is
pale blue while it is shut and yellow while it opens (`roverDoorColor`, placeholders for sprites of its
own), and it is not drawn once it can be passed ([world.md](./world.md#doors)). The npc badges are always
  drawn, with the overlay or without, and not for an npc that has fallen.
- **What follows the player is found through `PlayerCollection` on every update and frame**,
  and not kept: the controls, the HUDs, the prompt, and the centering key read the body the
  player is now. A switch of bodies ([world.md](./world.md#the-controlled-body)) therefore
  needs nothing of them but the menu, which the interaction system closes when it hears
  `EntityPossessed` (the switch the world makes of itself when the body falls included), and nothing of the cooldown, which the world sets and counts
  ([interaction.md](./interaction.md)). A body that was left is an npc and is drawn as one,
  with a health bar and a badge.
- **The ring around a body the player can switch to** (`render/switch_marker_render_system.go`)
  is a twelve-sided line in a placeholder green around each scientist that is infected and
  alive, other than the one the player is, in the overlay.
- **What an npc suspects is a ring over its head, with no number** (`render/suspicion_render_system.go`,
  layer 9). An npc at or above `suspicion.wary_at` has a ring that fills clockwise from the top
  with its level, over the whole of the range (`suspicionMarkAt`, a pure function of the points, tested
  without a window): a pale yellow while it is wary, and a bright orange-red once it watches, when a
  line also goes from it along the way it faces. A calm npc, and one that is fallen or infected,
  draws nothing, so a base at rest draws no mark. The placeholder colors are in the file. The system
  keeps nothing. The `suspicion` display of the overlay writes the points beside each npc that has
  any.
- **The infection under way is a line and a ring** (`render/infection_render_system.go`).
  From the controlled body to the scientist it is infecting, in a placeholder green, the
  line brightens and thickens as `World.Infecting().Progress()` goes from zero to one, and a
  ring about the target closes in to the size of its body. The system keeps nothing, and
  draws in the overlay.
- **Health is always shown, with the overlay or without** (`render/health_bar.go`). A
  living npc has a small bar over it, above its badge, and the player's is a bar and a
  number in the bottom left corner of the window (`render/health_hud_render_system.go`).
  Both are green, amber under six tenths, and red under three. The fallen have no bar. **Beside the
  player's bar is an air monitor** (`drawMonitor`): the pressure of the room the body is in and the
  oxygen in it (`P 1.00  O2 100%`, the pressure as a percent of a full atmosphere), red under the
  pressure that can be breathed, and for a body in a suit a second line with the air left in its canister (`SUIT O2 87%`,
  rounded up, red under a fifth; none for a suit with no canister), which is what the wearer breathes while the helmet is shut. It is laid out again only when a number changes.
- **Text that does not change is laid out once** (`Font.Prepare`, [engine.md](./engine.md#drawing)):
  the title of the objective in `Init`, and the health number
  and the count of hosts again when it changes, so that a frame lays out no text for
  the interface.
- **The objective is always shown** (`render/objective_hud_render_system.go`): what is
  asked, and under it how many scientists are infected, uninfected, and dead, and under that Patient Zero by title and name
  (`world.PatientZero`, laid out the first time the world has one), in the top left
  corner of the window. The panel that tab holds up says the same in the middle of the
  window (`menu/menu_objectives.go`, with the same line naming Patient Zero). Both ask the world
  ([world.md](./world.md#the-objective)), and the panel is handed the question by the
  game that opens it, since a menu has no world.
- **A charge, case, badge, keycard, crate, suit, or canister on the floor is the sprite of the item that the editor
  draws** (`objectItem`, `sprites.Set.Item`, [editor.md](./editor.md)), turned with its body; an object of a kind with
  no item would be a square of the color of its kind (`objectColor`) with a dark rim. In the inventory, in the held object, and in the boxes of a panel, an object of those kinds is the same sprite
  (`render/object_icon.go`), and a kind with no item is a square of that color with the first letter of its
  name; the number of its place is in the corner of the slot: the key (`1` to `4`) that, held, opens the radial menu on it (`controls/interaction_system.go`, `inventoryKeys`). The inventory is a row of four slots above the player's health
  (`render/inventory_hud_render_system.go`), a place is empty or holds one object,
  and a pickup takes the first empty one. A place is put down from its menu (`Put down`), which is the only way to set something down.
  What a body carries is how the player reads a host: a badge is its role, a keycard where it
  may go. A crate is the sprite of its item at 40 units, and on the hull of a rover that carries it
  (`render/rover_render_system.go`, `cargoOffset`) it is drawn in a row down the middle of the hull,
  turned with the rover. A player who drives a rover sees `Cargo n/m` above the slots of the
  inventory: how many of its cargo slots are full. **The name of the held body is written above the
  slots and above those lines** (`drawHostName`, `hostLabel`: its title and name, and nothing for a body with
  none). The radial menu names a scientist by `world.NameOf`, and the debug console's `what` starts
  its description of a scientist with the same title and name.
- **A rover that runs into something that does not move throws sparks** (`effects/sparks.go`, from `RoverBumped`): three for a light bump and up to twenty-four for the hardest, about fourteen at full speed, flying away from what it hit in a fan, faster for a harder blow, orange fading to red, and gone in about half a second. **A charge that goes off throws 48 all round** (`blastSparks`, from `ChargeDetonated`), at up to 700 units a second. They are the interface's alone, on a random source of its own, and have no effect on the world; the dust of the same bump is the world's.
- **A receiving locker, a rack of suits, a terminal, and an alarm are drawn as the sprite of their item** (`render/set_piece_render_system.go`), half a
  tile across in the middle of their tile and under the bodies; they are not solid. An alarm is a
  button 20 units across against the face of its wall (`Alarm.Button`), whose middle blinks red
  every half second of the world's clock while it is raised, and is heard ([audio.md](./audio.md)). What a terminal
  shows is a plate in the top right corner of the window (`render/terminal_hud_render_system.go`).
- **The slots of a locker are a panel over the game** (`render/locker_panel_render_system.go`,
  `controls/locker_panel_system.go`, `client.SlotPanel`): `Open` on the ring of a receiving locker or a rack of suits (the interaction system shows it) opens it, with the title of what it is (`world.NameOf`), and no key does. **The same panel shows the cargo of a rover** (`client.PanelView`): `Unload` on the ring of a rover opens it with the title *Rover cargo*, its boxes, large ones; enter or a click on a filled slot sets that crate down beside the rover (`world.InteractAtSlot` with `ActionUnload`), and the notice says why not when the rover moves or has no clear side. The locker's panel and it shows the title and the slots as **boxes like those of the inventory** (`SlotView`: `Columns` and `Box` give the
  layout, which is for a locker eight small boxes in two rows of four, and for a rack four, and for the cargo of a rover a row of
  large ones), each with the color and the letter of the kind it holds and its number in the corner, and the
  selected one framed. What the player carries is the inventory at the foot of the window, not listed here, which is lit
  while the panel is up. It is an overlay
  of the interface and not a `menu.Menu` view: the world goes on at its own pace while it is up, as at a
  terminal, and no backdrop covers the window. It is in the look of the menus (their palette and
  `menu.Fit`).
  - **Choosing.** Left and right select a box and wrap, up and down a row of boxes, and
    enter acts: it takes out what a filled slot holds, and puts the object carried last in an empty one. A mouse that
    moves onto a slot selects it (one at rest does not take the selection from the keys), and a click on a
    slot (a press and a release with no drag between) selects it and acts.
  - **Moving objects is dragging** (`controls/inventory_drag_system.go`, `client.InventoryDrag`, `world.MoveItem`).
    A press on a place that holds an object, in the inventory or in the open panel, takes hold of it; the
    object is drawn at the mouse, and the places of the inventory are framed (lit) while the panel is up
    or something is held, and the one it is over brighter. Letting go on another place moves it there, to
    the place it is let go on and not the first free one, and on an object of the same box changes the two
    places; the others do not move. An inventory and a locker trade objects, a cargo area only with itself, and a
    place of the inventory can be dragged to another with the panel shut, which is how they are put in order.
    Letting go on nothing, or escape, does nothing; a move that does not fit says so at the foot of the panel. The press that opened it is not read
    (the panel is opened on the update the key is, and reads input from the next). While the ring (`e`) is
    open the panel reads nothing, and a click on the panel is not the npc command's.
  - **The panel decides nothing.** An action is `world.InteractAtSlot`, so the checks (alive, in reach, the
    cooldown of half a second) and the cooldown are the world's, and a refusal is said at the foot of the
    panel (*No room to carry that.*, *That slot is full.*, *Nothing carried to put in.*, and *Not yet.* while
    the cooldown runs). The ring has no `Put in` or `Take out`: its one place, `Open`, is the panel.
  - **It closes** by escape (which is not also the pause menu's: `Gameplay.Update` leaves the
    pause menu alone while it is open, and the panel's system shuts it in the same update), when the player
    falls, when the locker is no longer the nearest thing in reach (walking away, or something nearer), and when
    the game loses focus. It reads the arrow keys, which pan nothing.
  - **Where it stands is `lockerPanelBounds`** (top left, from `healthHudMargin`, as wide as the objective
    plate and as tall as its rows), and nothing else says: it reads nothing of the objective HUD, and is drawn
    over it while open, so a rethought HUD moves the panel by that one function. `LockerPanelRowAt` is the
    hit test of the mouse over the same layout.
  - **It is written against a list of slots and a title** (`client.SlotView`: a title, `SlotRow`s, and the
    names of what is carried), so that a rack or the cargo of the rover shows its slots in it: only
    `client.LockerView` and the action in `lockerPanelSystem` know that the slots are a locker's.
- **An armed charge blinks red** (`armedLit`, `render/object_render_system.go`): twice a
  second, and eight times a second in the last second of its fuse. The blink is worked
  out from the fuse that is left and not from the time as it passed, so it slows with the
  fuse while the radial menu is open ([world.md](./world.md#charges)).
- **A scientist is drawn in the color of its role** (`render/scientist_render_system.go`, `roleTint`): white for the scientist, a warm orange for a freight handler, which is a placeholder for a uniform. An infected scientist is the green of infection, drawn a little toward its role's color, so that an infected handler is a yellower green than an infected scientist. The role is read from the routine component (`world.RoleKept`), and not from the badge, which allocates. **The head is drawn in the color of the scientist's hair** (`headTintOf`, from `IdentityComponent.Hair`), drawn toward the green of infection as the body is, so that the role (the body) and the infection both still read and the heads of a crew differ; a scientist with no identity has the head in the tint of its role. The fallen head follows the neck down in the same color.
- The images of a scientist's body have no head in them: the head is drawn over the body.
  The neck moves up the image as the body falls, so each frame of the fall has its own head
  and place for it (`fallenHead` in `render/scientist_animation.go`). A new fall animation
  needs a new table there. The fall begins with the first frame a scientist is drawn fallen in, and drops
  whatever animation was queued (an idle or a poke): a frame of the living has no head for a fallen body.
- **A scientist that is short of air gasps** (`world.LowOnAir`, [world.md](./world.md#health-and-death)): one that is
  standing goes through the idle animation at once and over and over, where one at rest waits
  three seconds for it and plays it three times. It is a placeholder for a pose of its own, and walking
  breaks it off. The player's body gasps as well. An npc does nothing else about it.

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
| `suspicion` | the points of suspicion of each npc that has any, beside it (`debug/suspicion_render_system.go`) |
| `cheats`    | nothing drawn: `b` hurts the player, `v` releases poison, a left click sends the npcs to the point, and the console's commands that change the game work, while this is up |

A set names displays worth having up together: `all`, `pathfinding` (`navmesh`, `paths`,
`routes`, `graph`), and `decompression` (`rooms`, `pressure`, `breach`). [rooms.md](./rooms.md#seeing-it) says what each mark of the rooms
and the air means.

**The backtick opens a console in the window**, a REPL over the top of it: the lines typed
and what each answered, and under them the line being typed. It is the one place a command
is typed and the one place an answer is printed. The backtick or escape closes it, whatever is typed or scrolled, and says so: the bar
reads `esc closes`, the first line of a console never used says how to leave it, and `help` ends with it. A name is
a display or a set.

| Line               | Does                                                         |
| ------------------ | ------------------------------------------------------------ |
| `on <name>...`     | shows them                                                   |
| `off <name>...`    | hides them                                                   |
| `toggle <name>...` | hides them if all are shown, and shows them otherwise        |
| `<name>...`        | the same as `toggle`                                         |
| `only <name>...`   | shows them and hides every other                             |
| `list`             | every display and set, and which are shown                   |
| `get [path]...`    | the numbers that tune the world: every one, or those named   |
| `set <path> <n>`   | changes one, and answers with what it is now                 |
| `what`             | what is at the mouse: its kind, state (a rover's cargo, a locker's slots), and the room's air |
| `infect`           | infects the scientist at the mouse (cheats)                  |
| `suspect <points>` | sets the suspicion of the scientist at the mouse, from 0 to 1000 (cheats); `what` says the level of a scientist that keeps one |
| `strange <points>` | sets the strangeness of the infected scientist at the mouse, from 0 to 1000 (cheats); `what` says the level of a host, and "strange" from `StrangeAt` |
| `errand`           | sends the scientist at the mouse on an errand to the middle of a tile (`errand <row> <col> [ms]`), to stand there for the time given or two seconds (`npc.SendOnErrand`); a routine waits it out and goes on at the step it was at (cheats) |
| `send`             | sends every npc, infected or not, to the mouse, which a click does only for the infected ones (cheats) |
| `alarm [reset]`    | says how many alarms are raised; with reset, puts every one back (cheats) |
| `answer`           | sends the scientist at the mouse to answer the raised alarm nearest it by walk, whatever the reach (`npc.Answer`), or says none is raised (cheats); `what` says of an answerer which alarm, whether it is walking or looking, and the time left of it |
| `clock [ms]`       | says the world's clock in game milliseconds; with a time, sets it (cheats) |
| `control`          | takes control of the infected scientist at the mouse, wherever it is (cheats) |
| `give <kind>`      | puts an object of a kind in the inventory of the body you hold (cheats); a crate is too big |
| `stock <kind> [slot]` | puts an object of a kind in a slot of the receiving locker or rack at the mouse, the first empty one unless the slot (from 1) is named (cheats) |
| `suit [put\|seal\|open\|off]` | puts on, seals, opens, or takes off the suit that the body you hold carries, or says its state (cheats) |
| `load <kind>`      | puts a new crate in the cargo of the rover at the mouse (cheats) |
| `unload`           | has the body you hold set down the crate loaded last in the rover at the mouse (cheats) |
| `empty`, `fill`    | takes all the air from the room at the mouse, or fills it (cheats) |
| `npc [infected] [role]` | puts an npc, or an infected one, at the mouse, of a role (`handler`) that keeps its routine from its first step (cheats) |
| `routine`          | where the loop of the scientist at the mouse is: its role, the step it is at ("going to" it, with how far, until it has arrived) and the next, the steps it has done, and whether it is held off, or broken off by an order |
| `bay [open\|close]` | asks the rover door at the mouse to open or shut, and says its state (cheats) |
| `smash`            | wrecks the robot at the mouse, as two blows of the rover do (cheats) |
| `stats [flush]`    | whether play stats are on, the session, and the batches sent, dropped, and queued, the last error, and whether the server stopped them ([play stats](#play-stats)); with flush, takes a sample and sends what is held at once |
| `help`             | the commands                                                 |

**A command is an entry of one table** (`commandTable`, `debug/command_table.go`): a name, its
usage, its line of `help`, whether it changes the game, and the function it runs. `consoleSystem.run`
asks the table after `get` and `set` and before the displays, and `help` lists the table, so a new
command is one entry. A command that changes the game answers that it needs the `cheats` display
unless that is up, as `b` and `v` do; one that only asks, such as `what`, answers always. A command
names a thing as the overlay's breach does, by the mouse: the scientist, object, or doorway whose
middle is nearest it within a tile, and the room under it. The commands that change the game each
call a function of the world, which a test calls too: `world.Infect`, `World.Control` (`Possess` by
the player's own body, with no reach asked), `World.Give` (a kind of `world.ObjectKinds`, which is
every kind that has a name), `World.SetRoomPressure`, and `npc.Create` (`world/setup.go`,
`debug/setup_commands.go`). A room that has a hole in its hull goes on from the pressure that `empty`
or `fill` sets, as it would from any.

In the game, `p` hides the overlay, and shows what it last hid (everything, the first time).
The keys of the console are in [controls.md](../reference/controls.md#the-debug-console).

**`get` and `set` read and change the numbers that tune the world** (`World.Tuning`,
[world.md](./world.md#motes)) by their path: the snake case names of the fields from the top, joined with dots, such as
`motes.dust_density` (`tuning.Paths` lists them, in the order of the struct). A number is changed in place, and
the next update runs on it. A path that is none is answered with the three nearest, a value that the number
cannot hold (not whole, not finite, out of range) with why, and the number is left as it was
(`debug/tuning_commands.go`, run before `execute` by `consoleSystem`).

**A game that is started with `LUNAR_FEVER_TUNING` set to a file reads the numbers from it**
([environment-variables.md](../reference/environment-variables.md)). `tuningReloadSystem`
(`debug/tuning_reload_system.go`), which runs after the systems of the world and is added
only then, reads the file when the game starts, before the motes fill the base, and looks at it every second of the game after that, and when its
time or length has changed lays it over the defaults: JSON of the shape of `world.Tuning`,
`{"motes": {"dust_density": 3}}`, where a number it leaves out is the default, so one taken out is put
back. A file that cannot be read or names what is no number leaves the numbers as they were and says so in the
console, once for each change of the file; a file that goes puts the defaults back. A number set in the console
stays until the file next changes. The simulator is given the same file by its `-tuning` flag, which
is how what was found by playing is run again with the same result.

- **It holds the keyboard while it is open** (`input.KeyboardState.Capture`,
  [engine.md](./engine.md#input-and-the-camera)): no other system sees a key or a character,
  so `w` does not walk, `p` does not hide the overlay, and escape does not open the pause
  menu. Closing it keeps the keyboard silent for the rest of that update. The world goes on
  running, since what the overlays show is the world moving. A game that ends with the
  console open gives the keyboard back.
- `Console` (`debug/console.go`) is the state, with no window and no keys: the line and the
  cursor, the history that up and down go through (a hundred lines), and the log that page
  up and page down scroll (five hundred lines). `consoleSystem` reads the keys among the
  controllers and runs a line with `execute` (`debug/commands.go`), and
  `consoleRenderSystem` draws it, the last of the interface. The line takes the printable
  characters of ASCII, which the font holds.
- A game that is not updated, because a menu has the focus, reads no keys, and the console
  cannot be open then: escape closes it before it could open the pause menu. Which displays
  are up belongs to one game, so a new game starts with none, and so does its console.
- **stdout is output only.** Nothing is read from the terminal the game was started in, and
  it is never put in raw mode, so a panic leaves it as it was found. What is written there
  is what should not affect drawing: the rate the game is going at (`debug/rates.go`),
  which is updates and frames a second, how long a frame took, how many times the
  sprite batch drew for each, the spread of the times of frames and updates (so that a hitch is
  seen), the CPU and GPU time of a frame, and the garbage collections of the second and their longest pause, on one line written over itself once a second. It is told by
  the engine (`window.Config.OnRates`, which `main` points at `RatesLine.Report`) and counted
  for every view, menus included, and nothing is drawn in the window for it, so it is the
  true rate. It is written only where stdout is a terminal, since a line a second would bury
  the rest of a pipe, and `main` takes it off the terminal when the game ends. Something
  else printed to the terminal while the game runs lands in the middle of that line: what the
  game reports while running goes in the window or in a file, not on stderr.
- A new display is a constant and a row in `client/debug_overlay.go`, and a check of
  `Debug.Shows` in what draws it. A new command is a case in `execute`, and `help` lists it.

Everything in `internal/game/client/debug` that draws or reads a key checks its display
first and costs nothing when it is off. Something worth seeing while working on a system is
added there and not printed. The one thing there that does not wait for a display is the
shake of the camera at a breach, which is part of the game and lives beside the key that
breaches.

## Play stats

`internal/game/client/playstats`. While play stats are on, the game sends the release server
batches of samples of what the game was like ([world.md](./world.md#play-stats) counts them,
[releases.md](./releases.md#play-stats) says what the server keeps and what is sent). Nothing
of it makes the game wait: the network is on a goroutine of its own, and the game hands it a
batch with a send that never blocks.

- **A `Session` is one run of the binary**, made by `menu.NewScreens` and held by the
  `Screens` (`Screens.PlayStats`), so it outlives the games played in it. It holds a random id
  made at launch and kept nowhere, the number of the last batch (`seq`, from 1, counted whether
  or not the batch was sent, so a gap the server sees is a batch lost), whether play stats are
  on, and the sender while they are. `cmd/lunar-fever/main.go` calls `Screens.StartPlayStats`
  with the settings file and `LUNAR_FEVER_STATS` (below), hands the session each second's
  `window.Rates` from `OnRates`, and calls `Session.Close` after the window is gone.
- **They are off unless the player turns them on**, with *Share play stats* in the main or the
  pause menu ([menus](#menus-and-screens)), and the choice is kept in the settings file
  (`client/settings`): `settings.json` in `os.UserConfigDir()` under `lunar-fever`, which holds
  `{"share_play_stats": false}` until then. A file that is missing or cannot be read or decoded
  is every default, so off; a write is made beside the file and renamed over it. A machine with
  no configuration directory keeps nothing, and a choice that cannot be kept holds for the run
  and says so in the notices. `client/settings` is the one place that touches the file, as
  `client/savedmap` is for `map.dat`, and `Screens` reads it only from `StartPlayStats`: until
  then it keeps nothing, so no test writes a player's settings.
- **`LUNAR_FEVER_STATS` decides over the file**: `off` keeps play stats off whatever it says,
  and `on` turns them on without it. Either way the menus cannot change them, and choosing the
  entry says why in the notices. `Screens.Offline` keeps them off the same way and gives the
  session a sender that posts nowhere, so the screenshot tool sends nothing.
- **A `StatsSystem` is one game's**, added last of the update in `newUpdateSystems` (so a sample
  counts everything the update did) by `newGameplayOn` when the game has screens; a game a test
  makes without them keeps none. It owns a `world/playstats.Counter` and takes a sample every
  `constants.PlayStatsSampleEveryMs` (10 s) of the world's clock, so a paused game, or the
  radial menu's slow world, samples less. Each sample carries the frame times of the seconds
  since the one before: the median of the seconds' median frame, rate, and thread time, and the
  worst of their 99th percentile and longest frame, 99th percentile update, and collection
  pause (`withRates`, `playstats/batch.go`). The session keeps the rates only while a game is
  played and play stats are on, at most 600 seconds of them.
- **A batch is handed over every sixth sample, at a win or a loss** (in the update after the
  world announces it), **and when the game is left**, to the main menu or by exiting, since the
  view's `Exit` reaches the system's. Turning play stats on in a game starts the counts and the
  cadence afresh, and turning them off drops the samples not yet sent.
- **The `Sender` posts one batch at a time** with `updates.SendStats`. `Offer` puts a batch on a
  channel of ten and returns at once, and a batch with no room is dropped. A batch that fails
  for the network, a 5xx, or a 429 is kept, at most ten (ten minutes of play) with the oldest
  dropped past that, and tried again after 30 s, doubling to 10 minutes, or after as long as
  a 429's `Retry-After` said. A 4xx other than 429 is a batch the server will never take, and
  stops the sender for the session. Turning play stats off stops it at once and drops what it
  holds. At exit `Session.Close` has it post what it holds, at once and once each, and waits at
  most a second; what is left is dropped. Nothing is written to disk.
- **The console's `stats` says what it is doing**, and `stats flush` sends now
  ([the console](#the-debug-overlay)). The console is handed the system with
  `Console.SetPlayStats`, through an interface of its own, so `client/debug` does not import
  `client/playstats`.
## Menus and screens

`internal/game/client/menu`.

- `Screens` makes every view the game moves between. The menus lead to the game and the
  game opens menus, so the one value that can make each is built where the program starts
  (`cmd/lunar-fever/main.go`) and handed to both. That is what keeps the packages from
  importing each other.
- A menu is a list of entries and what each does, inside a transition, so it fades
  ([engine.md](./engine.md)). It is one type, `Menu` (`menu/menu.go`), which the main,
  pause, end, and editor menus all are, with a delegate for what is particular to each, so
  how an entry is chosen is read in one place:
  - Up and down move through the entries and wrap, and enter chooses.
  - **The mouse chooses too.** A mouse that moves onto an entry selects it (the highlight
    follows it), and a click on an entry chooses it. A mouse at rest does not take the
    selection back from the keys, and a click is not read while the menu is fading in, so
    the click that opened it does not choose what is under it. The row of an entry is
    `entryWidth` by `entryHeight` at its place in the column (`rowAt`, `menu_entry.go`).
  - **One style draws them** (`menu/style.go`): a dark backdrop with scanlines and a glow of
    the fever's green rising from the bottom, a column at the left holding the title with its
    rule and a line under it (`SetTitle`), the entries, and the notices at the bottom. The
    selected entry is green on a highlight with a bar, the others are dimmed, and an entry
    added to a menu that is up fades in over `entryFadeMs`. A menu draws no art: a new menu
    is a `Menu` and gets the look, and a color or a size is changed in `style.go` only. What is
    drawn over the game in the same look (the locker panel) takes its palette and `Fit` from
    there, which are exported (`menu.FeverColor`, `TextColor`, `DimTextColor`, `HighlightColor`,
    `NoteColor`, `ErrorColor`, `BackdropColor`) and not repeated.
  - **Notices** are the lines a screen has at its bottom left for what went wrong or what to
    know (`Screens.Report` for an error, red; `Screens.Note` for a line to know, amber; both
    from any thread, each said once). The main menu shows them, so that a failed check for an
    update or a map that cannot be read is seen in the window and not written to a terminal
    that the rate line overwrites.

  | Menu      | Entries                                                                   | Opened by                  |
  | --------- | ------------------------------------------------------------------------- | -------------------------- |
  | main      | Play, Tile editor, Controls, Share play stats, Exit, and Download update under them when there is one | starting the game |
  | pause     | Resume, then Skip scene while a cutscene or the tutorial runs, Main menu, Feedback, Controls, Share play stats, Exit. Space and escape resume | escape in the game |
  | controls  | Back: the list of the controls beside it. Escape closes it                | Controls in the pause or main menu |
  | editor    | Save, Cancel, Main menu. Escape closes it                                 | escape in the editor       |
  | objective | none: a panel with the objective, for as long as tab is held              | tab in the game            |
  | end       | Play again, Main menu, Exit; says whether the fever spread or is gone     | the game being won or lost |
  | feedback  | none: a box to write in. Enter sends it, and escape closes it             | Feedback in the pause menu |
  | play stats | Turn on, Leave off, beside what play stats send and what they do not. Escape leaves them off | Share play stats in the main or pause menu, while they are off |
- **A menu reads input only while it has the focus.** The Controls panel and the feedback box are
  views over the menu that opened them, so a click on Back or an enter in the box is not also
  read by the entries beneath. A view that is closing gives the focus back at once, so the
  panel closes on the update after Back is chosen, and not in the one that the click is in.
- **The controls are one table** (`controlsTable`, `menu/controls_table.go`): the keys and mouse
  buttons a player uses and what each does, with the debug-only ones last, which the panel
  (`menu/menu_controls.go`, `Screens.ControlsMenu`) draws apart in amber. The always-on legend
  over the game is gone. **A key that is added or changed is added or changed in the table and in
  [controls.md](../reference/controls.md)**: `menu_controls_test.go` fails when the Playing table of
  the document and the table differ, and when a key that the controls systems, the camera, the
  game's view, or the console read is in none of its rows.
- **`menu.Load` replaces every view with a new one and builds it off the game's thread**, with
  a spinner turning meanwhile. What it builds may read files and compute. Whatever touches
  the window (a texture, a draw) belongs in the `Init` of the view it returns.
- A pause menu is over the game and takes its focus. It is an overlay only while it closes,
  so the game resumes as the menu fades.
- **The end of a game is a panel over it** (`menu/menu_end.go`, `Screens.EndMenu`). The game
  hears `GameWon` and `GameLost` ([world.md](./world.md#the-objective)), keeps which, and opens
  the panel when the update that announced it is over, once: a menu is not opened in the
  middle of an update. The panel is not an overlay, so it takes the focus and the world is
  not updated beneath it, as beneath the pause menu. Play again loads a new game from the
  same screens as the main menu's Play, but plays no scene: only the main menu's Play
  (`Screens.NewGame`, `gameplay.New` with `newGame`) plays the scenes of the level, the opening and
  the tutorial ([world.md](./world.md#scenes)), unless `LUNAR_FEVER_SCENES=off`. Nor does
  `LUNAR_FEVER_START=gameplay`. A map from the editor with no npc on it is won in its
  first update.
- **The main menu is up before the check for an update has answered**
  (`Screens.StartUpdateCheck`, `menu/menu_main.go`, [releases.md](./releases.md#the-update-check)).
  The check runs on a goroutine that leaves its answer in a channel of one, which the menu
  takes on an update of the game's thread: an update becomes the last entry, an error a
  notice, and a check that never answers costs nothing, since nothing waits for it, quitting
  included. A map saved from the editor that cannot be read is an error that way as well:
  `gameplay.New` reports it and returns the main menu.
- **The feedback box is a view over the pause menu** (`menu/menu_feedback.go`), and takes
  its focus, so a space typed in it resumes nothing. It reads the characters the keyboard
  typed and not keys ([engine.md](./engine.md#input-and-the-camera)), and takes the
  printable characters of ASCII, which are what the font draws, up to 1000 of them.
  Sending waits on the network, which the game's thread never does: a goroutine sends
  ([releases.md](./releases.md#feedback)), and the box reads how that went on a later
  update and says so under itself. What was sent is cleared, and what was not stays in
  the box for enter to try again. A test puts its own sender on the `Screens`, so none
  reaches the server.
- **Share play stats says its state** (*Share play stats: on* or *off*): `Menu.AddChangingEntry`
  asks the entry's text again on every update. Chosen while play stats are off, it opens the
  screen that says what they send (`menu/menu_play_stats.go`, `Screens.PlayStatsMenu`), whose
  Turn on, the entry enter chooses first, turns them on and keeps the choice; Leave off and
  escape change nothing. Chosen while they are on, it turns them off at once, with nothing to
  confirm, and keeps that. **The screen's text is what a player agrees to** (`playStatsText`),
  so it changes with what is sent ([releases.md](./releases.md#play-stats)). The game does not
  ask at first launch.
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

## Decisions

Choices that were made between alternatives, with what each was chosen over and what it
costs. [How to write a document](../how-to/write-a-document.md#where-a-fact-goes) says what
belongs here.

- **The numbers are tuned by a file that the game reloads, and by the console, and a release reads no file.**
  The file is named by an environment variable and is read only when it is set, chosen over a file
  that is looked for in the directory the game runs from, which a player would find and a release would
  read. The reload looks at the file once a second of the game, chosen over a watch of the directory,
  which is a dependency and a thread for a check that costs one `stat`. It costs a delay of up to a second, and
  that a number set in the console is lost when the file next changes.
- **The debug commands are typed in the window and not in the terminal.** Chosen over a
  panel in the terminal the game was started in, which needed raw mode (left on after a
  panic, and not there on Windows), a goroutine for its reads, and ANSI drawing of its own.
  The console reads the keys the game reads, runs on the game's thread, and is drawn by the
  sprite batch, so it is the same on every platform. The cost is that the console covers the
  top of the window while it is open, and that a command cannot be piped in.
- **The end of a game is a panel that takes the focus, and not a state the world stops in.**
  Chosen over a flag the update systems check, or a pause of the world, since a view that is
  not an overlay already leaves the world not updated, as the pause menu does, and adds
  nothing to the update. It costs that the last frame before the panel is not played out, and
  that the panel fades in over a world that is standing still.
- **The frame rate is written to stdout and not drawn.** Chosen over a counter in the window,
  which adds a draw to the frame it measures. The cost is that the rate is read from the
  terminal the game was started in, and is not seen at all from a launcher that has none.
- **A play stats sample is taken on the world's clock, and a batch sent on its sixth sample.**
  A sample every 10 s of world time follows play, so a paused game sends nothing new, and six to
  a batch keeps the requests to about one a minute. Chosen over sampling on wall time, which
  sends samples of a pause. Frame times come from `window.Rates`, which the window measures
  anyway, and not from the telemetry spans, which cost time in every frame they record.
- **Play stats are off until the player turns them on in the menus, and the game does not ask at
  first launch.** Fewer players find a switch than answer a question, which costs data; asking
  every player is the owner's to decide, and until then the game does not. The screen that turns
  them on says what is sent before anything is, and turning them off asks nothing.
- **The session of play stats is the `Screens`', not a game's**, since `Screens` is made once where
  the program starts and handed to every game: its id and `seq` run across the games of a run, and
  `seq` counts every batch made, sent or not, so the server can see a batch lost.
- **`LUNAR_FEVER_STATS` and offline screens decide play stats for the run, and the menus cannot
  change them**, so the owner's runs and the screenshot tool neither read nor write a player's
  settings; choosing the entry says why. `Screens` keeps no settings until `StartPlayStats` names
  the store, so no test writes the settings of the machine it runs on.
- **The test that play stats never make the game wait is a thousand updates**, each handing over
  a batch, finishing against a sender that never returns, with what has no room dropped. Chosen
  over timing the game with and without the system, which on a shared machine is noise.
