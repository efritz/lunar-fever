package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
)

type roverRenderSystem struct {
	*client.GameContext
	baseTexture rendering.Texture
	axleTexture rendering.Texture
	tireTexture rendering.Texture
}

func NewRoverRenderSystem(ctx *client.GameContext) system.System {
	return &roverRenderSystem{GameContext: ctx}
}

func (s *roverRenderSystem) Init() {
	s.baseTexture = s.Sprites.Rover.Base
	s.axleTexture = s.Sprites.Rover.Axle
	s.tireTexture = s.Sprites.Rover.Tire
}

func (s *roverRenderSystem) Process(elapsedMs int64) {
	s.SpriteBatch.Begin()

	for _, rover := range s.RoverCollection.Entities() {
		component, ok := s.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		tireRotation := float32(0)
		if roverComponent, ok := s.RoverComponentManager.GetComponent(rover); ok {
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

		s.drawCargo(rover, component.Body)

		s.drawCargo(rover, component.Body)

		// Front tires
		s.SpriteBatch.Draw(s.tireTexture, v2.X, v2.Y, w3, h3, rendering.WithRotation(component.Body.Orient+tireRotation), rendering.WithOrigin(w3, h3/2))
		s.SpriteBatch.Draw(s.tireTexture, v3.X, v3.Y, w3, h3, rendering.WithRotation(component.Body.Orient+tireRotation), rendering.WithOrigin(0, h3/2), rendering.WithSpriteEffects(rendering.SpriteEffectFlipHorizontal))

		// Back tires
		s.SpriteBatch.Draw(s.tireTexture, (x1+w/2)-w2/2-w3, (y1+h/2)-h3/2+axleOffset, w3, h3, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(w2/2+w3, h3/2-axleOffset))
		s.SpriteBatch.Draw(s.tireTexture, (x1+w/2)+w2/2, (y1+h/2)-h3/2+axleOffset, w3, h3, rendering.WithRotation(component.Body.Orient), rendering.WithOrigin(-w2/2, h3/2-axleOffset), rendering.WithSpriteEffects(rendering.SpriteEffectFlipHorizontal))
	}

	s.SpriteBatch.End()
}

// cargoCrateGap is the room between two crates of the cargo area, along the rover.
const cargoCrateGap = float32(16)

// cargoOffset returns where the crate in a slot of a cargo area of a number of slots is drawn,
// from the middle of the rover and along it: the slots are a row down the middle of the hull,
// the first at the front, with the row centered.
func cargoOffset(slot, slots int) float32 {
	pitch := 2*world.CrateHalfSize + cargoCrateGap
	return (float32(slot) - float32(slots-1)/2) * pitch
}

// drawCargo draws the crates that a rover carries on its hull, turned with it.
func (s *roverRenderSystem) drawCargo(rover entity.Entity, body *physics.Body) {
	roverComponent, ok := s.RoverComponentManager.GetComponent(rover)
	if !ok {
		return
	}

	slots := s.Tuning.Rover.CargoSlots
	for i, crate := range roverComponent.Cargo {
		objectComponent, ok := s.ObjectComponentManager.GetComponent(crate)
		if !ok {
			continue
		}

		half := objectComponent.Kind.HalfSize()
		center := body.Position.Add(body.Rotation.Mul(math.Vector{Y: cargoOffset(i, slots)}))
		inner := half - objectRimWidth

		s.SpriteBatch.FillRect(center.X-half, center.Y-half, 2*half, 2*half, objectRimColor, rendering.WithRotation(body.Orient), rendering.WithOrigin(half, half))
		s.SpriteBatch.FillRect(center.X-inner, center.Y-inner, 2*inner, 2*inner, objectColor(objectComponent.Kind), rendering.WithRotation(body.Orient), rendering.WithOrigin(inner, inner))
	}
}
