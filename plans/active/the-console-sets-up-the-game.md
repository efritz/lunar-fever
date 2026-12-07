# The console sets up the game: commands that ask and change the running world

For: the item of [debt.md](../debt.md#the-debug-console) on the commands the debug console
lacks.

**This plan blocks no implementation, and waits for nothing.** It is wanted before the checks
in the game that the other plans end with, each of which needs a state set up first: a second
infected host for the handoff of the group of bodies, a breached room beside an air lock, a
keycard in hand, a case to deliver, a sealed suit, a suspicious npc. Without it each is walked to
and done by hand every time. The plans that list it are
[npcs-work-at-things.md](./npcs-work-at-things.md),
[air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md),
[rover-garage-opens-onto-regolith.md](./rover-garage-opens-onto-regolith.md), and
[items-and-fixtures-fleshed-out.md](./items-and-fixtures-fleshed-out.md), and the playtests of
[goals.md](../goals.md#features-wanted).

This plan is a draft, and not started. It is read against the code again before milestone 1.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The debug console asks the running game what something is and changes it, so that the state a
check in the game needs is set up in a few lines in place of a walk: infect a scientist, take
control of one anywhere, give the body the player holds an item, empty or fill a room, put an
npc down. Each command is a function of the world, so a test and a scenario can call what the
console calls. The screenshot tool, which types text, can then script a setup and a picture of
it. A feature that adds a state adds the command that sets it.

## Context

Read against the code on 2026-12-07.

- The console is `internal/game/client/debug`: `console_system.go` reads a line and `run` tries
  `tuningCommand` (`get`, `set`, in `tuning_commands.go`) and then `execute` (`commands.go`),
  which turns displays of the overlay on and off. `consoleHelp` is the text of `help`. The
  console is a system of the client, and so changes the world between two of its updates.
- The keys that change the game for a try, `b` (hurt the player) and `v` (release poison), do
  nothing unless the `cheats` display is up, so that a release has them behind the console
  ([client.md](../../docs/explanation/client.md#the-debug-overlay)). The overlay's `x` breaches
  the wall or door at the mouse (`pickBreachTarget`, `breach_target.go`), which is how a debug
  key names a thing of the world.
- The world already has most of what the first commands call: `Infect` (`infected.go`),
  `Possess` (`possession.go`; `CanPossess` asks no distance, and reach is asked by the menu that
  offers it), `CreateObject` (`object.go`), and `npc.Create`. It has nothing that sets the
  pressure of a room while it runs: `World.Evacuate` (`outdoors.go`) empties a room before the
  world's first update, and only one with a hole in its hull, and `air.RoomState` holds the
  pressure. `empty` and `fill` need a function of their own.
- The controls reference lists the console's lines
  ([controls.md](../../docs/reference/controls.md)), and the screenshot tool's steps include
  `type TEXT` ([screenshot-tool.md](../../docs/reference/screenshot-tool.md)).
- Read [client.md](../../docs/explanation/client.md#the-debug-overlay) and
  [world.md](../../docs/explanation/world.md).

## Plan of work

1. **A command is an entry of one table, and changes the game only with cheats up.** The console
   has a table of commands: a name, what it takes, its line of `help`, and the function it calls.
   `run` asks the table after `get` and `set` and before the displays. A command that changes
   the game answers that it needs `cheats` unless that display is up, as `b` and `v` do; one that
   only asks answers always. A thing is named as the overlay names one, by the mouse: the
   scientist, object, door, or room nearest it. The first command is `what`, which answers what
   is at the mouse: its kind, and for a scientist whether it is alive and infected and what it
   carries, and for a room its pressure. Checked by tests of the console (`commands_test.go`):
   an unknown command, a command without `cheats`, and `what` over each kind.
2. **The commands the plans' checks need now.** `infect` (the scientist at the mouse), `control`
   (take control of the infected scientist at the mouse, wherever it is, which the group of
   bodies' handoff needs before the group can do it), `give <kind>` (an object of a kind into the
   inventory of the body the player holds, for every kind of object there is), `empty` and
   `fill` (the room at the mouse to no air or full), and `npc [infected]` (an npc at the mouse).
   Each calls a function of the world, and one that has none yet gets it in `world`, where a test
   calls it too. Checked by a test of each, and by a script of the screenshot tool that opens the
   console, sets `cheats`, infects a second scientist, and takes control of it.
3. **Every feature adds the commands for its states.** The conventions say so, and the plans in
   flight list theirs: `give keycard` and `give case` as the items plan adds them (no new command,
   as `give` takes every kind), the pressure of a chamber by `empty` and `fill`, and, when they are
   built, a suit's state, a scientist's suspicion, and a role. Checked by `help` listing every
   command, which a test holds against the table.
4. **Bring the documentation up to date.** `client.md#the-debug-overlay` (the commands, and
   `cheats`), `controls.md` (the console's lines), `screenshot-tool.md` (a script that sets up a
   state with the console), and `conventions.md` (a feature adds its commands). The line of
   [debt.md](../debt.md#the-debug-console) that links this plan is deleted.

## Validation

- `./scripts/check.sh` passes.
- In the game: with `cheats` up, `infect` and `control` make a second host and move into it from
  across the base; `give charge` puts a charge in the inventory; `empty` over a room empties it,
  and the pressure display shows it; without `cheats`, each refuses and says why; `what` answers
  either way.
- A script of the screenshot tool sets up the handoff of the group of bodies and saves a picture
  of it.
- `cmd/simulate` prints what it printed: nothing of the console is in the world's update.

## Progress

- [x] 2026-12-07: A command is an entry of one table, and changes the game only with cheats up.
- [x] 2026-12-07: The commands the plans' checks need now.
- [ ] Every feature adds the commands for its states.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07, the owner: this is a plan, which blocks no implementation and is wanted before the
  checks in the game of the plans in flight.
- 2026-12-07: a command that changes the game needs the `cheats` display, as the keys `b` and `v`
  do, so a release keeps them behind the console and one more step; asking needs nothing. A
  command names a thing by the mouse, as the overlay's breach does, and not by an id, which a
  player in the game cannot see.
- 2026-12-07: the table is `commandTable()`, a function and not a variable, so that `help`, which
  is an entry, can list the table it is in without an initialization cycle, and so that no
  package variable holds state. A test adds an entry by `runIn` over a longer table. `help` is an
  entry now, and prints the displays' and the numbers' lines and then the table's. `what` names the
  scientist, object, or doorway nearest the mouse within a tile (`pickDistance`), and always
  also answers the room under it.

- 2026-12-07: `give` takes every kind that `world.ObjectKinds` returns, which is every kind with a
  name, so a feature that adds a kind (the keycard, the case) and names it is given with no change
  to the console. `empty` and `fill` are `Air.SetPressure` by the room at the mouse, and so work
  on a room with no hole, which `World.Evacuate` refuses. `control` is `Possess` by the player's own
  body (`World.Control`), so it keeps the rules of `CanPossess` and asks no distance.
  `world/setup.go` holds the functions that have no other home.

## Discoveries

- 2026-12-07: the player's body is infected when a game starts, so `what` over it says so.
  `world.Infect` of a second scientist is the only step `infect` needs.
- 2026-12-07: a script of the screenshot tool does the handoff: backtick, `on cheats`, the mouse
  to a point, `npc infected`, `control`, each line entered by `key enter`. The camera follows to the
  new body, so the mouse then points at a different place. The script is in
  [screenshot-tool.md](../../docs/reference/screenshot-tool.md).

## Where it went in docs

- [ ] `docs/explanation/client.md`: the commands of the console, and `cheats`.
- [ ] `docs/reference/controls.md`: the console's lines.
- [x] `docs/reference/screenshot-tool.md`: setting up a state with the console in a script.
- [ ] `docs/reference/conventions.md`: a feature adds the commands for its states.
