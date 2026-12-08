package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// healthSystem announces the death of an entity that has been hurt and has no health left,
// and lays a scientist that died down where it stood. It does nothing from one update to
// the next: it acts when something is damaged.
type healthSystem struct {
	*World
}

func NewHealthSystem(ctx *World) system.System {
	return newHealthSystem(ctx)
}

func newHealthSystem(ctx *World) *healthSystem {
	return &healthSystem{World: ctx}
}

func (s *healthSystem) Init() {
	s.EntityDamaged.Subscribe(s.onEntityDamaged)
}

func (s *healthSystem) Process(elapsedMs int64) {}

func (s *healthSystem) onEntityDamaged(e EntityDamagedEvent) {
	healthComponent, ok := s.HealthComponentManager.GetComponent(e.Entity)
	if !ok {
		return
	}

	if !healthComponent.Alive() && !healthComponent.dead {
		healthComponent.dead = true
		s.layDown(e.Entity)
		s.EntityDied.Publish(EntityDeathEvent{e.Entity})
	}
}

// layDown gives a scientist that has died the collider of a body lying on the floor. It is
// done here, where the death is decided, so that the body is the same whether or not
// anything is drawing it.
func (s *healthSystem) layDown(entity entity.Entity) {
	if !s.GroupManager.HasGroup(entity, constants.KindScientist) {
		return
	}

	if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(entity); ok {
		physicsComponent.Body = newFallenScientistBody(physicsComponent.Body)
	}
}

// Damage takes health from an entity and announces that it has been hurt. An entity without
// health is left alone.
func Damage(ctx *World, entity entity.Entity, amount float32) {
	healthComponent, ok := ctx.HealthComponentManager.GetComponent(entity)
	if !ok {
		return
	}

	healthComponent.Health -= amount
	ctx.EntityDamaged.Publish(EntityDamagedEvent{entity})
}

// Revive gives an entity all its health back, as if it had not run out of it, and stands up a
// scientist that was laid down where it died, so that its death is announced again if it runs
// out once more. It is for a body that is put back as it was, as the simulator does between
// scenarios. An entity without health is left alone.
func Revive(ctx *World, entity entity.Entity) {
	healthComponent, ok := ctx.HealthComponentManager.GetComponent(entity)
	if !ok {
		return
	}

	healthComponent.Health = healthComponent.MaxHealth
	healthComponent.dead = false

	if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok && physicsComponent.Body.Name == constants.BodyFallenScientist {
		standing := NewScientistBody()
		standing.Position = physicsComponent.Body.Position
		standing.SetOrient(physicsComponent.Body.Orient)
		physicsComponent.Body = standing
	}
}
