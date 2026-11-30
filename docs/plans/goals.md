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

- The player is a scientist who walks the base, and gets in and out of a rover to drive it.
- The other scientists are sent to a point with a click and find their own way there,
  around each other and through doors ([../navigation.md](../navigation.md)).
- A door can be locked and unlocked from a radial menu, and a locked door is planned around
  ([../interaction.md](../interaction.md)).
- A wall or door can be breached, from the debug overlay only. The rooms on each side
  become one, the air goes out through a hole in the hull, and bodies are carried toward
  the hole ([../rooms.md](../rooms.md)).
- A scientist has health and can die ([../world.md](../world.md)).
- The base is drawn in a tile editor and saved to a file ([../editor.md](../editor.md)).
- A release is built for macOS and Windows and offered to running games as an update
  ([../releases.md](../releases.md)).

## What it is to become

Not yet written down. Nothing in the repository says what the player is trying to do, what
goes wrong on the base, or how a game ends, and it is the owner's to say. The features
below are what the documents and the code show to be missing, not a design.

## Features wanted

No order is meant. A feature with a plan links to it.

- **A room empties through an open door.** A door holds air whether it is open or shut, and
  a burst through the portal for as long as the door is open is "still to be done".
  *Stated:* [../rooms.md](../rooms.md), under Decompression.
- **Being outside, or in a room with no air, does something to a body.** "Nothing happens
  yet" to one that is. *Stated* as missing in [../rooms.md](../rooms.md), under
  Decompression. What should happen is not said. That it costs health is *inferred*.
- **The game has an objective.** Tab is "the objective" in the table of keys of the README,
  and the panel it opens is an empty rectangle
  (`internal/game/client/menu/menu_objectives.go`). Nothing in the world is an objective
  or decides that the game is won or lost. *Inferred.*
- **More to work at than a door.** An `Interactable` "today is a doorway", and the radial
  menu and `Choices` are built to take more kinds of thing and action. *Inferred* from
  [../interaction.md](../interaction.md). Which things is not said anywhere.
- **Something in the game breaches a wall.** A breach, the rooms, the air, and the camera
  shake are all built, and the only thing that starts one is `x` in the debug overlay.
  *Inferred.*

## Done

Features that were on this page, with the plan that built them.

- **Goals, plans, and debt are kept in the repository.**
  [completed/plans-in-the-repository.md](./completed/plans-in-the-repository.md)
