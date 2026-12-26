# The world

**Kind:** explanation

What the `World` holds, what is in it, and the order it is updated in. Read this before
adding a kind of entity, a component, or an update system, before changing how a level is
placed, how a tile map is stored, or what hurts a scientist, and before changing doors.
Where npcs go is in
[navigation.md](./navigation.md), rooms and breaches in [rooms.md](./rooms.md), and what
the player can work at in [interaction.md](./interaction.md). What the world is built on is
in [engine.md](./engine.md).

## The `World`

`internal/game/world/world.go`. One value holds the whole state of a game: the tile map, the
navigation mesh and lanes, the rooms, the motes, the entity, component, tag, and group
managers, the collections the systems walk, the index of bodies, and the topics things are announced on
([events and topics](../reference/events-and-topics.md)).

- **It knows nothing of the window, the keyboard, or how any of it is drawn**, so the game,
  the simulator, and the tests run the same world ([layering.md](../reference/layering.md)).
- `world.New` takes a tile map and the `navmesh.Base` its caller built from it
  (`navmesh.Construct`), and builds the mesh, the lanes, the rooms, the motes, and the index
  of bodies. It makes no entities. It takes options: `world.WithSeed` seeds the source of
  randomness the world owns, which only the motes draw on, and the default is
  `world.DefaultSeed` (1), and `World.Seed()` returns what it was given. `systems.NewWorld`
  passes them on.
- **A scientist has an identity**: a first name and a surname, the color of the hair, and for one
  body a title (`world.IdentityComponent`, [the crew](#the-crew)). A robot has none.
- **The mesh and the lanes are asked of the world each time they are needed and never
  kept** (`Base`, `Mesh()`, `LaneMap()`). A breach puts new ones in their place.
  `Navigation()` counts how often, for what must notice. The rooms are one `Partition` that
  a breach updates where it is, and a room keeps its id ([rooms.md](./rooms.md)).
- The world cannot outlive a change in the size of its map: the rooms and the index of
  bodies are made for the size it had. Only the editor grows a map, and it has no world.
- Everything announced on a topic is heard before `Publish` returns
  ([engine.md](./engine.md)), so a subscriber runs inside whatever made the announcement:
  the decompression system starts a burst inside `world.Breach`, in the middle of the
  controller that called it. The sounds of the game are the subscribers of most of them
  (`client/sound`, [audio.md](./audio.md)); nothing subscribes to `EntityMoved`.
- The game's `GameContext` embeds the `World` ([client.md](./client.md)). Code under
  `internal/game/world` takes the `World` and never a `GameContext`.
- **A concern whose logic needs nothing of the `World` is a package beneath it that does
  not import `world`**, and the `World` composes it. The air is one: the `World` embeds an
  `air.Air` (`internal/game/world/air`), so the pressure of a room and the bursts are still
  asked of the world, and of the systems that embed it. How a body is walked
  (`internal/game/world/walking`) is another, and holds no state.

## What is in it

Entities are made by functions in `internal/game/world/entities.go` and
`internal/game/world/npc/create.go`. What a thing is, is its tag or its groups, named by
constants in `internal/constants`.

The things, what makes each, and the components each carries are a table in
[components and entities](../reference/components-and-entities.md#entities).

- A scientist is the player or an npc. What is true of both, such as health and doors
  opening, is written against the scientist group. A robot is an npc and no scientist
  ([robots](#robots)).
- **A kind is both the group its entities are in and the name of their bodies**
  (`constants.KindScientist`, `KindWall`, `KindDoor`, `KindBench`), so that whoever holds a
  body and whoever holds an entity ask the same question. One body has a name and no
  group: a fallen scientist, which is still in the scientist group.
- Walls and doors are bodies filed under the edge of the tile they stand on, which is how a
  breach finds the ones to remove. A seal makes the bodies of one edge again
  (`createEdgeBodies`), so those are newer than everything else on the map. A wall's body sits `WallInset` inside the tile that owns
  it, so a wall between two floor tiles is two bodies, one for each.
- Walls, doors, and fixtures have no mass and are static. Nothing passes through anything:
  there are no collision categories ([engine.md](./engine.md)), and the only body that does
  not collide is an open door.
- **The fixtures are the bench, chair, giant thing, crate, locker, console, and table**
  (`maps.Fixtures`), each a sprite and a size in tiles. Every fixture is given a body named
  for the bench (`KindBench`), whatever fixture it is, as large as the tiles it covers and with
  its middle at the middle of them (`createFixtures`). The editor has a tool for each fixture
  ([editor.md](./editor.md)), and the default map is furnished by
  `level.builder.furnishOperations` and the three that follow it. These are furniture, solid and
  with no state: the locker and the terminal that are worked at are items of their own
  ([below](#items-on-a-map)), and are not the locker and console of the tile map.
- **The regolith has no edge.** Past the floor of the map nothing stops a body: the render draws
  the ground to wherever the camera looks, a rover driven off the map drives on for good, and a
  scientist, or a body that a burst carries through a hole in the hull, goes on into the open
  ground (with no air, so a scientist with no suit dies of it). The body index finds a body outside
  the map, only less quickly. Tested in `systems/map_edge_test.go`.
- Bodies are built from the sizes in `internal/constants`, and so is the inset of the
  navigation mesh. A body built from a literal of its own would stop fitting the mesh
  without anything failing. The rover is the one body with sizes of its own
  (`world/rover.go`): nothing plans a way for it.
- **The rover is the one body of more than one fixture**: its hull, an octagon, and a box
  for each axle and tire, measured from its art. Its bounds take in the tires, so what is
  drawn of it is placed from the middle of its body and not from its bounds.

## Objects

`internal/game/world/object.go`.

- **An object is a thing of the world that is neither part of the base nor a scientist**,
  and that a scientist can carry, but for the crate. What sort it is, is its
  `ObjectComponent.Kind`. There are seven (the suit is [below](#the-rover)), of which the crate is large: the explosive charge (`ObjectCharge`), which breaches a wall
  and hurts and throws what is about it ([below](#charges)), and three more that have a tool and are taken like any object: the sample case (`ObjectCase`), which the world can tell nothing of
  and is for carrying to a place and handing over; the badge (`ObjectBadge`), whose
  `ObjectComponent.Role` names the role of whoever carries it (`world.RoleOf`, `Role`: the scientist's
  and the freight handler's), and whose `ObjectComponent.IssuedTo` is who it was issued to, as
  "I. Varga", set by `GiveBadge` when its first holder has a name and kept when another holds it,
  so that a looted badge says whose it was ([the crew](#the-crew)); and the keycard (`ObjectKeycard`), whose
  holder (`world.HasKeycard`) is who may always open the door of an air lock (`Override` on its menu, `world.OverrideDoor`), which the
  rules of the air lock build on. **Every npc carries a badge**, in the first place of its
  inventory, so it is what the player reads of a host in the inventory of the body they
  hold: nothing else on the screen says a host's role. A keycard is carried by an npc whose
  `Spawn.Carries` has one; the editor places keycards on the floor only.
- **The crate** (`ObjectCrate`) is the one large kind. Every kind has a size, `ObjectKind.Size()`
  (`SizeSmall` or `SizeLarge`), which is the one question that each place an object can be kept
  asks: does it fit. A large object is never in an inventory or a locker: `CanPickUp`,
  `CreateCarriedObject`, and `Stock` refuse it, so `Take` is grey for it, and `give` and
  `stock` say it is too big. It lies on the floor with a body of 40 units (`CrateHalfSize`) and
  a density that makes it a few scientists in mass, so a walker pushes it only slowly. The editor places one with the freight crate tool (`ItemCrate`), and the default map has two.
- **Where an object is** is one of five places, and exactly one at a time: the floor (it has a
  body and is not `Carried`), a place of an inventory, a slot of a receiving locker or of a rack of suits, a slot of the cargo area
  of a rover, and a slot of a store that belongs to nothing else (`World.AddStore`). A kept object is `Carried` and has no body. The places hold it in a
  `SlotStore` (`slot_store.go`), which does not know whose it is: it has slots, `Put` and `Take`,
  and a rule of what it takes (`Accepts`, by size: small for a locker and for a body, large for a
  cargo area; and by kind, for a rack, which takes suits and nothing else), and
  its owner says how many slots there are, so that the number can be tuned while the world runs.
  `World.PlacesOf(object)` asks the world for the places that claim an object and does not name
  them, and a test (`everyObjectInOnePlace`) holds that every object has one. **A body's
  inventory is such a store** (`InventoryComponent.Store`, `Tuning.Body.InventoryCapacity` places
  of small objects): the places are independent, so an object taken out leaves the others where
  they were and one picked up takes the first free place, and `Items`, `At`, `Carried`, `Count`,
  and `IndexOf` read it. `MoveItem` reaches the inventory, a locker, and a cargo area through one
  `storeOf` and one rule, so a crate is refused by a body as it is by a locker.
- An object on the floor has a body: a square of 16 units, about a seventh of the mass of
  a scientist. It collides like anything else, so a scientist who walks into one pushes it
  along, and it stops nobody: an npc sent down a corridor with one lying in it arrives
  (`world/systems/object_test.go`). Npcs do not plan around objects or keep clear of them.
- **A burst of air carries an object, faster and further than a scientist.** It feels a
  quarter of the force a scientist does (`objectBurstShare`), being small, and has a
  seventh of the mass, and nothing in it braces: one in a room that opens to the outside
  is flung at several times walking speed and, if it is near the hole, leaves by it; the blast is over in a second or so, so one far from the hole comes to rest where the throw ends. It goes round corners
  with the flow as bodies do ([rooms.md](./rooms.md#decompression)), and does not pass
  through a wall at any update rate, which the limit on a step holds
  ([engine.md](./engine.md)).
- **A scientist with an inventory carries objects** (`internal/game/world/inventory.go`):
  up to four (`Tuning.Body.InventoryCapacity`), in the order they were picked up. Every scientist
  has an `InventoryComponent`. Only the player picks things up and sets them down: an npc
  has its badge and what its `npc.Spawn` says it carries (`Carries`, `world.CreateCarriedObject`), and
  six npcs of the default level have a charge on them.
- **A carried object has no body.** `world.PickUp` takes its physics component away, so it
  is nowhere in the world, collides with nothing, and is not found by anything that walks
  the bodies. Its `ObjectComponent` says that it is carried and by whom. It is still in
  the object group.
- `world.DropObject` sets down an object a scientist carries, which the player chooses from the menu of the inventory (`Put down`, [interaction.md](./interaction.md)); there is no key that sets down the last one, and `world.Drop`, which does, is for npcs and tests. It puts it just ahead of the scientist the way
  they face, with a new body. It does nothing if anything that collides lies between the
  scientist and the far side of where the object would go (`DropSpot`), so nothing is set
  down through a wall or onto a body, and the scientist turns to find room. A driver sets
  nothing down, and neither do the dead.
- **What a scientist carried when they died stays on them until it is looted.**
  `world.Loot` takes it into the inventory of a scientist who is up, in the order it was
  carried, for as long as there is room, and what does not fit stays. Nothing is spilled
  on the floor. The player loots from the radial menu
  ([interaction.md](./interaction.md)), so killing an npc that carries a charge is a way
  to get one.
- A level lists the objects it starts with (`Level.Objects`). The default one has four
  charges, and a map from the editor those that were placed on it
  ([below](#items-on-a-map)).

## Charges

`internal/game/world/charge.go` and `charge_system.go`.

- **A charge that lies on the floor is armed, and goes off when its fuse has run out.**
  `world.Arm` starts a fuse of three seconds (`ChargeFuseMs`), which the charge system
  counts down by the time each update is told, so it runs slowly with the rest of the
  world under the radial menu. The player arms one from the radial menu
  ([interaction.md](./interaction.md)). Nothing else does, and no npc can.
- **An armed charge is not taken back** (`CanPickUp`), and nothing disarms it. It is still
  a body on the floor: it is pushed by whoever walks into it and carried by a burst of
  air, and goes off where it has got to.
- **Going off, a charge is gone and breaches the one wall or door nearest it**
  (`world.Detonate`, `world.Breach`, [rooms.md](./rooms.md#breaching-a-wall)).
  `world.ChargeTarget` says which: the edge with a wall or door on it that is nearest the
  middle of the charge, measured to the nearest part of the edge, if that is within half
  a tile (`chargeReach`). The edges of the tile the charge is in and of the eight about
  it are asked, so a charge in a corner can take a wall that belongs to the next tile,
  and one that has been carried outside takes the hull from there. Of two edges as near
  as each other it is the first in the order they are asked. A charge with no wall that
  near breaches nothing, and its blast goes off all the same.
- **A charge announces its fuse and its going off.** `ChargeFuseTicked` (with where it lies)
  is published as it is armed and each time another `ChargeFuseTickMs`, half a second, has run
  out of the fuse, however long the updates are; an update that spans several gives one.
  `ChargeDetonated` comes before the wall it breaches is taken away, and before the blast
  hurts anyone, so that the bang is heard before the hole. Neither says anything of sound: the cue system of the client
  hears them ([audio.md](./audio.md)).
- **Then the blast reaches everything within `Tuning.Charge.BlastRadius` (two tiles and a
  half) of where the charge lay** (`blast`), measured to the middle of each body that moves,
  in the order of their ids. A wall, a door that is shut, or a fixture between them stops it
  (`World.ClearBetween`, after the body index is refreshed), and the wall or door the charge
  breached is gone already and stops nothing. A body with health loses `BlastDamage` (150) at
  the middle and `BlastEdgeDamage` (20) at the edge, in a straight line between (`Damage`), so
  a scientist within about a tile is killed. Every body caught is thrown straight away from
  the charge at `BlastPush` (0.4 units per millisecond) at the middle, falling to none at the
  edge, added to its velocity. An object on the floor is thrown and not broken, and **another
  charge on the floor is set off**: armed, with `ChainFuseMs` (150) of fuse, unless its own has
  less left, and not announced as a tick (`ignite`), so a row of charges goes off one after the
  other. A carried object has no body and is not reached, and neither is a body that rides in
  a rover (its collisions are off). A rover is too heavy to be thrown and has no health. The
  air that leaves by a hole the charge made moves bodies after that, as any breach does.
- Charges whose fuses run out in the same update go off in the order they were made, each
  finding what is still standing: the second of two by one wall takes the next wall
  along, if that is in its reach.

## The rover

`internal/game/world/rover.go`, `rover_component.go`, and `rover_system.go`.

A level has as many rovers as it parks, each its own entity in the group `constants.GroupRover`
(`World.RoverCollection`), with its own driver and its own state. The default level parks four
in the bays of the garage ([the default level](#the-default-level)).

- **A scientist drives the rover from inside it.** `EnterRover` makes them its driver
  (`RoverComponent.Driver`, `world.Driving`): their body collides with nothing and is put
  where the rover is on every update, at rest. `ExitRover` stands them beside it, on the
  first of its left, right, back, and front where no colliding body lies between its side
  and where they would stand, so nobody is put out through a wall. It refuses while the
  rover is faster than `StandingSpeed` or has no such side. Both are done from the radial
  menu ([interaction.md](./interaction.md)).
- **A rover carries crates.** `RoverComponent.Cargo` is a `SlotStore` of large objects with
  `Tuning.Rover.CargoSlots` (2) slots (`rover_cargo.go`), filled from the first free. `Load` takes
  a crate that lies on the floor within `Tuning.Rover.LoadReach` (40 units) of the hull, while the rover is
  stopped (below `StandingSpeed`) and a slot is free; the crate then has no body and is `Carried`, as an
  object in an inventory is, so it is where the rover is with no work of the rover system, and is in
  exactly one place (below). `Unload` sets the crate in the last filled slot down on the first of the rover's left, right, back, and front where its size is clear (the
  order `ExitRover` tries), while the rover is stopped. Both are on the radial menu ([interaction.md](./interaction.md)).
- Whoever drives writes `Throttle`, `Steer`, and `Brake` on the `RoverComponent`, and the
  rover system turns them into where it goes. In the game that is the client's rover
  control. A rover that nobody drives is braked.
- **The rover is steered like a car.** Its tires turn toward where they are steered
  (`Steering`, at most `Tuning.Rover.MaxSteering`) and straighten when let go. It turns only
  as it rolls: by the tangent of the tires' angle over the distance between its axles for
  every unit ahead, and the other way in reverse. Its speed ahead moves toward
  `Tuning.Rover.Speed` at full throttle and toward `Tuning.Rover.ReverseSpeed` in reverse,
  and a throttle against the way it rolls is a brake. With no throttle it coasts, slowed only
  by the damping of the physics system, which also holds its top speed to a third of
  `Speed`. The handling is the `Rover` group of `world.Tuning` (`RoverTuning`: the speeds,
  the steering and its rates, and the gains of throttle and brake), and the axles' distance
  is a size of the rover and no tuning.
- **It slides.** Its velocity is not turned with it. The speed across the way it faces is
  taken away by the grip of the tires (`Tuning.Rover.Grip`), slowly enough that a hard turn at speed
  carries it wide. More grip makes it follow its nose; less makes it drift further.
- Everything is worked out from the time an update is told, so the rover handles the same at
  any update rate, and runs slowly with the rest of the world under the radial menu.
- A driver who dies is no longer the driver: the body falls out where the rover is, and
  collides again.
- Doors do not open for the rover or for a scientist in it. Npcs do not plan around it, and
  walk into it where it is parked across their way.

## Health and death

`internal/game/world/health_system.go`, `internal/game/world/rover_impact_system.go`, and
`internal/game/world/suffocation_system.go`.

- A scientist starts with 100 health. `world.Damage` takes some and announces
  `EntityDamaged`. Nothing heals. Four things hurt today: the rover, the lack of air, the blast of a
  charge ([charges](#charges)), and the client's `b` key, while its `cheats` display is up ([client.md](./client.md)). The rover and a blast hurt a robot too, and the console's `smash` wrecks one.
- **A scientist with no air to breathe loses health for as long as they are there**: 10 a
  second outside or in a room at no pressure (`suffocationDamagePerSecond`), so one who
  starts whole lasts ten seconds. Air at half pressure or more (`BreathablePressure`) does
  no harm, and under that the loss grows evenly as the air thins, so a room that is
  emptying hurts a little at first. It stops when they are back in air, which a room that
  has been sealed comes to have again, and the health that was lost stays lost.
  `world.SuffocationRate` is what one scientist is losing now. The pressure is that of
  the room the middle of their body is in ([rooms.md](./rooms.md)). **`world.LowOnAir` says a
  scientist is short of air**, which a body shows: they are losing health to the lack of it, or they
  are sealed in a suit whose canister is down to `LowOxygen` (a fifth). It is false for one who
  has died.
- **A space suit with the helmet shut keeps its wearer's air** (`suit.go`). The suit is an object
  (`ObjectSuit`) carried in the inventory, where `Worn` and `Sealed` on its `ObjectComponent` say
  it is on and shut. A scientist puts one on open (`CanPutOn`, `PutOn`: up, carrying it, wearing no
  other), shuts the helmet only where the room under them has breathable air (`CanSealHelmet`,
  `SealHelmet`: a suit has air in it only if it was shut on some), and opens it or takes the suit
  off anywhere (`OpenHelmet`, `TakeOff`); each is announced on `SuitChanged`. A worn suit takes its
  place, so `Drop` sets down the last object that is not worn, and one that is looted or put in a
  locker or on a rack comes off, open. **A sealed scientist does not suffocate while the air in the suit lasts** (`SuffocationRate` is zero until `SuitOxygen` is, and then the loss is that of no air at all, wherever they are),
  **is not reached by poison** (a mote stays where it is), **does not infect** (a
  sealed controlled body cannot begin to infect) **and cannot be begun on by a carrier**. `CanInfect`
  itself is unchanged, so the console's `infect` still works on one. An open suit protects from
  nothing. **A suit is breathed from a canister** (`ObjectCanister`, `ObjectComponent.Canister` and `Fitted`): a new suit is made with a full one, `Tuning.Suit.OxygenMs` (two minutes) of air. It is used up (`breathSuit`, from the suffocation system; `OxygenSpentMs` of the canister) while the helmet is shut, and not at all while it is open, when the wearer breathes the room. **The air of the suit is what affects the wearer while the helmet is shut, and the air of the room while it is open**, and nothing fills a canister again: it is changed. `Remove canister` and `Install canister` (`RemoveCanister`, `InstallCanister`) work with the helmet open, take the canister out of the suit into the inventory and fit the one with the most air that is carried, and a suit with none has no air. A canister that is fitted is in the suit (`PlaceSuit`), and in no inventory and on no floor. The console's `suit [put|seal|open|off]` does each to the body the player holds.
- **The driver of the rover breathes its air** and loses nothing, wherever it is. Getting
  out of it outside is what costs.
- **A rover that runs into a scientist hurts it**, the player as much as an npc, by 100
  health for each unit per millisecond of the blow (`roverImpactDamagePerSpeed`). A rover
  flat out goes a third of a unit, so it takes a third. Its driver collides with nothing
  ([above](#the-rover)) and is not hurt. The rover impact system does
  nothing in `Process` but keep the time: it hears `EntitiesCollided`
  ([engine.md](./engine.md)).
- The speed of a blow is the slower of how fast the two closed and how fast the rover was
  itself going toward the scientist, and below 0.05 it does not hurt. So a scientist who
  walks into a rover that is parked or driving away is not hurt, and neither is one a
  rover pulls away against from rest.
- **One collision is one blow.** The speed cannot say that a blow has landed: an npc that
  is standing has its velocity taken from it on every update, so a rover pushing one along
  meets it at full speed on every step. A scientist the rover has hit is not hit again
  until the two have been apart for a quarter of a second (`roverImpactGapMs`). To hurt
  one twice the rover has to back off and come again.
- **Death is decided inside `Damage`, not on an update.** The health system does nothing in
  `Process`: it hears `EntityDamaged`, and when the health is gone it announces `EntityDied`
  once and lays the scientist down, before `Damage` returns. Its place in the update order
  is only where it subscribes.
- A scientist that dies stays in the world and in the scientist group: its body is
  exchanged for one lying down, a body wide and two long. Ask `Fallen` and not whether the
  entity exists. A door does not open for a fallen scientist beside it (Doors, below).
- **A robot that runs out of health is wrecked**, as a scientist falls: the health system exchanges
  its body for a wreck (`constants.BodyRobotWreck`) where it was ([robots](#robots)).

## Infection

`internal/game/world/infected.go`.

- **Infected is a state of a scientist**: a member of the hive mind. A scientist, the player
  or an npc, is infected if it has an `InfectedComponent`, which holds nothing. Ask
  `World.Infected(entity)`.
- **`world.Infect(ctx, entity)` is the one way to infect**, and returns whether it did. It
  refuses what is not a scientist, a scientist that has fallen, and one that is infected
  already (`world.CanInfect` asks the same without doing it). It announces `EntityInfected`
  once, before it returns ([events and topics](../reference/events-and-topics.md)).
- Nothing cures, and a scientist that dies infected stays infected.
- **Poison infects** ([motes](#motes)), and so does the controlled body, when the player chooses
  *Infect* on a scientist ([below](#infecting-a-scientist)). Being near infects nobody.
- An infected scientist does what it did before: nothing else in the world acts on the state
  yet. The scientist render system draws it in a green tint.

### Infecting a scientist

`internal/game/world/infection_system.go`.

- **A scientist is infected by being chosen**: the radial menu of a scientist who is not infected
  has one place, *Infect* (`InteractableScientist`, `ActionInfect`), and standing beside one
  infects nobody. `world.StartInfection(ctx, scientist, target)` is what choosing it calls, and
  returns whether it began; `world.CanStartInfection` asks the same without doing it, and `Why`
  says what is wrong when it is grey. **Infecting has no refusal for a suspicious scientist**: what
  makes it harder is that a watcher backs out of reach ([suspicion](#suspicion)), so the time is not
  kept, and `CanStartInfection` asks only for what is in reach at that moment.
- **Who can begin it**: the body the player controls, if it is infected, up, not sealed in a suit, and
  not at the wheel of the rover (`canInfectAtAll`), on a scientist that `CanInfect`, who is not sealed
  and not in the rover, within `InfectionReach` (96 units, a tile and a half, a little more than
  the 72 of the menu's reach) of the middle of the controlled body, with no wall, shut door, or
  fixture between the two middles (`World.infectable`). The scientist is offered to the body
  the player controls and to no other asker, and is found as the nearest thing in reach as an
  infected scientist is, so that one standing beside a door, a locker, or a rover is the thing the
  menu opens on when it is the nearest.
- **The infection system carries it on**: the controlled body has one target at a time. It takes
  `Tuning.Body.InfectionMs` (3000) of the time the updates are told, so it takes the same at
  any update length, and slower under the radial menu, as a charge's fuse does
  ([charges](#charges)). `World.Infecting()` returns the infection under way: `Source`,
  `Target`, `ElapsedMs`, `TotalMs` (the time as of the last update), and `Progress()` from zero to one. It is false when nobody has been
  chosen.
- **It is let go the moment it cannot go on**: the target is out of reach, behind a wall, sealed,
  in the rover, or fallen, or the body is, or the player has moved into another body. The time spent
  is lost, and it is not the same infection if the target comes back: it has to be chosen again.
  Chosen on another while one is under way, it begins on the other from nothing.
  `InfectionStarted` is announced at each start, and `InfectionCompleted` after
  `EntityInfected` when the target is infected ([events and
  topics](../reference/events-and-topics.md)).
- A world with no controlled body that is infected does no work.
- **What stands between two bodies is one helper of the world**, `World.ClearBetween`
  (`sight.go`), which infection asks. It is a line through the bounds of the static bodies
  that the body index finds, and a door that is open (its collisions are off), a scientist, and
  an object stop nothing. `World.Sees(observer, subject, reach, halfAngle)` adds a reach and a
  cone to it: the subject is no further than `reach` and within `halfAngle` of either side of
  the way the observer faces (a half turn or more is no cone).

## Suspicion

`internal/game/world/suspicion.go`, `suspicion_tuning.go`.

- **Suspicion is a number each npc keeps** of whoever the player controls, from 0 to
  `SuspicionMax` (1000) points. It is the `SuspicionComponent` of the npc, given by `npc.Create`
  and not given to the first body the player holds. It is held by the observer and not the body,
  so a switch changes whom it is of and the levels stay. It is kept in thousandths of a point, so
  that a rate in points per second times the milliseconds of an update is a whole number and any
  length of update reaches the same level.
- `world.Suspicion(ctx, e)` is the level in whole points (0 for one that keeps none),
  `world.SetSuspicion(ctx, e, points)` sets it, clamped, and returns false for one that keeps
  none, and `world.Watching(ctx, e)` returns the body an npc watches, if it does.
- The numbers are `Tuning.Suspicion` (`SuspicionTuning`): `WaryAt` (200 points, from which an npc
  shows a mark), `WatchAt` (800) and `CalmAt` (300), the level it begins to watch at and the one
  it falls to before it goes on, `AnswerAt` (200, the floor of an npc that answers an alarm), `SightReach` (5 tiles), `SightHalfAngle` (100 degrees), and `WarySightHalfAngle` (140 degrees, which an npc at or above `WaryAt` sees in),
  `RunningSpeed` (0.3 units per millisecond), and the rates in points per second,
  `RunningPerSecond` (200), `ChargePerSecond` (400), `InfectingPerSecond` (400), `OutOfPlacePerSecond` (150), and `FallPerSecond` (130), for a watcher `KeepAway` (2 tiles), `BackAwayFactor` (0.75 of a walk), and `BackAwayProbe` (32 units),, and for spread `SpreadReach` (4 tiles), `SpreadPerSecond` (100), `SpreadCap` (400), `CoworkerFactor` (2), and `CoworkerReach` (8 tiles).
- **The suspicion system** (`suspicion_system.go`) runs after the infection system and before the
  npcs. What the controlled body is doing is worked out once for the update, from a table of
  `signals` (a name, a test of the subject, a rate, the cause it alerts for, and an observer it does not raise): it is **running** (on its own feet, not at the
  wheel of the rover or carried by a burst of air, and faster than `RunningSpeed`) **carrying a charge**, **infecting** (the infection under way, `World.Infecting`, is the subject's), or **out of place** (`isOutOfPlace`: the role its badge names keeps a routine, and no stop of the loop that routine holds at this time of the clock, `Routine.LoopAt`, is in the room the body stands in; it is read from the badge, the clock, and the room, which any npc can know, and not from the body's own cursor, so a badge picked up is read as the body's role, and a body with no badge or of the scientist's role, which keeps no routine, is out of place nowhere), and a signal
  that is shown adds its rate. The scientist being infected is exempt from the last: it is being infected, and an npc that is infected is no observer from then on. Only if one is shown does each npc ask whether it sees the body
  (`World.Sees`, with `SightReach` and the cone: `SightHalfAngle`, or `WarySightHalfAngle` for an npc that began the update at or above `WaryAt`, since a wary npc is alert and looks around); a **witness** gains the sum of the
  rates in points per second times the milliseconds of the update, and an npc that is not a
  witness, or sees nothing wrong, falls at `FallPerSecond`, no lower than its floor. An infected, fallen, or controlled
  scientist keeps none.
- **A floor is a level below which an npc's suspicion does not fall while it lasts** (`floorOf`, one
  line for each kind of floor, the highest of those an npc has): `AnswerAt` while it answers an alarm.
  A level below the floor is raised to it at the start of the update, before the npc sees anything, and
  an npc that becomes wary by being raised to it is wary for the floor's cause (`CauseAlarm`), unless it
  saw something itself in the same update. A floor holds the fall only: a witness still rises by the
  signals and spread still raises it. So an answerer shows the ring and sees with
  `WarySightHalfAngle` all the way to the alarm, and one that sees a run watches from 200 points
  instead of nothing (three seconds of running instead of four). When the answer ends the floor goes,
  and the level falls as any does. The levels are integers on the components, the scientists are walked in
  the order of the collection, and there is no random source, so the same updates give the same
  levels at any length of step. A world with no controlled body raises nothing, and levels fall.
- **Suspicion spreads from a watcher to the npcs that see it.** An npc that is not watching does
  one thing in an update, the first that applies: it rises by what it sees the subject do (above), or it
  sees a watcher within `SpreadReach` (`World.Sees`, with the cone of the npc, above) and rises by
  `SpreadPerSecond`, or it falls. **Spread replaces the fall**: an npc that sees a watcher does not
  fall, so the rate means what it says whatever `FallPerSecond` is. It raises a level to `SpreadCap` (400, below
  `WatchAt`) and no higher, and holds a level that is at or above it, so spread alone makes an npc wary
  and never makes it watch. The most that any one watcher raises it by is what it gains, and not
  the sum, and a watcher with the observer's own role (`RoleOf`) raises it by `CoworkerFactor` times that, from
  `CoworkerReach`. The watchers are those at the start of the update (`gatherWatchers`), so the
  levels do not depend on the order the scientists are walked in, and a fallen or infected npc is
  none. With no controlled body there is no spread. An npc that is alerted after a spread and its own
  sighting is alerted for the sighting, since spread is no signal.
- **An npc becomes wary** (`Wary` of the component) when its level reaches `WaryAt`, and stays so until
  the level has fallen to nothing, so that it is roused once from calm and not again each time the
  level crosses `WaryAt`. `NpcWary` is announced when it becomes wary, with the `Cause` as for
  `NpcAlerted` (`CauseNone` for a level that spread or the console raised, `CauseAlarm` for an answerer
  raised to its floor).
- **A wary npc reacts** (`npc/reaction.go`): the npc movement system hears `NpcWary` and takes the
  first row of the table `reactions` that the npc takes, once, and announces `NpcReacted` with the
  `Reaction` and the tile it goes to. The one row is **sound the alarm** (`ReactionAlarm`), taken by an npc
  that became wary of what it saw itself (`sawItItself`, by the table `reportable`, which says for each
  `Cause` whether a wary npc of it saw something itself: the causes of the signals do, and `CauseNone`
  and `CauseAlarm` do not, so an answer never chains into another raise; a test fails for a cause with
  no entry): it is told (`npc.Tell`)
  to `Raise alarm` at the alarm that is the shortest walk from it, by the way it would plan
  (`Mesh.PlanWhere`, through the doors it may go through), the first added of two as far, passing over
  an alarm that is raised (it is answered already, and raising it again does nothing), and in a base
  with no alarm that is not raised it can walk to it does nothing. The order breaks its routine, as any order that is not
  the routine's, and a watcher keeps it while it watches and goes on with it once calm
  ([navigation.md](./navigation.md)). A watcher's backing away is an act against the body and no
  reaction.
- **A raised alarm is answered** (`npc/answer.go`): the npc movement system hears `AlarmRaised` and
  sends one npc to the alarm. Of the scientists that are up, not infected, not the body the player
  holds, not watching, not answering already, not on their way to raise an alarm, and not the one that
  raised it, those within `Tuning.Answer.Reach` (16 tiles) of the alarm in a straight line are asked
  for their walk to it, as for the nearest alarm, and the one with the shortest walk no longer than
  `Reach` answers, the first in the scientist collection of two as long; with none in reach, none does.
  The answerer gets an `AnswerComponent` (the alarm's `Tile`, the `Phase`, walking or looking, and
  the `RemainingMs` of it) and the middle of the alarm's tile as its target, which breaks its
  routine and lets go what it was told to work at. It begins to look once it is within `ArriveReach`
  (2 tiles) of the middle and slower than `StandingSpeed`, or its walk has ended anywhere (another
  body on the tile), or it has walked for `GiveUpMs` (30 seconds). It then **looks** for `LookMs` (8
  seconds): it stands where it arrived, its routine held off (`world.InterruptRoutine`), and sees all
  round (the suspicion system gives a looking answerer a half angle of a half turn, `coneOf`), and it
  turns in place at `LookTurnPerSecond` (a quarter turn a second), which is for show. At the end of the
  look it **clears** the alarm: `world.ResetAlarm` puts it back, so the siren stops, and
  `AlarmAnswered` is announced with `Cleared`, and its routine resets as after any order. The answer is
  **dropped**, the component taken, and `AlarmAnswered` announced not cleared, if the answerer falls, is
  infected, is entered, begins to watch (so one that sees the body do something wrong during its look
  leaves the alarm ringing), is given another target (the console's `send`), or the alarm is reset. The answerer goes to the alarm, and not to
  where the raiser saw anything: the alarm is all the base knows.
- **An npc watches** (`Watching` of the component) when its level reaches `WatchAt`, with the
  controlled body as its `Subject`, and goes on until it falls to `CalmAt`; what it does is the
  npc movement system's ([navigation.md](./navigation.md)): it faces the body, and backs away from it while it is within `KeepAway`, so that a watcher is kept in reach of an infection only when it is cornered. `NpcAlerted` is
  announced when it begins, with the `Cause`: the signal that raised the level the most in the update that took it to `WatchAt` (`CauseRunning`, `CauseCharge`, `CauseInfecting`, `CauseOutOfPlace`, or `CauseNone` for a level that was set) ([events and topics](../reference/events-and-topics.md)).
- The console's `suspect <points>` sets the suspicion of the scientist at the mouse, and `what`
  says it ([client.md](./client.md#the-debug-overlay)).

## The controlled body

`internal/game/world/possession.go`.

- **The player is the one body with the player tag** (`constants.TagPlayer`), and which body
  that is can change. `World.Controlled()` returns it, and false in a world with no player
  (the simulator's). What makes a body the player's is two things: the tag, and being
  outside the npc group. Health, inventory, and infection belong to the body and stay with it.
- **`world.Possess(ctx, from, to)` moves the player from the body `from` into `to`**, and
  returns whether it did. The tag moves, and the cooldown of the body entered is
  cleared, so there is none to wait out (every scientist keeps its own `InteractionComponent`). The body that is left joins the npc group
  (`GroupNpc`), and the body that is entered leaves it. `EntityPossessed` is announced once,
  after the bodies are exchanged, carrying `From` and `To`
  ([events and topics](../reference/events-and-topics.md)).
- **`world.CanPossess` is what it refuses**, and it asks the same without doing it: `from`
  must be the player, `to` a scientist that is infected and has not fallen, and the player
  must not be at the wheel of the rover (a switch from the rover is refused, so that the
  rover is never left with a driver who is an npc). The body that is left may have fallen:
  a player who has died can move on. **Distance is not asked**: whoever offers the switch
  asks it (`Interactable`, [interaction.md](./interaction.md)).
- **A player whose body falls is moved into the nearest infected body that is up**, in the
  update it falls in (`world.NewPossessionSystem`, `possession_system.go`), in the game and in
  the simulator. Fallen, having run out of health, is the only way a body stops acting.
  `world.Successor` picks it: of the scientists the player could move into (`CanPossess`),
  the nearest in a straight line from body to body, and of those as near, the lowest id, so
  that the choice does not depend on the order the scientists are walked in. The switch is
  `Possess`, so it is announced as any other, and the camera and the menu follow it
  ([client.md](./client.md)). A driver who dies is moved once the rover has let them out,
  in the update after at the latest. With no infected body up, the player stays where they
  fell, and the game is lost ([the objective](#the-objective)).
- **`world.NextHost(ctx, from)` is the next of the player's hosts**: of the scientists the
  player could move into (`CanPossess`), the one with the next entity id after `from`, wrapping
  from the highest to the lowest, and false if there is none. The client's `q` key
  (`controls/host_switch_system.go`) moves the player into it by `Possess`, wherever it is: with
  two hosts the cycle is a toggle.
- **Only infected bodies can be entered**, so the body that is left can be returned to only
  if it is infected: `level.Populate` infects the player, who is patient zero. `world.CreatePlayer` does not infect; a test that wants a
  player who can be gone back to infects it.
- **The npc movement system takes the body that was left over where it stands**, with no
  order, by subscribing to `EntityPossessed` in `Init` (`npc/movement_system.go`): its
  pathfinding component is reset and keeps its behavior, so a body left stands where it was left
  and does nothing until it is ordered. The first body was not made by `npc.Create` and has no
  pathfinding component until then, and gets `BehaviorReroute` (the level places the player by a
  position only). The
  body that is entered forgets its order. `npc.SendTo` sends whoever is an npc when it is
  called, which is never the controlled body; `npc.OrderTo`, which the click of the player calls, sends only the infected ones.
- The objective counts scientists, so a switch changes none of it: the body that is left
  and the one that is entered are both counted ([the objective](#the-objective)).

## Strangeness

`internal/game/world/strange.go`, `strange_tuning.go`.

- **A host keeps a strangeness, a number of its own**: `StrangeComponent.Level`, in thousandths of
  a point from 0 to `StrangenessMax` (1000), added to every host by `world.Infect`. It is what the
  host is, and not a level of the npcs: suspicion is what an npc makes of it. Nothing acts on it yet.
- **`world.NewStrangenessSystem` runs after the suspicion system.** The host the player holds is
  0. Every other that is up rises by `Tuning.Strangeness.DriftPerSecond` (10) and falls by the
  largest attention it has: `InViewPerSecond` (20) while the held body sees it (`World.Sees` with
  the suspicion tuning's `SightReach` and `SightHalfAngle`, the world's stand-in for the camera, which
  it does not know), `NearPerSecond` (50) while it is within `NearReach` (3 tiles) of the held body.
  A fallen host keeps what it had. Levels are integers, so the same updates give the same level at
  any length of step: a host left alone reaches `StrangeAt` (600 points, `world.IsStrange`) in a
  minute.
- **A choice from the radial menu of a host falls it by `WorkedAt` (500) points at once**
  (`world.WorkAtHost`, called by `Interact` once the action is done, so the cooldown keeps it to
  one for each choice).
- **The numbers are chosen, not tuned.** The console's `strange <points>` sets the level
  ([client.md](./client.md#the-debug-overlay)), and `what` says it.

## Motes

`internal/game/world/motes` (the model) and `internal/game/world/motes_system.go`.

- **Motes are specks that hang in the air of the whole base**: `World.Motes`, a
  `*motes.Motes`, holds them all, as a slice of `motes.Mote` with a `Kind` (`motes.Dust`
  or `motes.Poison`), a position, a velocity, an age and a life, and the size and shade that
  drawing wants. Read them with `All()` and `Count(kind)`; `Emit(kind, point, count)` makes
  some at the point, each with a random speed of up to 100 units a second along each axis so
  that a puff spreads to a tile and a half at most, up to the cap of the kind (8,192 of dust,
  4,096 of poison), and `Remove(i)` takes the one at an index of `All()` away by moving the
  last into its place, and `RemoveWithin(point, radius)` every one less than a radius from a point. A controller releases motes with `world.Emit(ctx, kind, point, count)`.
- **They draw on a source of randomness that the world owns**, a `*rand.Rand` made from the
  seed of `world.New`, so that a world made with one seed and updated the same way has the
  same motes, and so the same infections. Nothing else draws on it. Motes push no body, so the
  bodies of an update, and what the simulator prints of them, are the same with and without
  motes.
- **The numbers of the motes are one struct, `motes.Tuning`, on the world** (`World.Tuning.Motes`,
  from `world.DefaultTuning()` or the `world.WithTuning` option of `world.New`, which copies it).
  The motes read it through a pointer on every step and never copy it, so a number changed
  between updates is seen by the next. The numbers in this section are its defaults, those of
  the vents among them.
  `world.Tuning` has a second group, `Body` (`world.BodyTuning`), of how far a scientist
  reaches (`InteractionReach`, 72), how long the infection of a scientist takes
  (`InfectionMs`, 3000), how many objects one carries (`InventoryCapacity`, 4), and how long it waits between one thing it works at and the next (`InteractionCooldownMs`, 500); the
  world reads them through `World.Tuning` as it runs. A third, `Rover`, is how the rover
  handles ([the rover](#the-rover)), and a fourth, `Air` (`air.Tuning`), is
  the numbers of the air ([rooms.md](./rooms.md#decompression)): how fast a sealed room
  refills, how fast air evens out through a door and a hole, the force, spike, decay time, and reach of a burst, and
  what a chamber of an air lock reads and does (`match_margin`, `steady_per_second`, `cycle_ms`);
  `air.New` is given a pointer to it, and a burst keeps one. How an npc moves is six more:
  `Steering`, `Avoidance`, `Patience`, `Lanes`, `StepAside`, and `Destinations`
  (`internal/game/world/npc_tuning.go`, since package `npc` imports this one), which
  [navigation.md](./navigation.md) names the paths of. `RoverDoor` is how long a rover door
  takes from state to state (`OpeningMs` and `ClosingMs`, 1000 each, [doors](#doors)), `Robot`
  what a robot vacuum does ([robots](#robots)), and `Charge` the blast of a charge ([charges](#charges)). Every number that tunes the world is
  on the struct, and what is left a constant is a shape, a size, or a number of
  `internal/constants` ([conventions.md](../reference/conventions.md#code)); a feature that adds
  a number adds it to a group.
- **Dust is what something messy leaves, and it hangs in air.** There is none in the air of a room
  to begin with (`DustDensity` is 0 by default, and a tuning that gives it a density fills the
  rooms and has them make more, as before). What makes it is made by `world.EmitDust` and
  `EmitDustAlong`: **a charge that goes off leaves a puff of 60 motes where it was**
  (`Detonate`), and **a wall or door that is destroyed leaves dust along its whole length,
  about nine motes for ten units, in a spot every eight units pushed to one side or the other of
  it** (`motesSystem.onWallBreached`, so any breach does it: a charge's, the debug key's), and **a rover that runs into something that does not move leaves dust where it met it**, sixty motes for a blow at full speed, up to ninety, and none under a fifth of that, once for each contact (`roverImpactSystem.bump`), which also announces it (`RoverBumped`) for the sparks of the interface. Each
  mote lasts about 14 seconds, is blown by what blows in the room, and under 0.02 of pressure ages
  eight times as fast and is gone in a moment, as one is that a hole in the hull has taken. No room
  records its dust: a room that merges or splits keeps the motes in it. Poison is never made of
  the air: it lasts about 24 seconds, and is gone in thin air as dust is.
- **What carries a mote is the air** ([rooms.md](./rooms.md#what-carries-a-mote)). It asks the
  world through an `Atmosphere` of functions: the room a point is in and the pressure of a
  room, the force of the bursts at a point, and whether a mote may cross a side of a tile.
- **The motes system runs after decompression**, so that a mote is carried by the air as the
  update left it, as a body is. It also hears `WallBreached` and throws the motes within
  four tiles of the wall outward, once, at up to 900 units a second at the wall and less the
  further (`Blast`). It hears `DoorOpened` and `DoorShut` too, and puffs the motes within a tile
  and a half of the door at up to 160 units a second, as the leaf moving through the air does.
- **Poison infects.** After the motes are stepped, each scientist that is up and not infected
  (`world.CanInfect`) and has a mote of poison within `world.PoisonReach` (24 units, the
  apothem of the body) of the middle of their body is infected with `world.Infect`, and the
  mote is used up. A mote infects one scientist and a scientist takes one mote: scientists
  are taken in the order of the scientist collection, and the motes are found through the
  grid. A scientist that is fallen or infected takes none, and the mote stays. Dust infects
  nobody. Poison is carried, held, and let out as dust is, and a hole in the hull takes it
  with the air. Nothing is placed in a map: in the game the `v` key releases 40 motes of
  poison at the mouse while the `cheats` display is up ([controls](../reference/controls.md)).
- **A vent carries motes** ([rooms.md](./rooms.md#vents)). `Motes.Carry` runs before the step: each
  mote within `motes.vent_reach` (24 units, under half a tile, so in the tile of the end) of a vent
  end has a chance of 1.2 a second (`vent_draw_per_sec`), plus 8 times (`vent_suction`) the
  difference in pressure that the room of the end has over the other, of being taken out at the
  other end. It comes out as far from the middle as it went in, going outward at the speed it had,
  or 50 units a second (`vent_exit_speed`) if that is less. Dust and
  poison both go, a mote is not drawn from a room with no air, and none crosses a wall, since it
  is taken from one tile and put in another. A vent between rooms at one pressure passes motes
  slowly, and one between rooms at different pressures passes them faster from the room with more.
  **A fixture is a wall on every side**: the tiles it covers are `Atmosphere.Solid`, so a mote is held at
  the edge of one as at a wall (`mayGo`) and does not float over it as over floor, and none is made
  inside one, whether by a burst (`Emit`, which makes none at a point in a fixture), by the dust of the
  room, or by its first fill.
- **A body that moves stirs the motes round it.** Every body that is not static and is going
  faster than 20 units a second drags the motes near it along and pushes them out of its
  way, the more the nearer they are, as far from it as its own size and 34 units more: they
  are seen to part for whoever walks through them and to trail behind. No speed is more than
  320. A scientist, an object, and the rover all do it; a robot does not, since it takes them up.
- **A robot takes up the motes it passes over.** After the motes are stepped and poison has
  infected, every robot that has not been destroyed removes the motes of any kind whose middle is
  within `Tuning.Robot.CleanReach` (22 units, its body and six more) of its own
  (`motesSystem.clean`, `Motes.RemoveWithin`): sweeping, on its way to a room, or fleeing alike. The
  robots are taken in the order of the collection, and the motes are found through the grid and
  removed from the last index to the first, so the same list leaves the same motes, and nothing is
  allocated once the list of indexes has grown to the most taken at once.
- **The motes near a point are found through a grid of the motes by tile**
  (`Motes.Within`), made again from the list once for each update that asks, and not by
  measuring every body against every mote. **The air of a room is asked for once for each
  room in a step**, and not for each mote, by its number, so that a mote asks only which room
  it is in.
- The model has a step, and no clock: it moves on by the time of the update, at most 50
  milliseconds in one go, which a step of a paused game would pass.

## The objective

`internal/game/world/objective.go`.

- **The objective is to infect every scientist.** `World.Hosts` says how far that has got:
  how many scientists are infected and up (`Infected`), up and not infected (`Uninfected`),
  and fallen (`Dead`). A scientist is in one of the three, so they add up to every scientist
  (`Total`), the dead included. The player is a scientist and is counted, and so is the
  body they left: it is the scientists that are counted and not the npcs, so a switch
  ([the controlled body](#the-controlled-body)) changes no count.
- It is counted from the scientists when it is asked and kept nowhere, so nothing has to hear
  of an infection or a death. A scientist that dies is dead whether or not it was infected
  ([above](#health-and-death)).
- **`World.Outcome` says how the game stands**: `Playing`, `Won`, or `Lost`, worked out from the
  hosts when it is asked and kept nowhere. It is **won** when no living scientist is
  uninfected and the player controls a body that is infected and up. It is **lost** when no
  scientist that is up is infected: the player can only move into an infected body, so
  they have none. A game is **playing** otherwise. A player who has fallen while another
  infected scientist is up is moved into it before the outcome is asked
  ([the controlled body](#the-controlled-body)), so the outcome is of that body. Poison
  that is still in the air when the last infected body falls is not counted: nothing
  can be switched to it. A world with no scientist at all has no host to infect and is won
  as soon as it is asked; a world with no player is never won, since nobody controls a body.
- **The outcome system announces the end** (`outcome_system.go`): `GameWon` or `GameLost`,
  on the update that `Outcome` first stops being `Playing`, and never again for that world
  whatever happens after. It runs last of the update. It carries nothing; whoever hears it
  asks the world for the hosts.
- What the player is shown is said here too (`ObjectiveText`, `Hosts.Progress`), so the
  two places that show it say the same. `world.PatientZero` is the name of the body that has the
  title, with the title before it, which both places show under the count.

## Play stats

`internal/game/world/playstats`.

- **A `Sample` is what a game is like at one moment of the world's clock**, in counts only:
  the clock, the outcome, the hosts, how many npcs keep suspicion and how many of them are wary
  and watching, their highest and mean suspicion in whole points, and how many alarms ring. To
  that it adds what happened since the sample before: alarms raised, answered, and cleared,
  npcs that became wary or began to watch, infections started and completed, switches,
  deaths, and breaches. It holds no position, entity, or name. Its JSON names are those the
  release server keeps.
- **A `Counter` is made with a world and lives as long as it does**: it subscribes to the
  topics of those events when it is made, and topics cannot be unsubscribed from. `Take` reads
  the state, adds the counts, clears them, and returns the sample. It reads the world and
  changes nothing of it, and it is deterministic, so two worlds run alike give the same
  samples.
- **The simulator takes them** (`cmd/simulate -stats`, `Simulation.SampleStats`): every so many
  milliseconds of each scenario's run and once at its end, into `Result.Stats`. A scenario on the
  simulation's own world clears the counts when it starts, so what an earlier one did is not
  counted in it.

## Placing a level

`internal/game/world/level`. A `Level` is a tile map and where the player, the rover, and
the npcs start, in world units. `level.Default` is the built-in base, described [below](#the-default-level), with its
thirty-three npcs, an infected npc beside the player (a patient), and two robots.
`level.Edited` is a map from the editor with what was placed on it there
([below](#items-on-a-map)): the player, the rover, the npcs (and the patients, which are npcs that start infected), the robots (`Level.Robots`), the charges, the air locks, and the vents. **Nobody is on
such a map who was not placed on it**, so one without a rover has none (`Level.Rovers` is empty, and a level has as many as it parks),
and one without an npc has no one to infect but the player. A game needs its
player, so on a map with none placed the player starts where they do on the default map,
floor or not, and `Level.PlayerUnplaced` says so: the check of the level reports it as a problem
(`no player is placed`), which the editor shows. The simulator, which has actors of its own, clears it.

- **Entities are made in a fixed order**, so that they have the same ids on every run. Ids
  order every collection ([engine.md](./engine.md)), so a change to the order changes what
  every system meets first. `level.Populate` is two functions in this order: `PlaceOccupants`
  makes the player, the npcs, and the robots, and `PlaceBase` makes everything else of the level, the
  rover, the bodies of the map, and then the objects, which are last so that a level with more or
  fewer of them gives everything else the ids it had. `world.CreateMapBodies` makes every
  wall and door, tile by tile, and then every fixture. The air locks come last, and make no
  entity: `World.AddAirLock` finds the doorways of the room of each from the doors
  ([rooms.md](./rooms.md#air-locks)). `PlaceBase` (and so `Populate`) returns what is wrong with a level that does
  not stop it, an air lock between other than two doorways, and the game prints each.
  `level.Problems` is the same check alone, with no mesh and nobody made, and the editor asks it
  ([editor.md](./editor.md)).
- The simulator places the base of a level and not who is in it. `simulation.New` is given a
  `Level` and calls `PlaceBase` (`systems.NewWorldWith`, before the systems are initialized), then
  makes its own actors, so what it prints moves with the order of `PlaceBase` and not with
  the player or the npcs of the level. What `PlaceBase` says is wrong with the level is
  `Simulation.Problems`, and `cmd/simulate` prints each before its runs. A scenario places
  items by the same code: `Scenario.Base` is a `Level` whose items are laid over those of the
  level (`Scenario.laidOver`) in a world of its own, so a new kind of item needs no field of
  its own on `Scenario`.
- `map.dat` is the map the editor saves, read from the working directory by
  `internal/game/client/savedmap` and by nothing else. Only
  `internal/game/client/gameplay/gameplay.go` decides which level is played: the default one
  if there is no file or `LUNAR_FEVER_MAP=default`, and otherwise the saved map.
- **A save replaces `map.dat` whole or not at all.** `savedmap.Write` writes `map.dat.tmp`
  beside it and renames that over it, so a save that fails leaves the map saved before,
  and removes the file it was writing.
- **A `map.dat` that is there and cannot be read ends the game**, in the game and in the
  editor alike, with an error that names the file and a nonzero exit
  (`Context.Fail`, [engine.md](./engine.md)). Such a file is one that was cut short, or
  saved with another tile size, or whose size is not one a map has
  ([below](#the-tile-map)), or that may not be opened. Only a missing file means the
  default level, or a blank map in the editor: carrying on with another map would let the
  editor's next save replace a file that may only be damaged.

## The default level

`internal/game/world/level/default_map.go`. A map of 62 tiles by 56 that is five sectors and the
garage and apron in front of them, with every fixture in its rooms. Its rooms of air are counted by
`TestDefaultMapIsABigFurnishedBase`, which holds there are at least twenty-five.

- **Operations**, rows 1 to 20 and columns 8 to 30: the hub, where the player starts, the lab,
  the gallery, the store, and the hangar, joined by passages of every width an npc has to deal
  with (one tile, two, and three), with doors, and more than one way between most pairs.
- **The habitat**, east of it: the mess hall and the wardroom side by side, a corridor below
  them with a door into each of five cabins, a corridor from the lab and one from the gallery
  to the mess hall, and one down the east side to the concourse.
- **The concourse**, a hall four tiles deep along the whole of the south, with **the receiving locker** in front of its north wall, which starts with a sample case in it and is where two **freight handlers** (npcs of the concourse) begin, one at each of two steps of their loop: take the case out, carry it to the hangar (`defaultHangarStop`, and not to a bay, which is on the surface where a body with no suit has no air), put it back, and again (`level.defaultRoutines`, [above](#routines)). It is the hall which the store and
  the hangar open on to and the habitat's east corridor ends in. The hangar opens on it through
  three doors side by side, one doorway.
- **The south**: the workshop, the medbay with its ward and surgery (a wall and a door divide
  them), the greenhouse, and the power plant with its reactor and battery bay, each with a door
  from the concourse.
- **Four air locks** run from the workshop, the surgery, the greenhouse, and the battery bay to
  **the garage**: each is a chamber of three tiles with a door at each end
  ([rooms.md](./rooms.md#air-locks)). The garage is a walk one tile deep along the foot of the
  air locks (row 39) and four **bays** below it (rows 40 to 44), each 13 tiles wide, divided by
  walls and open on its north to the walk. It has a hole in its hull at the west end, and starts
  with no air ([rooms.md](./rooms.md#the-surface)). **One rover is parked in the middle of each
  bay**, 3.4 tiles across and 3.8 long in 13 by 5, and nowhere else. **A rack of suits stands on the side of the base of each air lock**, three rows north and two columns west of its tile (`defaultRacks`), with a suit hung on it and a spare canister lying beside it (`defaultObjectSpawns`), to be taken before going out. **Two crates lie on the walk**, three columns west of the middle of the first bay and two west of the second's (`defaultObjectSpawns`), which a body pushes to a rover and the rover loads. The south wall of the bays has
  **a rover door of five doors** in the middle of each (`level.defaultBayCols`), with **two
  switches** for it, one inside on the tile at the west end of the doors and one outside, so that
  the one in reach is the one at the end of the rover that is nearer the doors, and each pairs with
  its own bay (`TestDefaultMapBayDoorsEachHaveTheirOwnSwitches`). Beyond the doors is **the
  apron**, three tiles of floor (rows 45 to 47) whose south edge is open, so that a rover drives
  off the floor onto the regolith: the map is 56 tiles deep so that there is room to turn a
  rover round there, which takes about nine tiles from the doors
  (`TestEachRoverDrivesOutOfItsBayAndParksAgain`). A player walks out through an air lock, and a
  scientist who does loses health there ([above](#health-and-death)). Nothing of the base can be
  reached from the garage but through the doors of an air lock, and the apron only through a
  rover door, which npcs plan around while it is shut.
- **Six vents** join rooms of different sectors, in pairs of ends listed in
  `level.defaultVents`: the gallery with the mess hall, the store with the workshop, the wardroom
  with the last cabin, the ward with the greenhouse, the greenhouse with the reactor, and the
  hangar with the concourse ([rooms.md](./rooms.md#vents)).
- **Three alarms** are buttons on walls clear of the doors: the south walls of the hub and the mess
  hall, and the north wall of the concourse west of the receiving locker (`defaultAlarms`), so that a
  wary npc of any sector has one near
  ([interaction.md](./interaction.md)).
- **The player starts in the hub with a patient beside them.** There are thirty-three npcs, and
  with the player and the patient thirty-five scientists, two of them infected, so the game is
  neither won nor lost at the start. **Two robots** start in the hub and the mess hall (`defaultRobots`),
  and are no scientists. The operations sector, the habitat, and the concourse with
  the rooms south of it each have npcs of all four behaviors, and six carry a charge. Nobody, and
  nothing on the floor, starts inside a fixture, and every npc, charge, and rover can be walked
  to from the player (`TestDefaultLevelCanBeWalkedAcrossWithItsFurniture`); a scientist sent from
  the workshop to the surface goes out through the air lock and arrives there out of air
  (`TestAScientistWalksOutThroughAnAirLockOntoTheSurface`), and one walks back in again past the
  rovers (`TestAScientistWalksBackInThroughAnAirLockPastTheRovers`).

## The crew

`internal/game/world/crew` draws who the people of a level are, and imports nothing of the world.
`crew.Draw(seed, n)` returns `n` identities (`crew.Identity`: `First`, `Surname`, `Hair`): the pairs
of a first name and a surname of the pools (48 of each, so 2,304) are shuffled by a source of its
own that the seed alone makes, and the first `n` are taken, so no two of a crew share a full name,
and the first `k` of a crew of `n` are the crew of `k`. Past 2,304 the shuffle begins again, and
each surname has a numeral after it ("Varga 2"). The hair of the person at a place of the crew is
drawn from a source of its own that the seed and the place alone make, so that a field added to an
identity later changes no name and no earlier look. The pools are an international crew of 2155,
and hold none of the names of the crew of the 1982 film (`crew_test.go`).

- **`level.PlaceOccupants` draws a crew of one more than the npcs** from `World.Seed()`: the first is
  the player's body, which is also given the title **Patient Zero** (`world.TitlePatientZero`) and
  keeps it whoever holds it, alive or dead; the rest are the npcs' in the order of `Level.Npcs`.
  A spawn that names its person (`npc.Spawn.Identity`) keeps them and still uses its place in the
  crew, so naming one renames no other. Robots have none.
- **`world.NameOf` says who a scientist is** where it has an identity: "Ines Varga" for one who is
  up, "Ines Varga, infected" and "Ines Varga, dead" for the others, with the title first for Patient
  Zero ("Patient Zero Ines Varga, dead"). A scientist with none is "Scientist", "Infected scientist",
  or "Fallen scientist". A badge issued to someone is named "Badge: freight handler, I. Varga".
- **An identity is a component and makes no entity**, so the ids, the mesh hashes, and every run of
  the simulator are what they are without it. The crew has a source of its own, and the world's
  source, which the motes draw on, is not touched.
- **The simulator names its actors** in the order of the scenario (`Simulation.name`), except that
  the carrier is the first of the crew and has the title. `world.FullName` returns "Ines Varga", and
  false for a body with none (one made by `npc.Create` with no `Spawn.Identity`, as the scale
  harness does).

## The tile map

`internal/game/maps`. A `TileMap` is a grid of 64-bit words, one for each tile.
What lies on a map without being part of its tiles is [below](#items-on-a-map).

- **A saved map is a width, a height, the size of a tile, and then a word for each tile**,
  column by column, each a varint (`ReadTileMap`, `WriteTileMap`). A map is at most
  `maps.MaxTileMapSide` tiles a side, 1024, in a file and out of one: reading checks the
  width and height against that and against the bytes that follow before it makes a map of
  that size, so a file that is not a map is an error and never a panic, and writing refuses
  a map that could not be read back.
- **Tiles are named by row and then column**, and a point by x and then y, so the tile at
  `(row, col)` has its top left corner at `(col, row)` times the size of a tile. Going
  between the two is `maps/tile.go` ([layering.md](../reference/layering.md)).
- **A wall or door between two tiles is recorded on both**: a bit for the side on one, and
  the bit for the facing side on the other. `TileSides` (`maps/edits.go`) is the one
  description of which bits those are, and edits go through it to keep the two in step. A
  wall of the hull has floor on one side only and is recorded there.
- **An edge is named by one tile**: it is the south or the east edge of a tile
  (`maps.EdgeRef`, `TileMap.SetEdge`). That tile need not be floor or on the map. The hull
  wall on the north of a tile in the top row is the south edge of a tile in row -1, and
  `TileAt` rounds down, not toward zero, so that a point above or left of the map is in
  such a tile.
- A read of a tile off the map is zero and a write to one is dropped, so an edit beside
  the rim of the map need not check for it.
- The low bits are the floor, the walls and doors on each side, and the walls of fixtures.
  The bits for the outer faces of walls, their corners, and the ends of interior walls are
  only for drawing: `WithAestheticBits` works them out for a copy and they are never
  stored. Bits 48 and up hold which fixture has its top left corner on the tile, as a
  number and not a bit apiece.
- A fixture puts a wall of its own on each of its sides that faces floor. `CanStep` counts
  those and `HasBarrier` does not: **a fixture stops a body and not the air**
  ([rooms.md](./rooms.md)).
- The file is a run of varints: the width, the height, the size of a tile, the word of
  every tile, a column at a time, and then its sections, if it has any
  ([below](#items-on-a-map)). The size of a tile is written because it always
  was. It is fixed at `constants.TileSize`, and a file with another is refused
  (`maps.ErrTileSize`): the mesh, the bodies, and the art are built for the one size.
  Nothing else says which version of the format a file is.

## Items on a map

`internal/game/maps/items.go` and `internal/game/maps/saved_map.go`.

- **An item is something that is on a map when a game on it starts, placed on a tile and
  not part of the tile map**: a charge that lies there (`maps.ItemCharge`), or a sample case, a badge, a keycard, a crate, a suit, or a canister (`ItemCase`, `ItemBadge`, `ItemKeycard`, `ItemCrate`, `ItemSuit`, `ItemCanister`, each an object on the floor, in the order placed), where the
  player starts (`ItemPlayer`), where a rover is parked (`ItemRover`), or an npc
  (`ItemNpc`), or an infected npc (`ItemPatient`, an `npc.Spawn` with `Infected` set), or a robot (`ItemRobot`), or the mark of an air lock (`ItemAirLock`), which stands for no body and marks the room it is in
  ([rooms.md](./rooms.md#air-locks)), or the switch of a doorway (`ItemSwitch`, paired by `Populate` with the doorway nearest it, [rooms.md](./rooms.md#air-locks)), or the surface (`ItemSurface`, which `level.Edited` lists in `Level.Outdoors`, [rooms.md](./rooms.md#the-surface)), or a receiving locker, a rack of suits, a terminal, or an alarm (`ItemLocker`, `ItemRack`, `ItemTerminal`, `ItemAlarm`, which `level.Edited` lists in `Level.Lockers`, `Level.Racks`, `Level.Terminals`, and `Level.Alarms`, and `Populate` makes with `AddLocker`, `AddRack` (and hangs a suit on each rack), `AddTerminal`, and `AddAlarm`: set pieces, each a record on the `World` that is worked at, [interaction.md](./interaction.md)), or one end of a vent (`ItemVent`), which is joined to its other end (below). `level.Edited` makes a vent of each
  join, and `Populate` tells of an end that is joined to none (`Level.LooseVents`).
  It is in the middle of its tile. `maps.Items` holds them in the order they
  were placed, at most one to a tile, and at most one player
  (`ItemKind.Single`). `level.Edited` makes what each stands for, in that order.
- **An item of a kind that links is joined to another of its kind** (`ItemKind.Links`, today
  the ends of a vent). An `Item` holds the tile of the other (`Link`, with `Linked` set), and
  `Items` keeps the two ends agreeing: `Join` makes the join, `Remove` leaves the end it was
  joined to loose, `Place` puts an item back joined to what it was joined to if that is still
  loose, and `Shift` moves both. `Items.On` leaves loose an end whose other end is not on
  floor. The editor joins a new end to the first end that is loose, so ends placed one after
  the other are joined in pairs ([editor.md](./editor.md)).
- **An item is on floor that no fixture covers** (`TileMap.CanHoldItem`), and the editor
  keeps it so: it places none anywhere else, takes no floor from under one, and puts no
  bench over one ([editor.md](./editor.md)). The tiles themselves say nothing of the
  items, so `Items.On` still leaves out one that is anywhere else, for a file that was
  not saved by the editor. It is what is drawn, saved, and played.
- **The items are an optional section of the saved map.** After the last tile a file has
  any number of sections, each a number that says what it holds and then what it holds. The
  one section is the items (`2`): how many, and then for each, in the order placed, the name
  of its kind (its length, and then the bytes), its row, its column, and the item it is joined
  to (`0` for none, and otherwise the place of that item in the list, from 1). `maps.WriteMap`
  writes it only for a map that has items, so a map without any is the file it was before
  there were sections, and such a file is read as a map with none.
- **A kind is saved by its name, and never by its number** (`ItemKind.Name`,
  `maps.LookupItemKind`). The name of a kind is never changed or reused, and the number
  (the order of the constants) is free to change, so a kind can be added anywhere. A file
  from before names has its items in section `1`, by number: it is read, as the numbers
  were (`legacyKindNames`, which is never edited), with its vents joined in the order they
  came, and the next save writes it in section `2`.
- `maps.ReadMap` reads the tiles and the items, and is what the game and the editor read
  `map.dat` with (`savedmap`). Anything after the tiles that is not a section it knows is
  an error (`maps.ErrMapSection`), as are an item of no kind, one off the map, two on a
  tile, a second player, and a join that the item it names does not hold too: a save would otherwise drop what it did not read. `maps.ReadTileMap` reads the
  tiles alone and nothing after them, which is all the simulator asks of a map.

## Routines

A role may keep a routine (`routine.go`): a loop of steps, each a **stop** (a tile, a name, and how
long to stand at it after arriving) or a **phase**, which holds a routine of its own for a span of
the clock, so that a routine of phases (a day and a night) is a **schedule** and a routine nests as
deep as it is made. A routine has no time of its own: when its last step is done the first is next,
and an npc is never late, since nothing but its own steps moves its cursor, but for the clock, which
only a schedule reads. A routine holds phases or stops and not both.

- **The data.** `World.AddRoutine` gives a role its routine, one for each, and refuses one with no
  steps, a stop on a tile that is not floor, a phase of no time, a stop with a span, or a task at a
  thing that is not on its tile. `level.Level.Routines` places them, and `level.Populate` says of each
  that is refused. A stop is a tile, and the mesh point is found when it is walked to, since a breach
  builds the mesh again. A stop may carry a `Task`: an action at the receiving locker or terminal on
  its tile, which the npc is told (`npc.Tell`) when it gets there. A task **by kind** (`ByKind`) names
  the object that is put in or taken out, so that an npc told to put in with no object named does not
  put in what it picked up last, which for one that carries nothing else is its badge.
- **Where a body is.** `RoutineComponent` is a cursor with an index for each level of nesting,
  outermost first, which wraps round the steps it is of, so that where a body begins
  (`npc.Spawn.StartStep`) can be said before its routine is known: an npc is made before the routines
  of its level are placed, and holds the component, with its role, if its role is not the scientist's.
  `world.Expectation` is the stop that the cursor of a body is at, the stop after it in the same
  loop, and how far the body is from the middle of the stop. It is asked of the body the player holds
  as of an npc, and does not say what is suspicious.
- **The system.** `npc.NewRoutineSystem` is added after the suspicion system and before the npcs move.
  It sends each npc that holds the component to the stop of its step, stands it there for the dwell,
  and moves its cursor on: a step that cannot be taken is tried again and then given up, so that a stop
  no walk reaches does not stall the loop ([navigation.md](./navigation.md)). A schedule
  moves each npc to the phase that the clock is at (`RoutineComponent.FollowClock`), and an npc whose
  phase has changed is begun afresh at the head of the new phase's loop. `Tuning.Routines` holds
  `AtStopRadius` (48 units), `RetryMs` (1 second), `GiveUpMs` (2 minutes), `ResumeMs` (3 seconds), and
  `SettleRetries` (3).
- **Interrupted, and reset.** `InterruptRoutine` holds a routine off for a time and `ResumeRoutine`
  ends it; an order that was not the routine's (a click, a test, the console's `send`) breaks the loop
  until the npc has no target for `ResumeMs`. Either ends in a **reset**: the cursor goes to the head of
  the loop it is in, and not back to the step it left. A suspicion or an alarm that has an npc stop
  does so without the routine knowing. A click orders the infected only (`npc.OrderTo`).
- **An errand is waited out, and the loop goes on from where it was.** An npc sent on an errand
  (`npc.SendOnErrand`, or `npc.TellOnErrand` for work at a thing; the console's `errand`) holds its
  loop (`RoutineComponent.Errand`) until the errand is over, and then begins the step it was at
  afresh, and not the head of the loop ([navigation.md](./navigation.md)).
- **A body the player leaves stands where it was left**, and keeps no routine: the routine
  system leaves every infected npc alone, and only an order moves it ([the controlled
  body](#the-controlled-body)).
- **The body the player holds is not walked** (it is not an npc), but its cursor goes on when the
  player has stood within `AtStopRadius` of the stop of its step for the dwell
  (`routineSystem.followHeld`), so that `Expectation` of it says what a person of its role would be
  doing next, and the player may take a step at their own time. A stop that is work at a thing is
  stood at and not asked to be done.
- **What a player reads of it.** The terminal lists the stops of each role and says which step the held
  body is at ([interaction.md](./interaction.md)); `what` names the role and the step of the scientist
  at the mouse, `routine` says where its loop is, and a scientist is drawn in the color of its role
  ([client.md](./client.md#drawing)). The default level has two freight handlers, who take a sample
  case out of the receiving locker in the concourse, carry it to the hangar, and put it back
  (`level.defaultRoutines`).

## Robots

`internal/game/world/robot.go`, `internal/game/world/npc/create.go` (`CreateRobot`).

- **A robot vacuum is a body that walks by itself and is no scientist.** It is in the robot group
  (`constants.KindRobot`, `World.RobotCollection`) and the npc group, so the movement and routine
  systems walk it as an npc ([navigation.md](./navigation.md)), with `BehaviorReroute`; and it is in
  no scientist group, so it is not infected (`CanInfect`), entered (`CanPossess`), reached by poison,
  suffocated, or counted by [the objective](#the-objective), wrecked or not, and it suspects nothing by
  the suspicion system. It has no inventory, badge, or interaction. **It has health,
  `Tuning.Robot.MaxHealth` (50), which the rover and the blast of a charge take** ([below](#robots)).
- Its body is an octagon of `constants.RobotApothem` (16 units), smaller than a scientist's, so it
  fits wherever the mesh lets a scientist go. **A door opens for it** as for a scientist who is up,
  and does not shut on it, and npcs keep clear of it as of a scientist. Its `CanEnter` keeps it out of
  the chamber of an air lock (`World.IsAirLockRoom`), whose doors it does not work, and a breach is not
  sealed on one (`CanSeal`).
- **A robot cleans room after room** (`npc.NewRobotSystem`, `npc/robot_system.go`, before the routine
  system). With no room it picks the nearest of its section ([below](#robots)) that it has not cleaned in this round,
  measured in a straight line to the nearest tile of it that holds an item (`world.NearestTile`; of
  two as near, the lower id), and that a route of rooms reaches (`Partition.Route`), and is given a
  routine of its own of one stop on that tile ("next room"), which the routine system walks it to.
  **Once it is in the room it plans the sweep** (`world.Sweep`) from where it came in and keeps that
  as its routine (`RoutineComponent.Own`). **The sweep is one snake over the
  tiles of the room** that no fixture covers: down the first lane, over to the next and back up it, and
  so on, the lanes being the columns of a room at least as wide as it is tall and the rows of one
  taller than it is wide, so that the snake steps along the long side. It begins at the corner of the
  room's bounds nearest where the robot is (of two as near, the first of top left, top right, bottom
  left, bottom right), and each lane is gone the other way from the last that had a tile. A stop
  ("sweep", no dwell) is put on every tile of the snake, so the robot is walked from tile to tile and
  does not cut a corner of the snake: a tile under a fixture or of another room is left out, and the
  routine's walk takes it round to the next tile of the lane that is the room's, past a wall across
  the lane too. **It goes through each stop and does not stop at it**: its path is `Through`
  ([navigation.md](./navigation.md)), so it does not slow for a stop and has reached it within
  `Tuning.Robot.PassRadius` (12) of its middle, where an npc slows over 80 units and has arrived
  within 30. **It leaves out a tile it cannot get to now and goes on to the next of the snake**
  (`skipBlocked`), rather than being sent to it again and again: a tile a body stands on at rest (a
  scientist, up or fallen, or another robot, within `AgentRadius` and `RobotApothem` of its middle),
  the tile it has got no nearer to for `Tuning.Robot.SkipStuckMs` (a second), and one its walk ended
  short of. It goes on past as many as are so, and a tile left out is swept the next time the room is.
  A robot that is calm after fleeing is sent on to the tile it was at, which is not left out for it. When it has taken as many steps as the sweep has, the room is cleaned
  (`RobotComponent.Cleaned`); when no room is left the round is over and the next begins. A room it
  has not got into in `Tuning.Robot.TravelGiveUpMs` (a minute) is given up for the round, and one a
  breach merged into another is let go.
- **The robots divide the base into sections, one each** (`world.DivideSections`,
  `world/robot_section.go`). On its first update the robot system gives every robot that has none a
  section (`RobotComponent.Section`, `Sectioned`): the rooms that a robot may enter
  (`World.RobotMayEnter`, any but the chamber of an air lock, whose doors it does not work) and that
  are nearer it by a walk from door to door, as `Partition.Route` measures it, than any other robot.
  It is a search outward from every robot at once over the crossings of the doors; the room a robot
  starts in is its own, and of two robots as near a room it is the one made first, so the same base
  gives the same sections. A robot cleans only the rooms of its section. A room merged by a breach
  keeps the lower id, so it is the section of whichever robot had that room; the section of a wrecked
  robot is not taken up by another and stays unswept.
- **A robot cleans as it goes**: it takes up the dust and poison within `Tuning.Robot.CleanReach` of
  it wherever it is ([motes](#motes)), and stirs none out of its way. It goes to within twelve units of the
  middle of the tile at the end of a lane before it turns, so with its `CleanReach` of 22 a little at
  the wall is left.
- **Being blocked is the npcs' rule**: a body in a lane has it step round and go on
  (`BehaviorReroute`), and a stop that no walk reaches is given up by the routine system
  ([routines](#routines)). The console's `send` breaks its loop as it does an npc's, and it goes on from
  the head of its sweep.
- **A robot is set dressing: always suspicious of the player, and fleeing only the player.** The
  robot system holds its `SuspicionComponent` at `SuspicionMax` whether or not it sees the body the
  player holds, so the ring of a suspicious npc is drawn over it; it never watches, alerts nobody
  (`NpcAlerted`), and spreads nothing, since the suspicion system walks the scientists. What it does is
  flee: the body the player controls, while it is up and the robot sees it within
  `Tuning.Robot.FleeReach` (three tiles; `World.Sees` with eyes all round), makes it flee
  (`RobotComponent.Fleeing`, `world.Fleeing`) until it does not see it within `CalmReach` (five
  tiles). Another infected scientist, a patient among them, is nothing to it.
  The routine system leaves a fleeing robot alone, so the step it was at waits, and the movement
  system takes it away by the way a watcher backs (`backAwayDirection`,
  [navigation.md](./navigation.md)) at `FleeFactor` of a walk (1). Once calm it goes on with its sweep.
- **A robot does not go back and forth between fleeing and calm.** One that gets no further from the
  body for `Tuning.Robot.CorneredMs` (a second and a half, by more than four units) is cornered
  (`RobotComponent.Cornered`): it is calm where it is, and flees that body again only once it has been
  out of `CalmReach` or out of sight. A robot that fled the body in the room it sweeps, and has
  the body there still once calm, leaves the room to it until later in the round, and does not pick a
  room the body is in: a room is swept whole or not at all, and sweeping round a player who stands in
  it would bring it back to the body. One that fled on its way to a room gives that room up for the
  round, since its way there went by the body.
- **A robot can be wrecked.** The rover hurts it as it does a scientist (`roverImpactSystem.touch`), so
  two blows flat out wreck it; the blast of a charge hurts it as it does any body with health
  ([charges](#charges)), so one within about two tiles of the charge is wrecked; and the console's
  `smash` wrecks it at once. Nothing else hurts it, since it is a machine: no air, poison, or infection. A robot with no health
  left is a wreck (`World.Wrecked`): the health system exchanges its body for one named
  `constants.BodyRobotWreck`, of the same octagon, where it was and turned as it was, as it lays a
  fallen scientist down, and announces `EntityDied`. The robot system has a wreck let go of its room,
  its routine, and its flight, and holds its suspicion at nothing, so it shows no ring; the movement
  system lays it to rest as a fallen npc (`layToRest`), npcs keep clear of it as of a fallen body, it
  opens no door, cleans nothing, and is drawn as its wreck ([client.md](./client.md#drawing)). It stays in
  the robot and npc groups. `Revive` stands it up again. It is no host whether wrecked or not, so the
  objective is the same.

## The clock

`World.Clock` is the game milliseconds the update systems have been told, added up from the start
of the world (`clock.go`). It is the one time that systems share, and the only one that a result
may depend on: there is no wall clock in the world. It counts less while the game hands the systems
less time, as the radial menu does ([interaction.md](./interaction.md)). The console's `clock`
says it, and with cheats sets it (`World.SetClock`).

## Scenes

A **scene** (`world.Scene`, `scene.go`) is a script written in Go as plain data, as a routine
is: a type, a trigger, a cast, and steps. A world plays the scenes it is given
(`World.AddScene`). A level carries its scenes (`Level.Scenes`; the default level's are in
`level/default_scenes.go`, and an edited map has none), and `level.Populate` gives them to the world
only when `Level.PlayScenes` is set, which only a new game from the main menu does
([client.md](./client.md#menus-and-screens)); the simulator and tests play none unless they add one. The scene system
(`internal/game/world/scene`) starts a scene when its trigger comes (`OnNewGame`, the first update
of a world given it before; `OnSceneEnded`, the update after the scene it follows ends;
`OnRoomEntered`, below), and casts it: each member, in the order of the cast, is the body the player
holds (`CastPlayer`), the scientist with a title or a full name (`CastTitle`, `CastIdentity`), the
nearest scientist of a role to a member cast before it or to a tile (`CastNearestOfRole`), or what
the trigger brought: the body that tripped it (`CastTriggerBody`) and the tile it is about
(`CastTriggerTile`, a place a step may name as `At` but not as `Who`). It casts in the order of the
collections, so two worlds built alike cast alike. A scene whose cast cannot be filled (a member is
not there, has fallen, or is in another running scene) does not start. A `Once` scene plays once; one
that is not waits `CooldownMs` after it ends before its trigger is heard again, and a trigger that
comes while it runs or waits is let go.

Its steps are given to the world one after another, as orders it already carries out: a line
(`DoSay`, `DoPrompt`) is kept in `World.SceneLines` for its `Ms`; an errand, work, or a face
(`DoErrand`, `DoWork`, `DoFace`) is an errand of [navigation.md](./navigation.md) (`SendOnErrand`,
`TellOnErrand`, `FaceOnErrand`); a hold is `InterruptRoutine`; and a cutscene's camera step is kept in
`World.SceneCamera` for the client, and the world does not act on it. A step that waits (`Wait`)
holds the scene until its line has been shown, its errand is over, or its `Ms` has passed; one that
does not is given and the next follows in the same update. A `DoWait` with `Until` holds until a deed
of the player that happens after it is given: `UntilInfects`, the player's body begins an infection
(`InfectionStarted`), or `UntilPossesses`, the player switches bodies (`EntityPossessed`). A line's
text may name a member of the cast by first name (`{zero.first}`). A member that falls, is infected after it
was cast, takes a reaction, or answers an alarm ends the scene where it is (`SceneEnded` with
`Broken`), and what it told its cast is kept: the world goes on. A scene is announced as it starts,
steps, ends, and shows a line ([events-and-topics.md](../reference/events-and-topics.md)).

**A cutscene waits for calm.** At most one cutscene runs at a time, and one whose trigger has come
is pending until the first update in which `World.Calm()` holds: no npc is watching the body the
player holds, no alarm is raised, and no room is losing air (no burst of air is under way). Beats and
prompts do not wait, and run beside it and each other, but no body is in two scenes.
**The room trigger.** A scene armed with `OnRoomEntered` is watched each update
(`SceneState.Rooms`; a world with none armed does no room work, and a `Once` scene is no longer
watched once it has started): its trigger's body (the player's by default, or the scientist of a
title or an identity) has entered when it is in the room of the trigger's tile and was not in the
update before. The room is looked up afresh each update (`Rooms.At`, `Rooms.AtPoint`), so a breach that
joins or splits the rooms is followed. A body that was first looked at inside the room, or that the
player switched into there, has not entered it. A cutscene so triggered starts only if the body is
still in the room when it does: one whose body left while it waited for calm is dropped.

**What a scene leaves the player** is the client's to enforce, and the world's to say:
`World.SceneAllows` holds for an input (walking, the radial menu, the inventory, the locker panel,
switching bodies) unless a running cutscene takes them all or a running prompt lists the ones it leaves
(`Scene.Allow`; nil leaves all). A beat takes none. A prompt does not slow the world. A line with no `Ms` is held until
its scene ends (`SceneLine.Held`), which is how a prompt stays up until its event.
**A scene can lock the doors.** `DoLockDoors` locks every door that is not locked (`SetDoorLocked`) and
keeps which it locked (`SceneState.LockedDoors`); `DoUnlockDoors` gives back those and no other, so a
door the level locked stays locked. A scene ended by a skip gives them back as well.
**A cutscene, or a prompt marked `Scene.Skippable`, can be skipped** (`World.SkipScene`, which
`World.SceneSkippable` says is possible):
on the next update each of its cast is given the last errand or work of the steps it was not yet given,
so that the world is where the scene would have left it, the scene ends (`SceneEnded` with `Skipped`),
and its lines and its camera go at once. The scenes that follow it trigger as after any end, but for
those whose trigger says `UnlessSkipped`, which do not.
Scene state (`World.Scenes`) is plain values and is not saved.
**The default level's scenes** are the Patient Zero opening (a cutscene on a new game: the camera on
the player's body in the operations hub, a line, then the nearest scientist walks over and speaks to
them by name), the tutorial that follows it (two prompts, one held until the player begins an
infection and the next until they switch bodies, with every door locked from the first until the
second is done, so that the player has few places to go; skipping it from the pause menu ends both
and gives the doors back), and a `Once` beat in the medbay's ward, where the
scientist nearest it greets whoever walks in.

## The update

`internal/game/world/systems/systems.go` adds the systems of the world to a manager, and is
the only place they are listed. The game and the simulator both build their loop with it,
so a system added there runs in both. In order:

1. The clock counts the time the update is handed ([the clock](#the-clock)), so that every system reads the same time.
2. Bodies move, and their collisions are resolved.
3. Health and the rover's blows, which only subscribe here
   ([above](#health-and-death)).
4. The cooldown of every scientist's interaction is counted down
   ([interaction.md](./interaction.md)), so that the **controllers**, which call `Interact`,
   find it counted for the update: whatever decides from outside the world where bodies go. In
   the game these read the keyboard and mouse. The simulator has none. Before them the scenes
   are run ([scenes](#scenes)), so that what a scene leaves the player holds in the update it is
   set, and the npcs walk what a scene told them in the same update.
5. The fuses of armed charges run down, and a charge whose fuse has run out breaches its
   wall and hurts and throws what is about it, so that the doors and npcs of the same update meet the base as it now is.
6. The rover is driven as its driver asked, and carries them.
7. Doors open for the scientists beside them.
8. The controlled body infects the scientist that the player chose, once it has been kept in reach
   long enough ([above](#infecting-a-scientist)).
9. Npcs that see the controlled body run, carry a charge, or infect grow suspicious, and begin or stop
   watching it ([above](#suspicion)). Then each host that the player has left grows strange or falls
   back ([strangeness](#strangeness)).
10. Each robot decides whether it flees, and picks the room it cleans next or plans the sweep of the
    room it has come into ([robots](#robots)). Npcs that keep a routine are sent to the stop of their step, and the body the
    player holds goes on to its next ([routines](#routines)).
11. Npcs plan and steer.
12. Suffocation, once everything has said where each scientist is and who is driving.
13. Decompression, so that the force on a body is worked out from where the update
   leaves it. The next update turns it into velocity.
14. The motes, last: they are carried by the air as decompression left it, and the
    scientists that poison reached are infected ([above](#motes)).
15. A player whose body has fallen is moved into the nearest infected body that is up
    ([the controlled body](#the-controlled-body)), after everything that hurts.
16. The outcome, after everything that infects or hurts: `GameWon` or `GameLost` is announced
    in the update the game ends in, once ([the objective](#the-objective)).

Controllers run after physics and before doors and npcs so that both react in the same
update to what the player did.

- `systems.NewWorld` is a world over a map with the bodies of its walls and every system,
  initialized and with nobody in it. The simulator is built on it, and so are the tests
  that run every system (`internal/game/world/worldtest`).
- A system that the world needs goes in `systems.Add`. One that reads the keyboard is a
  controller and lives in the client.
- **The world has no notion of a player's input.** It offers what a controller calls:
  `SteerBody`, `BrakeBody`, and `Facing` of `world/walking` to move a body, `Damage`,
  `Breach`, `Drop`, `Arm`, `Emit`, and the functions of [interaction.md](./interaction.md).
- Steering blends a body's velocity toward `constants.WalkSpeed` along a direction, and
  physics damps it, so it settles below the speed asked for: a player walking settles at
  two thirds of `WalkSpeed`. A direction longer than one asks for a faster walk.
- Two speeds say that a body is still, for two purposes. Below `constants.RestingSpeed`
  (0.02) it has come to rest, which is what the npcs and the simulator ask. Below
  `world.StandingSpeed` (0.05) it is standing, which is what lets a scientist interact and
  what it is drawn by.

## Doors

`internal/game/world/door.go` and `internal/game/world/door_opener_system.go`.

- **A door has no open state of its own.** An open door is a body with its collisions off,
  which the opener decides again on every update from who is near. Drawing skips a door
  whose collisions are off.
- A door that is not operated (below) opens for any scientist who is up, or robot, whose middle is
  within 50 units of its own (`doorOpeningDistance`). It does not open for the rover, for a scientist who is driving
  it, or for a scientist who has fallen: one lying beside a door would hold it open for
  good.
- **No door shuts on a body that is in it.** An open door stays open while a scientist's
  or a rover's bounds touch its own, standing or fallen, so a body lying across a doorway
  keeps that door open.
- **A doorway that has a switch, or whose doors are air lock doors, is operated**
  (`World.AddSwitch`, `World.AddAirLock`, `DoorComponent.Operated`, which `refreshOperated`
  keeps true after a breach: an air lock door stays one when its air lock is gone, and a door
  that is neither is not operated and not held).
  A switch is placed on a tile and paired with the doorway whose middle is nearest it, within
  six tiles (`SwitchPairingDistance`), and the doors of that doorway open when it is asked to
  (`SetDoorHeld`, `DoorComponent.Held`, for all the doors side by side) and not when someone
  is near them. A locked doorway cannot be asked to open, and one that was locked since stays
  shut. This is how a rover gets through a door, as its driver cannot be at one, and nobody
  opens a door of an air lock by coming near it. A doorway that is an air lock's is asked to open only while its rules allow it, and to shut only while
  nobody is in it ([rooms.md](./rooms.md#air-locks)).
  A rover drives through a doorway of five doors (320 units, for its 219) once its driver has
  opened it from the seat, and a door does not shut on it. A driver reaches a switch from 72 units of
  the rover's body and the rover is 242 long, so one switch is out of reach once the rover is
  clear of the doorway: put a switch on each side to shut it from the far side
  (`systems/rover_door_test.go`). Npcs plan around a doorway of a switch (not of air lock doors)
  while it is not held, as around a locked one, and through it when it is
  ([rooms.md](./rooms.md#locking-a-door)).
- **A rover door is a doorway with a state of its own** (`rover_door.go`, `World.AddRoverDoor`):
  the doors side by side that the rooms, the air, and the mesh see as one doorway, which are
  one `RoverDoor` with a `State` that the door opener steps (`stepRoverDoors`) before it opens or
  shuts the bodies. Its doorway is always operated, so a switch paired with it asks for it to
  open (`SetDoorHeld`), and it is no air lock's and has no rule of one: it opens and shuts whenever it is asked, as a bay
  is on the surface, where it loses no air. Its states are **shut** and **opening**, which are solid (nothing
  passes a door that is partway open, so a rover is never caught by one), **open**, and **closing**, which can be passed. Asked to open, a shut
  door opens after `Tuning.RoverDoor.OpeningMs`; one that is open and is let go of starts to close
  once nobody is in it, and is shut after `ClosingMs` unless a body comes into it (the time
  starts again) or it is asked to open again (it is open at once). An opening door that is
  asked to shut is shut at once. A lock is not asked of the state: a locked door is not asked to open and an open one that is locked shuts when it is let go of and clear.
  Npcs plan through it only while it is open (`shutBySwitch`, with no switch needed). A breach of
  one of its doors makes it **destroyed**: what is left of its doorway is an ordinary doorway, not
  operated, so its switch works nothing. A tile marks it on a map (`ItemRoverDoor`, `Level.RoverDoors`),
  placed beside any door of the doorway, and a doorway of an air lock, one that is a rover door
  already, and a tile with no door on its edges are problems of the level. Tested in `systems/bay_door_test.go`.
- A locked door opens for nobody, and npcs plan around it. One that is locked while someone
  is in it stays open until they are out, by the rule above. Locking is in [rooms.md](./rooms.md).
- **A door of an air lock opens only if its rules say so** ([rooms.md](./rooms.md#air-locks)).
  Once every scientist has been held against the doors, the opener asks `World.MayOpen` for
  each door that is shut and would open, in the order of the doors, and a door of no air lock is
  always allowed. A door that is already open is not asked, so no rule shuts a door. A door
  that opens or shuts is announced once, on `DoorOpened` (with who it opened for) or
  `DoorShut`, and not once for each of its bodies; a door that is refused when it would open for someone sets `DoorComponent.Refused` for as long as it is, and so does an air lock door that the player is at while the rules would not open it. A scientist who asks an air lock door for what it refuses (`Open` while it is grey for the rules, `Close` with someone in the doorway, including when the player lets go on that grey choice) is announced on `DoorRefused` (`World.Interact`).
- **The opener finds the doors near each scientist in a grid of the doors**, and does not
  hold every door against every scientist. It lists the doors that have a body, with where
  each is, and makes the list and the grid again when a door or a body comes or goes. So
  a door's body stays where it was made: the opener does not see one that is moved.

## Decisions

Choices that were made between alternatives, with what each was chosen over and what it
costs. [README.md](../how-to/write-a-document.md#where-a-fact-goes) says what belongs here.

- **The body's inventory is a `SlotStore`, like a locker and a cargo area, and not a list.**
  Chosen over a list of its own beside the stores, which would give the panel, `MoveItem`, and
  the one-place test two ways to read a place, and over giving the store the body's order of
  picking up, which nothing reads. It costs that the order of picking up is not kept, and
  that `Drop` without a choice puts down the object of the last place and not the last picked up.
  The store is unexported on the component and read through methods, so that nothing writes a
  place around the rule.

- **The game is lost when no living scientist is infected, and not when the player's body
  falls.** Chosen over losing with the controlled body, since a player who has died can
  move into another infected body (`Possess` allows a fallen `from`), and the game is
  the fever and not one scientist. It costs that poison still in the air when the
  last infected body falls is not counted, since nothing can be switched to it.
- **Every living scientist is a viable host.** Chosen over working out which can be reached,
  since "viable" has no rule yet. It costs that a scientist sealed away, or in the rover,
  counts against a win.
- **The outcome is counted from the scientists when asked, and announced once by a system
  that latches.** Chosen over keeping it and updating it on each infection and death, which
  every way of being infected or hurt would have to remember to do, and over announcing every
  update it holds, which the client would have to ignore. It costs one pass over the
  scientists on each update, and that a world that goes on after its end says nothing more.
- **The count is of scientists and not of the npc group.** The npc group is the
  scientists who are not the player, so the count shifted by one with each switch of bodies.
- **The game and the simulator list the world's systems in one place** (`systems.Add`),
  with a gap for controllers. Chosen over each building its own loop, so that a system
  added for one runs in the other, in the same order, and the simulator measures the game
  that is played. The cost is that the order is one list for both: the simulator cannot
  leave a system out.
- **`world` is split by concern only where the concern stands without the `World`.** The
  air and walking moved out, because their logic is written against the tile map, the
  rooms, and a body. Health, doors, interaction, and the making of entities stay: what
  each does is a system that embeds the whole `World` or a function that takes it (the
  health system lays a body down with the physics and group managers, a door is found
  through the bodies filed by edge that a breach and the walls share, interaction reads
  three components and the doors). A package for one of them would hold a component and a
  few constants while every function stayed behind, and `world` cannot be imported from
  beneath itself. The cost is that `world` is still the largest package of the game.
- **Dust and poison are one model, in the world, over the whole map.** Chosen over dust that
  stays in the client over the same rules, which is cheaper (only the view is kept) and which
  poison and a vent could not use: whether poison reaches a scientist is a fact of the world
  that the simulator and the tests must see, and it has to be carried by the same air as the
  bodies are, in the same update. The cost is that dust is made and stepped where nobody looks
  (row 1 of [profiling.md](./profiling.md#what-is-expensive-today)).
- **The motes are a field of the `World` and a package beneath it, not embedded as the air
  is**, because what it offers (`Step`, `Emit`, `Remove`, `RemoveWithin`, `Count`) is too general to be
  promoted onto the `World` and every system that embeds it.
- **The seed is an option of `world.New`** (`world.WithSeed`, default `world.DefaultSeed`) and
  not a parameter, so that the many callers of `New` that have no use for it are unchanged.
  The game seeds its world from the shared random source, so that the motes differ between
  games; the simulator seeds a world of its own for each scenario that releases poison.
- **The crew has a source of its own, drawn from the seed of the world and not from the world's
  source of randomness.** The motes draw on the world's source, so a draw there would change every run
  with dust or poison in it; the crew is a function of the seed and the number of people alone.
- **Names are shuffled pairs, drawn as a crew**, so that a crew never repeats a full name, and each
  identity's other fields come from a source of its own place, so that an attribute added later
  reshuffles no name and no look.
- **Patient Zero is a title beside the drawn name**, and not in place of it, so that the first body
  is a person of the crew like the others, and the player reads the name the design document gives
  the first host.
- **A mote of poison infects one scientist and is used up**, chosen over a dose that thins or
  a mote that goes on to infect another, which is more to decide and shows nothing yet. A
  scientist takes one mote, whatever the number in reach.
- **Infected is an empty component that nothing removes**, and `Infect` is the one way to
  set it, so that whatever infects (poison, and what comes after it) goes through the one
  rule about who can be and announces it once.
- **The player is a role that moves between bodies, not a kind of entity.** Chosen over a
  second entity for the player that takes a body over, which would leave health, inventory,
  and position to be copied and the body that is left to be made. The cost is that the
  player's body is also an npc body with a pathfinding component of an npc: the first body is
  given one when it is left, by the movement system, because `world` cannot make it.
- **Only an infected scientist can be switched to, and `Possess` does not ask how far.** A
  switch to anyone would be a second way to infect; and reach is the offer's rule
  (`InteractableInReach`), so that the console's `control` can move the player
  without it. A switch from the wheel of the rover is refused, so that the rover is never
  left with an npc driving it.
- **A dead scientist is laid down by the health system, not by what draws it**, so that
  the body is the same whether or not anything is drawing it. The simulator and the tests
  see the collider the game does.
- **A value that two packages read is defined once, in `internal/constants`**, so that
  they cannot come to disagree, and a value that one package reads stays beside the code
  it tunes. The cost is a package that everything in the game imports, which is why it
  imports nothing.
- **The size of a tile is fixed.** The mesh's inset, the bodies, and the art are built for
  one size, so a map saved with another is refused and not scaled.
- **An object on the floor has a body that collides, and a carried object has none.** The
  engine has no collision categories, so the other choice was a body that collides with
  nothing, which a burst of air would carry through a wall. The cost is that a scientist who
  walks into an object pushes it along.
- **`Choices` is told which scientist is asking** ([interaction.md](./interaction.md)),
  since whether `Take` can be done depends on the room in that scientist's inventory, and
  nothing else an object offers depends on who asked.
- **A charge is set off by arming it from the radial menu, which starts a fuse that cannot
  be taken back.** Chosen over a key that sets off every charge the player has set down, and
  over a charge that goes off at once with the player in reach: it is all in the world, so
  it is tested without a window, and it needs no key.
- **An explosion breaches the one wall or door nearest the charge, and hurts and throws what
  it can see within a radius.** Chosen over one that breaches only, where a charge that was not
  by a wall was spent for nothing, and over breaching every edge within a tile. The blast is
  stopped by what stops a look, so a wall is cover, and a charge it reaches is armed with a short
  fuse rather than set off at once, so that a chain is seen and heard charge by charge, and one
  blast does not run through the others in the same call. Other objects are thrown and not
  destroyed, since the badges, keycards, and suits on the floor may be what an objective needs.
- **`Detonate` sets off a charge whether or not it is armed.** The fuse is the charge
  system's, and whatever else comes to set a charge off calls the same function.
- **Infecting is a choice from the radial menu, and takes the time the updates are told.** Chosen
  over infection by being near, which infected whoever the player stood beside, whether or not
  they meant to, and over a key of its own, since the menu is where every other thing worked at is
  and a choice is one more place on it. It costs that a scientist beside a door or a locker can
  shadow it, as the nearest thing in reach is what the menu opens on; and a target that changes loses its time,
  so two scientists at nearly the same distance can keep each other from being infected.
- **What is between two bodies is the static bodies the body index finds along the line.**
  Chosen over asking the tile map or the rooms, since a door that is shut and a fixture are
  bodies and a tile is not: a wall, a shut door, and a fixture stop it, a scientist, a fallen
  one, and a thing on the floor do not.
- **A saved map holds an item's kind by name, and a join by the place of the other item.**
  Chosen over the number of the kind, which a kind added anywhere but the end would change
  under every old map, and over joining ends by the order they were placed, which pairs a
  different two when an end is taken away. Names are never changed, and a file from before
  them is read through a table that is never edited. It costs a file a few bytes more for
  each item, a file from before names that a game of an older release cannot read once it is
  saved again, and a kind that must keep its name for good.
- **The numbers that tune the world are one value that it is handed when it is made.**
  Chosen over package variables that a file or the console set, which two worlds in one
  process would share and the simulator could not make the same twice, and over constants,
  which each change needs the code edited and the game started again for. The windowed game
  may change the numbers of its world as it runs (it is not run twice); a run that has to be
  the same twice is given its numbers by `world.WithTuning` and keeps them. It costs that a
  number is read through a pointer on each use, and that a group of numbers is moved onto
  the struct by hand. A group is defined beside the package that reads it, except where that
  package imports `world` (the npcs'), which `internal/game/world/npc_tuning.go` holds, and a
  number that is worked out of a size, or only keeps a division off zero, stays a constant.
- **The state of a suit is on the object, and a rack is a locker.** A suit is an
  `ObjectComponent` with `Worn` and `Sealed`, found by asking the inventory as `RoleOf` and
  `HasKeycard` do, chosen over a component on the scientist, which would be a second place the
  object and the body must agree on when a suit is looted, dropped, or hung up. It costs a scan
  of an inventory of at most four on each read. The rack is a `Locker` whose store takes one kind
  (`NewKindStore`), chosen over a set piece of its own, so that its ring, its panel, its drag,
  and its places are the locker's and a suit is in exactly one place. It costs that a rack has
  no `Put on` of its own: the suit is taken down and worked from the inventory. **Whether a body
  breathes room air is asked in the three systems that care** (suffocation, poison, and
  infecting) **and not in `CanInfect`**, which is the one rule of who may be
  infected, that the console's `infect` and tests use. **An npc does nothing about a suit**: it
  does not put one on, avoid a sealed body, or notice one, and it is made to wear one by
  `npc.Spawn` or the console.
- **A routine is a cycle with a cursor, and not a function of the clock.** An npc takes its next step
  when it is possible, and nothing is late: a routine that said where a body should be at a time would
  make a body that was pushed off its stop late for the rest of the loop, and a held body something to
  be late for. Chosen over a time-of-day schedule, which a game with no hour in it has no use for. The
  clock is kept for the one thing that is shared, the phase of a schedule, so that a crowd changes
  phase together. It costs that "where should this person be" has an answer only as the step they are
  at, which for the body the player holds is the step they have stood at the stop of.
- **A routine is data of a role, and the cursor is on the body.** What an npc holds is where it is in
  the loop, and the routine is found by role, so that the terminal's "where does this role go" cannot
  disagree with what the npcs of that role do. Chosen over a routine on each npc. A body may keep a routine of its own
  (`Own`, a robot's sweep), found before that of its role, so that what a body does by itself is
  a change of data. **An infected npc keeps no human's routine**: it is the fever's, which the click
  orders, and it stands where it is with no order.
- **The held body's cursor goes on by standing at the stop, not by doing the step.** The routine
  system cannot know that the player did the work of a stop, and reading every action would tie it to
  the interaction system. Standing at the stop for the dwell is what a person watching would see; a
  feature that wants the work read (suspicion's out-of-role) can ask for it.
- **A task by kind is walked to, then asked of.** A step that is work at a locker goes to the locker
  whether or not there is anything to take, so that a body with nothing to do there still goes, and the
  refusal is the answer at the place. Chosen over refusing with no walk, which kept a handler with no
  case at one stop for good.

- **Suspicion is held by the observer, of whoever is controlled, and not by a body.** Chosen over a
  number on the body, which would go with it through a switch and show the player's trick of becoming
  another body as a body that is suspected, and over a level for each pair of observer and subject,
  which costs memory in the square of the crowd. It costs that a body the player leaves behind is
  suspected by nobody, and that the only subject is the controlled body, so the cost is one look for
  each observer.
- **Suspicion is integers in the order of the collection, with no random source.** A float summed
  from rates over a variable step is not the same at 8 ms and at 16 ms, and a thousandth of a point
  per millisecond is.
- **The first answer of an npc is to stop and watch.** Chosen over running, calling out, or fighting
  on a first sighting, which would punish being seen before the player has learned what is seen, and
  over refusing the player anything: the levels fall on their own, so stealth and force both stay
  ways to play. A watcher backs out of reach of the body, so being watched costs the fever the
  infection of that npc unless it is cornered.
- **The cost of being watched is in the npc's movement, not in `CanStartInfection`.** A refusal to
  begin would tell the player no and say nothing about the world; a watcher that steps back is a fact
  they can see and play around, and the rule that lets a target go when it leaves reach is the one
  that already exists.
- **Anyone kept within reach for `Tuning.Body.InfectionMs` is infected, suspicious or not.** There is
  no refusal and no slower infection for a watcher, so one cornered is infected as fast as a calm
  npc, and a player who means to take one that will not come near has to hold it there.
- **A watcher backs at a fraction of a walk, `BackAwayFactor`, and not at a speed.** The physics
  damps a body steered along a direction, so it settles below the speed it is steered at; a fraction
  of the walk says "slower than the player" whatever the damping is. A body that walks at a watcher
  gains on it, and one that runs is seen to.
- **A watcher weighs a fan of ways to back and is cornered only at the end of a dead end.** Straight
  away pinned it against a wall or in a corner it could have stepped out of.
- **A watcher backs through an open doorway.** A velocity cannot keep it in its room, and it is kept
  as good: a player can drive a watcher into an air lock.
- **Humans learn that a body is infected by seeing it infect, not by its tint.** The green is for the
  player to read the world.
- **Spread replaces the fall, and a sighting comes before a spread.** With the fall applied beside
  spread, a spread slower than `FallPerSecond` would do nothing, and the number would not mean what it
  says.
- **A signal is a test of the subject alone**, worked out once for the update, so that the look
  through the walls is made only when one is shown. A signal that needs the observer (a body out of
  place for what one npc knows) would be a second kind of row.
- **Out of place is read from the badge, the clock, and the room, not from the body's cursor.** An npc
  knows the role a badge names and where that role goes at this time, and does not know where the
  body is in its own loop. Chosen over a body away from the stop of its own step, which would make a
  handler between two stops suspect and could not be read from outside. It costs that a body is in
  place anywhere in a room of any stop of the loop, and that a routine whose stops do not name the
  rooms walked through between them makes those rooms out of place for its role.
- **A wary npc reacts only to what it saw itself.** Spread raises the npcs near a watcher past
  `WaryAt`, and an npc made wary by spread that ran for the alarm would answer one sighting with a
  crowd of runners, and would report what it did not see. It costs that a crowd that saw a watcher
  and not the body does nothing about it but look around.
- **The nearest alarm is the shortest walk, not the nearest in a line.** An alarm behind a wall is as
  far as the way round it. It costs a plan to each alarm when an npc reacts, which is once for each
  time an npc is roused from calm.
- **An answer raises suspicion by priming and not by a rate.** An answerer is held at `AnswerAt`
  while it answers, so it sees more and watches sooner, and it gains nothing of its own: an alarm says
  that something is wrong, not what or who. Its cause is `CauseAlarm`, not `CauseNone`, so that
  `NpcWary` says why, and `reportable` refuses it, so that answering never chains into another raise.
- **Hearing the siren changes nobody else's suspicion.** Every npc within its thirty tiles growing
  wary at every alarm would make the alarm the strongest signal there is and turn a false alarm into a
  wary base.
- **One npc answers a raised alarm, the nearest by walk within `Tuning.Answer.Reach`.** More than one
  would bring a crowd to every alarm, which is a response of its own (reinforcements). The shortest
  walk for the reason of the nearest alarm. It costs a plan for each scientist in reach once for each
  raise, and nothing in an update otherwise.
- **The answerer goes to the alarm, not to where the raiser saw the body.** A wary npc keeps no place
  of what it saw, and an alarm that told where the body was would be the start of npcs knowing who is
  infected.
- **An answerer that sees nothing clears the alarm**, which is how an alarm calms. Without it a raised
  alarm rings until the console resets it, and the base has a siren it ignores. It costs that a player
  who hides through the look silences the alarm, which is the reward for hiding; a player's own raise
  is answered as any other, and so draws an answerer off as a decoy.
- **The walk to the nearest alarm passes over a raised one.** Raising a raised alarm does nothing, and
  it is answered already: an npc that walked to one would spend its walk for nothing. With every alarm
  in reach raised, a wary npc has none to walk to, as in a base with no alarm.
- **A robot is an npc and not a scientist.** The npc group is what the movement and routine systems
  walk, so a robot is steered, kept clear of, and re-routed as an npc is, with nothing copied; the
  scientist group is what is infected, entered, counted, hurt, and suspicious, which a robot is not.
  Chosen over a system of its own that walks it, which would be a second pathfinding, and over a
  scientist with a flag, which every rule of the scientists would have to ask. It costs that what
  walks the npc group (the console's `send`, the npc badges, the ring of suspicion) meets robots too.
- **A robot cleans by keeping a routine of its own.** The sweep of a room is data, a routine of stops
  given as `RoutineComponent.Own`, so the routine system sends, retries, and gives
  up its stops, and the movement system re-routes it when it is blocked. What is the robot's own is
  only the plan of the sweep, the choice of the next room, and that its path goes through its stops
  (`PathfindingComponent.Through`).
- **The sweep is a snake over the tiles, lane after lane, with a stop on every tile that is gone
  through.** The owner found the order of the sweep odd (2026-12-11), which took the run whose end was
  nearest the last next and so jumped between runs, and asked for a boustrophedon over the tiles of the
  room (down a column, over, and up the next), drawn dot by dot. A stop only at the ends of a stretch
  was tried first, so that the robot would not slow at each tile; the walk between the ends of two
  lanes is planned as any walk is, pulled taut on the mesh, and with the early arrival of an npc it cut
  the corners of the snake (the owner, 2026-12-11). So every tile is a stop, and the robot goes through
  each (`Through`) rather than the plan of a walk being changed for it: the paths of the npcs are as
  they were. The lanes
  go across the short side, as in the owner's picture of a wide room swept down its columns. It costs
  that a lane broken by a fixture or a wall is walked round to its next tile, wherever that is, and
  more turns in a long room than lanes along its length would take.
- **A robot's suspicion is held at the most there is, and what it does with it is flee the player.**
  A robot is set dressing (the owner, 2026-12-11): it suspects the body the player controls and no
  other, so it flees that body and not the patients or the hosts the player has made, which kept the
  robot of the hub cornered by the patient that starts there. A robot that watched would stand in reach
  of the fever. It shows the ring, and it raises no alarm and spreads no suspicion, since the
  suspicion system walks the scientists.
- **A robot that cannot get away is calm, and does not go back where it fled from.** The owner found
  the robot "always fleeing" (2026-12-11): in the hub, where the player starts, its sweep sent it back
  toward the player as soon as it was calm, so it went between a stop and the edge of its calm for as
  long as the player stood there (38% of a minute with the player still), and one in a corner of a
  room smaller than its calm reach fled for good. Chosen over smaller reaches, which narrow the
  circle and not the back and forth, and over a robot that leaves the room whenever it flees, which
  would never sweep the room the player works in. It costs that the part of a room near a player
  who stays is not swept in that round, and that a cornered robot stands near the player.
- **A wrecked robot is a fallen npc with a body of its own.** Its health is a `HealthComponent`, so
  `Fallen` is true of a wreck and every rule that leaves a fallen body alone (the routine, the movement,
  the doors, the ring, the overlay) leaves it alone with nothing added; the health system exchanges its
  body as it does a scientist's. Chosen over taking the wreck out of the robot and npc groups, which
  would leave it undrawn and walked into as nothing, and over a body that collides with nothing, which
  npcs and the air would walk and blow through. It costs that a wreck is in the way where a fallen
  scientist would be, a little smaller, and that what asks `Fallen` of an npc meets wrecks too.
- **Each robot has a section of the base, decided once.** The owner chose sections, one per robot,
  decided when the base is built, over robots that share every room, which sent both to the same
  rooms (2026-12-11). They are found by the nearest robot by walk, over the graph of rooms, rather
  than by tiles, since a robot cleans a room whole. They are decided on the first update rather than
  in `CreateRobot`, so that every robot of the level is made first. A wrecked robot's section is left
  unswept rather than divided again among the others, which is the simpler of the two.
- **A robot cleans in the motes system, after the step, and stirs nothing.** Chosen over the robot
  system, which runs before the motes are moved, so a mote stepped into its reach would be left for
  an update; and over taking up only while it sweeps, since a vacuum cleans wherever it goes (the
  owner, 2026-12-11). A robot that stirred the motes as a body does pushed what lay before it out of
  its reach, so it is left out of the bodies that stir them. It costs one search of the grid for each
  robot in an update, over the few tiles its reach touches.
- **`q` cycles through the hosts in the order of their ids, and there is no list to choose
  from.** Two bodies are played before anything more is wanted, and with two a cycle is a toggle.
  Chosen over a key for each host and a click on a host, which are for a larger group.
- **Strangeness is a number apart from suspicion, and attention to it is measured from the
  held body.** The world runs without a window, so "in the player's view" is what the held body sees
  (`World.Sees`), and the camera follows the held body, so the two are near enough. It costs that a
  host the camera shows but the held body does not see is not attended to.
- **Play stats are counted in the world layer** (`world/playstats`), and sent from the client and
  `updates`, so the simulator and the world's tests take exactly the samples a game sends, and the
  network stays in the one layer that knows the server. A sample holds counts and no position,
  entity, or name. `suspicion_mean` is rounded down to whole points, as `Suspicion` gives them,
  and `deaths` counts every `EntityDeathEvent`, robots included, since the event is what is
  counted and not a kind of body. A feature that adds an event worth counting adds it to
  `Sample` and to the server's `statsSample` (which refuses a field it does not know) together.
