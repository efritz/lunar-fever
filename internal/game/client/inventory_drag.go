package client

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// InventoryDrag is an object that the player has taken hold of with the mouse, to move it from one
// place of a box to another: a place of the inventory at the foot of the window, or of the panel
// of a locker or of the cargo of a rover. It is held from the press of the left button over a
// place that holds something until it is let go, and the world does the move (world.MoveItem).
// The inventory is lit while the panel is up or something is held, so that the places that
// objects can be moved between are seen.
type InventoryDrag struct {
	// Active is true while an object is held.
	Active bool

	// From is the place it was taken from, and Object what it is.
	From   world.ItemPlace
	Object entity.Entity

	// Start is where the mouse was when it was taken, and Mouse where it is now, in the window.
	// Moved is true once it has gone further than a click does.
	Start, Mouse math.Vector
	Moved        bool
}

// dragClickReach is how far, in pixels, the mouse may go from where it took hold of an object
// before it is a drag and no longer a click.
const dragClickReach = float32(4)

// Take takes hold of the object in a place, with the mouse at a point.
func (d *InventoryDrag) Take(from world.ItemPlace, object entity.Entity, at math.Vector) {
	*d = InventoryDrag{Active: true, From: from, Object: object, Start: at, Mouse: at}
}

// Follow moves what is held with the mouse.
func (d *InventoryDrag) Follow(at math.Vector) {
	d.Mouse = at
	if at.Sub(d.Start).Len() > dragClickReach {
		d.Moved = true
	}
}

// Drop lets go of what is held.
func (d *InventoryDrag) Drop() {
	*d = InventoryDrag{}
}
