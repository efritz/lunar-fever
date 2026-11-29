package physics

import (
	"cmp"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// collisionResolutionSystem pushes apart the bodies that overlap.
type collisionResolutionSystem struct {
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	entityCollection        *entity.Collection
	index                   *BodyIndex

	// moving holds the bodies of the step being resolved that can be pushed, and pairs the
	// bodies whose bounds touch. Both are kept between steps so that gathering them
	// allocates nothing.
	moving []collider
	pairs  []colliderPair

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
// that are near enough to one another to test.
func NewCollisionResolutionSystem(componentManager *component.Manager, collection *entity.Collection, index *BodyIndex) system.System {
	s := &collisionResolutionSystem{
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager),
		entityCollection:        collection,
		index:                   index,
	}
	s.visit = s.visitNeighbor

	return s
}

const iterations = 10 // TODO - rename

func (s *collisionResolutionSystem) Process(elapsedMs int64) {
	var contacts []*Contact

	s.index.Refresh()

	// Two bodies that cannot be pushed are never tested against one another, and most
	// bodies are walls. So the pairs are found from the bodies that can be pushed, each of
	// which asks the index for what its bounds touch.
	s.moving = s.moving[:0]
	for i, indexed := range s.index.indexed {
		if indexed.component.CollisionsDisabled || indexed.body.inverseMass == 0 {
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

	for _, pair := range s.pairs {
		body1 := pair.collider1.body
		body2 := pair.collider2.body

		for _, fixture1 := range body1.Fixtures {
			for _, fixture2 := range body2.Fixtures {
				if contact := NewContact(fixture1, body1, fixture2, body2); contact != nil {
					contacts = append(contacts, contact)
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

	// Only the bodies that can be pushed were, and the index holds them where they were.
	for _, collider := range s.moving {
		s.index.place(&s.index.indexed[collider.indexed])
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
