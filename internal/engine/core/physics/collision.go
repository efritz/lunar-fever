package physics

import (
	"cmp"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/event"
)

// EntitiesCollidedEvent says that the bodies of two entities overlapped on a step and were
// pushed apart. It is published once for the pair on every step that they overlap, so two
// bodies that rest against one another are announced on each. What tells a blow from a
// touch is ClosingSpeed.
type EntitiesCollidedEvent struct {
	// Entity1 is the entity with the lower id.
	Entity1 entity.Entity
	Entity2 entity.Entity

	// Normal is the unit direction in which the bodies touch, from the first toward the
	// second.
	Normal math.Vector

	// Velocity1 and Velocity2 are the linear velocities the bodies met with, before they
	// were pushed apart.
	Velocity1 math.Vector
	Velocity2 math.Vector
}

// ClosingSpeed returns how fast the bodies were coming together along the normal when they
// met. It is negative for bodies that overlap while moving apart. The spin of the bodies
// is not counted.
func (e EntitiesCollidedEvent) ClosingSpeed() float32 {
	return e.Velocity1.Sub(e.Velocity2).Dot(e.Normal)
}

// collisionResolutionSystem pushes apart the bodies that overlap.
type collisionResolutionSystem struct {
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	entityCollection        *entity.Collection
	index                   *BodyIndex
	collided                *event.Topic[EntitiesCollidedEvent]

	// moving holds the bodies of the step being resolved that can be pushed, and pairs the
	// bodies whose bounds touch. Both are kept between steps so that gathering them
	// allocates nothing, and so are the contacts between them and the collisions that are
	// announced once the step is done.
	moving     []collider
	pairs      []colliderPair
	contacts   []Contact
	collisions []EntitiesCollidedEvent

	// candidate is the body whose neighbors are being asked of the index, and visit is
	// visitNeighbor, held so that asking does not make a closure for every body.
	candidate collider
	visit     func(entity entity.Entity, bounds math.Rect) bool
}

// collider is a body that can collide this step. One that can be pushed has its place in the
// index, which is brought up to date once it has been.
type collider struct {
	entity  entity.Entity
	body    *Body
	indexed int
}

// colliderPair is two bodies whose bounds touch, the one of the entity with the lower id
// first.
type colliderPair struct {
	collider1 collider
	collider2 collider
}

// NewCollisionResolutionSystem creates the system that pushes apart the bodies of a
// collection. It keeps the index of those bodies up to date, and finds through it the bodies
// that are near enough to one another to test. It publishes to the given topic for each pair
// of bodies that it pushed apart.
func NewCollisionResolutionSystem(componentManager *component.Manager, collection *entity.Collection, index *BodyIndex, collided *event.Topic[EntitiesCollidedEvent]) system.System {
	s := &collisionResolutionSystem{
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager),
		entityCollection:        collection,
		index:                   index,
		collided:                collided,
	}
	s.visit = s.visitNeighbor

	return s
}

// impulsePasses is how many times a step applies the impulses of every contact. An impulse
// at one contact undoes some of what another did, and each pass leaves less to undo.
const impulsePasses = 10

func (s *collisionResolutionSystem) Process(elapsedMs int64) {
	s.index.Refresh()

	// Two bodies that cannot be pushed are never tested against one another, and most
	// bodies are walls. So the pairs are found from the bodies that can be pushed, each of
	// which asks the index for what its bounds touch.
	s.moving = s.moving[:0]
	for _, i := range s.index.dynamic {
		indexed := &s.index.indexed[i]
		if indexed.component.CollisionsDisabled || indexed.component.Body.Static() {
			continue
		}

		s.moving = append(s.moving, collider{entity: indexed.entity, body: indexed.body, indexed: i})
	}

	s.pairs = s.pairs[:0]
	for _, collider := range s.moving {
		if bounds, ok := s.index.Bounds(collider.entity); ok {
			s.candidate = collider
			s.index.Query(bounds, s.visit)
		}
	}

	// The index gives pairs in no useful order. Contacts are found and resolved in the order
	// of the entities, as they would be were every pair of bodies tested, which keeps the
	// outcome of a step from depending on how the index is laid out.
	slices.SortFunc(s.pairs, func(a, b colliderPair) int {
		return cmp.Or(
			cmp.Compare(a.collider1.entity.ID, b.collider1.entity.ID),
			cmp.Compare(a.collider2.entity.ID, b.collider2.entity.ID),
		)
	})

	s.collisions = s.collisions[:0]
	s.contacts = s.contacts[:0]
	for _, pair := range s.pairs {
		body1 := pair.collider1.body
		body2 := pair.collider2.body
		announced := false

		for _, fixture1 := range body1.Fixtures {
			for _, fixture2 := range body2.Fixtures {
				contact, ok := NewContact(fixture1, fixture2)
				if !ok {
					continue
				}
				s.contacts = append(s.contacts, contact)

				// A pair is announced once, by the first of its fixtures found to touch, with
				// the velocities the bodies have before any contact is resolved.
				if !announced {
					announced = true
					s.collisions = append(s.collisions, EntitiesCollidedEvent{
						Entity1:   pair.collider1.entity,
						Entity2:   pair.collider2.entity,
						Normal:    contact.normal,
						Velocity1: body1.LinearVelocity,
						Velocity2: body2.LinearVelocity,
					})
				}
			}
		}
	}

	for range impulsePasses {
		for i := range s.contacts {
			s.contacts[i].ApplyImpulse()
		}
	}

	fraction := correctionFraction(elapsedMs)
	for i := range s.contacts {
		s.contacts[i].Correct(fraction)
	}

	// Only the bodies that can be pushed were, and the index holds them where they were.
	for _, collider := range s.moving {
		s.index.place(&s.index.indexed[collider.indexed])
	}

	// Collisions are announced last, when every body is where the step leaves it and the
	// index agrees, so that a subscriber may do to a body whatever a later system may.
	for _, collision := range s.collisions {
		s.collided.Publish(collision)
	}
}

// visitNeighbor adds the pair of the candidate and a body whose bounds touch its own. A pair
// of bodies that can both be pushed is found from each of them, and is added from the one
// with the lower id.
func (s *collisionResolutionSystem) visitNeighbor(entity entity.Entity, _ math.Rect) bool {
	if entity == s.candidate.entity {
		return true
	}

	component, ok := s.physicsComponentManager.GetComponent(entity)
	if !ok || component.CollisionsDisabled {
		return true
	}

	neighbor := collider{entity: entity, body: component.Body}

	switch {
	case neighbor.body.inverseMass != 0 && neighbor.entity.ID < s.candidate.entity.ID:
	case neighbor.entity.ID < s.candidate.entity.ID:
		s.pairs = append(s.pairs, colliderPair{collider1: neighbor, collider2: s.candidate})
	default:
		s.pairs = append(s.pairs, colliderPair{collider1: s.candidate, collider2: neighbor})
	}

	return true
}
