# The player is one body at a time, and can switch to another infected one

For: "The player can absorb control of an npc, and switch between bodies" in
[goals.md](../goals.md). The fourth of seven plans, in the owner's order. It uses
[the infected state](../../docs/explanation/world.md#infection) that the motes plan defined.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

A map with two infected scientists on it, patient zero a and b, where the player controls
one, sees the other marked, and switches to it from the radial menu. The body they left
stays where it is, and is the other one that can be switched back to. In the simulator, a
test switches and the world carries on.

## Context

Written ahead, on 2026-12-05, at the owner's request. Read the code again before starting.

- **The player is the one entity with the `player` tag** (`constants.TagPlayer`, set in
  `CreatePlayer`, `internal/game/world/entities.go`), found through `World.PlayerCollection`.
  The player's other differences from an npc are components: an `InteractionComponent` (only
  the player is given one) and no pathfinding component, which an npc has
  (`npc.Create`, `internal/game/world/npc/create.go`). The inventory and health are on
  every scientist.
- **The client finds the player through that collection**: the controls under
  `internal/game/client/controls`, the camera, the HUDs
  (`internal/game/client/render`). A switch changes what the collection holds, and each of
  those has to be looked at for what it kept of the old body (a cached entity, an open menu,
  a cooldown).
- **The rover is the model.** Something is entered and left with the radial menu, and the
  player's body is carried by it ([world.md](../../docs/explanation/world.md#the-rover),
  [interaction.md](../../docs/explanation/interaction.md)).
- **The objective counts npcs** (`internal/game/world/objective.go`) as the group `GroupNpc`.
  A body the player has left would be an npc and one they have entered would not be, which
  moves what the count says. Plan 7 replaces the count; until then it moves by one.
- **Items** are placed on tiles and saved in a section of the map, and the player and the npcs
  are among them ([world.md](../../docs/explanation/world.md#items-on-a-map)).
- **Words.** *Patient zero a* is the body the player starts in, the player item of the map.
  *Patient zero b* is a second infected body placed beside it, for trying the switch.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **An infected patient item.** A new `ItemKind`, not `Single`, which is an npc that starts
   infected: the editor tool (a placeholder color, a row of the table of item colors that plan 2 makes), the level's placement
   (`level.Edited`, [world.md](../../docs/explanation/world.md#placing-a-level)), and the
   default level, which gets one beside the player so that the game can be tried.
2. **`world.Possess(ctx, from, to)`.** It moves what makes a body the player's from one to
   the other: the tag, the `InteractionComponent` with what it holds (the cooldown, so there
   is none to wait out), and the group and pathfinding component that the left body takes as
   an npc, where it idles. It refuses a target that is not infected, not alive, or not in
   reach, and a driver. A controlled body that is in the rover has to leave it first, or the
   switch is refused: decide, and write it in the decisions.
3. **The offer.** An infected scientist in reach is something to work at (`Interactable`,
   [interaction.md](../../docs/explanation/interaction.md#in-the-world)), offering `Take
   control`, which is disabled if it cannot be done as things stand. Added to `Choices` and
   `Interact` as the rover is. Which of two things in reach the menu opens on is the order
   `InteractableInReach` already has; put the scientist where it would be least in the way.
4. **What watches the player.** Each of the client's places that kept the player is read and
   fixed: the camera follows the new body, the HUDs read the new body, an open menu closes,
   and the controls find the body again by the collection and not by what they kept.
5. **The choice is shown.** The bodies the player can switch to are marked with a ring or
   a badge over them, a placeholder, drawn by a render system in the way of the health
   bars. Only bodies that are infected and alive are marked.
6. **The old body.** It stops where the player left it and does what an npc does with no
   order. Sending npcs with a click (`npc_command_system.go`) goes on sending whom it sent.
7. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: `Possess` refuses what it should and moves what it should, the level places the
  patient, the offer and the choice (in the interaction tests), and the controls follow a
  switch in the client's test harness.
- In the game: start on the default map, switch to the second body and back, and see the
  camera, the health bar, and the inventory follow.
- What must not change: the simulator's output (it has no player), and a map with no patient
  plays as it did.

## Progress

- [x] 2026-12-05: An infected patient item.
- [x] 2026-12-05: `world.Possess`.
- [x] 2026-12-05: The offer.
- [x] 2026-12-05: What watches the player.
- [x] 2026-12-05: The choice is shown.
- [ ] The old body.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: `Possess` does not ask for reach. Whoever offers the switch asks it (the offer
  of milestone 3), so later plans (a player who died, spores) can move the player without it.
- 2026-12-05: A switch from the wheel of the rover is refused. Leaving it first is the
  player's own act, and a rover with an npc at the wheel has no meaning.
- 2026-12-05: The player is infected by `level.Populate`, not by `CreatePlayer`, as patient
  zero a: the body the player leaves has to be infected to be returned to. `CreatePlayer`
  stays plain so that the tests of poison and infection keep an uninfected player.
- 2026-12-05: Only infected bodies can be switched to. The hive mind is the infected ones, and
  a switch to anyone would be a second way to infect.
- 2026-12-05: One controlled body at a time. Controlling a group is not yet.

## Discoveries

- 2026-12-05: Every client system found the player through `PlayerCollection` on each
  update or frame, so a switch needed only two fixes: the interaction system set a cooldown
  on the component it held, which a switch has moved to the new body, and the camera, which
  never followed the player, now eases to the entered body (`camera_follow_system.go`).

- 2026-12-05: `InteractableInReach` does not rank kinds: the nearest thing wins and a tie goes
  to the earlier kind in the order it is looked for. The infected scientist is looked for
  last, so it loses ties and is offered only where it is nearer than everything else.

- 2026-12-05: `Possess` is in `world/possession.go` with `CanPossess`, `World.Controlled`, and
  the `EntityPossessed` event. The pathfinding component is in `npc`, which `world` cannot
  import, so the npc movement system subscribes to the event and gives the left body one.

- 2026-12-05: The patient is an `npc.Spawn` with `Infected` set, and not a body of its own: it
  is made by `npc.Create` and infected at once, so the level, the objective, and the movement
  system treat it as any npc. The default map's patient is appended to the default level and
  not to `DefaultNpcSpawns`, which other callers take as the ten npcs.

## Where it went in docs

- [ ] `docs/explanation/world.md`: possessing a body, and the patient item.
- [ ] `docs/explanation/interaction.md`: the offer.
- [ ] `docs/explanation/client.md`: what follows the player, and the marker.
- [ ] `docs/explanation/editor.md`: the tool.
