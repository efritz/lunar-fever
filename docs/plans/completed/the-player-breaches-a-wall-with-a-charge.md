# The player breaches a wall with a charge

For: **The player breaches a wall with an explosive charge** in [goals.md](../goals.md),
which the owner asked to have started on 2026-11-30.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to.

## Goal

The player sets a charge down by a wall or a door, holds `e` on it, and chooses `Arm`. A
few seconds later it goes off: the charge is gone, the wall or door nearest it is breached,
and the air goes out as it does for any breach. It is seen in the game, and held by a test
that arms a charge beside a hull wall of a world with every system and finds the hole and
the room emptying.

## Context

- A charge is an object ([../../world.md](../../world.md#objects)):
  `internal/game/world/object.go` makes it, and `internal/game/world/inventory.go` picks it
  up and sets it down. On the floor it has a small, light body that is pushed by whoever
  walks into it and carried by a burst of air. Carried, it has no body.
- An object on the floor is an `Interactable` that offers `Take` alone
  (`internal/game/world/interactable.go`, [../../interaction.md](../../interaction.md)).
  What a thing offers is listed in `Choices` and done in `Interact`, and does not change
  with its state: an action that does not apply is disabled.
- `world.Breach(ctx, row, col, edge)` (`internal/game/world/breach.go`,
  [../../rooms.md](../../rooms.md#breaching-a-wall)) takes away the wall or door on an edge
  and does everything that follows from it. It is heard by the decompression system before
  it returns. Today only the debug overlay calls it
  (`internal/game/client/debug/breach_key_system.go`) and the simulator's breach scenarios
  (`internal/game/world/simulation/breach.go`).
- An edge is named by the south or east edge of a tile (`maps.EdgeRef`), and
  `TileMap.HasBarrier` says whether a wall or door stands on a side of a tile
  ([../../world.md](../../world.md#the-tile-map)).
- The systems of the world are listed in `internal/game/world/systems/systems.go`, for the
  game and the simulator alike ([../../world.md](../../world.md#the-update)). A new one is
  added with the `add-a-system` skill.
- Objects are drawn by `internal/game/client/render/object_render_system.go`
  ([../../client.md](../../client.md)).

A charge is *armed* from when `Arm` is chosen until it goes off. Its *fuse* is the time
that is left.

## Plan of work

1. **A charge can be armed, and counts down.** `ObjectComponent` gains whether the object
   is armed and the milliseconds left of its fuse. `world.Arm(ctx, object)` arms a charge
   that lies on the floor and is not armed, with a fuse of `ChargeFuseMs` (three seconds,
   to be tuned in the game), and `world.CanArm` says whether it would. An object offers
   `Take` and then `Arm` (`Choices`, `Interact`): `Arm` is disabled for a charge that is
   armed, and `Take` for one that is armed as well as for a full inventory, so `CanPickUp`
   refuses an armed charge. A charge system, a new file beside the other systems of
   `internal/game/world` and added to `systems.Add` after the controllers, takes the time of each update from the fuse of
   every armed charge. Checked by tests of the world: what an object offers before and
   after it is armed, and that the fuse falls by the time that passed.
2. **A charge whose fuse has run out breaches the wall nearest it.** `world.Detonate(ctx,
   object)` removes the object and breaches the one edge with a wall or door on it that is
   nearest the middle of the charge's body, where it is then and not where it was armed, if
   that edge is within `chargeReach` (half a tile). Of two as near as each other it is the
   first in a fixed order of the sides. With no such edge the charge is spent and nothing
   else happens. The edges asked are those of the tile the charge is in and of the eight
   about it (`world.ChargeTarget`). The charge system calls it when a fuse reaches nothing. Checked by tests
   of the world (a wall, a door, a hull wall named by a tile off the map, a charge in the
   middle of a room, two charges beside the same wall) and by a test over every system
   (`internal/game/world/systems`) that arms a charge beside a hull wall and finds the hole
   in `World.Breaches`, the charge gone, and the pressure of the room falling.
3. **An armed charge is seen to be armed.** The object render system draws an armed charge
   so that it can be told from one that is not, and so that the fuse running down can be
   read from it (a blink that quickens). Checked by a test of what is drawn for each, and
   by seeing it in the game.
4. **The documents say it.** [../../world.md](../../world.md#objects),
   [../../interaction.md](../../interaction.md), and
   [../../rooms.md](../../rooms.md#breaching-a-wall) describe arming, the fuse, and which
   edge goes, and "What the game is" in [../goals.md](../goals.md) says that a charge
   breaches a wall. Each document is changed in the commit that changes what it describes:
   this milestone is what is left when the others are done.

Not in this plan: an explosion hurts nobody and throws nothing, npcs do not arm charges or
get clear of one, and an armed charge cannot be disarmed. The `x` of the debug overlay
stays.

## Validation

- `./scripts/check.sh` passes.
- The test of milestone 2 over every system: a charge armed beside a hull wall leaves a
  hole there after its fuse and no sooner, and the room loses its air.
- The simulator's output does not change: `cmd/simulate` makes no objects, so the fixed
  scenarios, `-random`, `-crowd`, and `-breach` print what they printed, and the mesh
  hashes do not change. Compare a run from the tree before the first milestone with one
  after the last.
- In the game: take a charge, walk to a hull wall, press `q`, hold `e` on the charge and
  choose `Arm`, walk clear, and see the wall go and the air with it. Then seal the hole
  from the radial menu. Opening a window needs the sandbox off.

## Progress

- [x] 2026-11-30: A charge can be armed, and counts down.
- [x] 2026-11-30: A charge whose fuse has run out breaches the wall nearest it.
- [x] 2026-11-30: An armed charge is seen to be armed.
- [x] 2026-11-30: The documents say it.

2026-12-01: the owner played it in a window, the last line of the validation: a charge
set by a wall and armed from the radial menu took the wall, and the air went with it. The
fuse and the blink stay as they were built.

## Decisions

- 2026-11-30: a charge is set off by arming it from the radial menu, which starts a fuse.
  The owner chose this over a key that sets off every charge the player has set down, and
  over a charge that goes off at once with the player in reach. It is all in the world, so
  it is tested without a window, and needs no new key.
- 2026-11-30: an armed charge cannot be taken back. The owner chose it with the fuse.
- 2026-11-30: an explosion breaches and does nothing else. The owner chose this over one
  that hurts scientists near it, and one that throws them as well: the decompression that
  follows is what moves and hurts bodies, and whether killing a human helps is for the
  objective to say first.
- 2026-11-30: a charge breaches the one wall or door nearest it, within about half a tile.
  The owner chose this over every edge within a tile. A charge that is not by a wall is
  spent for nothing.

- 2026-11-30: the edges a charge can breach are those about the tile it is in and the
  eight around it, and not only the four sides of its own tile. A wall that ends at the
  corner of the tile belongs to the tile beside it and can be the nearest, and a charge
  that a burst has carried outside lies in a tile with no sides of its own.
- 2026-11-30: `Detonate` sets off a charge whether or not it is armed. The fuse is the
  charge system's, and whatever else comes to set a charge off calls the same function.

## Discoveries

- 2026-11-30: of two charges by one wall whose fuses run out together, the second takes
  the next wall along where that is in its reach, since the first has taken theirs by
  then. `TestTwoChargesByOneWallGoOffTogether` (`internal/game/world/charge_test.go`)
  showed it, and holds it.

- 2026-11-30: the simulator prints what it printed. `cmd/simulate -random 20 -crowd 6
  -breach` was run from the tree before the first milestone and from the tree after the
  third, and the 265 lines are the same.

## Outcome

Built: a charge that lies on the floor is armed from the radial menu, counts down a fuse
of three seconds, blinks faster as it runs out, and goes off: it is gone, and the one wall
or door nearest it within half a tile is breached, with everything a breach does. It is
all in the world and held by tests there and over every system, and the owner saw it in
the game on 2026-12-01. [../../world.md](../../world.md#charges),
[../../interaction.md](../../interaction.md), [../../rooms.md](../../rooms.md), and
[../../client.md](../../client.md) describe it. The simulator prints what it printed.

Not built, as the plan said it would not be: an explosion hurts nobody and throws nothing,
npcs neither arm a charge nor get clear of one, and an armed charge is not disarmed. None
is recorded as wanted. With the objective now to kill every npc
([../goals.md](../goals.md)), whether an explosion should hurt is the owner's to say again.

For the next plan: the questions put to the owner before any code (how it is set off,
whether it is taken back, what it hurts, how far it reaches) are the four decisions above,
and none had to be revisited. What could not be done here was seeing it: a plan that ends
in the window should say at the start that its last step is the owner's.
