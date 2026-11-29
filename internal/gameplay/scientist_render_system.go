package gameplay

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/rendering"
)

// scientistRenderSystem draws every scientist where its body is. Which frame each is drawn
// with is up to its scientistAnimation.
type scientistRenderSystem struct {
	*GameContext
	sprites    *scientistSprites
	animations map[int64]*scientistAnimation
}

func NewScientistRenderSystem(ctx *GameContext) system.System {
	return &scientistRenderSystem{
		GameContext: ctx,
		animations:  map[int64]*scientistAnimation{},
	}
}

func (s *scientistRenderSystem) Init() {
	s.sprites = loadScientistSprites(s.TextureLoader)
}

func (s *scientistRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()

	for _, entity := range s.ScientistCollection.Entities() {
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

	if healthComponent, ok := s.HealthComponentManager.GetComponent(entity); ok && healthComponent.Health <= 0 {
		// The health system has laid the body down, and the falling frames are drawn over
		// the whole of it
		x1, y1, x2, y2 := body.NonorientedBound()
		w := x2 - x1
		h := y2 - y1

		s.SpriteBatch.Draw(animation.deathFrame(elapsedMs), x1, y1, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2))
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
	if s.sprites.isInteracting(frame) {
		rotation += stdmath.Pi
	}
	s.SpriteBatch.Draw(frame, x1, y1, w, h, rendering.WithRotation(rotation), rendering.WithOrigin(w/2, h/2))

	// The head is always drawn, over the body
	s.SpriteBatch.Draw(s.sprites.head, x1, y1, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2))
}
