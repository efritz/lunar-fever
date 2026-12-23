# Components and entities

**Kind:** reference

The component types, the entity kinds that carry them, and the collections and groups they
are found by. How entities, components, and systems fit together is in
[the engine](../explanation/engine.md#entities-components-and-systems), and how a thing of
the world behaves in [the world](../explanation/world.md). To add a component follow
[how to add a system or a component](../how-to/add-a-system-or-component.md).

## Components

Each is a struct `XComponent`, an empty `XComponentType` that its `ComponentType` method
returns, and a typed manager that is a field of the `World` (`XComponentManager`).

| Component              | Package                       | Holds                                                                                  | Manager of the `World`        |
| ---------------------- | ----------------------------- | -------------------------------------------------------------------------------------- | ----------------------------- |
| `PhysicsComponent`     | `internal/engine/core/physics` | the `Body`, and `CollisionsDisabled` (an open door has it on)                          | `PhysicsComponentManager`     |
| `HealthComponent`      | `internal/game/world`         | `Health`, `MaxHealth`, and whether death has been announced                            | `HealthComponentManager`      |
| `InteractionComponent` | `internal/game/world`         | `Interacting` and `CooldownTimer`         | `InteractionComponentManager` |
| `DoorComponent`        | `internal/game/world`         | the `Edge` a door stands on, which its bodies share, and whether it is `Locked` or `Refused` by an air lock | `DoorComponentManager`        |
| `RoverComponent`       | `internal/game/world`         | the driver, `Throttle`, `Steer`, `Brake`, and how far the front tires are turned       | `RoverComponentManager`       |
| `ObjectComponent`      | `internal/game/world`         | the `Kind` of an object, which a scientist can carry, whether it is `Carried`, for a charge whether it is `Armed` and the `FuseMs` left, and for a suit whether it is `Worn` and `Sealed` and which canister is `Fitted`, and for a badge its `Role` and who it was `IssuedTo` | `ObjectComponentManager`      |
| `InventoryComponent`   | `internal/game/world`         | a `SlotStore` of the places in which a scientist carries objects (`Items()`, `At`)    | `InventoryComponentManager`   |
| `StrangeComponent`     | `internal/game/world`         | the `Level` of strangeness of a host (thousandths of a point, 0 to `StrangenessMax`), added by `world.Infect` (`world.Strangeness`, `world.SetStrangeness`) | `StrangeComponentManager`     |
| `SuspicionComponent`   | `internal/game/world`         | `Level` (thousandths of a point), `Watching` with its `Subject` (`world.SetSuspicion`, `world.Watching`), and `Wary`, from `WaryAt` until the level is nothing | `SuspicionComponentManager`   |
| `RoutineComponent`     | `internal/game/world`         | the `Cursor` of a body in the routine of its role, an index for each level of nesting, its `Role` once made with one, a routine of its own (`Own`, a robot's sweep), and what the routine system keeps of the step: the dwell (`ElapsedMs`), the time it has taken, and whether the loop is broken, held off, or waiting out an errand (`Errand`) (`world.Expectation`, `world.RoutineFor`) | `RoutineComponentManager`     |
| `RobotComponent`       | `internal/game/world`         | the `Room` a robot sweeps or goes to and whether it is `Sweeping`, the rooms `Cleaned` this round, and whether it is `Fleeing` and from whom (`world.Fleeing`), how far it has got and for how long not further, and whether it is `Cornered`, and the `Section` of rooms it cleans and whether it has been given it (`Sectioned`) | `RobotComponentManager`       |
| `IdentityComponent`    | `internal/game/world`         | a scientist's `First` name and `Surname`, the `Hair` color, and the `Title` of the one body that has it (`TitlePatientZero`); the player's and each npc's of a level, none on a robot (`world.GiveIdentity`, `world.FullName`) | `IdentityComponentManager`    |
| `AnswerComponent`      | `internal/game/world`         | the `Tile` of the alarm an npc answers, the `Phase` (`AnswerWalking`, `AnswerLooking`) and the `RemainingMs` of it, and the `Target` it walks to; added when it is sent and taken when its answer ends (`world.Answering`, `npc/answer.go`) | `AnswerComponentManager`      |
| `InfectedComponent`    | `internal/game/world`         | nothing: a scientist that has it is infected (`world.Infect` adds it, nothing removes it) | `InfectedComponentManager`    |
| `PathfindingComponent` | `internal/game/world/npc`     | an npc's `Target`, `CanEnter`, `Waypoints`, `Behavior`, `Patience`, the work it was told (`Work`) and the errand it was sent on (`Errand`), and what the movement system keeps | `npc.Components` (`PathfindingComponentManager` of the movement system and of the `GameContext`), not a field of the `World` |

## Entities

What each is, how it is built, and what it behaves like is in
[the world](../explanation/world.md#what-is-in-it). Checked against
`internal/game/world/entities.go` and `internal/game/world/npc/create.go`.

| Thing      | Made by                 | Tag or groups     | Components                                    |
| ---------- | ----------------------- | ----------------- | --------------------------------------------- |
| the player | `world.CreatePlayer`    | player, scientist | physics, health, interaction, inventory, and infected once infected |
| an npc     | `npc.Create`            | scientist, npc    | physics, health, pathfinding, inventory, suspicion, and infected once infected |
| a robot    | `npc.CreateRobot`       | robot, npc        | physics, health, pathfinding, routine, suspicion, robot |
| a rover    | `world.CreateRover`     | rover             | physics, rover                                |
| a wall     | `world.CreateMapBodies` | wall              | physics                                       |
| a door     | `world.CreateMapBodies` | door, and air-lock-door once `AddAirLock` makes it one | physics, door |
| a fixture  | `world.CreateMapBodies` | bench             | physics                                       |
| an object  | `world.CreateObject`    | object            | physics, object                               |

The player is a role of one body at a time: `world.Possess` moves the tag and the interaction
component to another, and the body left joins the npc group
([the controlled body](../explanation/world.md#the-controlled-body)).

## Collections of the `World`

`PlayerCollection`, `ScientistCollection`, `NpcCollection`, `RoverCollection`,
`DoorCollection`, `AirLockDoorCollection` (the bodies of the doors in the air-lock-door group,
which stay in it after their air lock is gone,
[explanation/rooms.md](../explanation/rooms.md#air-locks)), `ObjectCollection`, `RobotCollection`, and
`PhysicsCollection` (every entity with a physics component). They are fields of `internal/game/world/world.go`.
