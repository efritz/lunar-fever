package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// canOverride returns true if a scientist can override the door on an edge of the map: it is a door
// of an air lock, it is shut and not locked, and the scientist carries a keycard. The rules, the
// pressure, and whether the rooms are steady are not asked, which is what an override is. A lock
// is the player's own and is not a rule, so a locked door is unlocked before it is overridden.
func (w *World) canOverride(scientist entity.Entity, edge maps.EdgeRef) bool {
	if _, _, ok := w.AirLockOf(edge); !ok || !HasKeycard(w, scientist) {
		return false
	}

	component, ok := w.doorOn(edge)
	return ok && component.Operated && !component.Locked && !w.doorOpen(edge)
}

// OverrideDoor has a scientist open a door of an air lock with a keycard, whatever the rules of
// the chamber say. The doorway is held open and marked overridden, so that the opener opens it
// without asking them, and shutting it (SetDoorHeld) is the ordinary Close. Nothing then keeps the
// chamber from being open to both rooms. It returns false, and does nothing, if the scientist
// cannot override the door (canOverride).
func OverrideDoor(ctx *World, scientist entity.Entity, edge maps.EdgeRef) bool {
	if !ctx.canOverride(scientist, edge) {
		return false
	}

	ctx.eachDoorOfDoorway(edge, func(component *DoorComponent) {
		component.Held = true
		component.Overridden = true
	})

	return true
}
