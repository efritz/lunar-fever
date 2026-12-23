package controls

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/go-gl/glfw/v3.3/glfw"
)

// interactionSystem opens the interaction menu on what is in the player's reach while the
// interaction key is held, highlights the choice that the mouse points at, and does it when
// the key is let go. Letting go with the mouse on the middle of the menu, or on a choice
// that cannot be made, does nothing, but for a refusal that a door of an air lock announces.
type interactionSystem struct {
	*client.GameContext

	// choices is what an open menu offers as it is asked of the world on each update. It is
	// kept so that asking allocates nothing.
	choices []world.Choice

	// held is the key that opened the menu, which is let go of to choose: the interaction key,
	// or the key of an inventory place.
	held glfw.Key
}

// inventoryKeys are the keys of the places of the inventory, in order: one opens the menu of the
// object in its place, as the interaction key opens that of what is in reach. They are the
// four places that the inventory has.
var inventoryKeys = [...]glfw.Key{glfw.Key1, glfw.Key2, glfw.Key3, glfw.Key4}

func NewInteractionSystem(ctx *client.GameContext) system.System {
	return &interactionSystem{GameContext: ctx}
}

const interactionKey = glfw.KeyE

// Init closes the menu when the player moves into another body, which the world can do of
// itself when the body the player held falls (world.NewPossessionSystem): what the menu was
// opened on was in the reach of the body that was left.
func (s *interactionSystem) Init() {
	s.EntityPossessed.Subscribe(func(world.EntityPossessedEvent) { s.InteractionMenu.Close() })
}

func (s *interactionSystem) Process(_ int64) {
	for _, player := range s.PlayerCollection.Entities() {
		if !s.InteractionComponentManager.HasComponent(player) {
			continue
		}

		// What is in reach is looked for here, once for each update, and what the interface
		// wants to know of it (the prompt) reads it from the context.
		s.Reach.Update(s.World, player)

		// A scene that takes the radial menu closes one that is open, and opens none
		switch {
		case !s.SceneAllows(world.SceneInputRadialMenu):
			s.InteractionMenu.Close()
		case s.InteractionMenu.Open():
			s.updateMenu(player)
		case s.Keyboard.IsKeyNewlyDown(interactionKey) && s.Reach.Found:
			s.held = interactionKey
			s.InteractionMenu.Show(s.Reach.Target, s.Reach.Choices)
		case s.SceneAllows(world.SceneInputInventory):
			s.openCarried(player)
		}
	}
}

// updateMenu closes the open menu if the player can no longer reach what it was opened on,
// and otherwise follows the mouse over it until the key is let go.
func (s *interactionSystem) updateMenu(player entity.Entity) {
	target, ok := s.inReach(player)
	if !ok {
		s.InteractionMenu.Close()
		return
	}

	// The rover rolls on under an open menu, and getting out of it becomes possible once
	// it has stopped
	s.choices = world.AppendMenuChoices(s.choices[:0], s.World, player, target)
	s.InteractionMenu.Follow(target, s.choices)

	s.InteractionMenu.Point(s.Camera.Unproject(s.Mouse.Position()))
	if s.Keyboard.IsKeyDown(s.held) {
		return
	}

	// A choice that cannot be made is asked of the world as well: Interact does nothing for it,
	// but a door of an air lock that refuses it says so, which is heard.
	if action, ok := s.InteractionMenu.Pointed(); ok {
		if action == world.ActionOpenLocker || (action == world.ActionUnload && target.Kind == world.InteractableRover) {
			// The slot is chosen in the panel: the world has nothing to do for Open, and
			// Unload from the menu is Unload of the slot the player picks
			s.SlotPanel.Show(target, len(client.CarriedBy(s.World, player)), s.Mouse.Position())
		} else {
			world.Interact(s.World, player, s.InteractionMenu.Target, action)
		}
	}

	s.InteractionMenu.Close()
}

// inReach returns what the menu was opened on as it is now, if the player is alive and it
// is still what is in their reach. A player who is carried off, or dies, loses the menu.
func (s *interactionSystem) inReach(player entity.Entity) (world.Interactable, bool) {
	if healthComponent, ok := s.HealthComponentManager.GetComponent(player); !ok || !healthComponent.Alive() {
		return world.Interactable{}, false
	}

	// An object that is carried is worked at wherever the player is, for as long as they carry it
	if open := s.InteractionMenu.Target; open.Kind == world.InteractableCarried {
		target, ok := world.CarriedInteractable(s.World, player, open.Entity)
		return target, ok
	}

	target, ok := world.InteractableInReachOf(s.World, player)
	return target, ok && target.Same(s.InteractionMenu.Target)
}

// openCarried opens the menu on the object in the place of the inventory whose key was pressed,
// if there is one.
func (s *interactionSystem) openCarried(player entity.Entity) {
	inventory, ok := s.InventoryComponentManager.GetComponent(player)
	if !ok {
		return
	}

	// A key is a place of the inventory, empty or not: what is in the others does not move
	for i, key := range inventoryKeys {
		if i >= len(inventory.Items()) || !s.Keyboard.IsKeyNewlyDown(key) {
			continue
		}

		if target, ok := world.CarriedInteractable(s.World, player, inventory.Items()[i]); ok {
			s.held = key
			s.InteractionMenu.Show(target, world.MenuChoices(s.World, player, target))
		}

		return
	}
}
