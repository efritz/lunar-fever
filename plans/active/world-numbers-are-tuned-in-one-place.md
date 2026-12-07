# The numbers of the world are tuned in one place: every group on `world.Tuning`

For: the item of [debt.md](../debt.md#mechanics) that only the numbers of the motes are on the
tuning struct.

**This plan blocks**, each until the milestone named here is done:
- milestone 1 here blocks every milestone that adds a number to the world, so that it lands on
  the struct and never as a constant to move later: [npcs-work-at-things.md](./npcs-work-at-things.md)
  milestone 1 (the cooldown moves into the world),
  [air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md) milestone 4 (the margins of
  the pressure, and how long pressurizing takes),
  [rover-garage-opens-onto-regolith.md](./rover-garage-opens-onto-regolith.md) milestone 3 (how
  long a rover door takes from state to state), and the features of
  [goals.md](../goals.md#features-wanted) that have no plan yet and add numbers: routines,
  suspicion, a host that grows strange, suspicion that makes infecting harder, the humans
  killing the fever's bodies, and the space suits.
- milestone 2 here blocks [air-lock-doors-are-operated.md](./air-lock-doors-are-operated.md)
  milestone 4, whose numbers join those of the air.

This plan waits for nothing. Its other milestones block nothing, and can be done at any time
beside the rest.

This plan is started: milestones 1, 2, and 3 are done, and the rest are read against the code again before each.

This plan is kept as the work goes on ([README.md](../README.md)). Progress, decisions, and
discoveries are written here in the commit they belong to. It is deleted in the commit that
finishes the work, after what it established is in [docs](../../docs/README.md).

## Goal

Every number that tunes the world is a field of a group of `world.Tuning`, beside the package
that reads it, and so can be changed by playing: by the file the game reloads
(`LUNAR_FEVER_TUNING`), by `get` and `set` in the debug console, and by `-tuning` of
`cmd/simulate` and `cmd/scale`. A number that a feature adds lands there from its first commit.
What is not tuning stays a constant: the shape and size of a thing, and the numbers two packages
share in `internal/constants`. Nothing the world does changes: the simulator prints what it
printed.

## Context

Read against the code on 2026-12-07.

- `internal/game/world/tuning.go`: `world.Tuning` has one group, `Motes` (`motes.Tuning` in
  `internal/game/world/motes/motes.go`), handed to the world when it is made (`WithTuning`) and
  read by the package through a pointer. `ParseTuning` lays a JSON object over the defaults by
  path, which `internal/game/world/tuning` works out from the struct. The client reloads a file
  (`internal/game/client/debug/tuning_reload_system.go`) and the console reads and sets a path
  (`tuning_commands.go`). [world.md](../../docs/explanation/world.md#motes) describes it.
- The rest are constants, some forty in `internal/game/world`, some sixty in `world/npc`, and a
  dozen in `world/air`, among them:
  - the interaction and infection of a body: `InteractionReach`, `InfectionMs`,
    `InventoryCapacity`, and `interactionCooldown`, which is the client's
    (`internal/game/client/controls/interaction_system.go`) until the npc plan moves it;
  - the air: `refillPerSecond`, `doorMsPerTile`, `doorEven` (`air/air.go`), and the bursts
    (`air/burst.go`);
  - the rover's handling: `RoverSpeed`, `RoverReverseSpeed`, `RoverMaxSteering`, and the gains
    (`internal/game/world/rover.go`), beside its shape, which is no tuning;
  - npc movement: the steering, avoidance, patience, lanes, and stepping aside of
    `internal/game/world/npc`;
  - the spores and the vents of the motes: `SporeSpeed`, `SporeDrag`, `SporeFlightSec`
    (`motes/spore.go`), `VentReach`, `VentDrawPerSec`, `VentSuction`, `VentExitSpeed`
    (`motes/vent.go`).
- The documents repeat many of them ([debt.md](../debt.md#mechanics)), and a number a reader has
  to reason with names its constant ([write-a-document.md](../../docs/how-to/write-a-document.md#where-a-fact-goes)).
- The world is deterministic, and its state lives on the `World`, the `GameContext`, or a
  system, never in a package variable ([AGENTS.md](../../AGENTS.md)); a group is a value on the
  world, read through a pointer, as the motes' is.

## Plan of work

1. **The rule, and the numbers of interaction and infection.** The conventions say that a number
   that tunes the world is a field of a group of `world.Tuning` beside its package, with its
   comment, and that a feature adds its numbers there; what stays a constant is a shape, a size,
   or a number of `internal/constants` ([conventions.md](../../docs/reference/conventions.md)).
   The first group after the motes is the one every feature of the humans touches:
   `InteractionReach`, `InfectionMs`, and `InventoryCapacity`, with room for the cooldown that
   the npc plan brings into the world. Checked: the simulator prints what it printed, a tuning
   file that names each new path is taken, and `get` reads it in the console.
2. **The air.** `air.Tuning`, with `refillPerSecond`, `doorMsPerTile`, `doorEven`, and the
   numbers of the bursts. Checked as milestone 1, and by the breach scenarios (`-breach`), which
   print what they printed.
3. **The rover's handling.** Its speeds, steering, and gains, and not its shape. Checked as
   milestone 1, and by the rover's tests, unchanged.
4. **Npc movement.** The steering, avoidance, patience, lanes, and stepping aside of
   `world/npc`, in one group or a few. Checked as milestone 1, and by every run of the simulator
   and the digests of `cmd/scale`, which do not move.
5. **The spores and the vents of the motes.** Into `motes.Tuning`, beside the numbers that are
   there. Checked by the `-poison` scenarios, unchanged.
6. **Bring the documentation up to date.** `conventions.md` (the rule), `world.md#motes` and its
   Decisions (the struct has every group; "only the numbers of the motes" goes), the pages that
   repeat a number that moved (`navigation.md`, `rooms.md`, `interaction.md`), which name the
   path of the field in place of the constant, and `environment-variables.md` and
   `scripts-and-commands.md` where they give an example path. The line of
   [debt.md](../debt.md#mechanics) that links this plan is deleted.

## Validation

- `./scripts/check.sh` passes.
- After each milestone: `cmd/simulate` with the fixed scenarios, `-random`, `-crowd`, `-breach`,
  `-infect`, and `-poison` prints what it printed before, and `cmd/scale` gives the same digests.
- A tuning file that names one number of each new group is taken by `cmd/simulate -tuning` and
  changes what it prints; one that names a path that is none is refused.
- In the game, `get` and `set` in the console read and change a number of each group, and the
  reloaded file does the same while it runs.

## Progress

- [x] 2026-12-07: The rule, and the numbers of interaction and infection.
- [x] 2026-12-07: The air.
- [x] 2026-12-07: The rover's handling.
- [x] 2026-12-07: Npc movement.
- [x] 2026-12-07: The spores and the vents of the motes.
- [ ] Documentation: every page of docs that the work touches says what is now true.

## Decisions

- 2026-12-07, the owner: this is a plan, and its first milestone comes before any work that adds
  a number to the world.
- 2026-12-07: the groups are moved in the order that the plans blocked by this one need them
  (interaction, then the air), and the rest after, since nothing waits for them.

- 2026-12-07, milestone 1: the group is `world.Tuning.Body` (`world.BodyTuning`, defined in
  `internal/game/world/tuning.go`, since the world package reads it), so the paths are
  `body.interaction_reach`, `body.infection_ms`, and `body.inventory_capacity`. The cooldown is
  not a field yet: the group's comment says it joins when the npcs work at things, so that no
  number sits there unread.
- 2026-12-07, milestone 1: `InventoryComponent.Full()` became `World.InventoryFull(c)`, since
  the component does not know the capacity; `Infecting` gained `TotalMs`, set from the tuning
  on each update, so that `Progress()` needs no constant and a change mid-infection is seen.
  The inventory HUD keeps its slot rects in a slice grown to the capacity, where it had an
  array of the constant's size. `InfectionReach` (a tile and a half) was not in the plan's
  list and stays a constant, with the numbers of the infection that milestone 4 or a later one
  may take.
- 2026-12-07, milestone 3: the group is `world.Tuning.Rover` (`world.RoverTuning`, defined in
  `rover.go` beside the driving that reads it), with `speed`, `reverse_speed`, `max_steering`,
  `throttle_gain`, `brake_gain`, `grip`, `steer_rate`, and `straighten_rate`. `roverWheelbase`
  (the distance between the axles, which the collider's axles also fix) and `roverExitGap`
  stay constants as shape. `driveRover` takes the group by pointer from the system, so a
  change is seen by the next update. The rover's tests keep every assertion; only the names
  of the three exported constants they read became the fields of the world's tuning.

- 2026-12-07, milestone 2: the group is `world.Tuning.Air` (`air.Tuning`,
  `internal/game/world/air/tuning.go`), so the paths are `air.refill_per_second`,
  `air.door_ms_per_tile`, `air.door_even`, `air.vent_ms_per_tile`, `air.burst_force`,
  `air.burst_falloff_tiles`, and `air.min_burst_strength`. The last four were the bursts'
  constants (`ventMsPerTile`, `burstForce`, `burstFalloffTiles`, `minBurstStrength`).
  `burstClearance` (half a tile) is a size and stays a constant. `ductMsPerTile` was
  `4 * doorMsPerTile`, so it is now `ductSlowdown` (4) times the tuned `DoorMsPerTile`, and
  not a number of its own.
- 2026-12-07, milestone 2: `air.New` takes a pointer to the tuning and keeps it, as the motes
  do, and each `Burst` holds the same pointer, so a change is seen by the bursts under way.
  The group is last on `world.Tuning`, after the rover's, so that the lines of the console's `get` for the first
  groups do not move.

- 2026-12-07, milestone 5: the seven numbers are fields of `motes.Tuning`, after `max_step_sec`
  so that the console's `get` lines of the first motes do not move: `spore_speed`,
  `spore_drag`, `spore_flight_sec`, `vent_reach`, `vent_draw_per_sec`, `vent_suction`, and
  `vent_exit_speed`. `SporePuffCount` and `SporeReach` were not in the plan's list and stay
  constants: the first is the size of a puff and the second the front of a body.
- 2026-12-07, milestone 4: six groups, after the air's on `world.Tuning`: `Steering`,
  `Avoidance`, `Patience`, `Lanes`, `StepAside`, and `Destinations`, with 47 paths
  (`steering.desired_speed`, `avoidance.horizon_ms`, `patience.default_ms`, `lanes.standoff`,
  `step_aside.delay_ms`, `destinations.detour_factor`, and the rest). They are defined in
  `internal/game/world/npc_tuning.go`, not beside the code that reads them, because package
  `npc` imports `world` and a group in `npc` could not be a field of `world.Tuning`. The
  numbers stay constants where they are a size or worked out of one (`avoidanceRadius` and
  its contact radius, `destinationSpacing`, `settleRadius`, `stepAsideClearance`,
  `blockedSpotReach`), where they are the shape of a search (the angles and speed factors of
  avoidance, the rings of stepping aside and of the destinations, the cell of the crowd's grid),
  or where they only keep a division off zero (`avoidanceMinRelativeSpeed`). `maxSpeed` is
  `constants.WalkSpeed`, which two packages share.
- 2026-12-07, milestone 4: `cruiseFactor` was a constant of the gain and the damping, and is
  now `cruiseFactor(*world.SteeringTuning)`, worked out where it is used so that a gain
  changed in the console is seen at once. Where a function took no system (`avoid`,
  `blockSpot`, `releaseSpots`, `Progress.track`, `destinationState.choose`, `reachLimit`), it
  takes the group by pointer; the lane reservations keep a pointer to `Lanes`, as the air
  keeps its own. `DefaultPatienceMs` and the exported `Stuck()` became
  `patience.default_ms` and `Stuck(*world.PatienceTuning)`; nothing outside the package read
  either. `npc.RouteRefreshMs` (a test export) went, and the divergence test reads the world's.

## Discoveries

- Milestone 1: `cmd/simulate` with `-random 4 -crowd 3 -breach -infect -poison -closeups 0`
  prints the same 205 lines before and after, apart from the images directory. The numbers
  the plan names as constants were read in few places (two files for the reach, one for the
  infection, three for the capacity), so the move was small.
- Milestone 2: the same run prints the same 205 lines before and after the air moved, so the
  `-breach` scenarios are unchanged. The air's numbers were read only inside `air` (the
  bursts, `Refill`, `Equalize`, `mix`, and the ducts), so no other package changed but the
  world's `New` and the benchmark that makes an `air.Air`.
- Milestone 5: the numbers were read only inside `motes` (`Launch`, `flySpores`, `Carry`) and
  by three tests, and the motes already held the tuning by pointer, so nothing was passed
  anywhere new. The `-poison` scenarios print what they printed, as the defaults are the old
  constants.
- Milestone 4: `cmd/simulate` with `-random 6 -crowd 4 -mixed -breach -infect -poison
  -closeups 0` prints the same 219 lines before and after, and `cmd/scale` gives the same
  digests (`8-rooms-24-npcs`, and `-rooms 24 -npcs 200 -seed 2`), so moving the constants to
  fields of a struct changed no float result, though the compiler no longer folds them. A
  step of the 200-npc run was not slower. The npc tests used the constants by name, so they
  now take the defaults of the group (`world.DefaultSteeringTuning()` and the like) and read
  the rest from the system's tuning.

## Where it went in docs

- [x] `docs/reference/conventions.md`: a number that tunes the world is a field of `world.Tuning`.
- [ ] `docs/explanation/world.md`: the tuning struct and its groups (the air and the npcs'
  movement are in).

- [ ] `docs/explanation/navigation.md` (done for the npcs' movement), `docs/explanation/rooms.md`,
  and `docs/explanation/interaction.md`: the paths of the numbers they cite.
- [ ] `docs/reference/environment-variables.md` and `docs/reference/scripts-and-commands.md`: an
  example path, if one changes.
