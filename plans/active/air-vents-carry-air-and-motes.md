# A vent joins two rooms, and air and motes pass through it

For: "Air vents" in [goals.md](../goals.md). It stands on [the motes](../../docs/explanation/world.md#motes)
and [the items](../../docs/explanation/world.md#items-on-a-map) of the world.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A vent in one room and a vent in another, placed in the map, and air and dust and poison that
go from one to the other without a door or a hole between them. Poison released in one room
turns up in the other, and a room that loses its air through a breach draws on the room its
vent leads to.

## Context

Written ahead, on 2026-12-05, at the owner's request, and corrected against the code when the work began.

- **Rooms are joined only by portals and holes** ([rooms.md](../../docs/explanation/rooms.md#rooms)).
  `Partition.Route` is a graph over the rooms that follows those. A vent is a second graph
  over the same rooms that bodies do not use, so `Route` and the navigation mesh do not
  change and no npc plans through a vent.
- **The air of two rooms evens out through `Air.Equalize`** (`internal/game/world/air/air.go`)
  while a door between them is open: the pressures move toward each other by a rate for each
  tile of their reduced size, conserved, and a burst is made from the difference. A vent is
  the same exchange with a different rate and with no burst, since it moves no bodies.
- **The motes** come from plan 1: a model in a package of their own, in the world, that is
  carried by the force at a point and held by walls.
- **Items and the editor** are as in plan 2: a kind of item, placed on a floor tile, saved in
  the map's section, with a tool of its own.
- **Words.** A *vent end* is a vent placed on a tile of one room. A *vent* is two ends that
  are joined.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **A vent item.** A new `ItemKind` after the others, not `Single`, with a placeholder color (a row of the
   table of item colors that plan 2 makes)
   and an editor tool. The ends are joined in the order they were placed: the first with the
   second, the third with the fourth. An odd one at the end is a vent that leads nowhere and
   the level says so. (If that is awkward to place by hand, pairing by the tool is the next
   thing to try: place one, and the next placed is its other end.)
2. **The graph.** `air` gets a list of vents, each two room ids, found at placement from the
   room of each end's tile, and kept up to date by what a breach and a seal do to room ids
   (`Air.MergeRooms`, `Air.SplitRoom`, [rooms.md](../../docs/explanation/rooms.md#what-is-recorded-of-a-room)).
   A vent whose ends come to be in one room does nothing. The ends themselves are points in
   the world, kept by the world for the motes.
3. **Air through a vent.** A step of `Equalize`'s sort for each vent, at a rate of its own
   (`ventMsPerTile` is already taken by holes in the hull: pick a name that does not
   confuse), with no burst. A room with a hole in its hull that a vent gives air to loses it
   out of the hole, as with an open door (`Air.VentOpenings` runs after any exchange).
4. **Motes through a vent.** A mote within reach of a vent end is taken out at the other, with
   the speed it had turned outward. The rate is the one of the air, so a vent between rooms
   at one pressure still passes motes slowly, since there is no flow to carry them: decide in
   this milestone whether a mote moves only with a difference, and write the answer in the
   decisions. Dust and poison both go.
5. **Seen.** A vent end is drawn as a grate on the floor, a placeholder, and the debug
   overlay draws each vent as a line between its ends beside the graph of the rooms.
6. **The simulator.** A scenario with two rooms and a vent, and poison in one, prints when it
   turns up in the other.
7. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: the items section with the kind, the pairing, the graph after a merge and a split,
  air that goes through and is conserved, and a mote that goes through and does not pass a
  wall on the way.
- The scenario of milestone 6 is the same on every run of a seed.
- In the game: release poison near one end and see it come out of the other.
- What must not change: a map with no vent plays and prints what it did.

## Progress

- [x] 2026-12-05: A vent item.
- [x] 2026-12-05: The graph.
- [x] 2026-12-05: Air through a vent.
- [x] 2026-12-05: Motes through a vent.
- [x] 2026-12-05: Seen.
- [x] 2026-12-05: The simulator.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: The graph keeps the two tiles of each vent end (`air.Duct`), not room ids, and
  asks the partition which rooms they are in on every update. The plan had room ids kept up to date
  by `MergeRooms` and `SplitRoom`, which a split cannot do (the air does not know which tiles went to
  the new room); asking is a lookup of a tile and is right after any breach or seal. The air side
  is named a duct, since `Vent` is the air's method for a hole in the hull.
- 2026-12-05: The rate is 4 times the door's (`ductMsPerTile`), a narrower way.
- 2026-12-05: A mote passes a vent with no difference in air too, slowly (1.2 a second within
  reach of an end), and faster from the room with more air. A mote only with a difference would
  make poison in a sealed base at one pressure stay where it was, which is not the goal. The
  taking is by chance from the motes' own source of randomness, so a run of a seed is the same.
- 2026-12-05: A vent carries air and motes and not bodies. A scientist cannot use it. Nothing
  in the goal asks for it.

## Discoveries

- 2026-12-05: `level.Edited` pairs the ends (`Level.Vents`, and `LooseVent` for an odd one),
  and `Populate` reports the loose one as a problem as it does an air lock that is none.

## Where it went in docs

- [ ] `docs/explanation/rooms.md`: the vent graph, beside the doors and holes.
- [ ] `docs/explanation/world.md`: the item and the motes through it.
- [ ] `docs/explanation/editor.md`: the tool.
