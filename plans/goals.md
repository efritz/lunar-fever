# Goals

What the game is to become, and the features wanted for it. A plan for work in flight
([README.md](./README.md)) is linked from its feature here. Read this before starting a
feature, to see what it is part of, and when asked what is planned. What the game does is
described in [docs](../docs/README.md), as it is; this page is about what is wanted, and lists
nothing that is finished.

**The owner decides what is on this page.** An agent may add a feature that the owner has
asked for, or that a document or the code says is missing, and marks which: *stated* where
the owner or a document says it is wanted, with where, and *inferred* where it is only
evident from a gap, and *reported* where players asked for it in feedback, with how many
did. An inferred or reported feature is a question to the owner until they keep it or
strike it. The `set-goals` skill is how a line gets here.

## What the game is

A top-down game about a base on the moon, played alone. The player is the fever, in an infected
scientist who walks the base and drives its rovers: it infects a scientist by standing near
them, launches spores that puff into poison the air carries, and takes control of an infected
body in reach. The base has rooms whose air goes out through a breach, which a charge makes and
the player can seal; doors that lock; air locks; vents; and doorways worked from a switch. The
other scientists are sent with a click and find their own way. The game is won when every living
scientist is infected and the player holds an infected body, and lost when none is infected.
Maps are drawn in an editor. How each of these works is in [docs](../docs/README.md).

## What it is to become

**You are the lunar fever.** *Stated* (the owner, 2026-12-05). The fever is in a patient zero
that the player controls, and infecting a scientist absorbs them into the hive mind. The goal is
to spread until every possible host is infected, or the hosts that are left are fewer (as a
breach makes them). The way there is a set of mechanics, below, each wanted as an MVP: the
smallest version that can be played and that shows whether the mechanic is fun, with no more of
the game built around it than that takes. The humans are the npcs, and the game is
single-player.

**The Thing, on a lunar base.** *Stated* (the owner, 2026-12-07), and the frame for every
feature below. The humans are not scenery: they keep routines, notice what is out of place,
grow suspicious, fight back, call in reinforcements, and use the base itself (its doors, its
air locks, its air) against the fever and its hosts. A host the player takes over comes with a
role, and the player can **act as that person would**, so that nobody looks twice. Acting out of
role raises suspicion, and suspicion makes later infection harder. Suspicion is kept by each npc
and spreads through the groups they form (coworkers, those near each other). A suspicious npc
may turn on a host it knows is infected, whether or not the player controls it, so the player
has to look everywhere they might have left a clue; and an infected host left alone grows
stranger the longer it is, so leaving one is a choice with a cost. The humans can kill the
fever's bodies. **Stealth and force are both valid ways to play**, and a feature is built so
that neither becomes the only way that works. The humans' side is
[The humans answer](#the-humans-answer).

**How it is won and lost.** *Stated* (the owner, 2026-12-05 and 2026-12-07). The player wins
when no viable host is left uninfected and they control at least one, and loses when they have
no means left to infect a human. A viable host is every living human: the npcs are scientists,
and are to be other kinds of human too, security and medical among them. The means is the
control of an infected human host, which is what the world counts
([explanation/world.md](../docs/explanation/world.md#the-objective)). A way to carry the fever in
something that is not human (a lab rat was the owner's example) would keep the game going, and
the loss would then be asked of the means and not of the kind of body. Whether a scientist sealed
away from the fever should still count is for play to say ([debt.md](./debt.md#mechanics)).

## Features wanted

*Stated* (the owner, 2026-12-07): **there is no order.** Each feature is built in the way that
is simplest for the others to build on, and the list is kept as flat as it can be, so that
features are worked on at the same time. A feature that waits for nothing starts when someone
takes it up; one that needs another names the milestone it waits for, and waits for that alone.
Each is an MVP: what is listed is the outcome, and what is not listed is not wanted yet. A plan
is written when each starts, or ahead of it where the owner asks for one
([README.md](./README.md)). Where a feature has something to place in a map, the editor gets it
too, with a placeholder asset that tells it from the others, and no more art than that.

A plan of debt comes before the parts of features that need it, and waits for nothing itself
(the owner, 2026-12-07): **the simulator plan**,
[simulator-runs-a-whole-level.md](./active/simulator-runs-a-whole-level.md), before npc work that
is measured on a level with its items. The table names the milestone of it that a feature waits
for. A feature that adds a number to the world adds it to `world.Tuning`, and one that adds a
state adds the console command that sets it
([conventions.md](../docs/reference/conventions.md#code)). The checks in the game and the
playtests are set up with [the console](../docs/explanation/client.md#the-debug-overlay).

| Feature                                       | Waits for                                                                                                                                                                            | Plan                                                                                |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| The player controls a group of bodies         | Nothing. A body that holds a station while it is not selected: the npc plan's milestone 1.                                                                                           | none yet                                                                            |
| Npcs work at things                           | Nothing.                                                                                                                                                                             | [npcs-work-at-things.md](./active/npcs-work-at-things.md)                           |
| The doors of an air lock are operated by hand | Npcs on their way: the npc plan's 3 and the simulator plan's 2. The keycard: the items plan's keycard.                                    | [air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md)           |
| A rover garage                                | Its scenario: the simulator plan's 3. The bays: the simulator plan's 2.                                                                         | [rover-garage-opens-onto-regolith.md](./active/rover-garage-opens-onto-regolith.md) |
| A fuller world of items and fixtures          | Nothing.                                                                                                                                                                             | [items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md)     |
| The editor shows the problems of a map        | Nothing.                                                                                                                                                                             | [editor-shows-the-problems-of-a-map.md](./active/editor-shows-the-problems-of-a-map.md) |
| Space suits                                   | A rack to keep them in: the items plan's first fixture that holds things.                                                                | none yet                                                                            |
| Npcs have routines                            | The simulator plan's 2. A stop it works at: the npc plan's milestone 3 and the locker.                                                                       | none yet                                                                            |
| A host is read from what it carries           | The items plan's badge and terminal. A role other than the scientist: routines.                                                                                                      | none yet                                                                            |
| Acting naturally, and suspicion               | Nothing.                                                                                                                                                                             | none yet                                                                            |
| An infected host left alone grows strange     | Routines.                                                                                                                                                                            | none yet                                                                            |
| Suspicion makes infecting harder              | Suspicion.                                                                                                                                                                           | none yet                                                                            |
| The base answers                              | Suspicion, and the npc plan's milestone 3. An answer with an air lock: the air lock plan.                                                                                            | none yet                                                                            |
| The humans can kill the player's bodies       | Suspicion.                                                                                                                                                                           | none yet                                                                            |
| A first shift to play through                 | Routines, suspicion, the group of bodies, and the items plan's case and locker.                                                                                                      | none yet                                                                            |

- **The player controls a group of bodies.** The player is one body at a time today, and
  a switch leaves the body it left standing. Wanted: more than one body at once, and a way to
  choose which of them a key moves. Not specified further. *Proposed* first playtest, from an
  outside review of 2026-12-07: infect a second scientist, leave one host at a doorway, take the
  other across a room, and go back to the first without walking to it, which taking control
  cannot do today since it needs the body in reach. Before each key that moves a body, the
  player can say which body will move and where the other was left; and when the selected body
  falls, the player goes on in another, under the loss there is today. Two bodies are played
  before formations or orders for the group are wanted. *Inferred*, 2026-12-07: that playtest
  needs no new action of the world, since the keys move the selected body as they move the
  player's today. A body that acts while it is not selected (holds a station, works a switch)
  is what the "Hold this station" idea, below, needs.
- **Npcs work at things.** *Stated* (the owner, 2026-12-06 and 2026-12-07). An npc can choose
  what the radial menu offers the player, an `Open` or `Close` of a door first, and the world
  applies it by the same rules. The first door is one with a switch, whose `Open` and `Close`
  exist. Opening a door on the way, as a step of following a path, is the air lock plan's, and
  deciding what to choose, and when, is [The humans answer](#the-humans-answer). Plan:
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md).
- **The doors of an air lock are operated by hand.** *Stated* (the owner, 2026-12-06 and
  2026-12-07). A door of an air lock does not open when the player comes near it: the player
  chooses `Open` or `Close` from its radial menu, so getting through a chamber is a sequence the
  player does, and an npc on its way does the same for itself. `Open` is grey while the other
  side is open, `Close` is refused while someone is in the doorway, and a refusal can come with a
  sound. An air lock door is in a state that
  depends on the pressure of the room on its side, so the air of the chamber decides which of
  its doors can open: it offers `Open` while the chamber and that room are at the same pressure,
  and `Pressurize` or `Depressurize` while they are not; and while the pressure of that room is
  not steady, the door stays shut until there is a pressure to read. A keycard overrides an air
  lock door, so that its holder can always open it, its safety with it. Every door that is no
  door of an air lock and has no switch opens by being near it, and is locked and unlocked from
  its menu. Plan:
  [active/air-lock-doors-are-operated.md](./active/air-lock-doors-are-operated.md).
- **A rover garage.** *Stated* (the owner, 2026-12-06 and 2026-12-07). The room the rovers are
  parked in, or a new one, is a garage of bays that each hold a rover without boxing it in, with
  a door on each wide enough for a rover to drive out of onto the regolith. A bay's door is
  opened and closed from a switch paired with it on the wall. It is like an air lock in that a
  rover door may be a kind of entity of its own, with its own behavior and several states for its
  tiles; it has less safety in that nothing guards its air, since a bay is always in a zone with
  no air: it opens and closes whenever it is asked, unless it has been destroyed. Plan:
  [active/rover-garage-opens-onto-regolith.md](./active/rover-garage-opens-onto-regolith.md).
- **A fuller world of items and fixtures.** *Stated* (the owner, 2026-12-06 and 2026-12-07). An
  item is drawn as itself and not as a colored square, there are more kinds of item, and there are
  more fixtures to work at from the radial menu. The first pair is a sample case and a receiving
  locker, for [the first shift](#a-first-shift-to-play-through),
  and a badge, a keycard, and a terminal are wanted for [reading a host](#the-humans-answer).
  Plan: [active/items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md).

- **The editor shows the problems of a map.** *Stated* (the owner, 2026-12-07). The editor runs
  the validity check that the game and the simulator run on a level (`level.PlaceBase`'s
  problems: an air lock with no pairing, a loose vent, a surface item in a room with no hole, a
  switch with no doorway near) and lists what it finds, and never stops a save. Plan:
  [active/editor-shows-the-problems-of-a-map.md](./active/editor-shows-the-problems-of-a-map.md).

### Space suits

*Stated* (the owner, 2026-12-07). A suit has three states: off, on with the helmet open, and sealed. Suffocation, poison, and
infection by being near all ask one question of a body, whether it breathes room air or suit
air, and the suit answers it:

| State                           | On the airless surface   | Near another scientist, in air                                 |
| ------------------------------- | ------------------------ | -------------------------------------------------------------- |
| Off, or on with the helmet open | Hurt, as a body is today | Infects and is infected by being near, as today                |
| Sealed, with air in the suit    | Crosses unhurt           | Infection by being near does not cross the helmet, either way  |

MVP: at an air lock, a host takes a suit, seals it, crosses the surface on foot, and comes back
in and opens the helmet; the player can see whose helmet is sealed before choosing where to move
the fever. The suit lies by the air lock as an object until the items plan has a fixture that
holds things, which is then its rack. Tried by the same crossing with the helmet open, by
switching away from a sealed infected host and back (the suit and the infection stay with the
wearer), and by poison in the air against both states. Whether a supply of air that runs out
makes the crossing better is decided after it is played once, and a charger and spare canisters
follow that.

### The humans answer

*Stated* (the owner, 2026-12-07). These are in the order a player would meet them, not the order they are built in, which is the
table above. Each is an MVP of its own, and is written as a plan when it starts. Each is built
so that the player who goes unseen and the player who does not both have a game.

- **Npcs have routines.** *Stated* (the owner, 2026-12-07): a human has a role, which shows as a
  uniform and the tools and fixtures it carries and works at (the scientist is the one role
  there is today), and keeps to a schedule: it walks between the places it belongs (a bench, a
  bunk, a counter), works at each, and goes on to the next. MVP: one
  role with two stops on a loop, which the simulator runs and a player can watch, and a body the
  player leaves behind goes back to its routine. A stop the npc stands at for a time needs
  nothing more; a stop it works at uses
  [active/npcs-work-at-things.md](./active/npcs-work-at-things.md) and the items plan's locker.
- **A host is read from what it carries.** *Stated* (the owner, 2026-12-07): what a host is
  expected to do is learned by watching the others, and from what it carries: a badge or a
  keycard says its role and where it may go, and a role can be looked up at a computer
  terminal. Nothing shows it to the player outright. MVP: each npc carries a badge that names its
  role, seen in the inventory of the host the player holds, and a terminal that lists the roles
  of the base and where each goes. *Inferred*, 2026-12-07: a badge is also a signal for
  suspicion, since a body without the badge of a place it is in is out of place.
- **Acting naturally, and suspicion.** Suspicion is a number that each npc keeps. It is raised
  by what is out of place for the role it can read off a body (its uniform and what it carries,
  and whether it is somewhere the role goes: running, carrying a charge, a door forced, an
  infected body), and falls when the npc sees nothing wrong. It can spread to the npcs that
  are close to the one who is suspicious, coworkers and those near it. MVP: one npc, two
  signals, a number the player can see, and an npc that stops and watches when it is high; the
  spread comes after it works for one. Running and carrying a charge need no role, so the MVP
  waits for nothing.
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
  breach, call reinforcements, fight. Using an air lock to keep poison out is here, and so is a
  human with a keycard opening one against the fever.
- **The humans can kill the player's bodies.** *Stated* (the owner, 2026-12-07): there are
  weapons, and base security, a role with access to firearms, while other roles carry what suits
  them (medical equipment has scalpels). MVP: one security role with one weapon that hurts a
  body of the fever's, which is a new way to lose a body, and with it the player's choice of when
  to run and when to fight. A game is already lost when no living infected human is left
  ([explanation/world.md](../docs/explanation/world.md#the-objective)).

### A first shift to play through

*Stated* (the owner, 2026-12-07), from the delivery under [Roles](#ideas-not-yet-placed): one scene that routines, suspicion, and the group
of bodies are each tried in, so that each has something to do when it lands. A freight handler
takes a delivery from stores to the rover bay, where a receiver waits. The player watches one
delivery whole before doing anything, and a second run starts from the same places, so that
what they saw can be used. It is played under the objective there is: the job is a way to spread
the fever, and a delivery made wins nothing.

| Way              | What the player does                                               | Why it is played again                                                        |
| ---------------- | ------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| Pass as crew     | Takes control of the handler and makes the delivery on time.       | The receiver comes near enough to infect while checking what was handed over. |
| Use two hosts    | Leaves one host at receiving and sends the other for the delivery. | The player chooses who is in reach when the receiver turns to the handler.    |
| Spread it openly | Launches a spore at the handoff.                                   | A witness who sees it backs away; one out of sight works on until warned.     |

The plain delivery is built first, and the witness once routines and suspicion are in. One run
is played with the handoff missed: can the player tell who expected whom, what the witness saw,
and what to do differently next time? The first moment the player cannot explain is the cue to
fix before another role is added. The case that is handed over, and the locker it goes in, are
the first pair of [items-and-fixtures-fleshed-out.md](./active/items-and-fixtures-fleshed-out.md).

### What is shared

*Inferred*, 2026-12-07, from the plans and the code: the pieces that more than one feature
stands on, built once, by the plan named, and called by the rest.

- **An action asked of a body by name, and applied by the world**: every feature where a body
  acts without the keys (an npc working at things, a body of the group holding a station, a
  routine's stop, every answer of the humans). `world.Interact` checks only that an action is
  offered and enabled, and the client checks the rest for the player
  ([debt.md](./debt.md#mechanics)). Built by the first milestone of
  [npcs-work-at-things.md](./active/npcs-work-at-things.md).
- **The operated door**: `DoorComponent.Operated` and `Held` (`internal/game/world/door.go`)
  and `SetDoorHeld` (`internal/game/world/switch.go`), which exist. The air lock plan
  makes the doors of a chamber operated and has an npc open one on its way; the garage plan has
  an npc plan around a doorway with a switch that is shut, as around a locked one, draws an
  operated door, and makes the rover door, a door of its own kind built on the same doorway.
- **A fixture that holds things**: the receiving locker is the first, and the rack of the suits
  is another of its kind.
- **What a body carries**: the badge and the keycard are kinds of item, which reading a host,
  suspicion, and the override of an air lock door all ask of a body.
- **What an npc sees**: infection by being near already asks whether a wall, a shut door, or a
  fixture stands between two bodies (`clearBetween` in `internal/game/world/infection_system.go`),
  which is where sight for suspicion can start.

## Ideas not yet placed

From two outside reviews of the code (2026-12-07), and not decided: none is wanted until the
owner keeps it, and none is in an order. Each becomes a feature above, or is struck, when the
owner picks it. What the reviews agree on is a rule for all of
them: **a thing is made for both sides**, so that the fever uses it now and the humans use it
against the fever once they answer, and the radial menu is for what a host can change, so a
fixture with nothing to do is drawn and offers nothing. Each ends with the feature above that it
would go to if kept (*inferred*, 2026-12-07), so that it is weighed with that feature.

- **Roles** for routines, each a uniform and the tools it carries on the same kind of human:
  shift lead, freight handler, calibration technician, surface surveyor,
  galley steward, stores custodian, maintenance apprentice. A host is an obligation as well as a
  way in: someone expects a freight handler at the loading window. The first scene, a delivery
  between stores, receiving, and the rover bay, is wanted
  ([A first shift to play through](#a-first-shift-to-play-through)). Would go to: Npcs have
  routines, which wants one role first.
- **Furniture** of a barracks (bunks with curtains, lockers, a dressing bench, laundry cubbies,
  a washstand, a boot rack, a galley booth, a hot-water station, a call booth) and of a sample
  lab (a receiving bench, a photography stand, a glovebox, a microscope bench, a sectioning
  saw, a flat-file archive, a reference cabinet). Would go to: the items plan, as fixtures
  that are drawn and offer nothing, and the stops of routines.
- **Set pieces with a state** that a host works from the radial menu, which is an entity and not
  a bit of the tile map: an air handler that routes a sector's vents, an emergency valve that
  vents a room to vacuum and fills it again, a branch damper, a spring-return control that holds
  a passage open for as long as a host stays at it, a bulkhead panel that shuts a sector, a
  crate that holds objects (the receiving locker, which holds them, is wanted), a medbay bed, a planter that puffs poison, a sample
  hatch between two labs, a dispatch rack of job cards, a rover service bay, a pressure gauge on
  a door, an airflow telltale at a vent. Would go to: the items plan's fixtures to work at, and
  The base answers, which turns the same set pieces against the fever. The switch of a doorway
  is the first thing of this kind that is built.
- **Items**: a spore vial, an O2 canister, a sealant patch, a portable airflow tracer, an
  equipment clamp, a pager, a medkit, a crowbar, a welder. Would go to: the items plan's new
  kinds of item, and the crowbar to The humans can kill the player's bodies.
- **Mechanics**: leave a host at a post while another crosses ("Hold this station", a first
  puzzle for the group of bodies); a host told to stay or to resume its duties; a body that
  falls bursts into poison; the win scored by the share absorbed, so that killing is allowed and
  costs something; upgrades every few infections; an object carried by an infected body infects
  whoever takes it; scheduled decontamination of a sector, announced on a console; joining an
  interaction already in progress, and an absence that has a small consequence for someone
  (a missed delivery, a pager that goes unanswered). Would go to: the group of bodies (the
  first two), How it is won and lost (the score), infection (the object), The base answers
  (decontamination), routines (the last two), and nothing above yet (the burst, the upgrades).

## Not wanted for now

Features that were considered and put aside, with the reason, so that they are not
proposed again without it.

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
