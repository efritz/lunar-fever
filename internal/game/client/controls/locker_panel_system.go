package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// lockerPanelSystem works the panel of the slots of a locker or of the cargo of a rover, which
// the radial menu opens (`Open` at a locker, `Unload` at a rover: the interaction system shows
// it). Up and down, or a mouse that moves onto a row, select a slot; left and right choose which
// carried object goes in; enter, or a click on a slot, takes out of a filled slot and puts the
// chosen object in an empty one. It decides nothing of what may happen: the action is
// world.InteractAtSlot, with its checks and its cooldown, and a refusal is said in the panel.
//
// It closes the panel on escape, and when the player falls or is no longer in reach of the
// thing, which is when they walk away. The world goes on while it is open. It runs after the
// interaction system, which looks for what is in reach.
type lockerPanelSystem struct {
	*client.GameContext
}

func NewLockerPanelSystem(ctx *client.GameContext) system.System {
	return &lockerPanelSystem{GameContext: ctx}
}

func (s *lockerPanelSystem) Process(_ int64) {
	players := s.PlayerCollection.Entities()
	if len(players) == 0 || !s.InteractionComponentManager.HasComponent(players[0]) {
		s.SlotPanel.Close()
		return
	}

	player := players[0]
	// The radial menu opens it (the interaction system), and nothing else does
	if !s.SlotPanel.Open() {
		return
	}

	target, ok := s.inReach(player)
	if !ok || s.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) || !s.SceneAllows(world.SceneInputLockerPanel) {
		s.SlotPanel.Close()
		return
	}

	// The ring beside the panel is being used, and the mouse and the keys are its.
	if s.InteractionMenu.Open() {
		return
	}

	s.SlotPanel.Target = target
	s.work(player)
}

// inReach returns the locker the panel is open on as it is now, if the player is alive and it is
// still what is in their reach.
func (s *lockerPanelSystem) inReach(player entity.Entity) (world.Interactable, bool) {
	if healthComponent, ok := s.HealthComponentManager.GetComponent(player); !ok || !healthComponent.Alive() {
		return world.Interactable{}, false
	}

	target, ok := world.InteractableInReachOf(s.World, player)
	return target, ok && target.Same(s.SlotPanel.Target)
}

// work moves the selection by the keys and the mouse and does what enter or a click asks.
func (s *lockerPanelSystem) work(player entity.Entity) {
	panel := s.SlotPanel
	slots := len(client.PanelView(s.World, panel.Target, player).Slots)
	carried := client.CarriedBy(s.World, player)
	if panel.Target.Kind == world.InteractableRover {
		// Nothing is put in a rover's cargo from the inventory, so no carried object is chosen
		carried = nil
	}

	panel.Slot = min(panel.Slot, max(slots-1, 0))
	panel.Carried = min(panel.Carried, max(len(carried)-1, 0))

	// A locker has slots as long as the tuning gives it any
	if slots == 0 {
		return
	}

	// The slots are boxes in rows: left and right step along a row and on to the next, and up and
	// down step a row, and all of them wrap
	columns := max(client.PanelView(s.World, panel.Target, player).Columns, 1)
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyLeft) {
		panel.Slot = (panel.Slot + slots - 1) % slots
	}
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyRight) {
		panel.Slot = (panel.Slot + 1) % slots
	}
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyUp) {
		panel.Slot = (panel.Slot + slots - columns%slots) % slots
	}
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyDown) {
		panel.Slot = (panel.Slot + columns) % slots
	}

	position := s.Mouse.Position()
	moved := position != panel.Mouse
	panel.Mouse = position

	overSlot := render.PanelSlotAt(position, client.PanelView(s.World, panel.Target, player))
	if moved && overSlot >= 0 {
		panel.Slot = overSlot
	}

	// A press on a slot selects it, and what it does is the drag of the inventory (a drag
	// that ends where it began is a click, which acts)
	if s.Mouse.LeftButtonNewlyDown() {
		if overSlot >= 0 {
			panel.Slot = overSlot
		}

		return
	}

	if s.Keyboard.IsKeyNewlyDown(glfw.KeyEnter) || s.Keyboard.IsKeyNewlyDown(glfw.KeyKPEnter) {
		s.act(player, carried)
	}

	if s.Keyboard.IsKeyNewlyDown(glfw.KeyU) {
		s.suitUp(player)
	}
}

// suitUp takes the suit of the selected slot of a rack and puts it on.
func (s *lockerPanelSystem) suitUp(player entity.Entity) {
	panel := s.SlotPanel
	tile := panel.Target.Tile

	switch {
	case panel.Target.Kind != world.InteractableLocker || !s.IsRack(tile):
		panel.Notice = "Only a suit rack has a suit to put on."
	case !s.LockerSlots(tile)[panel.Slot].Filled:
		panel.Notice = "No suit in that slot."
	case world.InteractAtSlot(s.World, player, panel.Target, world.ActionPutOn, panel.Slot, entity.Entity{}):
		panel.Notice = ""
	case !world.CanSuitUpFrom(s.World, player, tile, panel.Slot):
		panel.Notice = "No room to carry it, or a suit is worn already."
	default:
		panel.Notice = "Not yet."
	}
}

// act takes what the selected slot holds out of it, or if it is empty puts the last of the carried
// objects in it.
func (s *lockerPanelSystem) act(player entity.Entity, carried []entity.Entity) {
	panel := s.SlotPanel
	if panel.Target.Kind == world.InteractableRover {
		s.unload(player)
		return
	}

	tile := panel.Target.Tile

	if s.LockerSlots(tile)[panel.Slot].Filled {
		if world.InteractAtSlot(s.World, player, panel.Target, world.ActionRetrieve, panel.Slot, entity.Entity{}) {
			panel.Notice = ""
		} else if !world.CanRetrieveFrom(s.World, player, tile, panel.Slot) {
			panel.Notice = "No room to carry that."
		} else {
			panel.Notice = "Not yet."
		}

		return
	}

	if len(carried) == 0 {
		panel.Notice = "Nothing carried to put in."
		return
	}

	// The object picked up last, which is what the keys put in (what is dragged goes where it is let go)
	object := carried[len(carried)-1]
	if world.InteractAtSlot(s.World, player, panel.Target, world.ActionStow, panel.Slot, object) {
		panel.Notice = ""
	} else if !world.CanStowAt(s.World, player, tile, object, panel.Slot) {
		panel.Notice = "That slot is full."
	} else {
		panel.Notice = "Not yet."
	}
}

// unload sets the crate of the selected slot of the rover down beside it.
func (s *lockerPanelSystem) unload(player entity.Entity) {
	panel := s.SlotPanel
	rover := panel.Target.Entity

	if !world.CargoSlots(s.World, rover)[panel.Slot].Filled {
		panel.Notice = "Nothing is in that slot."
		return
	}

	switch {
	case world.InteractAtSlot(s.World, player, panel.Target, world.ActionUnload, panel.Slot, entity.Entity{}):
		panel.Notice = ""
	case !world.CanUnloadAt(s.World, player, rover, panel.Slot):
		panel.Notice = "The rover must be stopped, with room beside it."
	default:
		panel.Notice = "Not yet."
	}
}
