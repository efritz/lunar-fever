# How to add a system or a component

**Kind:** how-to guide

This guide shows you how to add something that runs every update, or new data on an entity.
The step-by-step procedure, with the code to copy, is the `add-a-system` skill
(`.agents/skills/add-a-system/SKILL.md`); this guide is the route to it and the decisions
that come first.

1. **Decide the layer by what the system touches.** If it changes the world or decides what
   entities do, it goes in `internal/game/world` (or `world/npc` for npcs). If it reads the
   keyboard or mouse, it goes in `internal/game/client/controls`. If it draws, it goes in
   `internal/game/client/render` (or `client/debug` if only the debug overlay shows it).
   Which package may import which is in [layering](../reference/layering.md), and lint enforces it.
2. **If it reads input and changes the world, split it.** Put the decision in `world` as a
   function that takes plain values, and a thin system in `controls` that reads the input and
   calls it. That is what lets the simulator run everything that matters without a window.
3. **Write it and register it** as the `add-a-system` skill says. In the world, a system
   must do the same thing on every run: time is the `elapsedMs` it is handed and randomness
   comes from a seeded `*rand.Rand` (the `simulation_determinism` linter reports the rest).
4. **If you need new data on an entity, add a component:** the struct, an empty type for its
   kind, a `ComponentType` method, a typed manager field on the `World`, and where the entity
   is built, the component. The existing ones are listed in
   [components and entities](../reference/components-and-entities.md).
5. **If it should react to something that happens, subscribe to a topic** in `Init`. The topics
   are listed in [events and topics](../reference/events-and-topics.md). If the world announces
   nothing for what you need, add a topic to the `World`; do not call from the world into the
   client.
6. **Test it** without a window: build a `World`, run `Process`, look at the result
   (`internal/game/world/health_system_test.go` is the example).
7. **Run `./scripts/check.sh`.** If lint reports a layer rule, the system is in the wrong
   package: move it, do not suppress it.

If it moves npcs or changes what blocks them, also run `cmd/simulate` with `-random 20 -crowd 6`
before and after, and compare the text: a difference you did not intend is a bug.

To see why systems are shaped this way, read [the engine](../explanation/engine.md#entities-components-and-systems)
and [the world](../explanation/world.md#the-update).
