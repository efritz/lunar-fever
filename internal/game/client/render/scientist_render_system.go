package render

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// scientistRenderSystem draws every scientist where its body is. Which frame each is drawn
// with is up to its scientistAnimation.
type scientistRenderSystem struct {
	*client.GameContext
	sprites    *scientistSprites
	animations map[int64]*scientistAnimation
}

func NewScientistRenderSystem(ctx *client.GameContext) system.System {
	return &scientistRenderSystem{
		GameContext: ctx,
		animations:  map[int64]*scientistAnimation{},
	}
}

func (s *scientistRenderSystem) Init() {
	s.sprites = newScientistSprites(s.Sprites.Scientist)
}

func (s *scientistRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()

	for _, entity := range s.ScientistCollection.Entities() {
		// A scientist in the rover is not seen
		if _, driving := world.Driving(s.World, entity); driving {
			continue
		}

		s.render(elapsedMs, entity)
	}

	s.SpriteBatch.End()
}

func (s *scientistRenderSystem) render(elapsedMs int64, entity entity.Entity) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity)
	if !ok {
		return
	}
	body := physicsComponent.Body

	animation, ok := s.animations[entity.ID]
	if !ok {
		animation = newScientistAnimation(s.sprites)
		s.animations[entity.ID] = animation
	}

	if s.Fallen(entity) {
		// The health system has laid the body down, and the falling frames are drawn over
		// the whole of it
		bounds := body.NonorientedBound()
		w, h := bounds.Width(), bounds.Height()

		frame := animation.deathFrame(elapsedMs)
		s.SpriteBatch.Draw(frame.texture, bounds.Min.X, bounds.Min.Y, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2))

		// The head follows the neck down, and is as wide as the body it is drawn over
		if head, offset, ok := s.sprites.fallenHead(frame); ok {
			scale := w / fallFrameWidth
			center := body.Position.Add(body.Rotation.Mul(math.Vector{offset.X * scale, offset.Y * scale}))
			s.SpriteBatch.Draw(head, center.X-w/2, center.Y-w/2, w, w, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, w/2))
		}

		return
	}

	interacting := false
	if interactionComponent, ok := s.InteractionComponentManager.GetComponent(entity); ok {
		interacting = interactionComponent.Interacting
	}

	const spriteSize = 2 * constants.AgentApothem
	w := float32(spriteSize)
	h := float32(spriteSize)
	x1 := body.Position.X - w/2
	y1 := body.Position.Y - h/2

	// The interaction frames are drawn reaching toward the bottom of the image, which is
	// behind a body that faces the top of it, so they are turned around.
	frame := animation.bodyFrame(body.LinearVelocity.Len(), interacting, elapsedMs)
	rotation := body.Orient
	if frame.isInteracting() {
		rotation += stdmath.Pi
	}
	s.SpriteBatch.Draw(frame.texture, x1, y1, w, h, rendering.WithRotation(rotation), rendering.WithOrigin(w/2, h/2))

	// The head is always drawn, over the body
	s.SpriteBatch.Draw(s.sprites.head(), x1, y1, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2))
}
