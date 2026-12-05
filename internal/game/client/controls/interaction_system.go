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

	// choices is what an open menu offers as it is asked of the world on each update. It is
	// kept so that asking allocates nothing.
	choices []world.Choice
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

		// What is in reach is looked for here, once for each update, and what the interface
		// wants to know of it (the prompt) reads it from the context.
		s.Reach.Update(s.World, player)

		if s.InteractionMenu.Open() {
			s.updateMenu(player, interactionComponent)
		} else if s.Keyboard.IsKeyNewlyDown(interactionKey) && s.Reach.Found {
			s.InteractionMenu.Show(s.Reach.Target, s.Reach.Choices)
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
	s.choices = world.AppendChoices(s.choices[:0], s.World, player, target)
	s.InteractionMenu.Follow(target, s.choices)

	s.InteractionMenu.Point(s.Camera.Unproject(s.Mouse.Position()))
	if s.Keyboard.IsKeyDown(interactionKey) {
		return
	}

	if action, ok := s.InteractionMenu.Chosen(); ok && world.Interact(s.World, player, s.InteractionMenu.Target, action) {
		interactionComponent.Interacting = true

		// A switch to another body takes the component along, with no cooldown to wait out
		if s.InteractionComponentManager.HasComponent(player) {
			interactionComponent.CooldownTimer = int64(interactionCooldown * 1000)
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

	target, ok := world.InteractableInReachOf(s.World, player)
	return target, ok && target.Same(s.InteractionMenu.Target)
}
