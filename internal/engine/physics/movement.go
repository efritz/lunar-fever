package physics

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/engine/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/event"
)

// NewCollection returns the entities that have a physics component, which is what both
// physics systems run over. A world makes one and hands it to both.
func NewCollection(eventManager *event.Manager, componentManager *component.Manager) *entity.Collection {
	return entity.NewCollection(component.NewEntityMatcher(componentManager, physicsComponentType), eventManager)
}

// movementSystem moves every body by its velocity and damps the velocity.
type movementSystem struct {
	entityMovedEventManager *EntityMovedEventManager
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	collection              *entity.Collection
}

func NewPhysicsComponentSystem(eventManager *event.Manager, componentManager *component.Manager, collection *entity.Collection) system.System {
	return &movementSystem{
		entityMovedEventManager: NewEntityMovedEventManager(eventManager),
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager, eventManager),
		collection:              collection,
	}
}

const (
	// LinearDamping is the rate at which a body's linear velocity decays. A body steered
	// toward a velocity with gain g settles at g/(g+LinearDamping) of it.
	LinearDamping  = float32(2.0)
	angularDamping = float32(2.0)
)

func (s *movementSystem) Process(elapsedMs int64) {
	for _, entity := range s.collection.Entities() {
		s.move(entity, elapsedMs)
	}
}

func (s *movementSystem) move(entity entity.Entity, elapsedMs int64) {
	physicsComponent, ok := s.physicsComponentManager.GetComponent(entity)
	if !ok {
		return
	}

	body := physicsComponent.Body

	if body.inverseMass == 0 {
		return
	}

	body.LinearVelocity = body.LinearVelocity.Add(body.force.Muls(body.inverseMass * float32(elapsedMs)))
	body.AngularVelocity = body.AngularVelocity + (body.torque * body.inverseInertia * float32(elapsedMs))

	body.Position = body.Position.Add(body.LinearVelocity.Muls(float32(elapsedMs)))
	body.SetOrient(body.Orient + body.AngularVelocity*float32(elapsedMs))

	// Time-based exponential damping
	dt := float32(elapsedMs) / 1000.0
	linearDecay := float32(stdmath.Exp(float64(-LinearDamping * dt)))
	angularDecay := float32(stdmath.Exp(float64(-angularDamping * dt)))
	body.LinearVelocity = body.LinearVelocity.Muls(linearDecay)
	body.AngularVelocity = body.AngularVelocity * angularDecay
	// TODO - only if position or orient actually changed
	s.entityMovedEventManager.Dispatch(EntityMovedEvent{entity})

	// TODO - can do before dispatch?
	body.ClearForces()
}
