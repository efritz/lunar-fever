# Goals

What the game is, what it is to become, and the features wanted for it. Plans
([README.md](./README.md)) link up to a feature here. Read this before starting a feature,
to see what it is part of, and when asked what is planned.

**The owner decides what is on this page.** An agent may add a feature that the owner has
asked for, or that a document or the code says is missing, and marks which: *stated* where
the owner or a document says it is wanted, with where, and *inferred* where it is only
evident from a gap. An inferred feature is a question to the owner until they keep it or
strike it.

## What the game is

A top-down game about a base on the moon. This is what can be done in it today:

- The player is a scientist who walks the base, and gets in and out of the rover in the
  hangar to drive it ([../world.md](../world.md#the-rover)).
- The other scientists are sent to a point with a click and find their own way there,
  around each other and through doors ([../navigation.md](../navigation.md)).
- A door can be locked and unlocked from a radial menu, and a locked door is planned around
  ([../interaction.md](../interaction.md)).
- A wall or door can be breached, from the debug overlay only. The rooms on each side
  become one, the air goes out through a hole in the hull, and bodies are carried toward
  the hole. The player can seal the hole from the radial menu, which keeps the air that
  is left ([../rooms.md](../rooms.md)).
- A scientist has health and can die. They are hurt by a rover that runs into them, and
  by being outside or in a room that has lost its air ([../world.md](../world.md)). The health of each npc is a bar over it, and the player's
  is in the corner of the window ([../client.md](../client.md#drawing)).
- Charges lie about the base. The player takes one from the radial menu, carries up to
  four, and sets the last one down ahead of them with `q`. A charge does nothing yet
  ([../world.md](../world.md#objects)).
- The base is drawn in a tile editor and saved to a file ([../editor.md](../editor.md)).
- A release is built for macOS and Windows and offered to running games as an update
  ([../releases.md](../releases.md)).

## What it is to become

**The objective is to infect every human on the lunar base.** *Stated* by the owner, in
brief, on 2026-11-30. What infection is, how it passes from one body to another, and what
the humans do about it are not yet said, and are the owner's to say.

## Features wanted

No order is meant. A feature with a plan links to it. Each of these is *stated*, unless it
says otherwise: the owner kept or asked for it on 2026-11-30.

- **The game has an objective, and shows it.** Tab opens the objective panel, which is an
  empty rectangle (`internal/game/client/menu/menu_objectives.go`), and nothing in the
  world decides that the game is won or lost. The objective is the one above.
- **A sealed room fills with air again.** *Inferred*, 2026-11-30: a seal keeps the air
  that is left and nothing puts back what was lost, so a room that emptied before it was
  sealed can never be breathed in again ([../rooms.md](../rooms.md#sealing-a-breach)).
  Whether air should come back, and from where, is the owner's to say.
- **The player breaches a wall with an explosive charge.** A device that the player can
  set down, pick up again, and detonate, which breaches the wall it is set by. Today only
  `x` in the debug overlay starts a breach. The charge can already be carried and set
  down ([../world.md](../world.md#objects)): what is left is setting it off.
- **Objects are carried by a decompression.** Quickly, as they are light.

## Not wanted for now

Features that were considered and put aside, with the reason, so that they are not
proposed again without it.

- **A room empties through an open door.** Only a breach moves air, and a door holds it
  whether it is open or shut. The owner, 2026-11-30: doors can be magic for the moment,
  and this may come back if airlocks become a thing of the game
  ([../rooms.md](../rooms.md), under Decompression).

## Done

Features that were on this page, with the plan that built them.

- **Objects and an inventory.** Things in the world that are not bodies of the base or
  scientists, which the player can carry. The charge is the first, and does nothing yet.
  [completed/the-player-carries-objects.md](./completed/the-player-carries-objects.md)
- **A breach can be sealed.** Sealing one is something to work at, beside a doorway and
  the rover. It took no plan: [../rooms.md](../rooms.md#sealing-a-breach) describes it.
- **Being outside, or in a room with no air, costs health.** It is a decay that lasts for
  as long as the body is there, in the way of a poison, and stops when the body is back in
  air. It took no plan: [../world.md](../world.md#health-and-death) describes it.
- **Health can be seen.** A small health bar on each npc, and a small HUD in the player's
  view. It took no plan: [../client.md](../client.md#drawing) describes it.
- **Goals, plans, and debt are kept in the repository.**
  [completed/plans-in-the-repository.md](./completed/plans-in-the-repository.md)
