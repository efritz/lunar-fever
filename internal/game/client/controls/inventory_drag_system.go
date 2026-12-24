package controls

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// inventoryDragSystem lets the player take hold of an object in a place of a box with the mouse
// and put it down in another: a place of the inventory at the foot of the window, or of the panel
// of a locker or of the cargo of a rover while it is open. It moves objects between them, and
// within one, which is how the places of the inventory are put in the order the player wants
// them. What is moved is the world's to say (world.MoveItem), which refuses a move that does
// not fit, and the places are not moved to make room: an object goes to the place it is let go on,
// or changes places with the one that is there, in the same box.
//
// A press and a release on one place with no drag between is a click, which does what a click on
// a slot of the panel does (the panel's act). Escape lets go of what is held.
type inventoryDragSystem struct {
	*client.GameContext

	// panel works the slot of a panel that is clicked.
	panel *lockerPanelSystem
}

func NewInventoryDragSystem(ctx *client.GameContext) system.System {
	return &inventoryDragSystem{GameContext: ctx, panel: &lockerPanelSystem{GameContext: ctx}}
}

func (s *inventoryDragSystem) Process(_ int64) {
	players := s.PlayerCollection.Entities()
	if len(players) == 0 {
		s.Drag.Drop()
		return
	}

	player := players[0]
	if healthComponent, ok := s.HealthComponentManager.GetComponent(player); !ok || !healthComponent.Alive() || !s.SceneAllows(world.SceneInputInventory) {
		s.Drag.Drop()
		return
	}

	mouse := s.Mouse.Position()

	if !s.Drag.Active {
		if s.Mouse.LeftButtonNewlyDown() && !s.InteractionMenu.Open() {
			s.take(player, mouse)
		}

		return
	}

	s.Drag.Follow(mouse)
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) || s.InteractionMenu.Open() {
		s.Drag.Drop()
		return
	}

	if !s.Mouse.LeftButton() {
		s.release(player, mouse)
		s.Drag.Drop()
	}
}

// take takes hold of the object in the place that a point of the window is over, if one is.
func (s *inventoryDragSystem) take(player entity.Entity, at math.Vector) {
	place, ok := s.placeAt(player, at)
	if !ok {
		return
	}

	if object, ok := s.objectAt(player, place); ok {
		s.Drag.Take(place, object, at)
	}
}

// release does what the end of a drag asks: a move to the place it ends on, or, where it began and
// ended on one place, a click.
func (s *inventoryDragSystem) release(player entity.Entity, at math.Vector) {
	from := s.Drag.From
	to, over := s.placeAt(player, at)

	if !s.Drag.Moved || (over && to == from) {
		if from.Box != world.BoxInventory {
			s.SlotPanel.Slot = from.Slot
			s.panel.act(player, client.CarriedBy(s.World, player))
		}

		return
	}

	if !over {
		return
	}

	if s.Open() && !world.MoveItem(s.World, player, from, to) {
		s.SlotPanel.Notice = "That does not go there."
	} else if !s.Open() {
		world.MoveItem(s.World, player, from, to)
	} else {
		s.SlotPanel.Notice = ""
	}
}

// Open returns true while the panel of a box is up.
func (s *inventoryDragSystem) Open() bool {
	return s.SlotPanel.Open()
}

// placeAt returns the place of a box that a point of the window is over: a place of the
// inventory, or while the panel is open a slot of it.
func (s *inventoryDragSystem) placeAt(player entity.Entity, at math.Vector) (world.ItemPlace, bool) {
	if slot := render.InventorySlotAt(at, s.Tuning.Body.InventoryCapacity); slot >= 0 {
		return world.ItemPlace{Box: world.BoxInventory, Slot: slot}, true
	}

	if !s.SlotPanel.Open() {
		return world.ItemPlace{}, false
	}

	target := s.SlotPanel.Target
	slot := render.PanelSlotAt(at, client.PanelView(s.World, target, player))
	if slot < 0 {
		return world.ItemPlace{}, false
	}

	if target.Kind == world.InteractableRover {
		return world.ItemPlace{Box: world.BoxCargo, Rover: target.Entity, Slot: slot}, true
	}

	return world.ItemPlace{Box: world.BoxLocker, Tile: target.Tile, Slot: slot}, true
}

// objectAt returns the object in a place of a box that the player can reach.
func (s *inventoryDragSystem) objectAt(player entity.Entity, place world.ItemPlace) (entity.Entity, bool) {
	return world.ItemAt(s.World, player, place)
}
