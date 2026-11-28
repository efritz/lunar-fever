package world

import (
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
)

// healthSystem announces the death of an entity that has been hurt and has no health left.
// It does nothing from one update to the next: it acts when something is damaged.
type healthSystem struct {
	*World
	entityDeathEventManager *EntityDeathEventManager
}

func NewHealthSystem(ctx *World) system.System {
	return newHealthSystem(ctx)
}

func newHealthSystem(ctx *World) *healthSystem {
	return &healthSystem{
		World:                   ctx,
		entityDeathEventManager: NewEntityDeathEventManager(ctx.EventManager),
	}
}

func (s *healthSystem) Init() {
	NewEntityDamagedEventManager(s.EventManager).AddListener(s)
}

func (s *healthSystem) Exit() {}

func (s *healthSystem) Process(elapsedMs int64) {}

func (s *healthSystem) OnEntityDamaged(e EntityDamagedEvent) {
	healthComponent, ok := s.HealthComponentManager.GetComponent(e.Entity)
	if !ok {
		return
	}

	if healthComponent.Health <= 0 && !healthComponent.dead {
		healthComponent.dead = true
		s.entityDeathEventManager.Dispatch(EntityDeathEvent{e.Entity})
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
	NewEntityDamagedEventManager(ctx.EventManager).Dispatch(EntityDamagedEvent{entity})
}
