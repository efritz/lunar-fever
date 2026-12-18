# Interactions and the radial menu

**Kind:** explanation

What the player can work at, and the menu they choose what to do from. Read this before
adding something to work at or an action, or changing how the menu is opened, drawn, or
slows the game.

## In the world

`internal/game/world/interactable.go` and `interaction_component.go` beside it decide
everything that does not need a window, so it is tested without one:

- An `Interactable` is something of the base that a scientist can work at: where its middle
  is and what it is (`Kind`), a doorway, the switch of an operated doorway, a receiving locker, a terminal, an alarm, the rover, the hole a breach has left, an
  object lying on the floor, a fallen scientist who has something on them, an infected
  scientist the player can take control of, or a scientist who is not infected, whom the player's
  body can infect. `Same` says whether two are the same
  thing: the rover moves, so its `Position` is only where it was when it was found. It names
  its thing by its kind and one value: an `Entity`, an `Edge`, or a `Tile` (a switch's, a
  locker's, a terminal's, or an alarm's).
- **A kind is an entry of the table `interactableKinds`**: how one is found in reach of a point,
  what it offers, and what each action does. `InteractableInReach`, `AppendChoices`, and
  `Interact` loop over it. Its order is the order of ties.
- `InteractableFor(ctx, scientist)` is the nearest one within `Tuning.Body.InteractionReach` (72 units)
  of a scientist who is free to interact (`CanInteract`: alive, slower than
  `StandingSpeed`, and over the last time). `InteractableInReach` is the same from a point.
  The reach is measured to the nearest part of a door, of the rover's collider, or of the
  edge a hole is on, and not to a middle. Of two doors as near as each other the one made
  first is taken, and of two kinds of thing it is a door, then a switch, then a receiving locker, then a terminal, then an alarm, then a hole, then an object,
  then a fallen scientist, then the rover, then an infected scientist, then a scientist who is not
  infected, which are found only where nearer than the rest. An object is measured to its body, and one
  that is carried has none. A fallen scientist is measured to the body lying down, and
  one with nothing on them is nothing to work at. An infected scientist is one that is alive
  and is not the player's own body ([world.md](./world.md#the-controlled-body)). A scientist who
  is not infected is one that is alive and not the player's body, and **is offered to the body the player
  controls and to no other asker** (`interactableInReach` with its flag, `InteractableInReachOf`): to an
  npc it would be itself, and every npc beside it.
- **A scientist who is driving the rover has the rover in reach and nothing else**
  (`InteractableInReachOf`), however fast it rolls: the driver's body is carried at rest.
- Only an entity with an `InteractionComponent` can interact, and every scientist has one,
  the player's body and an npc alike (`npc.Create` gives it). It stays with its body when the
  player switches, and the cooldown of the body entered is cleared. An npc is drawn reaching
  only in the update after it has done something (`world.Interact`).
- **What is worked at is named** (`world.NameOf`): *Rover*, *Crate* (an object is named for its kind),
  *Rover door*, *Rover door switch*, *Air lock door*, *Door*, *Door switch*, *Receiving locker*, *Terminal*, *Alarm*,
  *Hole in the wall*, *Fallen scientist*, *Infected scientist*, *Scientist*. While the key waits to be pressed the name is
  drawn over the thing, with a line to it from the player (`drawTarget`), and the open menu has the name over its
  ring, so that where a rover, its crate, and the switch of its door are all in reach it is clear which one
  the menu is for. Those names, and the reason a grey choice gives under the ring, are drawn on a
  dark plate (`render/world_label.go`), since pale text on the light floor alone cannot be read.
- **The rules of the menu.** What the player is shown is `MenuChoices`, and it is built from three
  things, so that the menu shows what is relevant and nothing else:
  1. **A total order of actions** (`actionOrder`), one for every thing there is, so that an action
     is in the same place among the others wherever it is offered, and actions that go together
     (taking and giving, putting a suit on and taking it off, its visor) are side by side. An action
     that is missing from it is last, and a test holds that every action is in it.
  2. **Whether an action can be done now** (`Choice.Enabled`), decided by the thing and the one who
     asks.
  3. **Whether it is always shown** (`alwaysShown`), which is decided by what the thing is and never
     by whether the action works now: an action is always shown where its being grey is something
     to read (an air lock door's `Open`, `Pressurize`, or `Depressurize`, which shows the air; a charge's
     `Arm`, grey when it is armed), where it is what the thing is for (a switch's two, a locker's
     `Open`, a terminal's `Look up`, an alarm's `Raise alarm`, a breach's `Seal`, `Loot`, `Take control`, a rover's `Enter` or, for its driver,
     `Exit`, an object's `Take`, a crate's `Load`), for `Put down`, which is grey while the object
     is worn or otherwise active, and for the visor of a suit that is worn: `Seal helmet` while it is
     up and `Open helmet` while it is down, grey where it cannot be done (no air to seal on), and for the canister of a suit: `Remove canister` while one is fitted and `Install canister` while none is, grey with the helmet shut or with no canister carried.
  The menu is the choices that are enabled or always shown, in that order, and the wedges close up
  into equal ones: there is no gap where one is missing. A state with two ends (a suit on or off, its
  visor up or down, a door locked or not) is two actions side by side in the order of which one is
  enabled at a time, so it takes one place and reads as a toggle. **A thing that offers nothing now has
  an empty menu, which says *Nothing to do* where the wedges would be.** What `Interact` accepts is
  every choice that is enabled, shown or not, so a wedge that is not shown is not a way to do it.
  **A grey wedge that is pointed at says why**, where the reason is clear (`world.Why`, drawn under the
  ring): *Inventory full*, *Armed already*, *The other door is open*, *This door is open*, *The door is
  locked*, *The air is still changing*, *A door of the air lock is gone*, *It is still moving*, *No room beside
  it*, *Take it off first*, *Open the helmet first*, and the like. It is empty where there is none, and for a
  choice that can be made.
  A thing never shows what does not apply to it (`Arm` at a case, `Load` at anything but a crate), and
  never gets a wedge to say so.
- `Choices(ctx, scientist, target)` is every action a thing offers, each with whether that
  scientist can do it as things stand, in the order its entry writes them, which is not the order
  of the menu. **How many a thing offers does not change with its state or with who asks** (but for
  what is carried): a door always offers `Lock`, `Unlock`, `Open`, `Close`, then `Override`, and the ones that do not apply
  are disabled. `Open` and `Close` are an air lock door's ([rooms.md](./rooms.md#air-locks)):
  they ask for the doorway to be held open or let go (`SetDoorHeld`), `Open` is disabled while the
  rules of the chamber refuse it, and `Close` while someone is in the doorway, and both are
  disabled for a door that is no air lock door, a door with a switch among them, which is worked
  from its switch. An air lock door whose air lock a breach has ended is one still, and offers
  `Open` and `Close` with no rule of a chamber to refuse them. `Override` is the last place of a door: it is enabled for a scientist who carries a keycard (`world.HasKeycard`) while the door of an air lock is shut and not locked, whatever the rules and the air say, and holds the doorway open without asking them (`world.OverrideDoor`, [rooms.md](./rooms.md#air-locks)); it is grey for everyone else.
  **The third place of a door is the one choice whose action follows the state**: `Open` while the
  air of the chamber is the same as that of the room on the door's side, `Pressurize` while the
  chamber is below it, and `Depressurize` while it is above it ([rooms.md](./rooms.md#the-air-of-the-chamber)).
  `Pressurize` and `Depressurize` are enabled while both doorways are shut, and `Open` as the rules
  allow; the place is grey while the air of either cannot be read. It keeps its place, and
  `Interact` takes the action that the place reads now. A test over the table holds the length of what each kind offers, and not which action is in a place, which may follow the
  state. The rover offers `Enter`, `Exit`, `Open`, `Close`, then `Unload`. `Exit`
  is disabled until the rover has stopped where there is room to stand beside it
  ([world.md](./world.md#the-rover)). `Open` and `Close` work the switch of an operated
  doorway that is within reach of the rover, and are disabled where there is none, or the
  doorway is open (or locked, for `Open`) or shut already. A switch is something to work at
  on foot too, and offers the same two, with its own ring. A hole offers `Seal` alone, so its ring is whole,
  and it is disabled while a body is in the hole
  ([rooms.md](./rooms.md#sealing-a-breach)). An object offers `Take`, `Arm`, then `Load`. `Take` is disabled for a
  scientist whose inventory is full, for a charge that is armed, and for a crate, which is too big, and `Arm` for a charge
  that is armed already and for any object that is no charge (a case, a badge, a keycard), so an armed charge is still something to work at and offers
  nothing that can be done ([world.md](./world.md#charges)). `Load` is enabled for a crate that lies within reach of the hull of a stopped rover with a slot free, and loads it into the nearest such rover (`nearestLoadableRover`), and is disabled for every other object. A rover has its own `Load` too, enabled for the crate on the floor that is nearest its hull within `Tuning.Rover.LoadReach` while it is stopped and has a slot free (`crateToLoad`), so a crate is loaded from the rover's menu as well as its own. `Unload` is enabled for a rover that is stopped, carries a crate, and has a side clear to set it down on, and sets down the crate loaded last, and from the menu the client opens the panel of the cargo instead, so that the player chooses the slot (`UnloadAt`, `InteractAtSlot`); an npc told to `Unload` takes the last. The driver can do it from the seat ([world.md](./world.md#the-rover)). Setting one down is
  not an interaction: nothing is in reach to open the menu on. A fallen scientist offers
  `Loot` alone, which takes as much of what they carried as there is room for, and is
  disabled for a scientist whose inventory is full. An infected scientist offers
  `Take control` alone, which moves the player into them (`world.Possess`), and is disabled
  when the player cannot move (`world.CanPossess`: at the wheel of the rover). A scientist who is
  not infected offers `Infect` alone, which begins to infect them (`world.StartInfection`,
  [world.md](./world.md#infecting-a-scientist)), and is shown grey for a body that cannot
  (`CanStartInfection`: not the body the player holds, not infected, sealed, driving, too far, or
  with something in the way), with the reason from `Why`.
- **An object that is carried is worked at from the inventory** (`InteractableCarried`, `carried.go`),
  which is never found in reach: the client opens its menu on the object in a place of the inventory
  (`world.CarriedInteractable`, at the scientist). Its ring is three places whatever the object:
  the one use it has, which for a suit follows the state (`Put on`, then `Seal helmet`, then `Open
  helmet`; `Use`, grey, for any other), `Take off` (a suit that is worn), and `Put down` (the
  chosen object, and not the last picked up; grey for a suit that is worn, and where there is no
  room, `world.DropObject`). `Interact` asks that the scientist carries the object and not that it is
  in reach.
- **A receiving locker, a rack of suits, a terminal, and an alarm are set pieces**: each is placed as an item on a tile of
  free floor, is not solid, and is a record on the `World` (`locker.go`, `terminal.go`, `alarm.go`), as a
  switch is, and measured to the middle of its tile. **An alarm is a button on a wall**: its tile
  needs a wall on one side (`maps.TileMap.HasWall`; a door is not one), and `AddAlarm` puts the
  button on the first in the order north, south, west, east (`Alarm.Wall`, `Alarm.Button` on the
  face of that wall), and refuses a tile with none. A locker has `Tuning.Fixtures.LockerCapacity` (8) **slots**,
  each holding one object or none, and offers `Open` alone on its ring, one place however many
  slots it has, since a ring keeps its length. The world does nothing for `Open`
  (`ActionOpenLocker`: `Interact` returns false), and the client shows the panel of the slots
  for it. `Put in` and `Take out` are not on the ring, and are checked as the choices of a ring
  are (`lockerWork`, in `interact`). `Put in` takes the object the scientist picked
  up last (as `Drop` does) into the first empty slot, and is disabled for a scientist who
  carries nothing and while every slot is filled; `Take out` gives them what the first filled
  slot holds, and is disabled while the locker is empty and for a scientist with no room. They
  are what an npc is told (`npc.Tell`); **a slot is chosen by
  `world.InteractAtSlot`** (`Put in` of an object the scientist carries into a slot, or `Take
  out` of a slot), which is `Interact` with the same checks and the same cooldown, and
  `StowAt` and `RetrieveFrom` are the checked changes under it (`CanStowAt`,
  `CanRetrieveFrom`). A slot past a lowered `LockerCapacity` that still holds an object can
  be taken out and not filled again. The slots are a `SlotStore` (`slot_store.go`) that takes small
  objects only, as the cargo area of a rover is one that takes large ones. **A rack of suits is a locker** (`Locker.Rack`, placed with `AddRack`, named *Suit rack* by `NameOf`) **whose store takes suits and nothing else** (`NewKindStore`) and has `Tuning.Fixtures.RackCapacity` (4) slots: it has the same ring (`Open`), the same panel, and the same `Put in` and `Take out`, and a suit that is hung on it is taken off, open. A host takes a suit from it into the inventory and puts it on from the menu of the inventory, or does both at the rack: `Put on` (`SuitUpFrom`, with `CanSuitUpFrom`; not on the ring, as `Put in` is not) takes the suit of a slot, or of the first full one for an npc that is told no slot, and puts it on with the helmet open, and the panel's `u` key does it for the selected slot. `Put in` with no slot chosen does nothing for what is carried last if that is not a suit. An object in a slot has no body and is carried, so it is
  in exactly one place (`world.PlacesOf`, [world.md](./world.md#objects)): (`world.LockerSlots` says
  what is in each, `world.LockerHolds` lists the objects in the order of the slots, and the
  console's `what` names them). A player chooses a slot in the panel that `Open` on the ring opens at a locker
  ([client.md](./client.md#drawing)), which calls `InteractAtSlot`. A terminal
  offers `Look up` alone, always possible for a scientist who is up. When the body the player
  holds does it, the terminal shows the roles of the base (`world.RoleListing`: each role, how
  many scientists alive carry a badge that names it, and where it goes) over the window, in the
  corner (`render/terminal_hud_render_system.go`), until the player is out of reach of it
  (`world.TerminalReading`). An npc that looks up changes nothing the player sees. An **alarm**
  offers `Raise alarm` alone, enabled for a scientist who is up while the alarm is not raised:
  `world.RaiseAlarm` sets `Alarm.Raised` and announces `AlarmRaised` once, and it stays raised until
  `world.ResetAlarms` (the console's `alarm reset`) or an answerer that saw nothing clears it
  (`world.ResetAlarm`, one alarm). A raised alarm sounds a siren from its button until it is reset ([audio.md](./audio.md)); the
  nearest npc by walk within reach is sent to it, and a wary npc raises one as a reaction ([world.md](./world.md#suspicion)). A role with a routine goes to the
  names of its stops, and one with none, the scientist's, goes anywhere. The line of the role of the body the player holds says
  which step of its loop it is at and which is next ("you are at stores, and then the bay"): the
  cursor of the held body goes on when the player has stood at the stop of its step for the dwell, and
  it is not asked to do the work of a stop.
- **`Interact(ctx, scientist, target, action)` has a scientist do one, and checks it first**,
  by the same rules for every caller: the scientist is alive, has an `InteractionComponent`
  and is over its cooldown, `target` is in its reach now (`InReachOf`: it is what `InteractableInReachOf` gives,
  or the nearest of its kind within reach, so that a doorway nearer to the scientist does not hide it), and the action is offered and enabled. A refusal does nothing and costs no
  cooldown. Whether the scientist is standing is not asked here but when an interaction
  starts (`InteractableFor`): a player who lets go of the key while walking still does it.
  What is done sets `Interacting` and the cooldown, `Tuning.Body.InteractionCooldownMs`
  (500), except on a body that the action moved the component away from
  (`Take control`, which leaves none to wait out). An npc is told to do one by `npc.Tell`
  ([navigation.md](./navigation.md)): it walks to the thing, stands, and calls `Interact`
  once.

To add something to work at, add an `InteractableKind` and an entry to `interactableKinds`
with how it is found, what it offers, and what its actions do, in the place in the table that
is its place among ties, and a target for it in `TestAKindsRingKeepsItsLength`, which fails
for a kind that has none. To add an action, add an `Action` with a `Label` and handle it in
the entry that offers it; to add a choice to a kind, add it to the entry's `choices` and
`act`, and keep the length of its ring whatever the state.

## The menu

- **What the player could work at is looked for once for each update** (`client.Reach`,
  `internal/game/client/reach.go`, filled by the interaction system and kept on
  `GameContext.Reach`): the target, what it offers, and whether any of it can be done, which
  is when the prompt (the `e` beside the player) is drawn. It is as old as the last update. The
  menu keeps a copy of what it is given.
- `client.InteractionMenu` (`internal/game/client/interaction_menu.go`) is the state of the
  menu, kept on the `GameContext`: whether it is open, what it was opened on, its choices,
  and which the mouse points at. The first choice is at the top of the ring and the rest go
  clockwise (`WedgeAngle`). `WedgeAt` says which wedge an offset from the middle points
  into: only its direction matters, however far out it is, and nearer the middle than
  `InteractionMenuDeadRadius`, or farther than `InteractionMenuCancelRadius` (12 units past the ring), it points at none: **letting go in the middle or off the ring cancels**.
- `controls/interaction_system.go` works it. `e` newly down opens it on
  `InteractableFor` the player. While the key is held the wedge toward the mouse is
  highlighted, and the menu is kept on what it was opened on, where that is now and with
  what it offers now (`InteractionMenu.Follow`): the rover rolls on under an open menu, and
  `Exit` becomes possible when it stops. Letting the key go does the highlighted
  choice, if it is enabled, by calling `world.Interact`, which checks it again and sets what
  the world sets: the player's reach is played (`InteractionComponent.Interacting`, for one
  update) and half a second has to pass before the next (`CooldownTimer`, in milliseconds).
  Letting go on the middle or on a disabled choice does nothing.
- **The time to get over an interaction is counted down by the world**
  (`world.InteractionCooldownSystem`, which `systems.Add` runs before the controllers), for
  every scientist with an `InteractionComponent`, in the simulator as in the game. It also
  clears `Interacting`, so a reach lasts the update after it is made.
- The menu closes without a choice when the player dies, when the player is moved into
  another body (`EntityPossessed`, which the world announces of itself when the body falls), when what it was opened on is no
  longer the nearest thing in reach, and when the game loses the focus to another view.
- While it is open the player stands and faces what it is open on
  (`controls/player_movement_system.go`): the mouse is choosing, and the keys would walk
  them out of reach. A driver's rover is braked for the same reason
  (`controls/rover_movement_system.go`).
- **The world runs `InteractionMenuSlowdown` times slower while the menu is open.**
  `Gameplay.Update` hands the systems a shorter `elapsedMs`. Every system still runs on
  every update, so no key press is missed, and everything in the world is worked out from
  the time it is handed, so nothing else has to know. The camera slows with it. The time
  is divided in whole milliseconds and is never less than one. What is drawn is told the
  time as it passed, so sprites animate at their usual rate.
- `render/interaction_menu_render_system.go` draws it in the world, centered on what it is
  open on, so its size follows the camera's zoom. The sprite batch draws rectangles, so a
  wedge is a fan of them along the radii of the ring, in opaque colors: the slices overlap
  toward the middle, and a color that let the ground through would be darker there.
  `render/interaction_render_system.go` draws the `e` beside the player while there is
  something to open the menu on that offers a choice that can be made, and the menu is not
  already open. A driver sees it once the rover has stopped where they can get out.
- The sizes of the menu are in world units, as it is drawn in the world: nothing points
  nearer the middle than 14, and the ring is from 22 to 72. The outside of the ring and
  `Tuning.Body.InteractionReach` are both 72 and nothing ties them.
- `render/door_render_system.go` draws a locked door in red.
