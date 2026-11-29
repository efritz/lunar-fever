package physics

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// collisionResolutionSystem pushes apart the bodies that overlap.
type collisionResolutionSystem struct {
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	entityCollection        *entity.Collection

	// colliders holds the bodies of the step being resolved. It is kept between steps so
	// that gathering them allocates nothing.
	colliders []collider
}

// collider is a body that can collide this step, with the bounds it is first tested by.
type collider struct {
	body  *Body
	bound math.Rect
}

func NewCollisionResolutionSystem(componentManager *component.Manager, collection *entity.Collection) system.System {
	return &collisionResolutionSystem{
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager),
		entityCollection:        collection,
	}
}

const iterations = 10 // TODO - rename

func (s *collisionResolutionSystem) Process(elapsedMs int64) {
	var contacts []*Contact

	// Every pair of bodies is tested below, so each body is looked up and bounded once here
	// and not once for every pair it is part of. The bodies keep the order of the entities,
	// which is the order contacts are found and resolved in.
	s.colliders = s.colliders[:0]
	for _, entity := range s.entityCollection.Entities() {
		component, ok := s.physicsComponentManager.GetComponent(entity)
		if !ok || component.CollisionsDisabled {
			continue
		}

		s.colliders = append(s.colliders, collider{body: component.Body, bound: component.Body.CoverBound()})
	}

	for i, collider1 := range s.colliders {
		for _, collider2 := range s.colliders[i+1:] {
			body1 := collider1.body
			body2 := collider2.body

			if body1.inverseMass == 0 && body2.inverseMass == 0 {
				continue
			}

			if !collider1.bound.Intersects(collider2.bound) {
				continue
			}

			for _, fixture1 := range body1.Fixtures {
				for _, fixture2 := range body2.Fixtures {
					if contact := NewContact(fixture1, body1, fixture2, body2); contact != nil {
						contacts = append(contacts, contact)
					}
				}
			}
		}
	}

	for j := 0; j < iterations; j++ {
		for _, contact := range contacts {
			contact.ApplyImpulse()
		}
	}

	for _, contact := range contacts {
		contact.Correct()
	}
}
