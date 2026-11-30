# Debt and follow-ups

What is known to be unfinished, untried, or wrong in what is already built: the work a plan
left over, a limit a document admits to, a `TODO` in the code. A feature the game does not
have yet is in [goals.md](./goals.md). Friction with the harness is in the struggle log
(`.agents/struggle-log/README.md`). Read this before working in an area, to see what is
already known about it, and add to it when a plan finishes with something left.

- **An item is one line that says what is wrong and where it is written down.** The topic
  document or the code stays the place that describes it. This page is the list.
- An item is removed from the code or the document by the change that fixes it, and its
  line here moves to the done list in the same commit.
- An item large enough to need a plan links to it ([README.md](./README.md)).

## Releases and updates

All from the "Not done" list of [../releases.md](../releases.md), unless marked.

- Nothing is signed or notarized, on either platform. A browser saves the macOS binary
  quarantined.
- The Windows binary and its update have been built and never run on Windows.
- There is no build for Intel Macs or for Linux.
- The binary an update replaces is left beside the new one until the next update.
  `TODO - remove old binary` in `internal/updates/update.go`.
- Nothing removes an old release from the server, whose disk is 1 GB against about 35 MB a
  release. [../releases.md](../releases.md), under the server.

## Rooms and the mesh

- A breach builds the whole navigation mesh again, about 5 ms on the default map, in an
  update that otherwise takes a small part of a millisecond. "A larger base will want only
  the rooms beside the edge built again." [../rooms.md](../rooms.md), under what a breach
  does.

## The map and the editor

- A fixture is placed where every tile it covers has floor, without asking that no wall
  stands between those tiles. `TODO` in `internal/game/maps/edits/fixture.go`.
- The base renderer derives the tile bits that exist only for drawing on every frame.
  `TODO - cache` in `internal/game/client/maprender/base_renderer.go`.
- Saving from the editor by key panics when the save fails, where a view can now end the
  game with an error (`Context.Fail`). Either way loses the edits, so what it should do is
  the owner's to say. `internal/game/client/editor/editor.go`

## Objects

- What a scientist carried when they died stays in their inventory and cannot be got at.
  [../world.md](../world.md#objects)
- Nothing ties where a level puts an object to the map it is played on: a map from the
  editor gets one charge beside where the player starts, floor or not, as it gets its
  player and npc. `internal/game/world/level/level.go`

## Physics

`TODO`s of the engine, none described in a document. Whether each is still wanted is the
owner's to say.

- The movement system announces that a body moved on every step, whether or not it did.
  `internal/engine/core/physics/movement.go`
- `Body.SetOrient` and `Body.ApplyTorque` are marked as possibly unused, and `ApplyForce`
  cannot apply a force at a point. `internal/engine/core/physics/body.go`
- The bias in `greaterThan`, which picks the reference face of a contact, has no
  explanation, and a fixture does not know its body.
  `internal/engine/core/physics/contact.go`

## The harness

- Nothing holds that a link from [goals.md](./goals.md) or this page to a plan names a file
  that exists, or that a completed plan is in a done list. A plan moved to `completed/`
  without its line leaves a dead link. `dev/harness-lint/plans.go`

## Done

- A check holds the shape of a plan and where it lives: `plans` in `dev/harness-lint`, as
  proposed in
  [completed/plans-in-the-repository.md](./completed/plans-in-the-repository.md), under
  its outcome. What it holds is in [README.md](./README.md), under what is checked.
- `doc-paths` does not read completed plans, so moving a file no longer means correcting
  the path in the plans that name it.
- Saving the map writes a file beside `map.dat` and renames it over it, so a write that
  fails leaves the map that was there. `internal/game/client/savedmap`
- `maps.ReadTileMap` returns an error for a file whose width or height is negative, past
  `maps.MaxTileMapSide`, or more than the data after them holds, where it panicked or
  allocated what the file asked for. `internal/game/maps`
- An update that cannot put the new binary in place renames the previous one back, and an
  error says so, or says where the previous one is if that fails too.
  `internal/updates/update.go`
- Collisions push bodies apart by a share of their overlap that depends on the time that
  passed and not on the number of updates. The study and its numbers are in
  [../engine.md](../engine.md), under physics.
- `iterations` of the collision system is `impulsePasses`, named for what it counts.
