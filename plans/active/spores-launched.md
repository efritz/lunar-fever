# The player launches a spore that becomes poison

For: "Spores" in [goals.md](../goals.md). The sixth of seven plans, in the owner's order. It
stands on [the motes](../../docs/explanation/world.md#motes) that plan 1 made and the
[controlled body](../../docs/explanation/world.md#the-controlled-body).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A key launches a spore from the controlled body, the way it faces. It flies, comes to rest at
a wall or at the end of its flight, and puffs into poison that drifts and infects, so the
player can infect a room from a doorway.

## Context

Written ahead, on 2026-12-05, at the owner's request. Read the code again before starting.

- **Motes** are plan 1's model: positions and velocities in a package beneath `world`, held by
  walls, carried by the air. A spore is a third kind of mote with a flight of its own.
- **Setting an object down** is the model for a launch: `world.Drop` puts it ahead of the
  scientist the way they face and refuses when something that collides is between
  ([world.md](../../docs/explanation/world.md#objects)). The key for it is a controller in
  `internal/game/client/controls` (`drop_key_system.go`), and the world offers the function
  only, since the world has no notion of input ([world.md](../../docs/explanation/world.md#the-update)).
- **Facing** is `walking.Facing`, and a body facing direction `d` has orientation
  `atan2(d.Y, d.X) + π/2` ([AGENTS.md](../../AGENTS.md)).
- **Velocities** are in units per millisecond.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **A spore kind in the model.** A mote of kind spore, with a velocity that is held (slowed by
   a drag only), that flies for `SporeFlightMs` and ends at that or at a wall, where it
   becomes a puff. It does not infect on the way. Tests in the model's package.
2. **The puff.** `SporePuffCount` motes of poison made where the spore ended, spread a little
   by the source of randomness the world owns. Plan 1's `Emit` is what makes them.
3. **`world.Launch(ctx, scientist)`.** A living, infected scientist who is not driving makes a
   spore at the front of their body going the way they face. It refuses while a cooldown of
   `SporeCooldownMs` runs, which is counted by the world, as the charge's fuse is. No ammo,
   and nothing in an inventory: not yet.
4. **The key.** A controller in the client, beside the key that drops a charge, and added to
   the control hints (`controls_hud_render_system.go`).
5. **The picture.** A spore is drawn as a bright speck with a short trail, a placeholder, and
   the puff as poison is drawn.
6. **The simulator.** A scenario launches a spore into a room and prints how many it infected.
7. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: flight and its end (at a wall, at the end of the time), the puff count, the cooldown
  at two update lengths, and a launch refused for a dead or driving scientist.
- In the game: launch a spore across a room and see the poison infect the npcs there.
- What must not change: a world with no spore does no work.

## Progress

- [x] 2026-12-05: A spore kind in the model.
- [x] 2026-12-05: The puff.
- [x] 2026-12-05: `world.Launch`.
- [x] 2026-12-05: The key.
- [x] 2026-12-05: The picture.
- [x] 2026-12-05: The simulator.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: A spore becomes a puff of poison where it lands and does not infect in flight.
  Chosen over one that infects what it touches, which makes it a projectile, and the goal
  says it acts like an infecting mote.
- 2026-12-05: A cooldown and no count. The owner said one launch and one spore is the MVP.

- 2026-12-05: A spore is a `motes.Spore` in a list of its own beside the motes, not a third
  `Kind` in the list of them. The motes' counting, caps, grid, wind, wake, and vents all
  assume dust or poison, and a spore uses none of them; a separate list leaves them as they
  are and makes "a world with no spore does no work" true by construction. The plan's first
  two milestones were one change, since the puff is how a flight ends.

- 2026-12-05: The cooldown is one for the world and not for each scientist, a field of
  `World` counted down by the motes system: there is one player, and a switch of bodies
  should not give a second launch. `Launch` also needs the scientist to be infected, since
  the spore is the infection's.

- 2026-12-05: The key is `f`, the one letter beside the others that nothing read, and the
  control hint reads "Launch a spore".

## Discoveries

## Where it went in docs

- [ ] `docs/explanation/world.md`: the launch and the spore.
- [ ] `docs/explanation/client.md`: the key and the picture.
