package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
)

type roverRenderSystem struct {
	*client.GameContext
	baseTexture rendering.Texture
	axleTexture rendering.Texture
	tireTexture rendering.Texture

	animationDelta int64
	animationIndex int64
}

func NewRoverRenderSystem(ctx *client.GameContext) system.System {
	return &roverRenderSystem{GameContext: ctx}
}

func (s *roverRenderSystem) Init() {
	s.baseTexture = s.TextureLoader.Load("rover/base").Region(0, 0, 69, 123)
	s.axleTexture = s.TextureLoader.Load("rover/axle").Region(0, 0, 177, 45)
	s.tireTexture = s.TextureLoader.Load("rover/tire").Region(0, 0, 22, 45)
}

func (s *roverRenderSystem) Process(elapsedMs int64) {
	s.animationDelta += elapsedMs
	for s.animationDelta > 150 {
		s.animationDelta -= 150
		s.animationIndex += 1
	}

	s.SpriteBatch.Begin()

	for _, entity := range s.RoverCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		tireRotation := float32(0)
		if roverComponent, ok := s.RoverComponentManager.GetComponent(entity); ok {
			tireRotation = roverComponent.Steering
		}

		// The hull is drawn at twice the size of its art, about the middle of the body. The
		// collider is made to these sizes (world/rover.go) and not the other way around:
		// its bounds take in the tires.
		w, h := float32(138), float32(246)
		x1, y1 := component.Body.Position.X-w/2, component.Body.Position.Y-h/2
		// s.SpriteBatch.FillRect(x1, y1, w, h, rendering.Color{1, 1, 0, .35}, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w/2, h/2))

		w2 := float32(177)
		h2 := float32(45)
		axleOffset := float32(60)
		w3 := float32(22)
		h3 := h2

		v2 := component.Body.Rotation.Mul(math.Vector{-w2 / 2, -axleOffset}).Add(math.Vector{x1 + w/2 - w3, y1 + h/2 - h3/2})
		v3 := component.Body.Rotation.Mul(math.Vector{+w2 / 2, -axleOffset}).Add(math.Vector{x1 + w/2, y1 + h/2 - h3/2})

		// Axel and body
		s.SpriteBatch.Draw(s.axleTexture, (x1+w/2)-w2/2, (y1+h/2)-h2/2+axleOffset, w2, h2, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w2/2, h2/2-axleOffset))
		s.SpriteBatch.Draw(s.axleTexture, (x1+w/2)-w2/2, (y1+h/2)-h2/2-axleOffset, w2, h2, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w2/2, h2/2+axleOffset))
		s.SpriteBatch.Draw(s.baseTexture, x1, y1, w, h, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w/2, h/2))

		// Front tires
		s.SpriteBatch.Draw(s.tireTexture, v2.X, v2.Y, w3, h3, rendering.WithRotation(component.Body.Orient+tireRotation), rendering.WithOrigin(w3, h3/2))
		s.SpriteBatch.Draw(s.tireTexture, v3.X, v3.Y, w3, h3, rendering.WithRotation(component.Body.Orient+tireRotation), rendering.WithOrigin(0, h3/2), rendering.WithSpriteEffects(rendering.SpriteEffectFlipHorizontal))

		// Back tires
		s.SpriteBatch.Draw(s.tireTexture, (x1+w/2)-w2/2-w3, (y1+h/2)-h3/2+axleOffset, w3, h3, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w2/2+w3, h3/2-axleOffset))
		s.SpriteBatch.Draw(s.tireTexture, (x1+w/2)+w2/2, (y1+h/2)-h3/2+axleOffset, w3, h3, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(-w2/2, h3/2-axleOffset), rendering.WithSpriteEffects(rendering.SpriteEffectFlipHorizontal))
	}

	s.SpriteBatch.End()
}
