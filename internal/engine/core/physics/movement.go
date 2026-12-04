package physics

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/event"
)

// NewCollection returns the entities that have a physics component, which is what both
// physics systems run over. A world makes one and hands it to both.
func NewCollection(entities *entity.Manager, componentManager *component.Manager) *entity.Collection {
	return entity.NewCollection(component.NewEntityMatcher(componentManager, physicsComponentType), entities)
}

// EntityMovedEvent says that the movement system has moved the body of an entity or turned
// it. A body that a step left where it was and as it was turned is not announced.
type EntityMovedEvent struct{ Entity entity.Entity }

// movementSystem moves every body by its velocity and damps the velocity.
type movementSystem struct {
	moved                   *event.Topic[EntityMovedEvent]
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	collection              *entity.Collection

	// movable holds the entities of the collection whose bodies have mass, in the order of
	// the collection. Most bodies are walls, which nothing moves, so a step does not look at
	// them. It is listed again whenever the collection's members change (version). A body is
	// told apart by its mass when its entity is listed: a component given a body of another
	// kind after that is moved or left by the kind it had.
	movable []entity.Entity
	version uint64
	listed  bool
}

// NewMovementSystem returns the system that moves bodies by their velocity. It publishes to the given
// topic for each body that a step moves or turns.
func NewMovementSystem(componentManager *component.Manager, collection *entity.Collection, moved *event.Topic[EntityMovedEvent]) system.System {
	return &movementSystem{
		moved:                   moved,
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager),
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
	if version := s.collection.Version(); !s.listed || version != s.version {
		s.version, s.listed = version, true
		s.list()
	}

	// Every body is damped by the same amount in a step, which depends only on its length.
	dt := float32(elapsedMs) / 1000.0
	linearDecay := float32(stdmath.Exp(float64(-LinearDamping * dt)))
	angularDecay := float32(stdmath.Exp(float64(-angularDamping * dt)))

	for _, entity := range s.movable {
		s.move(entity, elapsedMs, linearDecay, angularDecay)
	}
}

// list makes movable the entities of the collection that have a body with mass.
func (s *movementSystem) list() {
	s.movable = s.movable[:0]
	for _, entity := range s.collection.Entities() {
		if physicsComponent, ok := s.physicsComponentManager.GetComponent(entity); ok && !physicsComponent.Body.Static() {
			s.movable = append(s.movable, entity)
		}
	}
}

// move takes a body through a step of elapsedMs, and damps its velocities by the given
// factors, which are those of a step of that length.
func (s *movementSystem) move(entity entity.Entity, elapsedMs int64, linearDecay, angularDecay float32) {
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

	// A step is no longer than half the narrower side of the body, however fast it is
	// going and however long the update, so that a body cannot pass through one that is
	// thinner than it is fast. It keeps its velocity, and covers the ground over more steps.
	step := body.LinearVelocity.Muls(float32(elapsedMs))
	if length := step.Len(); length > body.maxStep && body.maxStep > 0 {
		step = step.Muls(body.maxStep / length)
	}

	position, orient := body.Position, body.Orient
	body.Position = body.Position.Add(step)
	body.SetOrient(body.Orient + body.AngularVelocity*float32(elapsedMs))

	// Time-based exponential damping
	body.LinearVelocity = body.LinearVelocity.Muls(linearDecay)
	body.AngularVelocity = body.AngularVelocity * angularDecay

	// The forces are spent before anyone is told, so that what a subscriber applies is
	// kept for the next step.
	body.ClearForces()

	// A body at rest is where it was and is not announced.
	if body.Position != position || body.Orient != orient {
		s.moved.Publish(EntityMovedEvent{entity})
	}
}
