# Goals

What the game is, what it is to become, and the features wanted for it. A plan for
work in flight ([README.md](./README.md)) is linked from its feature here. Read this before
starting a feature, to see what it is part of, and when asked what is planned. What the game
does is described in [docs](../docs/README.md), as it is; this page is about what is wanted.

**The owner decides what is on this page.** An agent may add a feature that the owner has
asked for, or that a document or the code says is missing, and marks which: *stated* where
the owner or a document says it is wanted, with where, and *inferred* where it is only
evident from a gap, and *reported* where players asked for it in feedback, with how many
did. An inferred or reported feature is a question to the owner until they keep it or
strike it. The `set-goals` skill is how a line gets here.

## What the game is

A top-down game about a base on the moon. This is what can be done in it today:

- The player is a scientist who walks the base, and gets in and out of the rover in the
  hangar to drive it ([explanation/world.md](../docs/explanation/world.md#the-rover)).
- The other scientists are sent to a point with a click and find their own way there,
  around each other and through doors ([explanation/navigation.md](../docs/explanation/navigation.md)).
- A door can be locked and unlocked from a radial menu, and a locked door is planned around
  ([explanation/interaction.md](../docs/explanation/interaction.md)).
- A wall or door can be breached. The rooms on each side
  become one, the air goes out through a hole in the hull, and bodies are carried toward
  the hole. The player can seal the hole from the radial menu, and a room with no hole
  in its hull slowly fills with air again ([explanation/rooms.md](../docs/explanation/rooms.md)).
- A scientist has health and can die. They are hurt by a rover that runs into them, and
  by being outside or in a room that has lost its air ([explanation/world.md](../docs/explanation/world.md)). The health of each npc is a bar over it, and the player's
  is in the corner of the window ([explanation/client.md](../docs/explanation/client.md#drawing)).
- Charges lie about the base. The player takes one from the radial menu, carries up to
  four, and sets the last one down ahead of them with `q`. A burst of air carries a
  charge out through the hole with everything else ([explanation/world.md](../docs/explanation/world.md#objects)).
- The player arms a charge that lies on the floor from the radial menu. Three seconds
  later it goes off and breaches the wall or door nearest it
  ([explanation/world.md](../docs/explanation/world.md#charges)).
- An open door lets the air of its two rooms even out, so a room beside one that has lost its
  air loses its own through the door ([explanation/rooms.md](../docs/explanation/rooms.md#decompression)).
- The objective is to kill every other scientist. How many are alive of how many there
  were is in the corner of the window, and on the panel that tab holds up
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). Nothing happens when it is done.
- A breach, a charge, a blow, and a death are heard, louder and panned by where they
  happened, and a beacon in the gallery hums louder and higher as the view comes up to it
  ([explanation/audio.md](../docs/explanation/audio.md)).
- The base is drawn in a tile editor and saved to a file, with the player, the npcs, the
  rover, and the charges that are placed on it there ([explanation/editor.md](../docs/explanation/editor.md)).
- A release is built for macOS and Windows and offered to running games as an update
  ([explanation/releases.md](../docs/explanation/releases.md)).
- A player writes feedback in a box on the pause menu, and it is kept on the
  release server until it is read ([explanation/releases.md](../docs/explanation/releases.md#feedback)).

## What it is to become

**The goal is to infect (or kill) all human players.** *Stated* by the owner on
2026-12-05, replacing every goal that was here before. The way to it is a set of mechanics,
below, each wanted as an MVP: the smallest version that can be played and that shows
whether the mechanic is fun, with no more of the game built around it than that takes.
The humans are the npc scientists, and the game is single-player ("human players" is the
owner's word, 2026-12-05). What a win or a loss is waits until these mechanics are in, as
the owner said on 2026-12-04.

## Features wanted

No order is meant. A feature with a plan links to it. Each of these is *stated* by the
owner on 2026-12-05, and each is an MVP: what is listed is the outcome, and what is not
listed is not wanted yet.

- **The player can absorb control of an npc, and switch between bodies.** The way the
  player gets in and out of the rover, for a scientist: the player is one body at a time,
  and can move to another. The bodies that can be switched to are marked, so a player can
  see which. Today the player is the one body in the world with a controller, and the
  rover is the only thing that is entered and left
  ([explanation/world.md](../docs/explanation/world.md#the-rover),
  `internal/game/world/rover.go`). MVP: one controlled body, a switch to a body in reach,
  the choice of bodies shown. Not yet: control of a group.
- **Direct infection.** The body the player controls infects an npc that is a short
  distance away, with a placeholder animation between the two. Nothing in the world is
  infected today. MVP: one infected state on a body, caused by being near the carrier, and
  seen.
- **Airborne infection.** An infection that travels as motes in the air, through rooms and
  through vents, and infects the bodies it reaches. Today dust is drawn by the client
  only, and the world has no record of it
  ([explanation/client.md](../docs/explanation/client.md#effects)). The world is
  deterministic and runs without a window, so a mote that infects has to be in the world.
  MVP: infected motes in the world that move with the air of a room, and infect a body in
  them.
- **Poison motes in the air.** The same as airborne infection, with a different result for
  an npc: the motes kill or hurt where infection takes control. Health already decays for
  a body outside or in a room without air
  ([explanation/world.md](../docs/explanation/world.md#health-and-death)). MVP: a second
  kind of mote, whose outcome on an npc is a loss of health.
- **Air locks.** A pair of doors that keeps a room's air in while a body goes through, with
  some control on them, such as one door that is always locked, or doors that open only
  when the pressure is what is expected. Today a door is open or locked, and an open door
  lets the air of two rooms even out
  ([explanation/rooms.md](../docs/explanation/rooms.md#decompression)). Reported by 1
  player, 2026-12-05. MVP: one air lock, with the one rule for when its doors open.
- **Air vents.** A separate graph over the rooms, where a vent is an end of an edge and a
  room is joined to another room that is not breached to it. Air and motes go through it.
  Today rooms are joined only by gaps, doors, and breaches, and there is no second graph
  ([explanation/rooms.md](../docs/explanation/rooms.md)). Reported by 1 player,
  2026-12-05. MVP: a vent in two rooms, and what passes between them.

## Not wanted for now

Features that were considered and put aside, with the reason, so that they are not
proposed again without it.

## Done

Features that were on this page, with the page of [docs](../docs/README.md) that now
describes what was built. A plan is deleted when its work is finished, so nothing here links
one.

- **A room empties through an open door.** The owner, 2026-12-04: an experiment, kept the
  same day. An open door lets two rooms even out their air, as a gap does
  ([explanation/rooms.md](../docs/explanation/rooms.md#decompression)).

- **The game plays sounds for what happens in the world.** The owner, 2026-12-03: a system
  for playing sounds during updates or renders. A breach, a blow, a death, and a charge
  going off are heard, louder and panned by where they happened, and a beacon hums louder as
  the player comes up to it ([explanation/audio.md](../docs/explanation/audio.md)).

- **The air is seen moving.** The owner, 2026-12-04: wind rushing between rooms, drawn as a
  ripple in the picture along the way the air goes, which wanted the engine to draw a frame
  through a pass of its own. It became a ring through the picture at a breach, wind along the
  flow of a burst, and dust that hangs in the rooms and thins with their air
  ([explanation/client.md](../docs/explanation/client.md#effects)).

- **The player breaches a wall with an explosive charge.** The owner, 2026-11-30: it is
  armed from the radial menu and goes off after a fuse, breaches the one wall or door
  nearest it, and does nothing else
  ([explanation/world.md](../docs/explanation/world.md#charges)).

- **The game has an objective, and shows it.** The owner, 2026-12-01: to kill every npc,
  with a count of how many are alive of how many there are. It took no plan:
  [explanation/world.md](../docs/explanation/world.md#the-objective) describes it.

- **A player can send feedback, and it can be read and managed.** The owner, 2026-11-30:
  an entry in the terminal that posts text to the server, admin routes to read and manage
  it, and skills to harvest it and set goals. It took no plan:
  [explanation/releases.md](../docs/explanation/releases.md#feedback) describes it.

- **Objects are carried by a decompression.** Quickly, as they are light. It took no plan:
  [explanation/world.md](../docs/explanation/world.md#objects) describes it.
- **Objects and an inventory.** Things in the world that are not bodies of the base or
  scientists, which the player can carry. The charge is the first
  ([explanation/world.md](../docs/explanation/world.md#objects)).
- **A sealed room fills with air again, over time.** The owner, 2026-11-30. It took no
  plan: [explanation/rooms.md](../docs/explanation/rooms.md#decompression) describes it.
- **A breach can be sealed.** Sealing one is something to work at, beside a doorway and
  the rover. It took no plan: [explanation/rooms.md](../docs/explanation/rooms.md#sealing-a-breach) describes it.
- **Being outside, or in a room with no air, costs health.** It is a decay that lasts for
  as long as the body is there, in the way of a poison, and stops when the body is back in
  air. It took no plan: [explanation/world.md](../docs/explanation/world.md#health-and-death) describes it.
- **Health can be seen.** A small health bar on each npc, and a small HUD in the player's
  view. It took no plan: [explanation/client.md](../docs/explanation/client.md#drawing) describes it.
- **Goals, plans, and debt are kept in the repository.** [README.md](./README.md) says how.
