# How to add a system or a component

**Kind:** how-to guide

This guide shows you how to add something that runs every update, or new data on an entity.
A system is anything with `Process(elapsedMs int64)` (`internal/engine/core/ecs/system`). It
may also have `Init`, which the manager calls before the first `Process`, and `Exit`; leave
out the ones that would be empty. To see why systems are shaped this way, read
[the engine](../explanation/engine.md#entities-components-and-systems) and
[the world](../explanation/world.md#the-update).

## Pick the package

Where a system lives is decided by what it touches, and that decision is the one that is
expensive to get wrong. Which package may import which is in
[layering](../reference/layering.md), and lint enforces it.

| The system...                                         | Package                                                                             | It embeds             |
| ----------------------------------------------------- | ----------------------------------------------------------------------------------- | --------------------- |
| moves bodies, decides what entities do, changes state | `internal/game/world`, or `world/npc` for npcs                                      | `*World`              |
| reads the keyboard or mouse                           | `internal/game/client/controls`                                                     | `*client.GameContext` |
| draws                                                 | `internal/game/client/render`, or `client/debug` if only the debug overlay shows it | `*client.GameContext` |

**A system that reads input and changes the world is two things.** The decision goes in
`world` as a function or a system that takes plain values, and a thin system in
`internal/game/client/controls` reads the input and calls it (`npc_command_system.go` calling
into `world/npc/commands.go` is the example). That is what lets the simulator run everything
that matters without a window.

## Write it

Follow `internal/game/world/health_system.go` for the world and
`internal/game/client/render/door_render_system.go` for a render system.

- An unexported struct that embeds the context, and an exported constructor that returns
  `system.System`.
- State the system needs between updates is a field on the struct, not a package variable:
  the tests and the simulator build many worlds in one process (`package_state` linter).
- Load textures and subscribe to events in `Init`, not in the constructor. An event is an
  `event.Topic` field on whatever it is about (`World.EntityDamaged`,
  `EntityManager.Removed`): `s.EntityDamaged.Subscribe(s.onEntityDamaged)`. The topics are
  listed in [events and topics](../reference/events-and-topics.md). If the world announces
  nothing for what you need, add a topic to the `World`; do not call from the world into the
  client.
- Iterate a collection from the context (`s.NpcCollection.Entities()`), and check the second
  result of every `GetComponent` (`component_lookup` linter):

  ```go
  for _, entity := range s.NpcCollection.Entities() {
      component, ok := s.PhysicsComponentManager.GetComponent(entity)
      if !ok {
          continue
      }
      ...
  }
  ```

- In `world`, a system must do the same thing on every run (`simulation_determinism` linter):
  time is the `elapsedMs` it is handed, randomness comes from a seeded `*rand.Rand`, and
  nothing depends on the order a map is ranged in. Entities are numbered in the order they are
  created, so create them in a fixed order.
- Do not add a telemetry span for the system: the system manager already times every system
  under its type name. Add spans inside a system only to split up one that is expensive
  ([profiling](../explanation/profiling.md)).

## Register it

- **A world system:** `systems.Add` in `internal/game/world/systems/systems.go`. Order within a
  layer is the order added, and it matters: physics and collision resolution run first, the
  game's controllers next, and the systems that react to where bodies are run after.
- **An input system:** pass it to `systems.Add` as a controller from
  `internal/game/client/gameplay/gameplay.go`, so that it runs after physics and before the
  systems that react.
- **A render system:** the render manager in `internal/game/client/gameplay/gameplay.go`, with
  a layer number. Higher layers draw on top.

A system added only to the game does not run in the simulator. If the simulator should run it,
it belongs in `systems.Add`.

## Add a component

Follow `internal/game/world/health_component.go`: the struct, an empty type for its kind, and
a `ComponentType` method on the pointer. Then add a typed manager field to `World` in
`world.go` and build it in `New`. If systems need the entities that have it, add a collection
there too. Add the component where the entity is built, in `entities.go`. The existing ones
are listed in [components and entities](../reference/components-and-entities.md).

## Check it

- A world system gets a test in `world` that builds a `World`, runs `Process`, and looks at
  the result. No window is needed. `health_system_test.go` is the example.
- If it moves npcs or changes what blocks them, run `cmd/simulate` with `-random 20 -crowd 6`
  before and after, and compare the output. A difference you did not intend is a bug.
- Run `./scripts/check.sh` (the first run builds `./custom-gcl`, which needs the sandbox off). If lint reports a layer rule, the system is in the
  wrong package: move it, do not suppress it.
