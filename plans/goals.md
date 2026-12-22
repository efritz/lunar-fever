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
scientist who walks the base and drives its rovers, which carry crates a body cannot ([world.md](../docs/explanation/world.md#the-rover)): it infects a scientist the player chooses
from the menu, and takes control of an infected body in reach. The base has rooms whose air goes out through a breach, which a charge makes and
the player can seal; doors that lock; air locks; vents; doorways worked from a switch; and receiving lockers, whose slots a panel at the locker shows, and objects that are moved by dragging between a body's places, a locker, and a rover's cargo ([interaction.md](../docs/explanation/interaction.md), [client.md](../docs/explanation/client.md#drawing)). A body takes a space suit from a rack by an air lock, shuts its helmet on the air in its canister, and crosses the surface unhurt, neither infecting nor infected by being near ([rooms.md](../docs/explanation/rooms.md#the-surface)). The
other scientists find their own way: a human of a role keeps a routine, a loop of stops that it walks and works at (the freight handlers carry a sample case from the receiving locker to the hangar and back), which an order, a fall, or a suspicion breaks and it begins again, and the infected bodies are sent with a click ([world.md](../docs/explanation/world.md#routines)). Robot vacuums sweep the rooms one after another, always suspicious of the player, and flee the body the player controls ([world.md](../docs/explanation/world.md#robots)). Every npc carries a badge that names its role, which the player reads in the inventory of a body they hold, and a terminal lists where each role goes ([world.md](../docs/explanation/world.md#routines), [interaction.md](../docs/explanation/interaction.md)). A human who sees the player's body run, carry a charge, infect, or stand where the role on its badge does not go grows suspicious, stops, and watches it, backs out of its reach so that it is not infected where it stands, and makes those near it wary, one of whom may go and raise an alarm ([world.md](../docs/explanation/world.md#suspicion)). The game is won when every living
scientist is infected and the player holds an infected body, and lost when none is infected.
Maps are drawn in an editor, which lists what is wrong with a map
([editor.md](../docs/explanation/editor.md)). How each of these works is in [docs](../docs/README.md).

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

**The tone is dread.** *Stated* (the owner, 2026-12-16). The narrative and tone are drawn
from *The Thing*: dread and paranoia, in a base of people the player comes to know by name. A
feature is weighed by whether it adds to that, or takes from it.

**Names and tone from the design document.** The owner's wording from the early design document,
kept unless the owner changes it, and not invented since. *Setting:* occupied Luna, 2155; NR-Sikong
founds Heritage in 2067, a helium-3 outpost in a lava tube near the Marius Hills, which by 2155 is
the "Heritage Hole", a boomtown with a pirate economy and districts named after Verne, Wells and
Selene ([lore plan](active/lore-and-districts-with-a-difficulty-curve.md)). *Premise:* the player
is "the Fever", a "sentient virus simulator"; infected agents are "Fevered"; the first host is
"Patient Zero", which is a title of the first body beside its drawn name (the owner, 2026-12-16;
[plan](active/every-npc-has-a-name-and-a-look.md)). *Monsters:* Tubeworm, Pandora, Tank, Bomb
([plan](active/fevered-monsters.md)). *Other names:* Comm Link, psych profiles. *Voice:* abilities
like "Poet" or "Makes great coffee" ([plan](active/abilities-gained-only-by-infecting.md)), with
wit and dark humor beside the dread. Heritage's district names and the tone are open to rename.

**The base is generated.** *Stated* (the owner, 2026-12-16). The base is to be generated by a
program, and the 62x56 default base is one seed of it and not the base. Nothing generates a
base today.

**Suspicion is the model, and Trust is not.** *Stated* (the owner, 2026-12-16). Each npc keeps
its own suspicion, which spreads between npcs ([world.md](../docs/explanation/world.md#suspicion)),
and that is the chosen model, over the three tiers of Trust in the early design document. Trust
is not to be added back.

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
(the owner, 2026-12-07). The table names the milestone of a plan that a feature waits for. The
simulator runs a whole level, so npc work is measured on a level with its items. A feature that adds a number to the world adds it to `world.Tuning`, and one that adds a
state adds the console command that sets it
([conventions.md](../docs/reference/conventions.md#code)). The checks in the game and the
playtests are set up with [the console](../docs/explanation/client.md#the-debug-overlay).

| Feature                                       | Waits for                                                                                                                                                                            | Plan                                                                                |
| --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| The player controls a group of bodies         | Nothing.                                                                                                                                                                               | [draft](./active/hosts-the-player-is-not-holding.md) |
| Npcs choose their routine by persona          | Nothing.                                                                                                                                                                             | none yet                                                                            |
| An infected host left alone grows strange     | Nothing.                                                | [draft](./active/hosts-the-player-is-not-holding.md) |
| A watcher thwarts the infected further              | Nothing.                                                                                                                                                                           | none yet                                                                            |
| A suspicious npc runs or calls for help              | The base answers an alarm, milestone 2 (the reportable causes), and the hosts plan, milestone 3 (the subjects); running waits for the frenzy, milestone 2 (the run). | [draft](./active/suspicious-npcs-act.md) |
| An npc that saw an infection tells those near it              | The hosts plan, milestone 3 (the subjects), and the frenzy, milestone 2. | [draft](./active/suspicious-npcs-act.md) |
| The fever can knock a human down              | Nothing.                                                                                                                                                                           | none yet                                                                            |
| The base answers                              | Nothing.                                                                                      | none yet                                                                            |
| The base answers an alarm                     | Nothing.                                                                                      | [draft](./active/the-base-answers-an-alarm.md)                                      |
| The humans can kill the player's bodies       | Nothing.                                                                                                                                                                           | none yet                                                                            |
| A found body unsettles the npcs               | The base answers an alarm, milestone 3; the hosts plan, milestone 3; a suspicious npc runs or calls for help, milestone 1 (the order of the rises). | [draft](./active/a-found-body-unsettles-the-npcs.md)                                |
| An infected npc frenzies before it turns      | The base answers an alarm, milestone 3; a suspicious npc runs or calls for help, milestone 1 (the call, which the victim gives). | [draft](./active/an-infected-npc-frenzies-before-it-turns.md)                       |
| Every npc has a name and a look               | Nothing.                                                                                                                                                                             | [draft](./active/every-npc-has-a-name-and-a-look.md)                                |
| A first shift to play through                 | The group of bodies, [milestone 1](./active/hosts-the-player-is-not-holding.md); a crowd arrives, [milestone 3](./active/a-crowd-arrives.md) (the handoff is two npcs at one locker). A named receiver is the names plan's milestone 2, and is not waited for. | none yet                                                                            |
| Telemetry mode                                | Nothing.                                                                                                                                                                             | [draft](./active/telemetry-mode.md)                                                 |
| Scripted scenes                               | Nothing. The guard scene uses the found body, [milestone 1](./active/a-found-body-unsettles-the-npcs.md), if it has landed, and the tutorial seen once uses telemetry mode, [milestone 5](./active/telemetry-mode.md) (the settings file). | [draft](./active/scripted-scenes.md)                                                |
| Sprite variants                               | Nothing to start; outfits for security, medic, and engineer are worn when those roles exist, and body builds wait for the art.                                                     | [draft](./active/sprite-variants.md)                                                |

- **The player controls a group of bodies.** The player is one body at a time today, and
  a switch leaves the body it left standing. Wanted: more than one body at once, and a way to
  choose which of them a key moves. Not specified further. *Proposed* first playtest, from an
  outside review of 2026-12-07: infect a second scientist, leave one host at a doorway, take the
  other across a room, and go back to the first without walking to it, which taking control
  cannot do today since it needs the body in reach. Before each key that moves a body, the
  player can say which body will move and where the other was left; and when the selected body
  falls, the player goes on in another, under the loss there is today. Two bodies are played
  before formations or orders for the group are wanted. A draft plan, with the feature below:
  [hosts-the-player-is-not-holding.md](./active/hosts-the-player-is-not-holding.md). *Inferred*, 2026-12-07: that playtest
  needs no new action of the world, since the keys move the selected body as they move the
  player's today. A body that acts while it is not selected (holds a station, works a switch)
  is what the "Hold this station" idea, below, needs.

- **Telemetry mode.** The owner, 2026-12-22, through the supervisor: a mode of the game that
  publishes stats to the server during gameplay, on a cadence. The draft makes it opt-in, off by
  default, and counts only (the objective, suspicion, alarms, infections, frame time), and ends with
  the owner's open questions: [telemetry-mode.md](./active/telemetry-mode.md).

- **Scripted scenes.** The owner, 2026-12-22, through the supervisor: scenes written declaratively,
  as actions the world takes as inputs and plays out while it keeps running, with the player's
  control set by the type of scene. The draft writes them in Go, adds an errand that returns an npc
  to its routine, triggers, a skip, lines, and the camera of a cutscene, gives four example scenes,
  and ends with the owner's open questions: [scripted-scenes.md](./active/scripted-scenes.md).

- **Sprite variants.** The owner, 2026-12-22, through the supervisor: a styled look applied onto a
  base body animation (a security guard's uniform over the human walk cycle), built on a UV lookup
  after the Astortion devlog, with layered sprites as the fallback (the owner's decision). The draft
  gives every scientist a skin tone, hair, a build, and the outfit of its role over one set of frames,
  and ends with the owner's open questions: [sprite-variants.md](./active/sprite-variants.md).

### The order the active plans are built in

*Inferred*, 2026-12-16, from a review of where the plans in `active/` meet, and kept to the owner's
rule that a feature waits only for what it needs: this is the order that the waits of the table, and
the pieces of suspicion that several plans share, give the plans already written. It is no ranking of
what is wanted, and a step whose waits are met starts when someone takes it up. A plan that is written
or rewritten says where it goes here.

1. **Crowd, milestones 1 to 3** ([a-crowd-arrives.md](./active/a-crowd-arrives.md)), with **names,
   milestones 1 to 4** ([every-npc-has-a-name-and-a-look.md](./active/every-npc-has-a-name-and-a-look.md))
   and **hosts, milestones 1, 2, and 4**
   ([hosts-the-player-is-not-holding.md](./active/hosts-the-player-is-not-holding.md)) beside it: none
   touches suspicion or steering. Crowd milestone 4 any time.
2. **The alarm answer, milestones 1 to 4** ([the-base-answers-an-alarm.md](./active/the-base-answers-an-alarm.md)),
   which builds the reportable causes, the floor, and what a raised alarm is to the walk.
3. **Hosts, milestone 3**, which says what a rise with no body of its own does to the subject before
   more rises are written.
4. **Suspicious npcs, milestones 1 and 2** ([suspicious-npcs-act.md](./active/suspicious-npcs-act.md)),
   which build the call and write the order of the rises.
5. **The frenzy, milestones 1 to 4**
   ([an-infected-npc-frenzies-before-it-turns.md](./active/an-infected-npc-frenzies-before-it-turns.md)),
   on the call, which builds the run.
6. **Suspicious npcs, milestones 3 to 5**, and **the found body, milestones 1 to 3**
   ([a-found-body-unsettles-the-npcs.md](./active/a-found-body-unsettles-the-npcs.md)), in either order,
   one at a time on the suspicion system.
7. **Hosts, milestone 5** (resume duties), on the host's own role.
8. **The stubs**, each when what it names is there: the talk
   ([timed-conversation.md](./active/timed-conversation.md)); the cabinet, which needs a medical bay
   ([a-psych-profile-cabinet.md](./active/a-psych-profile-cabinet.md)); abilities, which need the persona
   and fixtures to work at ([abilities-gained-only-by-infecting.md](./active/abilities-gained-only-by-infecting.md));
   the monsters, which need hosts milestone 1, a source of poison, fleeing poison, and an owner's call on
   the loss ([fevered-monsters.md](./active/fevered-monsters.md)); and the lore, which needs the
   generator ([lore-and-districts-with-a-difficulty-curve.md](./active/lore-and-districts-with-a-difficulty-curve.md)).
9. **Telemetry mode, milestones 1 to 6** ([telemetry-mode.md](./active/telemetry-mode.md)), any
   time and beside any step: it reads the world and changes nothing of it, and counts what the
   alarm answer and suspicion already announce. A step that adds an event worth counting adds it to
   the sample if this plan has landed.
10. **Scripted scenes, milestones 1 to 6** ([scripted-scenes.md](./active/scripted-scenes.md)), any
    time and beside any step: the errand is a new kind of npc order beside the reactions and the
    answer, and a scene only gives orders the world already carries out. Milestone 7's guard scene
    uses the found body's find if step 6 has landed, and its own sight of a fallen body if not;
    milestone 8 waits for telemetry milestone 5, the settings file. A step that adds an event a
    scene could start on adds it to the triggers if this plan has landed.
11. **Sprite variants, milestones 1 to 6** ([sprite-variants.md](./active/sprite-variants.md)), any
    time and beside any step: it draws and changes nothing the world reads but two fields of the crew
    that are drawn after the hair. It follows names milestone 4 (the hair it replaces), and milestone 7
    (builds) waits for the art. A plan that adds a role gives it an outfit if this plan has landed.

### The humans answer

*Stated* (the owner, 2026-12-07). These are in the order a player would meet them, not the order they are built in, which is the
table above. Each is an MVP of its own, and is written as a plan when it starts. Each is built
so that the player who goes unseen and the player who does not both have a game.

- **Npcs choose their routine by persona.** *Stated* (the owner, 2026-12-09): an npc may take a
  different routine, or invoke an interrupt routine, by its persona: its rank, its role, and some
  random attributes. Today a routine is found by role, with the cursor on the body, and an
  interruption resets to the head of the loop the npc is in ([world.md](../docs/explanation/world.md#routines)).
  *Proposed* MVP, for the owner to keep or strike: a second routine for the freight handler and a
  rule that picks one of the two for each handler, from an attribute that the npc is made with, which
  the simulator and the terminal can show.
- **An infected host left alone grows strange.** The longer an infected npc goes without the
  player's attention, the further its behavior drifts from its role, and the more of what it
  does is noticed by the npcs near it. Attention comes in scales that put a host back toward a
  baseline of behaving normally, each by a different amount: the host in the player's view, near
  one of their bodies, worked at from the radial menu, and controlled. MVP: one drift, a
  zombie-like behavior as a placeholder (what the clues are is left to find out by trying it),
  which raises suspicion nearby, and which the player ends by attending to it. A draft plan, with the group of
  bodies: [hosts-the-player-is-not-holding.md](./active/hosts-the-player-is-not-holding.md).
- **A watcher thwarts the infected further.** *Stated* (the owner, 2026-12-13). A watcher backs out
  of reach today ([world.md](../docs/explanation/world.md#suspicion)); more acts of the same kind, each
  its own MVP: shut a door between itself and the body, keep a fixture between them, stand where
  another npc sees it. Anyone kept within reach long enough is still infected, suspicious or not,
  so each costs the fever a way to get there and refuses it nothing.
- **A suspicious npc runs or calls for help.** *Stated* (the owner, 2026-12-10, kept 2026-12-13): the
  reactions still to build, beside the alarm that a wary npc raises today
  ([world.md](../docs/explanation/world.md#suspicion)). Run: the npc walks off from the body at a
  run, which is the running signal to every npc that sees it. Call for help: the npcs within reach of
  a call, seen or not, are raised as spread raises them, by what is heard and not seen. A draft plan, with
  telling those near: [suspicious-npcs-act.md](./active/suspicious-npcs-act.md).
- **An npc that saw an infection tells those near it.** *Stated* (the owner, 2026-12-13). Today an
  npc that sees a body infect gains suspicion of it, and an npc that sees a watcher gains some by
  spread, so those near become wary and the nearest see it too; no npc is told what was seen, and
  none knows that a body is infected. What is left: telling those near it what it saw, whether or not
  they saw it, and a suspicious npc that turns on a host it knows is infected, whoever controls it,
  which needs a set of known hosts on the observer and a reason to act on one. A draft plan, with
  running and calling: [suspicious-npcs-act.md](./active/suspicious-npcs-act.md).
- **The fever can knock a human down.** *Stated* (the owner, 2026-12-10): a way to strike, knock
  out, or otherwise physically disable a human, which may need an item. Today nothing a body does
  holds a human in place, and a suspicious one keeps out of reach, so a human who will not come
  near cannot be infected but by cornering it (`internal/game/world/infection_system.go`). Not
  specified further: whether it needs an item (the crowbar under [Ideas](#ideas-not-yet-placed) is
  one), how long a human stays down, and what it costs in suspicion are for its plan.
- **A found body unsettles the npcs.** *Stated* (the owner, 2026-12-16, from the early design
  document's trust, which a murdered body found lowers for the whole base): an npc that comes on a
  fallen scientist grows suspicious and stays uneasy, and a body seen standing over one is suspect.
  No npc learns from it who is infected. A draft plan:
  [a-found-body-unsettles-the-npcs.md](./active/a-found-body-unsettles-the-npcs.md).
- **An infected npc frenzies before it turns.** *Stated* (the owner, 2026-12-16, from the early
  design document's infection, which is "not immediate"): the victim of an infection reacts, runs
  off, and alerts others before it is a host the player can use, so that infecting is a risk and not
  a free three seconds. A draft plan:
  [an-infected-npc-frenzies-before-it-turns.md](./active/an-infected-npc-frenzies-before-it-turns.md).
- **The base answers.** What the humans do with what they know, one response at a time, each
  its own MVP: answer an alarm (a wary npc raises one today, and nothing answers it:
  [world.md](../docs/explanation/world.md#suspicion); the nearest npc walking over to look is a draft
  plan, [the-base-answers-an-alarm.md](./active/the-base-answers-an-alarm.md), which the found body
  and the frenzy wait for), flee poison, shut an air lock or a door
  against it, seal a breach, call reinforcements, fight. Using an air lock to keep poison out is here, and so is a
  human with a keycard opening one against the fever.
- **The humans can kill the player's bodies.** *Stated* (the owner, 2026-12-07): there are
  weapons, and base security, a role with access to firearms, while other roles carry what suits
  them (medical equipment has scalpels). MVP: one security role with one weapon that hurts a
  body of the fever's, which is a new way to lose a body, and with it the player's choice of when
  to run and when to fight. A game is already lost when no living infected human is left
  ([explanation/world.md](../docs/explanation/world.md#the-objective)).

### The crew are people

- **Every npc has a name and a look.** *Stated* (the owner, 2026-12-16, from the early design
  document's characters, each named and drawn from a pool): each scientist has a first name, a
  surname, and a look from a pool, so that each is a person, the same for the same seed so that the
  simulator is deterministic. A draft plan:
  [every-npc-has-a-name-and-a-look.md](./active/every-npc-has-a-name-and-a-look.md).

### A first shift to play through

*Stated* (the owner, 2026-12-07), from the delivery under [Roles](#ideas-not-yet-placed): one scene that routines, suspicion, and the group
of bodies are each tried in, so that each has something to do when it lands. A freight handler
takes a delivery from stores to the rover bay, where a receiver waits. The player watches one
delivery whole before doing anything, and a second run starts from the same places, so that
what they saw can be used. It is played under the objective there is: the job is a way to spread
the fever, and a delivery made wins nothing.

| Way              | What the player does                                               | Why it is played again                                                        |
| ---------------- | ------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| Pass as crew     | Takes control of the handler and makes the delivery on time.       | The receiver comes near enough to be chosen and infected while checking the handoff. |
| Use two hosts    | Leaves one host at receiving and sends the other for the delivery. | The player chooses who is in reach when the receiver turns to the handler.    |
| Spread it openly | Infects the receiver at the handoff, in view of others.            | A witness who sees it backs away; one out of sight works on until warned.     |

The plain delivery is built first, and the witness once routines and suspicion are in. One run
is played with the handoff missed: can the player tell who expected whom, what the witness saw,
and what to do differently next time? The first moment the player cannot explain is the cue to
fix before another role is added. The case that is handed over, and the locker it goes in, are
built ([interaction.md](../docs/explanation/interaction.md)); neither is placed in the default map.

### What is shared

*Inferred*, 2026-12-07, from the plans and the code: the pieces that more than one feature
stands on, built once, by the plan named, and called by the rest.

- **The operated door**: `DoorComponent.Operated` and `Held` (`internal/game/world/door.go`)
  and `SetDoorHeld` (`internal/game/world/switch.go`), which exist. The doors of a chamber
  are operated, and an npc opens one on its way. An npc plans around a doorway with a switch
  that is shut, as around a locked one, an operated door is drawn, and the rover door is a door
  of its own kind built on the same doorway (all built).
- **A fixture that holds things**: the receiving locker and the rack of the suits (`Locker.Rack`, built).
- **What a body carries**: the badge and the keycard are kinds of item, built, which reading a host,
  suspicion, and the override of an air lock door all ask of a body.
- **What an npc sees**: infecting a scientist already asks whether a wall, a shut door, or a
  fixture stands between two bodies (`World.ClearBetween` in `internal/game/world/sight.go`),
  which is where sight for suspicion can start.

*Inferred*, 2026-12-16, from the review of where the active plans meet: the pieces of suspicion and
movement that more than one draft stands on, none built yet. Each is built once, by the plan named,
and the others add to it and do not build their own. They are built one plan at a time.

- **The reportable causes**, the set `sawItItself` asks in place of `Cause != CauseNone`, and **the
  floor**, the highest an npc's fall stops at, and **a raised alarm**, which the walk to the nearest
  alarm skips: [the-base-answers-an-alarm.md](./active/the-base-answers-an-alarm.md).
- **The call**, the one rise of suspicion that is heard and not seen, which a wary npc, a runner, and a
  frenzying victim all give with one set of numbers, and **the order of the rises** in an update:
  [suspicious-npcs-act.md](./active/suspicious-npcs-act.md), milestone 1.
- **The run**, how an npc moves faster than a walk, on a path or away from a body, with one speed, used
  by a frenzying victim and a runner:
  [an-infected-npc-frenzies-before-it-turns.md](./active/an-infected-npc-frenzies-before-it-turns.md),
  milestone 2.
- **Subjects** beyond the held body, and which subject a rise with no body leaves:
  [hosts-the-player-is-not-holding.md](./active/hosts-the-player-is-not-holding.md), milestone 3.
- **Known hosts**, the bodies an npc holds as infected: [suspicious-npcs-act.md](./active/suspicious-npcs-act.md),
  milestone 4.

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
  saw, a flat-file archive, a reference cabinet). Would go to: more fixtures, drawn and offering
  nothing, and the stops of routines.
- **Set pieces with a state** that a host works from the radial menu, which is an entity and not
  a bit of the tile map: an air handler that routes a sector's vents, an emergency valve that
  vents a room to vacuum and fills it again, a branch damper, a spring-return control that holds
  a passage open for as long as a host stays at it, a bulkhead panel that shuts a sector, a
  crate that holds objects (the receiving locker, which holds them, is built), a medbay bed, a planter that puffs poison, a sample
  hatch between two labs, a dispatch rack of job cards, a rover service bay, a pressure gauge on
  a door, an airflow telltale at a vent. Would go to: more fixtures to work at, and
  The base answers, which turns the same set pieces against the fever. The switch of a doorway,
  the receiving locker, and the terminal are built.
- **Items**: a spore vial, an O2 canister, a sealant patch, a portable airflow tracer, an
  equipment clamp, a pager, a medkit, a crowbar, a welder. Would go to: more kinds of item
  (the case, badge, and keycard are built), and the crowbar to The humans can kill the player's bodies.
- **Mechanics**: leave a host at a post while another crosses ("Hold this station", a first
  puzzle for the group of bodies); a host told to stay or to resume its duties; a body that
  falls bursts into poison; the win scored by the share absorbed, so that killing is allowed and
  costs something; upgrades every few infections; an object carried by an infected body infects
  whoever takes it; scheduled decontamination of a sector, announced on a console; joining an
  interaction already in progress, and an absence that has a small consequence for someone
  (a missed delivery, a pager that goes unanswered). Would go to: the group of bodies (the
  first two), How it is won and lost (the score), infection (the object), The base answers
  (decontamination), routines (the last two), and nothing above yet (the burst, the upgrades).
- **Lore and districts** with a difficulty curve: a history of the base, and places of it, each
  harder than the last, that lead to an end. *Stated* (the owner, 2026-12-16, from the early design
  document's setting). Would go to: the generated base, as what it is generated from. A draft plan:
  [lore-and-districts-with-a-difficulty-curve.md](./active/lore-and-districts-with-a-difficulty-curve.md).
- **Fevered monsters**: Fevered bodies merged into a creature the player controls, such as
  Pandora, which does not move and gives off poison, best put by an air filter. *Stated* (the owner,
  2026-12-16, from the early design document). Would go to: nothing above yet. A draft plan:
  [fevered-monsters.md](./active/fevered-monsters.md).
- **Timed conversation**: a timed small talk with an npc that tells the player what it is, and
  that makes it more wary of the player. *Stated* (the owner, 2026-12-16, from the early design document).
  Would go to: the badge and the terminal that say a role (built). A draft plan:
  [timed-conversation.md](./active/timed-conversation.md).
- **Abilities gained only by infecting**: a skill an npc has that the player cannot learn but by
  infecting someone who has it. *Stated* (the owner, 2026-12-16, from the early design document). Would
  go to: Every npc has a name and a look. A draft plan:
  [abilities-gained-only-by-infecting.md](./active/abilities-gained-only-by-infecting.md).
- **Map checks for a generated base**: lines of the editor's problem list that read a map for what three
  drafts say a generator must get right: an alarm with no stop of any routine within the answer's reach
  ([the-base-answers-an-alarm.md](./active/the-base-answers-an-alarm.md)), a room further than a frenzy's
  run from every alarm ([an-infected-npc-frenzies-before-it-turns.md](./active/an-infected-npc-frenzies-before-it-turns.md)),
  and a 1-wide corridor longer than a crowd can step aside in ([a-crowd-arrives.md](./active/a-crowd-arrives.md)).
  *Inferred* (2026-12-16, from those drafts, none of which builds one). Would go to: the generated base.
- **A psych-profile cabinet**: a file in a medical bay that tells the player what the npcs of a
  base are, if it is read unseen. *Stated* (the owner, 2026-12-16, from the early design document). Would
  go to: the badge and the terminal that say a role (built). A draft plan:
  [a-psych-profile-cabinet.md](./active/a-psych-profile-cabinet.md).

## Not wanted for now

Features that were considered and put aside, with the reason, so that they are not
proposed again without it.

- **A fixed timestep for the game, and vsync.** The owner, 2026-12-07, after two outside reviews
  proposed it: not unless there is a real reason to change the loop. What is wanted instead
  is to see how the time of an update and of a frame is spread, which the rates line on the
  terminal shows ([profiling.md](../docs/explanation/profiling.md)).
- **A scripting language for the behavior of things (Lua, Starlark).** The owner, 2026-12-07:
  premature while iteration in Go is this fast. The world is checked by linters and run
  headless without cgo, which a script would escape. Revisit if someone who does not write Go
  adds content, or the same behavior is written a third time with different numbers.
- **Random stats for each npc.** The owner, 2026-12-16: the design document's psych stats drawn at
  random are not wanted. An attribute of an npc is one the game reads: its role, its persona, an
  ability ([abilities-gained-only-by-infecting.md](./active/abilities-gained-only-by-infecting.md)),
  each added to the identity through the per-index source of
  [every-npc-has-a-name-and-a-look.md](./active/every-npc-has-a-name-and-a-look.md).
- **Code signing and notarizing the macOS binary.** The owner, 2026-12-05: not wanted. It
  costs an Apple Developer account, $99 a year, and matters only for the first download
  from a browser, since the game's own updates are not quarantined.
