# Events and topics

**Kind:** reference

Every topic the engine and the world publish on, what each event carries, who publishes it,
and who subscribes. How topics behave (order, no unsubscribing) is in
[the engine](../explanation/engine.md#events), and to add a subscriber follow
[how to add a system or a component](../how-to/add-a-system-or-component.md). Topics are
`event.Topic[E]` (`internal/engine/core/event`): subscribers are called in the order they
subscribed, before `Publish` returns.

## The world's topics

Fields of the `World` (`internal/game/world/world.go`). The world announces what happens and
knows nothing of its listeners: sound and the shockwave are subscribers in the client.

| Topic              | Event                                   | Carries                                                                            | Published by                                  | Subscribed by                                                                 |
| ------------------ | --------------------------------------- | ---------------------------------------------------------------------------------- | --------------------------------------------- | ----------------------------------------------------------------------------- |
| `EntityMoved`      | `physics.EntityMovedEvent`              | `Entity`: a body that a step moved or turned                                       | `internal/engine/core/physics/movement.go`    |                                                                               |
| `EntitiesCollided` | `physics.EntitiesCollidedEvent`         | `Entity1` (the lower id), `Entity2`, `Normal`, `Velocity1`, `Velocity2`; `ClosingSpeed()` | `internal/engine/core/physics/collision.go` | `world/rover_impact_system.go`, `client/sound/cue_system.go`            |
| `EntityDamaged`    | `world.EntityDamagedEvent`              | `Entity`                                                                           | `world.Damage` (`health_system.go`)           | `world/health_system.go`, `client/sound/cue_system.go`                        |
| `EntityDied`       | `world.EntityDeathEvent`                | `Entity`; announced once                                                           | `world/health_system.go`                      | `client/sound/cue_system.go`, `world/playstats/counter.go` |
| `EntityInfected`   | `world.EntityInfectedEvent`             | `Entity`; announced once for each scientist                                        | `world.Infect` (`infected.go`)                |                                                                               |
| `EntityPossessed`  | `world.EntityPossessedEvent`            | `From` (the body the player left), `To` (the body they are); once for each switch  | `world.Possess` (`possession.go`), which the possession system calls for a player who falls | `world/npc/movement_system.go`, `client/controls/camera_follow_system.go`, `client/controls/interaction_system.go`, `world/playstats/counter.go` |
| `InfectionStarted` | `world.InfectionStartedEvent`           | `Source` (the controlled body), `Target`; each time the target begins to be infected | `world/infection_system.go`                   | `world/playstats/counter.go` |
| `InfectionCompleted` | `world.InfectionCompletedEvent`         | `Source`, `Target`; after `EntityInfected` for the target                          | `world/infection_system.go`                   | `world/playstats/counter.go` |
| `NpcAlerted`         | `world.NpcAlertedEvent`                 | `Observer`, `Subject`, `Cause` (what raised it most: running, a charge, infecting, or out of place; none if it was set); when an npc's suspicion reaches `WatchAt`, once for each time it begins to watch | `world/suspicion_system.go`                   | `world/playstats/counter.go` |
| `NpcWary` | `world.NpcWaryEvent` | `Observer`, `Subject`, `Cause` (as for `NpcAlerted`, or the alarm, `CauseAlarm`, for an answerer raised to its floor); when an npc's suspicion reaches `WaryAt` from nothing, once until it has fallen to nothing again | `world/suspicion_system.go` | `npc/reaction.go`, which takes a reaction, `world/playstats/counter.go` |
| `NpcReacted` | `world.NpcReactedEvent` | `Npc`, `Reaction`, `Tile` (the alarm it goes to); when a wary npc takes a reaction | `npc/reaction.go` | `world/scene/system.go`, which ends a scene the npc is in |
| `AlarmAnswered` | `world.AlarmAnsweredEvent` | `By`, `Tile`, `Cleared` (it looked, saw nothing, and reset the alarm); when the answer of an npc sent to an alarm ends, whichever way | `npc/answer.go` | `world/playstats/counter.go` |
| `SceneStarted` | `world.SceneStartedEvent` | `Scene` (its name); when a scene starts, with its cast bound | `world/scene/system.go` | none yet |
| `SceneStepped` | `world.SceneSteppedEvent` | `Scene`, `Step` (its index); when a running scene begins a step | `world/scene/system.go` | none yet |
| `SceneEnded` | `world.SceneEndedEvent` | `Scene`, `Skipped`, `Broken` (a member of its cast fell, was infected, or was taken by a reaction or an answer); when a scene ends, whichever way | `world/scene/system.go` | none yet |
| `SceneLine` | `world.SceneLineEvent` | `Scene`, `Speaker` (none for a prompt), `Prompt`, `Text` (with the names of the cast filled in); when a scene shows a line or a prompt | `world/scene/system.go` | none yet |
| `AlarmRaised` | `world.AlarmRaisedEvent` | `By`, `Tile`; when a scientist raises an alarm that was not raised | `world/alarm.go` | `simulation`, which records it; the npc movement system, which sends an npc to answer it (`npc/answer.go`), `world/playstats/counter.go` |
| `GameWon`          | `world.GameWonEvent`                    | nothing; announced once, in the update that the outcome is `Won`                   | `world/outcome_system.go`                     | `client/gameplay/gameplay.go`, `client/playstats/stats_system.go` |
| `GameLost`         | `world.GameLostEvent`                   | nothing; announced once, in the update that the outcome is `Lost`                  | `world/outcome_system.go`                     | `client/gameplay/gameplay.go`, `client/playstats/stats_system.go` |
| `WallBreached`     | `world.WallBreachedEvent`               | the `maps.EdgeRef`, `Sides` (the rooms either side as they were), `Merges` (rooms gone) | `world/breach.go`                        | `world/decompression_system.go`, `world/motes_system.go`, `world/simulation/simulation.go`, `client/effects/shockwave.go`, `client/sound/cue_system.go`, `client/debug/breach_key_system.go`, `world/playstats/counter.go` |
| `ChargeFuseTicked` | `world.ChargeFuseTickedEvent`           | `Position`                                                                         | `world/charge.go`, `world/charge_system.go`   | `client/sound/cue_system.go`                                                  |
| `ChargeDetonated`  | `world.ChargeDetonatedEvent`            | `Position`                                                                         | `world/charge.go`                             | `client/sound/cue_system.go`, `client/effects/shockwave.go`, `client/effects/sparks.go`, `client/debug/breach_key_system.go` |
| `DoorOpened`       | `world.DoorOpenedEvent`                 | the `maps.EdgeRef`, `By` (the scientist it opened for); once for a door, not each body | `world/door_opener_system.go`            | `client/effects/dust_system.go`, `client/sound/cue_system.go`                 |
| `DoorShut`         | `world.DoorShutEvent`                   | the `maps.EdgeRef`; once for a door, not each body                                 | `world/door_opener_system.go`                 | `client/effects/dust_system.go`, `client/sound/cue_system.go`                 |
| `RoverBumped`      | `world.RoverBumpedEvent`                | `Position` where it met it, `Away` from the thing toward the rover, `Speed` of the blow; once for each contact with something that does not move, over a speed of 0.08 | `world/rover_impact_system.go`                | `client/effects/sparks.go`                                                    |
| `SuitChanged`      | `world.SuitChangedEvent`                | `Scientist`, `Suit`, and `Worn` and `Sealed` as they are after; once for each step | `world/suit.go`                               | none yet                                                                      |
| `DoorRefused`      | `world.DoorRefusedEvent`                | the `maps.EdgeRef`, `By` (who asked); on every ask, an npc waiting asks on every update | `world/interactable.go`                  | `client/sound/cue_system.go`                                                  |

## The entity manager's topics

On `EntityManager` (`internal/engine/core/ecs/entity/manager.go`), reached through the
`World`.

| Topic     | Event                 | Means                                                                 | Published by                                                                                  | Subscribed by (outside the engine) |
| --------- | --------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | ---------------------------------- |
| `Created` | `entity.CreatedEvent` | an entity was made; nothing is attached to it yet                     | `entity.Manager`                                                                              |                                    |
| `Changed` | `entity.ChangedEvent` | a component or group was added to an entity or taken from it    | the component and group managers                                                              |                                    |
| `Removed` | `entity.RemovedEvent` | an entity is gone; everything keeps what it knows of it until it hears this | `entity.Manager`                                                                        | `world/rover_impact_system.go`, `client/render/scientist_render_system.go`, `client/sound/cue_system.go`; inside the engine, the collections and the component, group, and tag managers |
