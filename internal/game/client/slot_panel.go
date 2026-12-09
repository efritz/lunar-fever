package client

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// SlotPanel is the panel of the slots of a thing that holds objects, drawn over the game beside
// what the player is working at: a title, a row for each slot, and under them what the player
// carries, with one slot and one carried object selected. It is opened and closed by the
// locker panel system, which reads the keys and the mouse, and drawn by a render system. The
// world goes on while it is up.
//
// The panel itself knows a list of slots and a title (SlotView), and not what holds them, so
// that a rack or the cargo of the rover can be shown in it: today only a locker opens it.
type SlotPanel struct {
	open bool

	// Target is the thing it was opened on, a receiving locker or a rover.
	Target world.Interactable

	// Slot is the selected slot, and Carried the index of the selected object among those the
	// player carries, in the order of the inventory.
	Slot    int
	Carried int

	// Mouse is where the mouse was on the last update, so that it selects a row only when it
	// moves onto one.
	Mouse math.Vector

	// Notice is why the last thing asked was refused, in words, or empty.
	Notice string
}

// Open returns true while the panel is up.
func (p *SlotPanel) Open() bool {
	return p.open
}

// Show opens the panel on a locker, with the first slot selected and the object the player
// picked up last (the last of carried), which is the one Put in with no slot chosen takes. The mouse
// is where it is now, so that a mouse at rest does not take the selection from the keys.
func (p *SlotPanel) Show(target world.Interactable, carried int, mouse math.Vector) {
	*p = SlotPanel{open: true, Target: target, Carried: max(carried-1, 0), Mouse: mouse}
}

// Close takes the panel down.
func (p *SlotPanel) Close() {
	*p = SlotPanel{}
}

// SlotRow is one slot as the panel shows it: what is in it, or that it is empty.
type SlotRow struct {
	Label  string
	Filled bool

	// Kind is the kind of object in it, for the color and the letter of its box, when Filled.
	Kind world.ObjectKind
}

// SlotView is what a panel draws: a title, and the slots as boxes laid out in rows of Columns, each
// Box units across. What is carried is the inventory at the foot of the window, which is not listed
// here.
type SlotView struct {
	Title   string
	Slots   []SlotRow
	Columns int
	Box     float32
}

// A locker is a grid of small boxes, like the inventory with more of them, and the cargo of a
// rover a row of large ones, since what it holds is large.
const (
	lockerColumns = 4
	lockerBox     = float32(30)
	cargoColumns  = 3
	cargoBox      = float32(52)
)

// rowOf is the slot of a store as a panel shows it.
func rowOf(w *world.World, slot world.Slot) SlotRow {
	if !slot.Filled {
		return SlotRow{Label: "Empty"}
	}

	row := SlotRow{Label: objectName(w, slot.Object), Filled: true}
	if component, ok := w.ObjectComponentManager.GetComponent(slot.Object); ok {
		row.Kind = component.Kind
	}

	return row
}

// LockerView returns what the panel shows for the locker on the tile of a target.
func LockerView(w *world.World, target world.Interactable, _ entity.Entity) SlotView {
	view := SlotView{Title: world.NameOf(w, target), Columns: lockerColumns, Box: lockerBox}
	for _, slot := range w.LockerSlots(target.Tile) {
		view.Slots = append(view.Slots, rowOf(w, slot))
	}

	return view
}

// PanelView returns what the panel shows for the thing it is open on: a locker's slots, or the
// cargo area of a rover.
func PanelView(w *world.World, target world.Interactable, scientist entity.Entity) SlotView {
	if target.Kind != world.InteractableRover {
		return LockerView(w, target, scientist)
	}

	view := SlotView{Title: "Rover cargo", Columns: cargoColumns, Box: cargoBox}
	for _, slot := range world.CargoSlots(w, target.Entity) {
		view.Slots = append(view.Slots, rowOf(w, slot))
	}

	return view
}

// CarriedBy returns what a scientist carries, in the order of their inventory, which is the
// order the panel lists it in.
func CarriedBy(w *world.World, scientist entity.Entity) []entity.Entity {
	inventory, ok := w.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return nil
	}

	return inventory.Carried()
}

// objectName is the name of the kind of an object.
func objectName(w *world.World, object entity.Entity) string {
	if component, ok := w.ObjectComponentManager.GetComponent(object); ok {
		return component.Kind.Name()
	}

	return "object"
}
