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
overlay is on, whether the player is driving the rover, and the open radial menu.

- A system of the client takes the `GameContext`. Anything that could be decided without a
  window is decided in the world and called from here, so that it is tested there.
- State of the client lives on the `GameContext` or on a system, never in a package
  variable (`package_state` linter).

## The gameplay view

`internal/game/client/gameplay/gameplay.go` builds the world from a level, an update
manager, and a render manager, and is the only place the systems of the game are listed.

- **Update** is `systems.Add` from the world with the client's controllers in the place the
  world leaves for them, and then the camera director.
- **Render** is one manager whose layers are the draw order, from the ground up: the
  regolith, the base, the scientists and the rover, the doors, the prompt, the badges, and
  the radial menu on top. Debug drawing sits between them at the height it belongs. A new
  render system takes the layer of what it should cover.
- The view sets the camera's matrix around the render systems. What is drawn in the world's
  space goes through the sprite batch, and the interface is drawn in window space.
- A view without focus (a menu is over it) closes the radial menu and does nothing else, so
  the game is paused by not being updated.
- **Slowing the game is scaling the time each system is told**, never skipping updates:
  while the radial menu is open every system still runs on every update, so no key is
  missed.
- The keys the view itself reads: escape for the pause menu, tab for the objective, space to
  bring the camera to the player, `p` for the debug overlay.

## Controls

`internal/game/client/controls`. Each is a system that reads input and calls into the
world, and runs as a controller ([world.md](./world.md)).

| System            | Does                                                                         |
| ----------------- | ---------------------------------------------------------------------------- |
| player movement   | `w` `a` `s` `d` walk, shift walks faster, and the player faces the mouse      |
| rover movement    | `r` gets in and out of the rover, and `w` `a` `s` `d` then drive it           |
| camera movement   | the arrow keys pan and the wheel zooms                                       |
| interaction       | holding `e` opens the radial menu on what is in reach, and letting go chooses |
| damage key        | `b` hurts the player, standing in for hazards that do not exist yet          |
| npc command       | a left click sends the npcs to that point                                    |

A control decides nothing that the world could: it turns keys into a call such as
`world.SteerBody`, and the rule about what happens is in the world.

## The camera

`internal/game/client/camera_director.go`.

- **The camera does not follow the player.** It is panned by hand, and space eases it to
  the player.
- `AddShake` keeps the larger of the shake under way and the one asked for, and the shake
  fades with time. Today only a breach shakes it.
- The shake draws on `math/rand`, which the world may not: a camera shake is not part of
  the world, and nothing the simulator prints depends on it.

## Drawing

`internal/game/client/render` draws the game, `internal/game/client/maprender` the tile map
(for the game and the editor both), and `internal/game/client/debug` the overlay.

- A render system reads the world and writes nothing to it.
- **Nothing drawn from the mesh, the rooms, or a breach is kept between frames.** A breach
  replaces them, so a render system asks the world again each frame.
- Draws that share a texture are kept together, because a change of texture sends the batch
  ([engine.md](./engine.md)). The npc badges draw every square and then every letter for
  that reason.
- Textures are loaded in a system's `Init`, which runs on the game's thread once there is a
  window, and never in its constructor.

## The debug overlay

`p` turns it on. It draws colliders, rooms and their pressure, the doorways between rooms,
the navigation mesh and graph, each npc's path and the rooms it may not enter, the flow of
air and the force on bodies during a decompression, and the update and frame rates. With it
on, `x` breaches the wall under the mouse.

Everything in `internal/game/client/debug` checks `Debug` first and costs nothing when it is
off. Something worth seeing while working on a system is added there and not printed.

## Menus and screens

`internal/game/client/menu`.

- `Screens` makes every view the game moves between. The menus lead to the game and the
  game opens menus, so the one value that can make each is built where the program starts
  (`cmd/lunar-fever/main.go`) and handed to both. That is what keeps the packages from
  importing each other.
- A menu is a list of entries and what each does, inside a transition, so it fades
  ([engine.md](./engine.md)).
- **`menu.Load` replaces every view with a new one and builds it off the game's thread**, with
  a spinner turning meanwhile. What it builds may read files and compute. Whatever touches
  the window (a texture, a draw) belongs in the `Init` of the view it returns.
- A pause menu is over the game and takes its focus. It is an overlay only while it closes,
  so the game resumes as the menu fades.
- `LUNAR_FEVER_START=gameplay` starts in the game without the menu, for unattended runs
  ([profiling.md](./profiling.md)).

## Testing without a window

`internal/game/client/clienttest` builds what a test of the client needs: an engine context
that has a keyboard and a mouse and no window, a `GameContext` over a small map, and
`Press`, `Release`, and `Point` to act as the player.

- A test calls a system's `Process`, or a view's `Update`, and looks at the world. It never
  calls `Init` on something that draws or renders a view, since those need a window.
- This works because the engine makes nothing on the GPU until it is first used, and
  because a system's constructor loads nothing.
- What a control does is asserted on the world (where the body went, whether the door is
  locked), and not on what would be drawn.
