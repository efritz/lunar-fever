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

- The player is the fever: an infected scientist, patient zero, who walks the base, and gets in
  and out of one of the rovers parked on the surface, which an air lock leads out to, to drive it
  ([explanation/world.md](../docs/explanation/world.md#the-rover)).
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
- The player infects a scientist by standing near them for three seconds, launches a spore
  with `f` that puffs into poison, and takes control of an infected scientist in reach from the
  radial menu, the body they leave standing as an npc. Poison is a mote that the air carries
  through the base, through vents, and out of a hole in the hull
  ([explanation/world.md](../docs/explanation/world.md#infection-by-being-near),
  [motes](../docs/explanation/world.md#motes),
  [the controlled body](../docs/explanation/world.md#the-controlled-body),
  [explanation/rooms.md](../docs/explanation/rooms.md#vents)). An air lock never has both of its
  doors open ([explanation/rooms.md](../docs/explanation/rooms.md#air-locks)).
- The objective is to infect every scientist. How many are infected, uninfected, and dead
  is in the corner of the window, and on the panel that tab holds up
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). The game is won when no
  living scientist is uninfected and the player controls an infected body that is up, and lost
  when no living scientist is infected, and a panel says which and leads to a new game or the
  main menu ([explanation/client.md](../docs/explanation/client.md#menus-and-screens)).
- A backtick opens a console in the window for debug commands
  ([explanation/client.md](../docs/explanation/client.md#the-debug-overlay)).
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

**You are the lunar fever.** *Stated* by the owner on 2026-12-05, replacing every goal that
was here before. The fever is present in a patient zero that the player controls, and
infection is absorbing a scientist into the hive mind. The goal is to spread until every
possible host is infected, or the number of hosts is reduced (by the base itself, as a
breach does). The way to it is a set of mechanics, below, each wanted as an MVP: the smallest
version that can be played and that shows whether the mechanic is fun, with no more of the
game built around it than that takes. The humans are the npc scientists, and the game is
single-player ("human players" is the owner's word, 2026-12-05).

**The Thing, on a lunar base.** *Stated* by the owner on 2026-12-07, and the frame for every
feature below. The goal is to infect everything that can be infected. The humans are not scenery:
they will keep routines, notice what is out of place, grow suspicious, fight back, call in
reinforcements, and use the base itself (its doors, its air locks, its air) against the fever and
its hosts. A host the player takes over comes with a role, and the player can **act as that
person would**, so that nobody looks twice. Acting out of role raises suspicion, and suspicion
makes later infection harder. **Stealth and force are both valid ways to play**, and a feature
is built so that neither becomes the only way that works. The owner's answers of the same day: suspicion is tracked per npc and can
spread through the groups the npcs form (coworkers, those near each other); a suspicious npc may
turn on a host it knows is infected, whether or not the player controls it, so that the player
has to look everywhere that they might have left a clue; and an infected host left alone grows
stranger the longer it is, so leaving one is a choice with a cost. The humans can kill the
player's bodies. Of the two ways of playing, the
routines, the suspicion, and the defense are the humans' side, wanted after the mechanics of the
fever below ([The humans answer](#the-humans-answer)).

**How it is won and lost.** *Stated* by the owner on 2026-12-05. The player plays while
they still have a viable host, and wins when no viable host is left uninfected and they
control at least one. It is built: the world counts the hosts and announces the end
([explanation/world.md](../docs/explanation/world.md#the-objective)). "Viable" is every living
human (the npcs are scientists today, and are to be other kinds of human, security and medical
among them), and a scientist sealed away from the fever is not yet left out of it
([debt.md](./debt.md#mechanics)). *Stated* by the owner on 2026-12-07: the player loses when they
have no means left to infect a human. Today that is the control of one infected human host, which
is what the world counts, so nothing changes yet. A later way to carry the fever in something
that is not a human (a lab rat was the owner's example) would keep the game going, and the loss
would be asked of the means and not of the kind of body.

## Features wanted

Each of these is *stated* by the owner on 2026-12-05, and each is an MVP: what is listed is
the outcome, and what is not listed is not wanted yet. **They are listed in the order the
owner wants them built**, on 2026-12-05, and a plan is written when each starts
([README.md](./README.md)). Where a feature has something to place in a map, the editor gets
it too, with a placeholder asset that tells it from the others, and no more art than that.

- **The player controls a group of bodies.** The player is one body at a time today, and
  a switch leaves the body it left standing. Wanted: more than one body at once, and a way to
  choose which of them a key moves. Not specified further.
- **Npcs work at things.** *Stated* by the owner on 2026-12-06, and wanted before the feature
  below, which it blocks. An npc can choose what the radial menu offers the player, an `Open`
  or `Close` of a door first, and the world applies it by the same rules. Deciding what to
  choose, and when, is "Npcs react to the fever" under Not wanted for now. Plan:
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md).
- **The doors of an air lock are operated by hand.** *Stated* by the owner on 2026-12-06,
  under the air lock above, and blocked by the feature above. A door of an air lock does not
  open when the player comes near it: the player chooses `Open` or `Close` from its radial
  menu, so getting through a chamber is a sequence the player does, and an npc chooses them
  for itself. Other doors are as they are. Plan:
  [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md).
- **A rover garage.** *Stated* by the owner on 2026-12-06. The room the rovers are parked in
  today, or a new one, is a garage of bays that each hold a rover without boxing it in, with a
  door or an air lock wide enough for a rover on each, that it can drive out of onto the
  regolith. Plan:
  [active/rover-garage-opens-onto-regolith.md](./active/rover-garage-opens-onto-regolith.md).
- **A fuller world of items and fixtures.** *Stated* by the owner on 2026-12-06. An item is
  drawn as itself and not as a colored square, there are more kinds of item, and there are more
  fixtures to work at from the radial menu. Plan:
  [active/items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md).

### The humans answer

*Stated* by the owner on 2026-12-07, as a phase after the features above, and not started until
they are in. It was "Npcs react to the fever" under Not wanted for now. These are in the order a
player would meet them, each an MVP of its own, and each is written as a plan when it starts.
Each is built so that the player who goes unseen and the player who does not both have a game.

- **Npcs have routines.** *Stated* roles of 2026-12-07: a human has a role, which shows as a
  uniform and the tools and fixtures it carries and works at (the scientist is the one role
  there is today), and keeps to a schedule: it walks between the places it belongs (a bench, a
  bunk, a counter), works at each, and goes on to the next. MVP: one
  role with two stops on a loop, which the simulator runs and a player can watch, and a body the
  player leaves behind goes back to its routine. It builds on
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md), which has an npc choose what
  the radial menu offers.
- **Acting naturally, and suspicion.** Suspicion is a number that each npc keeps. It is raised
  by what is out of place for the role it can read off a body (its uniform and what it carries,
  and whether it is somewhere the role goes: running, carrying a charge, a door forced, an
  infected body), and falls when the npc sees nothing wrong. It can spread to the npcs that
  are close to the one who is suspicious, coworkers and those near it. MVP: one npc, two
  signals, a number the player can see, and an npc that stops and watches when it is high; the
  spread comes after it works for one.
- **An infected host left alone grows strange.** The longer an infected npc goes without the
  player's attention, the further its behavior drifts from its role, and the more of what it
  does is noticed by the npcs near it. Attention comes in scales that put a host back toward a
  baseline of behaving normally, each by a different amount: the host in the player's view, near
  one of their bodies, worked at from the radial menu, and controlled. MVP: one drift, a
  zombie-like behavior as a placeholder (what the clues are is left to find out by trying it),
  which raises suspicion nearby, and which the player ends by attending to it.
- **Suspicion makes infecting harder.** What it costs the fever to be suspected. MVP: a
  suspicious npc keeps its distance, so the three seconds of standing near it do not come, and
  a lower suspicion lets the fever near again. A suspicious npc may also turn on a host that it
  knows is infected, whoever controls it, so the player has to look for clues they left. MVP: an
  npc that has seen an infected body in the act tells those near it.
- **The base answers.** What the humans do with what they know, one response at a time, each
  its own MVP: raise an alarm, flee poison, shut an air lock or a door against it, seal a
  breach, call reinforcements, fight. The air lock plan's "use air locks to keep poison out"
  and "a keycard that overrides an air lock" are here.
- **The humans can kill the player's bodies.** *Stated* by the owner on 2026-12-07: there are
  weapons, and base security, a role with access to firearms, while other roles carry what suits
  them (medical equipment has scalpels). MVP: one security role with one weapon that hurts a
  body of the fever's, which is a new way to lose a body, and with it the player's choice of when
  to run and when to fight. A game is already lost when no living infected human is left
  ([explanation/world.md](../docs/explanation/world.md#the-objective)).

## Ideas not yet placed

Gathered 2026-12-07 from two outside reviews of the code that the owner asked for, and not
decided: none is wanted until the owner keeps it, and none is in an order. Each becomes a feature
above, or is struck, when the owner picks it. What the reviews agree on is a rule for all of
them: **a thing is made for both sides**, so that the fever uses it now and the humans use it
against the fever once they answer, and the radial menu is for what a host can change, so a
fixture with nothing to do is drawn and offers nothing.

- **Roles** for routines, each a uniform and the tools it carries on the same kind of human:
  shift lead, freight handler, calibration technician, surface surveyor,
  galley steward, stores custodian, maintenance apprentice. A host is an obligation as well as a
  way in: someone expects a freight handler at the loading window. The first scene proposed is
  a late delivery between stores, receiving, and the rover bay, that can be met three ways.
- **Furniture** of a barracks (bunks with curtains, lockers, a dressing bench, laundry cubbies,
  a washstand, a boot rack, a galley booth, a hot-water station, a call booth) and of a sample
  lab (a receiving bench, a photography stand, a glovebox, a microscope bench, a sectioning
  saw, a flat-file archive, a reference cabinet).
- **Set pieces with a state** that a host works from the radial menu, which is an entity and not
  a bit of the tile map: an air handler that routes a sector's vents, an emergency valve that
  vents a room to vacuum and fills it again, a branch damper, a spring-return control that holds
  a passage open for as long as a host stays at it, a bulkhead panel that shuts a sector, a
  locker or crate that holds objects, a medbay bed, a planter that puffs poison, a sample
  hatch between two labs, a dispatch rack of job cards, a rover service bay, a pressure gauge on
  a door, an airflow telltale at a vent.
- **Items**: a spore vial, an O2 canister, a sealant patch, a portable airflow tracer, an
  equipment clamp, a pager, a medkit, a crowbar, a welder.
- **A space suit** with three states (off, on with the helmet open, sealed). One question that
  suffocation, poison, and infection by being near all ask of a body: does it breathe room air
  or suit air. A sealed suit lets a host work in vacuum and blocks infection by being near, both
  ways, and the infection of the wearer stays. A rack and a charger at an air lock go with it.
- **Mechanics**: leave a host at a post while another crosses ("Hold this station", a first
  puzzle for the group of bodies); a host told to stay or to resume its duties; a body that
  falls bursts into poison; the win scored by the share absorbed, so that killing is allowed and
  costs something; upgrades every few infections; an object carried by an infected body infects
  whoever takes it; scheduled decontamination of a sector, announced on a console; joining an
  interaction already in progress, and an absence that has a small consequence for someone
  (a missed delivery, a pager that goes unanswered).

## Not wanted for now

Features that were considered and put aside, with the reason, so that they are not
proposed again without it.

- **A keycard that overrides an air lock.** The owner, 2026-12-05: a hint of where the air
  lock's rules go later, and not to be built with it. It belongs to The base answers, above.
- **A fixed timestep for the game, and vsync.** The owner, 2026-12-07, after two outside reviews
  proposed it: not unless there is a real reason to change the loop. What would be wanted instead
  is to see how the time of an update and of a frame is spread ([debt.md](./debt.md#performance)).
- **A scripting language for the behavior of things (Lua, Starlark).** The owner, 2026-12-07:
  premature while iteration in Go is this fast. The world is checked by linters and run
  headless without cgo, which a script would escape. Revisit if someone who does not write Go
  adds content, or the same behavior is written a third time with different numbers.

- **Code signing and notarizing the macOS binary.** The owner, 2026-12-05: not wanted. It
  costs an Apple Developer account, $99 a year, and matters only for the first download
  from a browser, since the game's own updates are not quarantined.

## Done

Features that were on this page, with the page of [docs](../docs/README.md) that now
describes what was built. A plan is deleted when its work is finished, so nothing here links
one.

- **A bigger default base.** The owner, 2026-12-05: twenty-eight rooms in five sectors with every
  fixture in them, six vents between sectors, four air locks that lead out onto an airless
  surface, and four rovers parked there
  ([explanation/world.md](../docs/explanation/world.md#the-default-level),
  [explanation/rooms.md](../docs/explanation/rooms.md#the-surface)). A level parks any number of
  rovers. Left over: the editor cannot make a surface or park rovers on one that starts with no
  air ([debt.md](./debt.md#objects)).

- **The player launches a spore that becomes poison.** The owner, 2026-12-05: the `f` key
  launches a spore from the body the player controls, the way it faces, and it flies, ends at a
  wall or after 1.2 seconds, and puffs into poison that drifts and infects
  ([explanation/world.md](../docs/explanation/world.md#motes)). Left over: anything more than one
  launch and one spore, such as a count or a range, which is the line of this feature that was not
  asked for.
- **The body the player controls infects a scientist near it.** The owner, 2026-12-05: stand
  within a tile and a half of a scientist for three seconds, with nothing between, and they
  are infected, with a line and a closing ring drawn between the two
  ([explanation/world.md](../docs/explanation/world.md#infection-by-being-near)).

- **The player can absorb control of an npc, and switch between bodies.** The owner,
  2026-12-05: the player is one body at a time, and an infected scientist in reach offers
  `Take control` on the radial menu; the body that is left stands where it is, as an npc,
  and the bodies that can be switched to are ringed. The default map has the player and a
  patient beside them ([explanation/world.md](../docs/explanation/world.md#the-controlled-body)).
  Left over: control of a group, which is a line of the features wanted.

- **Air locks.** *Stated* for keeping, 2026-12-05 (first reported by 1 player the same day). A
  chamber between two doorways, placed in the editor as an item, never has both open at once,
  and the rule for when a door of one opens is a list that more rules are put in
  ([explanation/rooms.md](../docs/explanation/rooms.md#air-locks)).
- **Motes are one system of the world, and poison is a mote that infects.** The owner,
  2026-12-05: dust and poison are specks of the world that the air carries, a scientist that
  poison reaches is infected, and the simulator releases poison and prints who was infected
  ([explanation/world.md](../docs/explanation/world.md#motes)). Left over: the dust has not
  been tuned in motion ([debt.md](./debt.md#effects)), and the cost of the motes is a line of
  [debt.md](./debt.md#mechanics).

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

- **The game is won and lost.** The owner, 2026-12-05: the objective counts infected,
  uninfected, and dead hosts, the game is won when no living host is uninfected and the player
  controls an infected body that is up, and lost when no living host is infected. Each ends the
  game on a panel, and the simulator says how a run ended
  ([explanation/world.md](../docs/explanation/world.md#the-objective)). It replaced the first
  objective, which was to kill every npc and which the owner asked for on 2026-12-01.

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
- **Air vents.** *Stated* for keeping, 2026-12-05 (first reported by 1 player the same day). A
  vent is two floor tiles, placed in the editor as a pair of items, that join their rooms for
  air and motes, dust and poison, with no door or hole between them
  ([explanation/rooms.md](../docs/explanation/rooms.md#vents)). Left over: a vent is no way for a
  body.
