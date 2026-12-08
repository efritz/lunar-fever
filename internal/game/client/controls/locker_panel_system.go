package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/client/render"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// lockerPanelKey opens the panel of the slots of a locker or of the cargo of a rover, and shuts it
// again.
const lockerPanelKey = glfw.KeyR

// lockerPanelSystem opens the panel of the slots of the locker in the player's reach when
// lockerPanelKey is tapped, and works it: up and down, or a mouse that moves onto a row,
// select a slot; left and right choose which carried object goes in; enter, or a click on a
// slot, takes out of a filled slot and puts the chosen object in an empty one. It decides
// nothing of what may happen: the action is world.InteractAtSlot, with its checks and its
// cooldown, and a refusal is said in the panel.
//
// It closes the panel when the key is tapped again, on escape, and when the player falls or is
// no longer in reach of the locker, which is when they walk away. The world goes on while it
// is open. It runs after the interaction system, which looks for what is in reach.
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
	if !s.SlotPanel.Open() {
		if s.Keyboard.IsKeyNewlyDown(lockerPanelKey) && s.Reach.Found &&
			(s.Reach.Target.Kind == world.InteractableLocker || s.Reach.Target.Kind == world.InteractableRover) && !s.InteractionMenu.Open() {
			s.SlotPanel.Show(s.Reach.Target, len(client.CarriedBy(s.World, player)), s.Mouse.Position())
		}

		return
	}

	target, ok := s.inReach(player)
	if !ok || s.Keyboard.IsKeyNewlyDown(glfw.KeyEscape) || s.Keyboard.IsKeyNewlyDown(lockerPanelKey) {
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

	if s.Keyboard.IsKeyNewlyDown(glfw.KeyUp) {
		panel.Slot = (panel.Slot + slots - 1) % slots
	}
	if s.Keyboard.IsKeyNewlyDown(glfw.KeyDown) {
		panel.Slot = (panel.Slot + 1) % slots
	}

	if len(carried) > 0 {
		if s.Keyboard.IsKeyNewlyDown(glfw.KeyLeft) {
			panel.Carried = (panel.Carried + len(carried) - 1) % len(carried)
		}
		if s.Keyboard.IsKeyNewlyDown(glfw.KeyRight) {
			panel.Carried = (panel.Carried + 1) % len(carried)
		}
	}

	position := s.Mouse.Position()
	moved := position != panel.Mouse
	panel.Mouse = position

	overSlot, overCarried := render.LockerPanelRowAt(position, slots, len(carried))
	if moved && overSlot >= 0 {
		panel.Slot = overSlot
	}

	if s.Mouse.LeftButtonNewlyDown() {
		if overSlot >= 0 {
			panel.Slot = overSlot
			s.act(player, carried)
		} else if overCarried >= 0 {
			panel.Carried = overCarried
		}

		return
	}

	if s.Keyboard.IsKeyNewlyDown(glfw.KeyEnter) || s.Keyboard.IsKeyNewlyDown(glfw.KeyKPEnter) {
		s.act(player, carried)
	}
}

// act takes what the selected slot holds out of it, or if it is empty puts the selected carried
// object in it.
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

	object := carried[panel.Carried]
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
