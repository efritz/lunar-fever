package world

import (
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// The functions of this file set a running world up for a try: the debug console calls them,
// and so can a test or a scenario. Each changes the world as the game would have, by the
// same functions, and returns false, changing nothing, where the game would not allow it.

// ObjectKinds returns every kind of object there is, which is every kind that has a name.
func ObjectKinds() []ObjectKind {
	var kinds []ObjectKind
	for kind := ObjectKind(0); kind.Name() != ""; kind++ {
		kinds = append(kinds, kind)
	}

	return kinds
}

// ObjectKindNamed returns the kind of object with a name, in any case.
func ObjectKindNamed(name string) (ObjectKind, bool) {
	for _, kind := range ObjectKinds() {
		if strings.EqualFold(kind.Name(), name) {
			return kind, true
		}
	}

	return 0, false
}

// Control moves the player into an infected scientist wherever it is, which is Possess with no
// reach asked, as the menu that offers the switch asks it. It returns false if the player
// could not move (CanPossess).
func (w *World) Control(to entity.Entity) bool {
	from, ok := w.Controlled()
	return ok && Possess(w, from, to)
}

// Give puts a new object of a kind in the inventory of the body the player holds. It returns
// false if there is no such body or its inventory is full.
func (w *World) Give(kind ObjectKind) bool {
	player, ok := w.Controlled()
	if !ok {
		return false
	}

	_, ok = CreateCarriedObject(w, kind, player)
	return ok
}

// LoadNew puts a new object of a kind in the cargo area of a rover, as if it had been loaded.
// It returns false, and creates nothing, if the kind is not large or the rover has no slot
// free.
func (w *World) LoadNew(rover entity.Entity, kind ObjectKind) bool {
	roverComponent, ok := w.RoverComponentManager.GetComponent(rover)
	if !ok || roverComponent.Cargo.Accepts(kind) != nil {
		return false
	}

	slot, free := roverComponent.Cargo.FirstFree(w.Tuning.Rover.CargoSlots)
	if !free {
		return false
	}

	object := CreateObject(w, kind, math.Vector{})
	objectComponent, ok := w.ObjectComponentManager.GetComponent(object)
	if !ok {
		return false
	}

	objectComponent.Carried = true
	w.PhysicsComponentManager.RemoveComponent(object)
	roverComponent.Cargo.Put(slot, object)

	return true
}

// SetRoomPressure sets the air of the room at a point of the world, from none (0) to full (1),
// and returns false outside a room. A room with a hole in its hull goes on from there as it
// would from any pressure.
func (w *World) SetRoomPressure(point math.Vector, pressure float32) bool {
	return w.Air.SetPressure(w.Rooms.AtPoint(point), pressure)
}
