package render

import (
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
)

// infectedTint is the color an infected scientist is drawn in, in place of white: a sickly
// green, which is a placeholder for how the hive mind is to look.
var infectedTint = rendering.Color{R: 0.55, G: 1, B: 0.5, A: 1}

// roleTint is the color a scientist of a role is drawn in, in place of white: the scientist's is
// none, and a freight handler's is a warm orange, a placeholder for a uniform. An infected scientist
// is drawn in the green of infection, drawn toward its role's color so that the role is seen still.
func roleTint(role world.Role) rendering.Color {
	switch role {
	case world.RoleFreightHandler:
		return rendering.Color{R: 1, G: 0.68, B: 0.3, A: 1}
	default:
		return rendering.White
	}
}

// tintOf returns the color that a scientist of a role is drawn in.
func tintOf(role world.Role, infected bool) rendering.Color {
	return infectedOr(roleTint(role), infected)
}

// headTintOf returns the color that the head of a scientist is drawn in: the color of their hair,
// where they have an identity, which is what the head is a picture of, drawn toward the green of
// infection as the body is. A scientist with none is drawn as the body is, in the tint of the role.
func headTintOf(hair *crew.Color, role world.Role, infected bool) rendering.Color {
	if hair == nil {
		return tintOf(role, infected)
	}

	return infectedOr(rendering.Color{R: float32(hair.R) / 255, G: float32(hair.G) / 255, B: float32(hair.B) / 255, A: 1}, infected)
}

// infectedOr returns a tint as it is, or, for an infected scientist, the green of infection drawn
// toward it so that it is seen still.
func infectedOr(tint rendering.Color, infected bool) rendering.Color {
	if !infected {
		return tint
	}

	const toward = 0.4
	return rendering.Color{
		R: infectedTint.R + (tint.R-1)*toward,
		G: infectedTint.G + (tint.G-1)*toward,
		B: infectedTint.B + (tint.B-1)*toward,
		A: 1,
	}
}

// scientistRenderSystem draws every scientist where its body is. Which frame each is drawn
// with is up to its scientistAnimation.
type scientistRenderSystem struct {
	*client.GameContext
	sprites *scientistSprites

	// animations are by the id of the entity, as the components of a manager are: ids are
	// counted from one and never used again, so a slice is read where a map would be hashed.
	// An entity that is removed gives its slot up.
	animations []*scientistAnimation

	// drivers are the scientists at the wheel of a rover, found once for each frame and not
	// by asking every rover about every scientist.
	drivers []entity.Entity
}

func NewScientistRenderSystem(ctx *client.GameContext) system.System {
	return &scientistRenderSystem{GameContext: ctx}
}

func (s *scientistRenderSystem) Init() {
	s.sprites = newScientistSprites(s.Sprites.Scientist)
	s.EntityManager.Removed.Subscribe(s.onEntityRemoved)
}

func (s *scientistRenderSystem) onEntityRemoved(e entity.RemovedEvent) {
	if id := int(e.Entity.ID); id < len(s.animations) {
		s.animations[id] = nil
	}
}

// animation returns the animation of a scientist, which it begins the first time it is asked.
func (s *scientistRenderSystem) animation(e entity.Entity) *scientistAnimation {
	id := int(e.ID)
	if id >= len(s.animations) {
		s.animations = append(s.animations, make([]*scientistAnimation, id+1-len(s.animations))...)
	}

	if s.animations[id] == nil {
		s.animations[id] = newScientistAnimation(s.sprites)
	}

	return s.animations[id]
}

// findDrivers lists the scientists at the wheel of a rover, which are not seen.
func (s *scientistRenderSystem) findDrivers() {
	s.drivers = s.drivers[:0]

	for _, rover := range s.RoverCollection.Entities() {
		if roverComponent, ok := s.RoverComponentManager.GetComponent(rover); ok && roverComponent.Driven {
			s.drivers = append(s.drivers, roverComponent.Driver)
		}
	}
}

func (s *scientistRenderSystem) Process(elapsedMs int64) {
	s.findDrivers()

	s.SpriteBatch.Begin()

	for _, entity := range s.ScientistCollection.Entities() {
		// A scientist in the rover is not seen
		if slices.Contains(s.drivers, entity) {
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

	animation := s.animation(entity)

	role, infected := world.RoleKept(s.World, entity), s.Infected(entity)
	tint := tintOf(role, infected)
	headTint := headTintOf(s.hairOf(entity), role, infected)

	if s.Fallen(entity) {
		// The health system has laid the body down, and the falling frames are drawn over
		// the whole of it
		bounds := body.NonorientedBound()
		w, h := bounds.Width(), bounds.Height()

		frame := animation.deathFrame(elapsedMs)
		s.SpriteBatch.Draw(frame.texture, bounds.Min.X, bounds.Min.Y, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2), rendering.WithColor(tint))

		// The head follows the neck down, and is as wide as the body it is drawn over
		if head, offset, ok := s.sprites.fallenHead(frame); ok {
			scale := w / fallFrameWidth
			center := body.Position.Add(body.Rotation.Mul(math.Vector{offset.X * scale, offset.Y * scale}))
			s.SpriteBatch.Draw(head, center.X-w/2, center.Y-w/2, w, w, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, w/2), rendering.WithColor(headTint))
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

	s.drawSuit(entity, body.Position, body.Orient)

	// The interaction frames are drawn reaching toward the bottom of the image, which is
	// behind a body that faces the top of it, so they are turned around.
	frame := animation.bodyFrame(body.LinearVelocity.Len(), interacting, world.LowOnAir(s.World, entity), elapsedMs)
	rotation := body.Orient
	if frame.isInteracting() {
		rotation += stdmath.Pi
	}
	s.SpriteBatch.Draw(frame.texture, x1, y1, w, h, rendering.WithRotation(rotation), rendering.WithOrigin(w/2, h/2), rendering.WithColor(tint))

	// The head is always drawn, over the body
	s.SpriteBatch.Draw(s.sprites.head(), x1, y1, w, h, rendering.WithRotation(body.Orient), rendering.WithOrigin(w/2, h/2), rendering.WithColor(headTint))
}

// hairOf returns the color of the hair of a scientist, and nil for one with no identity.
func (s *scientistRenderSystem) hairOf(scientist entity.Entity) *crew.Color {
	if identity, ok := s.IdentityComponentManager.GetComponent(scientist); ok {
		return &identity.Hair
	}

	return nil
}

// suitColor is the color of the outline of a worn suit, and sealedColor the ring that shows its
// helmet is shut: placeholders, drawn behind the body.
var (
	suitColor   = rendering.Color{R: 0.95, G: 0.62, B: 0.1, A: 0.55}
	sealedColor = rendering.Color{R: 0.6, G: 0.95, B: 1, A: 0.9}
)

// drawSuit draws the outline of the suit that a scientist has on, and a bright ring around it
// when the helmet is shut, behind their body.
func (s *scientistRenderSystem) drawSuit(scientist entity.Entity, position math.Vector, orient float32) {
	if _, worn := world.WearsSuit(s.World, scientist); !worn {
		return
	}

	const size = constants.AgentApothem * 2
	if world.Sealed(s.World, scientist) {
		const ring = size + 8
		s.SpriteBatch.FillRect(position.X-ring/2, position.Y-ring/2, ring, ring, sealedColor, rendering.WithRotation(orient), rendering.WithOrigin(ring/2, ring/2))
	}

	s.SpriteBatch.FillRect(position.X-size/2, position.Y-size/2, size, size, suitColor, rendering.WithRotation(orient), rendering.WithOrigin(size/2, size/2))
}
