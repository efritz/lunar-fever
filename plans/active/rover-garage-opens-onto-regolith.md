# A rover garage: bays to park a rover in, with a way out onto the regolith

For: the feature "A rover garage" in [goals.md](../goals.md). The owner asked for it,
2026-12-06. This plan is a draft, written from one reading of the code, and is to be filled in
when it is started.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The default map has a garage: the room the rovers are parked in today, made into bays that
each hold a rover with room to spare, so that a rover parked in one is not boxed in by a wall,
a fixture, or another rover, and a door or air lock wide enough for a rover in each bay leads out
onto the regolith. The player can drive a rover out of its bay and away over the regolith. It is
seen in the game, in a test that drives a rover out of every bay, and in the simulator's digest of
the default map, which changes.

## Context

- The rovers are on the surface (`surface()` in `internal/game/world/level/default_map.go`):
  floor in rows 39 to 47 and cols 6 to 58, walled round, with a hole in the hull at the west end,
  a room that starts with no air. `defaultRoverSpawns` has four, in row 43 at cols 19, 31, 45,
  and 55, each in the clear between the doors of two air locks. A rover is about four tiles by
  four. The regolith is the ground the render draws under everything
  (`internal/game/client/render/regolith_render_system.go`), not a tile of the map.
- **A scientist who is driving does not open doors**: `door_opener_system.go` skips one that is
  `Driving`. A rover cannot pass any door today, and the four air locks are a chamber one tile
  wide, between rooms and the surface, for a scientist on foot.
- A doorway is doors side by side, and an air lock is a room with two doorways at least two
  door-opening distances apart ([rooms.md](../../docs/explanation/rooms.md#air-locks)); the
  hangar already has a passage of three doors. So a doorway four or five doors wide is
  a map change, and the rover passing through it is the new behavior.
- `rover_test.go` holds that the rover turns in less than five tiles and more than three.
- Read [world.md](../../docs/explanation/world.md#the-rover),
  [rooms.md](../../docs/explanation/rooms.md#air-locks), and
  [client.md](../../docs/explanation/client.md) for the regolith.

## Plan of work

To be written. The milestones in mind:

1. **A door can be operated from a switch that is paired with it, and a rover goes through
   an open door.** A switch is a thing in the world, placed on a map beside a doorway and
   paired with it, that offers `Open` and `Close` on the radial menu, and the driver works at it
   from the rover's seat. Whether a driver has a switch in reach (today the rover is all a
   driver has in reach), how a switch is paired with a doorway on a map, how it is placed in the
   editor, and what it is drawn as are the questions of this milestone. The air lock plan
   ([air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md)) makes the doors of an air
   lock hand-operated with the same `Open` and `Close`, and its controls may be the same
   switch, so the two are made together: a switch is the one way to operate a doorway, and
   the air lock plan's menu entries on the door itself are one way to reach it.
2. **What lies outside the garage.** Whether the regolith is a place the rover can drive on
   (a body outside every room has no wall to stop it, and nothing marks an edge), and whether
   the map needs a boundary at its own edge.
3. **The bays and the doors, on the default map.** Walls between bays, a doorway or an air lock
   for each, rover spawns in the bays with clear room around them. A test drives a rover out of
   each. The golden hashes of the mesh and the digests of the simulator change, and are updated
   with it.
4. **Bring the documentation up to date.** Read every page named under *Where it went in
   docs*, and search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this
   work touched (a name, a path, a command, a number), and make each say what is now true and
   nothing of what was or will be.

## Validation

To be written. At least: a test that parks a rover in each bay and drives it out onto the
regolith; `./scripts/check.sh` passes; the mesh hashes and the simulator's digests are replaced
by the commit that changes the map, and say so.

## Progress

- [ ] A rover can go through a door.
  - 2026-12-06, done: the world side (`internal/game/world/switch.go`). A switch is paired with
    the nearest doorway, operated doors open from `SetDoorHeld` and not by being near, a rover
    in a door holds it open, and the menu of the rover and of the switch offers `Open` and
    `Close`. Tested in `switch_test.go`; the rover's ring is now four choices, `Exit` at its right.
  - 2026-12-07, done: `maps.ItemSwitch`, with a tool in the editor and a row of
    `maprender.ItemColor`, and `level.Edited` puts it in `Level.Switches`, so a switch is placed,
    saved, and played.
  - Left: a sprite for the switch and a change in how an operated door is drawn, a test that a
    rover drives through a wide doorway, and the same in the simulator. Nothing on the default
    map has a switch yet.
- [ ] The regolith outside the garage is somewhere a rover can drive.
- [ ] The garage of the default map, with its bays and doors.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-06: the garage is the room the rovers are in today, and a new one is fine if that is
  easier. A door or an air lock, wide enough for a rover, is on each bay. Chosen by the owner.
- 2026-12-06: a rover does not open a door by driving up to it. The driver opens it from a switch
  paired with the doorway, which has an entry on the radial menu, in the way air lock controls
  might be done later. Chosen by the owner.

## Open questions

- Is a bay's door a plain door or an air lock? A plain door lets the air of the garage out
  when it is open, and the garage has no air today, so nothing is lost; but a garage with air
  in it for scientists to work in is a different room.
- How wide is "wide enough, and not so wide it captures"? The rover is four tiles, and
  turns in three to five.
- Does a body that drives off the edge of the map matter?

## Discoveries

- 2026-12-06: the radial menu is generic over a ring of any number of choices, and the client
  names no kind of interactable: a new one needs no client code, only a way to be seen. The ring
  places choice i clockwise from the top, so the four choices of the rover put `Exit` at its right
  where two put it at the bottom (`controls/systems_test.go`).
- 2026-12-06: a driver does not open doors (`door_opener_system.go`), so no rover can leave a
  room by a door. Found by reading the opener while planning.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the default level, and the rover.
- [ ] `docs/explanation/rooms.md`: the surface, and the doorways of the garage.
