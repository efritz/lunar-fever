---
name: add-a-system
description: Add an ECS system or component to Lunar Fever in the right layer, registered in the right order, and passing the game's linters. Use when adding something that runs every update (movement, AI, damage, timers), something that draws entities, something that turns input into actions, or new per-entity data.
---

# Skill: add a system or a component

The procedure is `docs/how-to/add-a-system-or-component.md`: pick the package, write it,
register it, add a component, check it. Follow it. This skill adds what an agent has to keep in
mind while doing so:

- **The layer decides everything**, and a system that reads input and changes the world is two
  systems (the decision in `world`, a thin one in `controls`). Read
  `docs/reference/layering.md` before creating a package.
- **Do not suppress a layer finding**: the system is in the wrong package, so move it.
- **A system in `world` must be deterministic**, and one added only to the game does not run in
  the simulator. If it moves npcs, run `cmd/simulate` before and after and compare.
