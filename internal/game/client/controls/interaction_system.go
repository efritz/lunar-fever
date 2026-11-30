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
// that cannot be made, does nothing.
type interactionSystem struct {
	*client.GameContext
}

func NewInteractionSystem(ctx *client.GameContext) system.System {
	return &interactionSystem{GameContext: ctx}
}

const interactionKey = glfw.KeyE

var interactionCooldown = 0.5

func (s *interactionSystem) Process(elapsedMs int64) {
	for _, player := range s.PlayerCollection.Entities() {
		interactionComponent, ok := s.InteractionComponentManager.GetComponent(player)
		if !ok {
			continue
		}

		interactionComponent.CooldownTimer -= elapsedMs
		interactionComponent.Interacting = false

		if s.InteractionMenu.Open() {
			s.updateMenu(player, interactionComponent)
		} else if s.Keyboard.IsKeyNewlyDown(interactionKey) {
			if target, ok := world.InteractableFor(s.World, player); ok {
				s.InteractionMenu.Show(target, world.Choices(s.World, player, target))
			}
		}
	}
}

// updateMenu closes the open menu if the player can no longer reach what it was opened on,
// and otherwise follows the mouse over it until the key is let go.
func (s *interactionSystem) updateMenu(player entity.Entity, interactionComponent *world.InteractionComponent) {
	target, ok := s.inReach(player)
	if !ok {
		s.InteractionMenu.Close()
		return
	}

	// The rover rolls on under an open menu, and getting out of it becomes possible once
	// it has stopped
	s.InteractionMenu.Follow(target, world.Choices(s.World, player, target))

	s.InteractionMenu.Point(s.Camera.Unproject(s.Mouse.Position()))
	if s.Keyboard.IsKeyDown(interactionKey) {
		return
	}

	if action, ok := s.InteractionMenu.Chosen(); ok && world.Interact(s.World, player, s.InteractionMenu.Target, action) {
		interactionComponent.Interacting = true
		interactionComponent.CooldownTimer = int64(interactionCooldown * 1000)
	}

	s.InteractionMenu.Close()
}

// inReach returns what the menu was opened on as it is now, if the player is alive and it
// is still what is in their reach. A player who is carried off, or dies, loses the menu.
func (s *interactionSystem) inReach(player entity.Entity) (world.Interactable, bool) {
	if healthComponent, ok := s.HealthComponentManager.GetComponent(player); !ok || !healthComponent.Alive() {
		return world.Interactable{}, false
	}

	target, ok := world.InteractableInReachOf(s.World, player)
	return target, ok && target.Same(s.InteractionMenu.Target)
}
