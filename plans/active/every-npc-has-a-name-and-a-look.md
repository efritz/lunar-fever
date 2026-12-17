# Every npc has a name and a look: the crew are people

**A draft, written ahead at the owner's request (2026-12-16). Milestones 1 to 4 are built (2026-12-17); the last, the read of the documentation, is left.** It is read
against the code again before its first milestone ([README.md](../README.md)). It was written
from the code at `b2b136d`.

For: the feature *Every npc has a name and a look* in [goals.md](../goals.md), asked for by the
owner through the supervisor on 2026-12-16, after the comparison of the early design document with
the game (its character appendix: every character has a first name and surname and an appearance,
drawn from a pool).

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Every scientist of a level, the player's first body among them, has a first name and a surname and
a look (the color of the hair on the head drawn over the body), drawn from a pool so that no two of a
crew share a full name. The player reads who they are about to infect, who they hold, and whose body
lies in the corridor: the radial menu, the console's `what`, a label over the held host's inventory, and the badge
say the name. **The same seed gives the same crew**, on every machine, in the game, the simulator,
and the tests, and drawing it touches nothing the world's update reads, so no run of the simulator
changes. It is seen in the game (names on the menu, heads of several colors) and in tests.

## Context

Read [world.md](../../docs/explanation/world.md) (What is in it, Objects for the badge, Placing a
level, The default level) and [client.md](../../docs/explanation/client.md#drawing).

- **Who is in a level** is placed by `level.PlaceOccupants` (`internal/game/world/level/level.go`):
  the player (`world.CreatePlayer`), then each `npc.Spawn` of `Level.Npcs` (`npc.Create`,
  `npc/create.go`), then the robots. The simulator makes its actors itself, in the order of the
  scenario (`simulation/actor.go`). A spawn has a position, a behavior, a role, a start step, what it
  carries, and whether it starts infected; nothing names it.
- **The seed.** `world.WithSeed` seeds the world's one random source, which only the motes draw on
  (`world.go`). The game seeds it from `rand.Int63()` (`client/context.go`), so each game differs; the
  simulator from `Scenario.Seed`; tests from `DefaultSeed`. Drawing a crew must not draw from that
  source, or every run with motes would change. The `simulation_determinism` linter allows a
  `*rand.Rand` that the caller seeds (`dev/linters/simulation_determinism.go`).
- **How a scientist is drawn** (`client/render/scientist_render_system.go`): the body sprite in the
  tint of its role (`roleTint`: white, or orange for a freight handler, a placeholder for a uniform),
  drawn toward green when infected (`tintOf`), and the head (`assets/source/game/scientist/head/1.png`,
  a pale blob seen from above, which is the hair) drawn over it in the same tint. The other three heads
  are the head tipping back as the body falls (`fallenHeads`), and not variants.
- **What names a thing for the player** is `world.NameOf` (`name.go`): a scientist is "Scientist",
  "Infected scientist", or "Fallen scientist", and an object is `objectNameOf`. The badge names a role
  (`badge.go`, `ObjectComponent.Role`).

Words of this plan: an **identity** is a scientist's name and look; the **crew** is the identities of
a level, drawn together.

**Names and voice from the design document.** The owner's wording, kept unless the owner changes it:
a character's name is a first name and a surname, drawn from pools restricted by type. Its abilities
show the voice ("Poet", "Makes great coffee", "Can pilot XA7 aircraft"; see
[abilities-gained-only-by-infecting.md](./abilities-gained-only-by-infecting.md)), with wit and dark
humor beside the dread. The first host is "Patient Zero", which this plan gives the player's first
body as a title beside its drawn name (the owner, 2026-12-16; milestones 2 and 3).

## Plan of work

1. **The pool and the draw, beneath the world.** A new package, `crew` under `internal/game/world`, that imports
   nothing of the world (a row in [layering.md](../../docs/reference/layering.md) and its depguard
   rule): `FirstNames` and `Surnames`, 48 of each, and `Hair`, eight colors, all **chosen**; and
   `Draw(seed int64, n int) []Identity`, which makes a `rand.New(rand.NewSource(seed ^ crewSalt))` of
   its own, shuffles the pairs of first name and surname (48 × 48 = 2,304) and takes the first `n`, so
   no two of a crew share a full name, and past 2,304 begins the shuffle again with a numeral after the
   surname. The look of the `i`th identity is drawn from a source of its own seeded from `seed` and
   `i`, so that a field added later (the persona attributes of *Npcs choose their routine by persona*)
   changes no name and no earlier look. The pool is an international crew of 2155 (the design
   document's lunar city and its rail-and-freight company), and holds none of the names of the crew of
   the 1982 film, which a test of the package holds. Tests: the same seed gives the same crew, another
   seed another; `n` of 2,304 has no repeat; the 2,305th has a numeral; the first `k` of a crew of `n`
   are the crew of `k`.
2. **An identity on every scientist.** `world.IdentityComponent` (`identity.go`: `First`, `Surname`,
   `Hair`) and `World.Seed()`, which returns what `WithSeed` was given. `level.PlaceOccupants` draws a
   crew of one more than the npcs and gives the first to the player's body and the rest to the npcs in
   their order. The player's first body keeps its drawn name and is given the **title** "Patient Zero"
   as well (`IdentityComponent.Title`, empty on every other body), which stays with that body whoever
   holds it, alive or dead. `npc.Spawn` gains `Name` (and `Hair`), which, where set, are used in place of the draw
   for that spawn, so a scene can name its people (the first shift's receiver). The simulator gives its
   actors identities the same way, in the order of the scenario, so its tests can ask for them (the
   carrier is the first, and carries the title); it prints the names it has always printed. Robots have
   none. `world.FullName(ctx, e)` returns "Ines Varga", and false for a body with none. No entity is
   made, so the ids, the mesh hashes, and every golden run stay as they are. Tests: the default level
   with seed 1 gives a fixed list of names (a golden list, changed only by a change of the pool); two
   levels of the same seed give the same crew; a spawn's `Name` wins; the player's first body, and only
   it, has the title "Patient Zero", and its drawn name is the first of the crew all the same.
3. **The name where the player reads.** `NameOf` gives a scientist's name ("Ines Varga", "Ines Varga,
   infected", "Ines Varga, dead") where it has one and what it gives today where it has none, with the
   title beside the name where it has one ("Patient Zero Ines Varga", "Patient Zero Ines Varga, dead"),
   so the radial menu says it; the objective (the corner of the window and the panel that tab holds up,
   [client.md](../../docs/explanation/client.md#drawing)) names Patient Zero by the title and
   its name, beside the counts; the
   badge is issued to its first holder (`ObjectComponent.IssuedTo`, set by `GiveBadge`) and named
   "Badge: freight handler, I. Varga", so a looted badge still says whose it was; `what` says the name;
   and the row of the inventory at the foot of the window gains a label with the held host's name. Tests of `NameOf` (with and
   without the title) and of the console's `what`, and screenshots of the menu on a scientist and on
   Patient Zero, and of the objective (the `screenshot` skill).
4. **The look.** The head is drawn in the hair color of its identity, drawn toward the green of
   infection as the body is (`tintOf`), and the body keeps the tint of its role, so the role and the
   infection both still read. A scientist with no identity is drawn as today. Tested in the pure part
   (`headTintOf`), as `tintOf` is, and looked at in a screenshot of the default level, a crew of ten,
   which should show several heads.
5. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and
   search `docs`, the skills, `AGENTS.md`, and the comments of the code for what this work touched
   ("Scientist" as a name, `NameOf`, the badge, `PlaceOccupants`), and make each say what is now true
   and nothing of what was or will be. The summary at the top of `goals.md` says the crew have names.

## Validation

- `./scripts/go.sh test ./internal/game/...` holds the tests above, and among them the golden list of
  the default crew at seed 1, which says that the draw is the same on every machine.
- `./scripts/check.sh` passes with **no change** to any fixed scenario of the simulator, to the mesh
  hashes, or to the `-random` runs: the identity is read by nothing the update reads.
- In the game: start a new game twice. The crews differ (the game picks a seed), and within a game
  the menu over each scientist names a different person; heads of several colors walk the base; a
  fallen scientist's menu says whose body it is; a looted badge names its first holder.

## Progress

- [x] 2026-12-17: The pool and the draw, beneath the world.
- [x] 2026-12-17: An identity on every scientist.
- [x] 2026-12-17: The name where the player reads.
- [x] 2026-12-17: The look.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-16: The crew is drawn from the world's seed with a source of its own, and not from the
  world's random source. The world's source is drawn on by the motes, so a draw there would change
  every run with dust or poison in it; a source of the crew's own keeps the simulator's runs as they
  are and still makes the crew a function of the seed alone.
- 2026-12-16: Names are shuffled pairs, drawn as a crew, so that a crew never repeats a full name; and
  each identity's other fields come from a source of its own index, so the persona attributes wanted
  later are added without reshuffling a name or a look.
- 2026-12-16: The look is the hair, the one part of the drawing that is the person's and not the role's.
  The body's tint is the role (a placeholder for a uniform, `debt.md`) and the green is the infection,
  and both have to read at a glance; the head is the part with nothing to say yet. More of a look (a
  face, a build, a cap) waits for art.
- 2026-12-16: No gender, age, or other attribute is **drawn by this plan**. Nothing in the game would
  read it yet. *Abilities gained only by infecting*
  ([abilities-gained-only-by-infecting.md](./abilities-gained-only-by-infecting.md)) and the persona of
  *Npcs choose their routine by persona* add fields to the identity through the per-index source of
  milestone 1, each when something reads it. Random stats are not wanted (the owner, 2026-12-16, under
  *Not wanted for now* in [goals.md](../goals.md#not-wanted-for-now)).
- 2026-12-16: **Decided by the owner**: the first body is **Patient Zero**, as a title beside its drawn
  name, in the menu and the objective, and not in place of the name and not lore only. It is applied in
  milestones 2 and 3. A title keeps the first body a person of the crew, with a name like the others,
  while the design document's name for the first host is what the player reads.
- 2026-12-16: Robots have no names. They are set dressing (`debt.md`, the owner, 2026-12-11); a serial
  number is a small later step if the owner wants one.

- 2026-12-17: `npc.Spawn` gains `Identity *crew.Identity` (a name, and the hair with it) in place
  of the planned `Name` and `Hair` fields, so that a scene names a whole person with one field. A
  spawn that has one still uses its place in the crew, so that naming one renames no other.
- 2026-12-17: The simulator's crew is drawn in the order of the scenario's actors, but the carrier
  is made the first of the crew whatever its place (the carrier is an `Others` actor, and the first
  actor is the scenario's own npc). It is the player's body there, and has the title.

- 2026-12-17: The name on the inventory is drawn above the cargo and suit lines, and the objective
  plate grows from 40 to 52 units to hold a third line for Patient Zero. The objective panel of tab
  takes the name through a second question handed to it by the game, as it is for the hosts.

## Discoveries

- 2026-12-17: The simulator removes the actors of `Others` when a run ends, so a test of their
  identities calls `Simulation.name` on actors it made, and does not read the world after `Run`.

### With a generated base

A crew is a function of the seed and the number of people, and reads nothing of the map, so a base
generated from a seed gets its crew from the same seed with no more work: the generator makes
`Level.Npcs`, and `PlaceOccupants` names them. A generator that wants named people in a scene (a
receiver, a shift lead) sets `Spawn.Name`. Because the draw takes the first `n` of a shuffle, a
generator that adds an npc at the end keeps every name before it; one that reorders its spawns
renames them, so a generator should place people in an order that is stable for its seed.

### With open debt

- *A role is told apart by a color tint and has no uniform* (Objects, `debt.md`): the look leaves the
  body to the role on purpose (third decision), so this does not touch that line.
- *Objects are not placed in the default map since an object shifts the ids* (Objects): the identity is
  a component and makes no entity, and the badge gains a field and not an entity, so the ids hold.
- *Nothing asks that an npc placed in the editor has a way through* (Objects): an npc from a map file
  gets a drawn name like any other; naming one in the editor is not part of this plan.
- *Npcs choose their routine by persona* (`goals.md`): the identity is where the persona's attributes
  would be kept, and the per-index source of milestone 1 is made for them. The two plans do not wait on
  each other.
- The badge that names its holder (milestone 3) makes a looted badge a
  clue to the player, and could be a clue to the npcs (a body carrying another's badge); that is a
  signal of suspicion for its own line, *inferred* and not planned here.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the identity, the draw and its seed, `Spawn.Name`, the title of
  Patient Zero, and the badge's holder; in Decisions, why the crew has a source of its own, why the look
  is the hair, and why Patient Zero is a title.
- [ ] `docs/explanation/client.md`: the head drawn in the hair color, the name and title on the menu, the
  label over the inventory, Patient Zero in the objective, and `what`.
- [ ] `docs/reference/components-and-entities.md`: the `IdentityComponent` and `IssuedTo` of the badge.
- [ ] `docs/reference/layering.md`: the new `crew` package and what it may import.
