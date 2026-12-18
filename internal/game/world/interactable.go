package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// InteractableKind is what sort of thing an Interactable is.
type InteractableKind int

const (
	InteractableDoorway InteractableKind = iota
	InteractableRover
	InteractableBreach
	InteractableObject
	InteractableFallen
	InteractableInfected
	InteractableScientist
	InteractableSwitch
	InteractableLocker
	InteractableTerminal

	// InteractableCarried is an object that a scientist carries, which they work at from their
	// inventory (CarriedInteractable). It is never found in reach.
	InteractableCarried

	// InteractableAlarm is an alarm, at which a scientist raises the alarm.
	InteractableAlarm
)

// Interactable is something of the base that a scientist can work at: a doorway, the
// rover, the hole a breach has left, an object lying on the floor, a fallen scientist
// with something on them, an infected scientist that the player could take control of, a
// scientist who is not infected, that the fever could infect, or a switch, a receiving locker, a terminal, or an alarm. It names its thing by its kind and one value: an
// entity, an edge, or a tile.
type Interactable struct {
	Kind InteractableKind

	// Position is the middle of it, where it was when it was found. The rover moves.
	Position math.Vector

	// Entity is the rover, the object, the fallen scientist, or the infected scientist.
	Entity entity.Entity

	// Edge is the first of the doors of a doorway, or the edge of the map that the hole of a
	// breach is on.
	Edge maps.EdgeRef

	// Tile is the tile of a switch, a locker, a terminal, or an alarm.
	Tile maps.Tile
}

// Same returns true if two interactables are the same thing, wherever each was found.
func (i Interactable) Same(other Interactable) bool {
	return i.Kind == other.Kind && i.Entity == other.Entity && i.Edge == other.Edge && i.Tile == other.Tile
}

// Action is something a scientist can do to an Interactable.
type Action int

const (
	ActionLockDoor Action = iota
	ActionUnlockDoor
	ActionEnterRover
	ActionExitRover
	ActionSealBreach
	ActionPickUp
	ActionLoot
	ActionArm
	ActionTakeControl
	ActionInfect
	ActionOpenDoor
	ActionCloseDoor
	ActionPressurizeDoor
	ActionDepressurizeDoor
	ActionStow
	ActionRetrieve
	ActionLookUp
	ActionOverrideDoor
	ActionOpenLocker
	ActionLoad
	ActionUnload
	ActionPutOn
	ActionSealHelmet
	ActionOpenHelmet
	ActionTakeOff
	ActionPutDown
	ActionInstallCanister
	ActionRemoveCanister
	ActionRaiseAlarm
)

// Label returns the word for an action that a player is shown.
func (a Action) Label() string {
	switch a {
	case ActionLockDoor:
		return "Lock"
	case ActionUnlockDoor:
		return "Unlock"
	case ActionEnterRover:
		return "Enter"
	case ActionExitRover:
		return "Exit"
	case ActionSealBreach:
		return "Seal"
	case ActionPickUp:
		return "Take"
	case ActionLoot:
		return "Loot"
	case ActionArm:
		return "Arm"
	case ActionTakeControl:
		return "Take control"
	case ActionInfect:
		return "Infect"
	case ActionOpenDoor:
		return "Open"
	case ActionCloseDoor:
		return "Close"
	case ActionPressurizeDoor:
		return "Pressurize"
	case ActionDepressurizeDoor:
		return "Depressurize"
	case ActionStow:
		return "Put in"
	case ActionRetrieve:
		return "Take out"
	case ActionLookUp:
		return "Look up"
	case ActionRaiseAlarm:
		return "Raise alarm"
	case ActionOverrideDoor:
		return "Override"
	case ActionOpenLocker:
		return "Open"
	case ActionLoad:
		return "Load"
	case ActionUnload:
		return "Unload"
	case ActionPutOn:
		return "Put on"
	case ActionSealHelmet:
		return "Seal helmet"
	case ActionOpenHelmet:
		return "Open helmet"
	case ActionTakeOff:
		return "Take off"
	case ActionPutDown:
		return "Put down"
	case ActionInstallCanister:
		return "Install canister"
	case ActionRemoveCanister:
		return "Remove canister"
	default:
		return ""
	}
}

// Choice is an action that something offers, and whether it can be done as things stand.
// How many a thing offers does not change with its state or with who asks, so that each
// choice is always found in the same place among the others (TestAKindsRingKeepsItsLength).
// What a place holds may follow the state.
type Choice struct {
	Action  Action
	Enabled bool
}

// InteractableFor returns what a scientist could start working at now: what is in its
// reach (InteractableInReachOf), if it is free to interact at all (CanInteract). A driver
// is carried at rest in the rover, and so is free to however fast the rover rolls.
func InteractableFor(ctx *World, scientist entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	interactionComponent, ok := ctx.InteractionComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	healthComponent, ok := ctx.HealthComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	if !CanInteract(physicsComponent, interactionComponent, healthComponent) {
		return Interactable{}, false
	}

	return InteractableInReachOf(ctx, scientist)
}

// InteractableInReachOf returns what is in the reach of a scientist, whether or not it is
// free to interact: the rover, for a scientist who is driving it, and otherwise the nearest
// thing to where it stands.
func InteractableInReachOf(ctx *World, scientist entity.Entity) (Interactable, bool) {
	if rover, ok := Driving(ctx, scientist); ok {
		return roverInteractable(ctx, rover)
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return Interactable{}, false
	}

	// A scientist who is not infected is offered to the body the player controls, which is the one
	// that infects: to any other it would be itself, and every npc beside it
	controlled, _ := ctx.Controlled()
	return interactableInReach(ctx, physicsComponent.Body.Position, scientist == controlled)
}

// InReachOf returns true if a thing is in the reach of a scientist: it is what
// InteractableInReachOf gives, or it is the nearest of its kind within reach, so that a doorway
// that is nearer to where the scientist stands does not hide a locker that it is told to work at.
// A scientist, who is offered to the body the player controls alone, is only what is nearest.
func InReachOf(ctx *World, scientist entity.Entity, target Interactable) bool {
	if nearest, ok := InteractableInReachOf(ctx, scientist); ok && nearest.Same(target) {
		return true
	}

	if target.Kind == InteractableScientist || target.Kind == InteractableInfected || target.Kind == InteractableCarried {
		return false
	}
	if _, driving := Driving(ctx, scientist); driving {
		return false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	entry, ok := interactableEntryOf(target.Kind)
	if !ok {
		return false
	}

	candidate, _, found := entry.find(ctx, physicsComponent.Body.Position, ctx.Tuning.Body.InteractionReach)
	return found && candidate.Same(target)
}

// InteractableOf returns a rover or an object that lies on the floor as something to work at,
// found where it is now: what a script tells an npc to work at when it knows the thing and not
// where it is. The flag is false for anything else, and for an object that is carried.
func InteractableOf(ctx *World, e entity.Entity) (Interactable, bool) {
	if ctx.RoverComponentManager.HasComponent(e) {
		return roverInteractable(ctx, e)
	}

	if ctx.ObjectComponentManager.HasComponent(e) {
		return bodyInteractable(ctx, InteractableObject, e)
	}

	return Interactable{}, false
}

// roverInteractable returns a rover as something to work at.
func roverInteractable(ctx *World, rover entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: InteractableRover, Position: physicsComponent.Body.Position, Entity: rover}, true
}

// bodyInteractable returns an entity with a body as something to work at, found where its
// body is.
func bodyInteractable(ctx *World, kind InteractableKind, e entity.Entity) (Interactable, bool) {
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(e)
	if !ok {
		return Interactable{}, false
	}

	return Interactable{Kind: kind, Position: physicsComponent.Body.Position, Entity: e}, true
}

// interactableEntry is a kind of thing a scientist can work at: how one is found, what it
// offers, and what each of its actions does.
type interactableEntry struct {
	kind InteractableKind

	// find returns the nearest of its kind that is nearer to a point than within, and how far
	// that is. The flag is false if none is.
	find func(ctx *World, from math.Vector, within float32) (Interactable, float32, bool)

	// choices appends what it offers a scientist, in their places on its ring.
	choices func(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice

	// act does an action that choices offered, and returns false if it did nothing.
	act func(ctx *World, scientist entity.Entity, target Interactable, action Action) bool
}

// interactableKinds is the table of kinds, which is only read. Its order is the order of ties:
// of two things as near as each other, the one of the earlier kind is found, as a later kind
// is taken only where it is nearer than all the earlier ones. A switch is found where it is
// nearer than every door, a locker, a terminal, and an alarm after it, and an infected scientist and one who is
// not are the last of them.
var interactableKinds = [...]interactableEntry{
	{kind: InteractableDoorway, find: findDoorway, choices: doorwayChoices, act: actAtDoorway},
	{kind: InteractableSwitch, find: findSwitch, choices: switchChoices, act: actAtSwitch},
	{kind: InteractableLocker, find: findLocker, choices: lockerChoices, act: actAtLocker},
	{kind: InteractableTerminal, find: findTerminal, choices: terminalChoices, act: actAtTerminal},
	{kind: InteractableAlarm, find: findAlarm, choices: alarmChoices, act: actAtAlarm},
	{kind: InteractableBreach, find: findBreach, choices: breachChoices, act: actAtBreach},
	{kind: InteractableObject, find: findObject, choices: objectChoices, act: actAtObject},
	{kind: InteractableFallen, find: findFallen, choices: fallenChoices, act: actAtFallen},
	{kind: InteractableRover, find: findRover, choices: roverChoices, act: actAtRover},
	{kind: InteractableInfected, find: findInfected, choices: infectedChoices, act: actAtInfected},
	{kind: InteractableScientist, find: findScientist, choices: scientistChoices, act: actAtScientist},
	{kind: InteractableCarried, find: findNothing, choices: carriedChoices, act: actAtCarried},
}

// interactableEntryOf returns the entry of a kind.
func interactableEntryOf(kind InteractableKind) (interactableEntry, bool) {
	for i := range interactableKinds {
		if interactableKinds[i].kind == kind {
			return interactableKinds[i], true
		}
	}

	return interactableEntry{}, false
}

// InteractableInReach returns the nearest thing that can be worked at from a point of the
// world. The flag is false if nothing is in reach. Of two things as near as each other it
// is the one of the earlier kind in interactableKinds.
func InteractableInReach(ctx *World, from math.Vector) (Interactable, bool) {
	return interactableInReach(ctx, from, false)
}

// interactableInReach is InteractableInReach, and finds a scientist that could be infected as well
// when it is asked to (the body the player controls asks).
func interactableInReach(ctx *World, from math.Vector, withScientists bool) (Interactable, bool) {
	var nearest Interactable
	nearestDistance, found := ctx.Tuning.Body.InteractionReach, false

	for i := range interactableKinds {
		if interactableKinds[i].kind == InteractableScientist && !withScientists {
			continue
		}

		if candidate, distance, ok := interactableKinds[i].find(ctx, from, nearestDistance); ok {
			nearest, nearestDistance, found = candidate, distance, true
		}
	}

	return nearest, found
}

// findDoorway finds the first of two doors equally near, in the order they were made. The
// doorway is found by its first door, and measured to the nearest of its doors.
func findDoorway(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest maps.EdgeRef
	found := false

	for _, door := range ctx.DoorCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(door)
		if !ok {
			continue
		}

		doorComponent, ok := ctx.DoorComponentManager.GetComponent(door)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = doorComponent.Edge, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	first, _, ok := ctx.doorway(nearest)
	if !ok {
		return Interactable{}, 0, false
	}

	center, _ := ctx.DoorwayCenter(first)
	return Interactable{Kind: InteractableDoorway, Position: center, Edge: first}, within, true
}

// findSwitch finds a switch, measured to the middle of its tile.
func findSwitch(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest Switch
	found := false

	for _, candidate := range ctx.switches {
		if distance := candidate.Position.Sub(from).Len(); distance < within {
			nearest, within, found = candidate, distance, true
		}
	}

	return Interactable{Kind: InteractableSwitch, Position: nearest.Position, Tile: nearest.Tile}, within, found
}

// findBreach finds a breach, measured to the nearest part of its hole.
func findBreach(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest BreachedEdge
	found := false

	for _, breach := range ctx.breaches {
		a, b := breach.Ends()
		if distance := math.PointToSegmentDistance(from, a, b); distance < within {
			nearest, within, found = breach, distance, true
		}
	}

	return Interactable{Kind: InteractableBreach, Position: nearest.Center(), Edge: nearest.EdgeRef}, within, found
}

// findObject finds the first of two objects equally near, in the order they were made. One
// that is carried has no body, and is not there to be found.
func findObject(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest entity.Entity
	found := false

	for _, object := range ctx.ObjectCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = object, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	target, ok := bodyInteractable(ctx, InteractableObject, nearest)
	return target, within, ok
}

// findFallen finds a fallen scientist, which is something to work at for as long as they have
// something on them. The first of two equally near, in the order they were made.
func findFallen(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest entity.Entity
	found := false

	for _, scientist := range ctx.ScientistCollection.Entities() {
		if !ctx.Fallen(scientist) {
			continue
		}

		inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
		if !ok || inventoryComponent.Count() == 0 {
			continue
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = scientist, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	target, ok := bodyInteractable(ctx, InteractableFallen, nearest)
	return target, within, ok
}

// findRover finds a rover, measured to its collider as a door is.
func findRover(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest entity.Entity
	found := false

	for _, rover := range ctx.RoverCollection.Entities() {
		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = rover, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	target, ok := roverInteractable(ctx, nearest)
	return target, within, ok
}

// findInfected finds an infected scientist that is alive and is not the player's own body.
// The first of two equally near, in the order they were made.
func findInfected(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest entity.Entity
	found := false

	controlled, _ := ctx.Controlled()
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if scientist == controlled || ctx.Fallen(scientist) || !ctx.Infected(scientist) {
			continue
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = scientist, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	target, ok := bodyInteractable(ctx, InteractableInfected, nearest)
	return target, within, ok
}

// findScientist finds a scientist who is alive, is not infected, and is not the player's own body:
// one that the fever could infect. The first of two equally near, in the order they were made.
func findScientist(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest entity.Entity
	found := false

	controlled, _ := ctx.Controlled()
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if scientist == controlled || !CanInfect(ctx, scientist) {
			continue
		}

		physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
		if !ok {
			continue
		}

		if distance := physicsComponent.Body.CoverBound().DistanceTo(from); distance < within {
			nearest, within, found = scientist, distance, true
		}
	}

	if !found {
		return Interactable{}, 0, false
	}

	target, ok := bodyInteractable(ctx, InteractableScientist, nearest)
	return target, within, ok
}

// Choices returns the actions that something offers a scientist. Which it offers is the
// same for everyone. Whether one can be done may depend on who asks: an object can be
// taken only by a scientist with room to carry it.
func Choices(ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return AppendChoices(nil, ctx, scientist, target)
}

// AppendChoices is Choices, written to the end of a list that the caller keeps and reuses
// where it asks on every update or frame, so that asking allocates nothing.
func AppendChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	entry, ok := interactableEntryOf(target.Kind)
	if !ok {
		return choices
	}

	return entry.choices(choices, ctx, scientist, target)
}

// actionOrder is the one order of every action there is, which is the order of the wedges of
// any menu: what a menu offers is sorted by it, so that the same action is in the same place
// among the others whatever it is offered at, and actions that go together are side by side. An
// action that is not listed is last. A new action is added here, in its group.
var actionOrder = [...]Action{
	// Getting in and out, and taking over
	ActionEnterRover, ActionExitRover, ActionTakeControl, ActionInfect,

	// Taking and giving
	ActionPickUp, ActionLoot, ActionLoad, ActionUnload, ActionStow, ActionRetrieve, ActionOpenLocker, ActionLookUp,

	// Calling for the base
	ActionRaiseAlarm,

	// An object's own state: a charge is armed, and a suit is put on and its visor lowered. The
	// two of a pair are side by side, and only one is enabled at a time, so they are one place.
	ActionArm,
	ActionPutOn, ActionTakeOff,
	ActionSealHelmet, ActionOpenHelmet,
	ActionInstallCanister, ActionRemoveCanister,
	ActionPutDown,

	// Doors and breaches
	ActionLockDoor, ActionUnlockDoor,
	ActionOpenDoor, ActionPressurizeDoor, ActionDepressurizeDoor, ActionCloseDoor, ActionOverrideDoor,
	ActionSealBreach,
}

// actionRank returns where an action is in actionOrder.
func actionRank(action Action) int {
	for i, ranked := range actionOrder {
		if ranked == action {
			return i
		}
	}

	return len(actionOrder)
}

// alwaysShown returns true if a menu shows an action of a thing whether or not it can be done
// now. It is decided by what the thing is and not by whether the action works at the moment, so
// that the same thing always has the same wedges to read: a state that is read from a wedge being
// grey (an air lock door's air, a charge that is armed already), the main thing a thing is for
// (a door's switch, a locker, a rover's wheel), and putting something down. Anything else shows
// only while it can be done, so that nothing irrelevant is on the menu.
func alwaysShown(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch target.Kind {
	case InteractableDoorway:
		return ctx.IsAirLockDoor(target.Edge) && (action == ActionOpenDoor || action == ActionPressurizeDoor || action == ActionDepressurizeDoor)
	case InteractableSwitch:
		return action == ActionOpenDoor || action == ActionCloseDoor
	case InteractableLocker:
		return action == ActionOpenLocker
	case InteractableTerminal:
		return action == ActionLookUp
	case InteractableAlarm:
		return action == ActionRaiseAlarm
	case InteractableBreach:
		return action == ActionSealBreach
	case InteractableFallen:
		return action == ActionLoot
	case InteractableInfected:
		return action == ActionTakeControl
	case InteractableScientist:
		return action == ActionInfect
	case InteractableCarried:
		if action == ActionPutDown {
			return true
		}

		// The visor of a suit that is worn: the end that it is not at, which is grey where it
		// cannot be done, such as sealing where there is no air
		objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
		if !ok || objectComponent.Kind != ObjectSuit {
			return false
		}

		// The canister of a suit: Remove while there is one and Install while there is none, grey
		// where it cannot be done (the helmet is shut, or no canister is carried)
		if action == ActionRemoveCanister {
			return objectComponent.Fitted
		}
		if action == ActionInstallCanister {
			return !objectComponent.Fitted
		}

		if !objectComponent.Worn {
			return false
		}

		return (action == ActionSealHelmet && !objectComponent.Sealed) || (action == ActionOpenHelmet && objectComponent.Sealed)
	case InteractableRover:
		// The wheel: the driver sees how to get out, and anyone else how to get in
		driving, _ := Driving(ctx, scientist)
		atWheel := driving == target.Entity
		return (action == ActionExitRover && atWheel) || (action == ActionEnterRover && !atWheel) ||
			action == ActionLoad || action == ActionUnload
	case InteractableObject:
		objectComponent, ok := ctx.ObjectComponentManager.GetComponent(target.Entity)
		if !ok {
			return false
		}

		switch action {
		case ActionPickUp:
			return objectComponent.Kind.Size() == SizeSmall
		case ActionArm:
			return objectComponent.Kind == ObjectCharge
		case ActionLoad:
			return objectComponent.Kind == ObjectCrate
		}
	}

	return false
}

// MenuChoices returns what the menu of a thing shows to a scientist: the choices that it offers
// that are enabled or always shown (alwaysShown), in the order of actionOrder. A thing that
// offers nothing now has none, and the menu says so. What Interact accepts is every choice that
// is enabled, shown or not (Choices).
func MenuChoices(ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return AppendMenuChoices(nil, ctx, scientist, target)
}

// AppendMenuChoices is MenuChoices, written to the end of a list that the caller keeps and
// reuses where it asks on every update or frame, so that asking allocates nothing.
func AppendMenuChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	start := len(choices)
	choices = AppendChoices(choices, ctx, scientist, target)

	// Keep what is shown, and order it by insertion, which is as cheap as a few wedges need
	shown := choices[:start]
	for _, choice := range choices[start:] {
		if !choice.Enabled && !alwaysShown(ctx, scientist, target, choice.Action) {
			continue
		}

		shown = append(shown, choice)
		for i := len(shown) - 1; i > start && actionRank(shown[i-1].Action) > actionRank(shown[i].Action); i-- {
			shown[i-1], shown[i] = shown[i], shown[i-1]
		}
	}

	return shown
}

func doorwayChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	locked := ctx.DoorLocked(target.Edge)

	// Open and Close are the choices of an air lock door, whether or not its air lock is one
	// still. Any other door keeps the places, and has them grey, since a ring keeps its length.
	// The third place of a door of an air lock is the one whose action follows the air: Open, or
	// Pressurize or Depressurize.
	airLock := ctx.IsAirLockDoor(target.Edge)

	first := Choice{Action: ActionOpenDoor}
	if air, ok := ctx.airOfDoor(target.Edge); ok {
		first.Action = air.action
	}

	switch first.Action {
	case ActionOpenDoor:
		first.Enabled = airLock && canHoldDoor(ctx, target.Edge, true)
	default:
		first.Enabled = ctx.canCycleChamber(target.Edge)
	}

	return append(choices,
		Choice{Action: ActionLockDoor, Enabled: !locked},
		Choice{Action: ActionUnlockDoor, Enabled: locked},
		first,
		Choice{Action: ActionCloseDoor, Enabled: airLock && canHoldDoor(ctx, target.Edge, false)},
		Choice{Action: ActionOverrideDoor, Enabled: ctx.canOverride(scientist, target.Edge)},
	)
}

func switchChoices(choices []Choice, ctx *World, _ entity.Entity, target Interactable) []Choice {
	door := switchOn(ctx, target.Tile).Door

	return append(choices,
		Choice{Action: ActionOpenDoor, Enabled: canHoldDoor(ctx, door, true)},
		Choice{Action: ActionCloseDoor, Enabled: canHoldDoor(ctx, door, false)},
	)
}

func breachChoices(choices []Choice, ctx *World, _ entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionSealBreach, Enabled: CanSeal(ctx, target.Edge)})
}

func objectChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices,
		Choice{Action: ActionPickUp, Enabled: CanPickUp(ctx, scientist, target.Entity)},
		Choice{Action: ActionArm, Enabled: CanArm(ctx, target.Entity)},
		Choice{Action: ActionLoad, Enabled: nearestLoadableRover(ctx, scientist, target.Entity) != nil},
	)
}

func fallenChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionLoot, Enabled: CanLoot(ctx, scientist, target.Entity)})
}

func roverChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	roverComponent, ok := ctx.RoverComponentManager.GetComponent(target.Entity)
	_, canExit := exitSpot(ctx, target.Entity)

	// The driver works the switch of a doorway from the seat, and what it offers does not
	// change with whether there is one in reach
	canOpen, canClose := roverSwitchChoices(ctx, target.Entity)

	return append(choices,
		Choice{Action: ActionEnterRover, Enabled: ok && !roverComponent.Driven},
		Choice{Action: ActionExitRover, Enabled: canExit},
		Choice{Action: ActionOpenDoor, Enabled: canOpen},
		Choice{Action: ActionCloseDoor, Enabled: canClose},
		Choice{Action: ActionLoad, Enabled: crateBeside(ctx, scientist, target.Entity)},
		Choice{Action: ActionUnload, Enabled: CanUnload(ctx, scientist, target.Entity)},
	)
}

// crateBeside returns true if there is a crate that a scientist could load into a rover.
func crateBeside(ctx *World, scientist, rover entity.Entity) bool {
	_, ok := crateToLoad(ctx, scientist, rover)
	return ok
}

func infectedChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionTakeControl, Enabled: CanPossess(ctx, scientist, target.Entity)})
}

// scientistChoices is the ring of a scientist who is not infected: Infect, which is grey for
// whoever cannot begin it (CanStartInfection).
func scientistChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionInfect, Enabled: CanStartInfection(ctx, scientist, target.Entity)})
}

// Interact has a scientist do an action to something, and returns true if it was done. It
// returns false, and does nothing, unless the scientist is alive, has an InteractionComponent
// and is over its cooldown, the target is what is in its reach now, and the action is
// offered and enabled. Whether the scientist is standing is not asked: that is asked when an
// interaction starts (InteractableFor), and not when it is applied. A scientist that has done
// it is reaching, and waits out the cooldown (InteractionCooldownMs), which the
// InteractionCooldownSystem counts down.
func Interact(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	return interact(ctx, scientist, target, action, nil)
}

// interact is Interact, and at a locker does the action at the slot that a caller chose when it
// is given one (InteractAtSlot).
func interact(ctx *World, scientist entity.Entity, target Interactable, action Action, pick *slotPick) bool {
	interactionComponent, ok := ctx.InteractionComponentManager.GetComponent(scientist)
	if !ok || interactionComponent.CooldownTimer > 0 {
		return false
	}

	healthComponent, ok := ctx.HealthComponentManager.GetComponent(scientist)
	if !ok || !healthComponent.Alive() {
		return false
	}

	if target.Kind == InteractableCarried {
		// An object carried is worked at from the inventory, with nothing in reach to look for
		if _, _, carried := ctx.carries(scientist, target.Entity); !carried {
			return false
		}
	} else if !InReachOf(ctx, scientist, target) {
		return false
	}

	entry, ok := interactableEntryOf(target.Kind)
	if !ok {
		return false
	}

	choices := entry.choices(nil, ctx, scientist, target)
	if target.Kind == InteractableLocker {
		choices = lockerWork(choices, ctx, scientist, target)
	}

	for _, choice := range choices {
		if choice.Action != action {
			continue
		}

		if !choice.Enabled {
			refuseAtDoorway(ctx, scientist, target, action)
			continue
		}

		done := false
		if pick != nil {
			done = actAtLockerSlot(ctx, scientist, target, action, *pick)
		} else {
			done = entry.act(ctx, scientist, target, action)
		}

		if !done {
			return false
		}

		interactionComponent.Interacting = true
		interactionComponent.CooldownTimer = ctx.Tuning.Body.InteractionCooldownMs

		if target.Kind == InteractableInfected {
			WorkAtHost(ctx, target.Entity)
		}

		return true
	}

	return false
}

// refuseAtDoorway announces that a door of an air lock has refused a scientist, if the grey
// choice they made at it is one it refuses: Open while the rules keep it shut, and Close while
// someone is in the doorway. A choice that is grey for another reason (the door is open
// already, or is locked) is not a refusal of the air lock, and says nothing.
func refuseAtDoorway(ctx *World, scientist entity.Entity, target Interactable, action Action) {
	if target.Kind != InteractableDoorway {
		return
	}

	component, ok := ctx.doorOn(target.Edge)
	if !ok || !component.Operated {
		return
	}

	if _, _, airLock := ctx.AirLockOf(target.Edge); !airLock {
		return
	}

	switch {
	case action == ActionOpenDoor && !component.Held && !component.Locked && !ctx.mayHold(target.Edge, true):
	case action == ActionCloseDoor && component.Held && !ctx.mayHold(target.Edge, false):
	default:
		return
	}

	ctx.DoorRefused.Publish(DoorRefusedEvent{EdgeRef: target.Edge, By: scientist})
}

func actAtDoorway(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionOverrideDoor:
		return OverrideDoor(ctx, scientist, target.Edge)
	case ActionLockDoor:
		return SetDoorLocked(ctx, target.Edge, true)
	case ActionUnlockDoor:
		return SetDoorLocked(ctx, target.Edge, false)
	case ActionOpenDoor, ActionCloseDoor:
		return SetDoorHeld(ctx, target.Edge, action == ActionOpenDoor)
	case ActionPressurizeDoor, ActionDepressurizeDoor:
		return ctx.CycleChamber(target.Edge)
	}

	return false
}

func actAtSwitch(ctx *World, _ entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionOpenDoor, ActionCloseDoor:
		return SetDoorHeld(ctx, switchOn(ctx, target.Tile).Door, action == ActionOpenDoor)
	}

	return false
}

func actAtBreach(ctx *World, _ entity.Entity, target Interactable, action Action) bool {
	if action == ActionSealBreach {
		return Seal(ctx, target.Edge)
	}

	return false
}

func actAtObject(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionPickUp:
		return PickUp(ctx, scientist, target.Entity)
	case ActionArm:
		return Arm(ctx, target.Entity)
	case ActionLoad:
		rover := nearestLoadableRover(ctx, scientist, target.Entity)
		return rover != nil && Load(ctx, scientist, target.Entity, *rover)
	}

	return false
}

// nearestLoadableRover returns the rover that a crate would be loaded into: the nearest one
// that the scientist can load it into (CanLoad), the first of the collection when two are as
// near. It returns nil if there is none, which is the case for every object but a crate.
func nearestLoadableRover(ctx *World, scientist, object entity.Entity) *entity.Entity {
	objectPhysics, ok := ctx.PhysicsComponentManager.GetComponent(object)
	if !ok {
		return nil
	}

	var (
		nearest  *entity.Entity
		distance float32
	)

	for _, rover := range ctx.RoverCollection.Entities() {
		if !CanLoad(ctx, scientist, object, rover) {
			continue
		}

		roverPhysics, ok := ctx.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		if d := distanceToHull(roverPhysics.Body, objectPhysics.Body.Position); nearest == nil || d < distance {
			nearest, distance = &rover, d
		}
	}

	return nearest
}

func actAtFallen(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	if action == ActionLoot {
		return Loot(ctx, scientist, target.Entity)
	}

	return false
}

func actAtRover(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionOpenDoor, ActionCloseDoor:
		found, ok := switchInReachOfRover(ctx, target.Entity)
		if !ok {
			return false
		}
		return SetDoorHeld(ctx, found.Door, action == ActionOpenDoor)
	case ActionEnterRover:
		return EnterRover(ctx, scientist, target.Entity)
	case ActionExitRover:
		if rover, ok := Driving(ctx, scientist); !ok || rover != target.Entity {
			return false
		}
		return ExitRover(ctx, target.Entity)
	case ActionLoad:
		crate, ok := crateToLoad(ctx, scientist, target.Entity)
		return ok && Load(ctx, scientist, crate, target.Entity)
	case ActionUnload:
		return Unload(ctx, scientist, target.Entity)
	}

	return false
}

func actAtInfected(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	if action == ActionTakeControl {
		return Possess(ctx, scientist, target.Entity)
	}

	return false
}

func actAtScientist(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	if action == ActionInfect {
		return StartInfection(ctx, scientist, target.Entity)
	}

	return false
}

// switchOn returns the switch on a tile. A tile with none gives the zero Switch.
func switchOn(ctx *World, tile maps.Tile) Switch {
	for _, candidate := range ctx.switches {
		if candidate.Tile == tile {
			return candidate
		}
	}

	return Switch{}
}

// canHoldDoor returns true if the doorway of a door can be asked to open (true) or to shut
// (false) as things stand: to open if it is not open already and is not locked, and to shut
// if it has been asked to open. A door of an air lock is asked to open only while the rules
// of its chamber allow it, and to shut only while no one is in it ([World.mayHold]).
func canHoldDoor(ctx *World, door maps.EdgeRef, open bool) bool {
	component, ok := ctx.doorOn(door)
	if !ok || !component.Operated {
		return false
	}

	if open {
		return !component.Held && !component.Locked && ctx.mayHold(door, true)
	}

	return component.Held && ctx.mayHold(door, false)
}

// roverSwitchChoices returns whether the driver of a rover can open and shut the doorway of the
// nearest switch to it, if there is one in reach.
func roverSwitchChoices(ctx *World, rover entity.Entity) (canOpen, canClose bool) {
	found, ok := switchInReachOfRover(ctx, rover)
	if !ok {
		return false, false
	}

	return canHoldDoor(ctx, found.Door, true), canHoldDoor(ctx, found.Door, false)
}
