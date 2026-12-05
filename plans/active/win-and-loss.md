# The game is won when no viable host is left uninfected, and lost with no host of your own

For: "The game is won and lost" in [goals.md](../goals.md). The last of seven plans, in the
owner's order, since it counts what the others make.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

The corner of the window says how many hosts are infected, uninfected, and dead. When no
viable host is left uninfected and the player controls a living infected body, the game says
they have won. When they have no living infected body, it says they have lost. Both can be
tested in the world without a window.

## Context

Written ahead, on 2026-12-05, at the owner's request. Read the code again before starting.

- **The objective today** is `World.Objective` in `internal/game/world/objective.go`, counted
  from the npcs when asked and kept nowhere: how many npcs there are and how many are alive,
  complete when none is. `ObjectiveText` is the sentence the game shows. Nothing follows from
  it: a game whose objective is complete goes on
  ([world.md](../../docs/explanation/world.md#the-objective)). It is drawn by
  `internal/game/client/render/objective_hud_render_system.go`.
- **A scientist is alive or fallen** (`World.Fallen`), and the player is among the scientists
  but not among the npcs. Once [the player switches bodies](../../docs/explanation/world.md#the-controlled-body)
  the body they left is an npc and the one they entered is not, and the count has to be of
  scientists and not of the group.
- **Death** is decided inside `Damage` and announced as `EntityDied`
  ([world.md](../../docs/explanation/world.md#health-and-death)). The client has a view for
  the dead player (`internal/game/client/gameplay`, `death_test.go`): read what it does now.
- **Words.** A *host* is a living scientist. A *viable* host is one that is a host that the
  fever can reach: for the MVP, every living scientist. An *infected* host is a living one that
  is infected.

## Plan of work

**The documentation is kept true as the work goes.** `docs` describes the code as it is, so the commit that finishes a
milestone also changes every page of `docs` that the milestone makes untrue, and a page is not left to say what the code no
longer does until the end. What a page says of work that is not built yet is nothing: it is written when the work lands.

1. **Count hosts.** `World.Objective` becomes `Hosts`: infected, uninfected, and dead, from the
   scientists, with the dead kept in the total. Still counted when asked and kept nowhere. The
   text and `Progress` are rewritten, and the interface says it in the corner of the window.
2. **The outcome.** `World.Outcome()` is `Playing`, `Won`, or `Lost`. Won when no living
   scientist is uninfected and at least one infected is living and controlled; lost when no
   living scientist is infected. A world with no scientists to infect is won when it starts
   (as an empty objective is today): say so in the tests.
3. **What is announced.** The world announces the outcome once, on the update it changes, as
   `GameWon` and `GameLost`, so the client and the simulator hear it and nothing polls.
4. **The client ends the game.** A won or lost game shows a panel with the words and a way to
   the main menu or to start again, through the menu system the game has. The world stops
   being updated, or goes on with nothing to do: pick the cheaper in the first commit and
   write it in the decisions.
5. **The simulator** prints the outcome of a run, and the scenarios of plans 1, 5, and 6 say
   whether the fever won.
6. **Bring the documentation up to date.** Read every page named under *Where it went in docs*, and search `docs`, the skills,
   `AGENTS.md`, and the comments of the code for what this work touched (a name, a path, a command, a number), and make each say
   what is now true and nothing of what was or will be. The checks of `./scripts/harness-lint.sh` hold paths, links, and the
   references pages; the rest is read.

## Validation

- Tests: the counts, each outcome and its edges (the last infected dies in the update the
  last host is infected; the controlled body dies and another infected lives), and that the
  announcement is once.
- In the game: infect everyone, win; let the poison go out of a breach and the infected die,
  lose.
- What must not change: nothing that is not the objective or the end.

## Progress

- [x] 2026-12-05: Count hosts.
- [x] 2026-12-05: The outcome.
- [x] 2026-12-05: What is announced.
- [x] 2026-12-05: The client ends the game.
- [x] 2026-12-05: The simulator.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-05: The loss is the lack of a living infected body, which is the owner's "you play
  while you still have a viable host". Poison or spores already in the air when the last
  infected body dies are not counted: the player cannot control them, and nothing can be
  switched to. If that proves too harsh in play, it is a rule here to change.
- 2026-12-05: A world with no scientists is won (nothing to infect), checked before the loss. A
  world with scientists and no living infected one is lost, and a world with no player is never won.
  A player who has fallen with another infected scientist up is still playing, since `Possess`
  allows a fallen `from`.
- 2026-12-05: The first outcome that is not `Playing` is the end and is announced once; the
  system latches, so nothing is announced after it even if the world goes on.
- 2026-12-05: The world is not updated once the panel is up, since the panel is a view that takes the
  focus, as the pause menu does: that is the cheaper of the two, with nothing added to the update.
- 2026-12-05: The simulator says the outcome only for a run that has a carrier (a player), and the hosts
  for a poison run that has none. The scenarios of poison and spores have no player, so they cannot be
  won; two infection scenarios were added instead, one that is won and one that is lost.
- 2026-12-05: Every living scientist is viable. "Viable" is the owner's word, and one who is
  sealed away is the first thing it might be made to mean.

## Discoveries

- 2026-12-05: Populate infects the player, so the default map starts with two infected scientists
  (the player and the patient) among its twelve. A test world made with `CreatePlayer` has an
  uninfected player, which is `Lost` until something is infected.

## Where it went in docs

- [ ] `docs/explanation/world.md`: the objective and the outcome.
- [ ] `docs/explanation/client.md`: the panel, and what the corner of the window shows.
