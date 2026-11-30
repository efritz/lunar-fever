# The client

The running game: the view that plays a world, the systems that read the keyboard and
mouse, what draws a frame, the camera, the debug overlay, and the menus. Read this before
adding a control, a render system, a menu, or a screen, and before writing a test of any of
them. The world it plays is in [world.md](./world.md) and what it is built on in
[engine.md](./engine.md). The radial menu is in [interaction.md](./interaction.md), the
editor in [editor.md](./editor.md), and the update check in [releases.md](./releases.md).

## The `GameContext`

`internal/game/client/context.go`. It embeds the `World` and the engine's `window.Context`,
and adds what only the running game has: the camera and its director, whether the debug
overlay is on, whether the player is driving the rover and how far its tires are turned,
the open radial menu, and the manager of the npcs' pathfinding components.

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
- **Render** is one manager whose layers are the draw order, from the ground up. Systems
  that share a layer draw in the order they were added. A new render system takes the
  layer of what it should cover.

  | Layer | Draws                                                                   |
  | ----- | ----------------------------------------------------------------------- |
  | 0     | the regolith                                                            |
  | 1     | the base, and with debug on the navigation mesh and graph               |
  | 2     | debug: the tint of each room, the flow of air                           |
  | 3     | the scientists, the rover                                               |
  | 4     | debug: colliders                                                        |
  | 5     | the doors                                                               |
  | 6     | the `e` prompt                                                          |
  | 7     | debug: room labels, the graph over the rooms, the breach target, bursts |
  | 8     | debug: npc routes and paths, the force of air on bodies                 |
  | 9     | the npc badges                                                          |
  | 10    | the radial menu                                                         |
- The view sets the camera's matrix around the render systems. What is drawn in the world's
  space goes through the sprite batch, and the interface is drawn in window space.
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

## Controls

`internal/game/client/controls`. Each is a system that reads input and calls into the
world, and runs as a controller ([world.md](./world.md)).

| System            | Does                                                                                      |
| ----------------- | ----------------------------------------------------------------------------------------- |
| player movement   | `w` `a` `s` `d` walk, left shift walks half again as fast, and the player faces the mouse |
| rover movement    | `r` takes and gives back the wheel of the rover, and `w` `a` `s` `d` then drive it        |
| camera movement   | the arrow keys pan and the wheel zooms (`camera.Controller`, [engine.md](./engine.md))    |
| interaction       | pressing `e` opens the radial menu on what is in reach, and letting go chooses            |
| damage key        | `b` takes 15 of the player's 100 health, standing in for hazards that do not exist yet    |
| npc command       | a left click sends the npcs to that point                                                 |

Two systems of the debug overlay run as controllers too: the `x` key that breaches, and
the one that shakes the camera when anything is breached.

**A control decides nothing that the world could**: it turns keys into a call such as
`walking.SteerBody`, and the rule about what happens is in the world, where the simulator and
the tests of the world have it too. Three things do not hold to this yet, and a change near
one of them is the time to move the rule:

- The time a scientist takes to get over an interaction is counted down in
  `controls/interaction_system.go`, though `world.CanInteract` reads it
  ([interaction.md](./interaction.md)).
- How the rover turns is in `controls/rover_movement_system.go`. It turns, and its tires
  straighten, by the time that has passed, at rates that are radians per millisecond.
- `r` moves nobody. The player's body stays where it was and is not steered while the rover
  is driven, and the wheel can be taken from anywhere on the map.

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
  ([engine.md](./engine.md)). The npc badges draw every square and then every letter for
  that reason.
- Textures are loaded in a system's `Init`, which runs on the game's thread once there is a
  window, and never in its constructor.
- A render system is told the time since the last frame as it passed. Slowing the game
  slows the world and not what animates it, so a sprite's frames turn over at their usual
  rate while the radial menu is open.
- An open door is not drawn, and a locked one is drawn in red. The npc badges are always
  drawn, with the overlay or without, and not for an npc that has fallen.

## The debug overlay

`p` turns it on. It draws colliders, rooms and their pressure, the doorways between rooms,
the navigation mesh and graph, each npc's path and blocked spots and the rooms it may not
enter, the flow of air and the force on bodies during a decompression, and the update and
frame rates. With it on, `x` breaches the wall or door under the mouse.
[rooms.md](./rooms.md#seeing-it) says what each mark of the rooms and the air means.

Everything in `internal/game/client/debug` that draws or reads a key checks `Debug` first
and costs nothing when it is off. Something worth seeing while working on a system is added
there and not printed. The one thing there that does not wait for `Debug` is the shake of
the camera at a breach, which is part of the game and lives beside the key that breaches.

## Menus and screens

`internal/game/client/menu`.

- `Screens` makes every view the game moves between. The menus lead to the game and the
  game opens menus, so the one value that can make each is built where the program starts
  (`cmd/lunar-fever/main.go`) and handed to both. That is what keeps the packages from
  importing each other.
- A menu is a list of entries and what each does, inside a transition, so it fades
  ([engine.md](./engine.md)). Up and down move through the entries and wrap, and enter
  chooses.

  | Menu      | Entries                                                         | Opened by            |
  | --------- | --------------------------------------------------------------- | -------------------- |
  | main      | Download update (when there is one), Play, Tile editor, Exit    | starting the game    |
  | pause     | Resume, Main menu, Exit. Space resumes as well; escape does not | escape in the game   |
  | editor    | Save, Cancel, Main menu. Escape closes it                       | escape in the editor |
  | objective | none: a panel shown for as long as tab is held                  | tab in the game      |
- **`menu.Load` replaces every view with a new one and builds it off the game's thread**, with
  a spinner turning meanwhile. What it builds may read files and compute. Whatever touches
  the window (a texture, a draw) belongs in the `Init` of the view it returns.
- A pause menu is over the game and takes its focus. It is an overlay only while it closes,
  so the game resumes as the menu fades.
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
