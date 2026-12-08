package client

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// Reach is what the player could work at, if they are free to, and what it offers. It is
// looked for once for each update, by the system that reads the interaction key
// (controls.interactionSystem), and kept here, so that whatever else wants to know (the
// prompt beside the player, which is drawn on every frame) reads it and does not search the
// world for it again. It is as old as the last update.
type Reach struct {
	// Found is true if there is something in the player's reach that they are free to work at,
	// and Target is that, and Choices what it offers.
	Found   bool
	Target  world.Interactable
	Choices []world.Choice

	// Offers is true if any of the choices can be made, which is when the player is shown the
	// key to open the menu with. The rover offers its driver nothing until it has stopped where
	// there is room to get out.
	Offers bool
}

// Update looks for what the player could work at now. It reuses what it kept of the last
// look, and allocates nothing once that has been as large as it gets.
func (r *Reach) Update(w *world.World, player entity.Entity) {
	r.Choices = r.Choices[:0]
	r.Offers = false

	target, ok := world.InteractableFor(w, player)
	if r.Found = ok; !ok {
		return
	}

	r.Target = target
	r.Choices = world.AppendMenuChoices(r.Choices, w, player, target)

	for _, choice := range r.Choices {
		if choice.Enabled {
			r.Offers = true
			return
		}
	}
}
