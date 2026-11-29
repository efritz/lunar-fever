package physics

import (
	"github.com/efritz/lunar-fever/internal/engine/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
)

// collisionResolutionSystem pushes apart the bodies that overlap.
type collisionResolutionSystem struct {
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	entityCollection        *entity.Collection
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

	entities := s.entityCollection.Entities()
	for i := 0; i < len(entities); i++ {
		for j := i + 1; j < len(entities); j++ {
			component1, ok1 := s.physicsComponentManager.GetComponent(entities[i])
			component2, ok2 := s.physicsComponentManager.GetComponent(entities[j])
			if !ok1 || !ok2 {
				continue
			}

			if component1.CollisionsDisabled || component2.CollisionsDisabled {
				continue
			}

			body1 := component1.Body
			body2 := component2.Body

			if body1.inverseMass == 0 && body2.inverseMass == 0 {
				continue
			}

			if !body1.CoverBound().Intersects(body2.CoverBound()) {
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
