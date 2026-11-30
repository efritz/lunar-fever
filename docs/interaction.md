# Interactions and the radial menu

What the player can work at, and the menu they choose what to do from. Read this before
adding something to work at or an action, or changing how the menu is opened, drawn, or
slows the game.

## In the world

`internal/game/world/interactable.go` decides everything that does not need a window, so it
is tested without one:

- An `Interactable` is something of the base that a scientist can work at: where its middle
  is and what it is. Today it is a doorway.
- `InteractableFor(ctx, scientist)` is the nearest one within `InteractionReach` of a
  scientist who is free to interact (`CanInteract`: alive, standing, and over the last
  time). `InteractableInReach` is the same from a point.
- `Choices(ctx, target)` is the actions it offers, each with whether it can be done as
  things stand. **What a thing offers does not change with its state**: a door always
  offers `Lock` then `Unlock`, and the one that does not apply is disabled. An action is
  then always in the same place on the menu.
- `Interact(ctx, target, action)` does one, and refuses one that is disabled.

To add something to work at, give `Interactable` what names it, find it in
`InteractableInReach`, and list its actions in `Choices` and `Interact`. To add an action,
add an `Action` with a `Label` and handle it in those two.

## The menu

- `client.InteractionMenu` (`internal/game/client/interaction_menu.go`) is the state of the
  menu, kept on the `GameContext`: whether it is open, what it was opened on, its choices,
  and which the mouse points at. The first choice is at the top of the ring and the rest go
  clockwise (`WedgeAngle`). `WedgeAt` says which wedge an offset from the middle points
  into: only its direction matters, however far out it is, and nearer the middle than
  `InteractionMenuDeadRadius` it points at none.
- `controls/interaction_system.go` works it. `e` newly down opens it on
  `InteractableFor` the player. While the key is held the wedge toward the mouse is
  highlighted. Letting the key go does the highlighted choice, if it is enabled, and plays
  the player's reach (`InteractionComponent.Interacting`, for one update, with the
  cooldown). Letting go on the middle or on a disabled choice does nothing.
- The menu closes without a choice when the player dies, when what it was opened on is no
  longer the nearest thing in reach, and when the game loses the focus to another view.
- While it is open the player stands and faces what it is open on
  (`controls/player_movement_system.go`): the mouse is choosing, and the keys would walk
  them out of reach.
- **The world runs `InteractionMenuSlowdown` times slower while the menu is open.**
  `Gameplay.Update` hands the systems a shorter `elapsedMs`. Every system still runs on
  every update, so no key press is missed, and everything in the world is worked out from
  the time it is handed, so nothing else has to know. The camera slows with it.
- `render/interaction_menu_render_system.go` draws it in the world, centered on what it is
  open on, so its size follows the camera's zoom. The sprite batch draws rectangles, so a
  wedge is a fan of them along the radii of the ring, in opaque colors: the slices overlap
  toward the middle, and a color that let the ground through would be darker there.
  `render/interaction_render_system.go` draws the `e` beside the player while there is
  something to open the menu on.
- `render/door_render_system.go` draws a locked door in red.
