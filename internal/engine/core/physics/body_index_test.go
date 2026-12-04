package physics

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/stretchr/testify/assert"
)

// indexed returns the entities that the index finds in an area, in the order of their ids.
func indexed(w *world, minX, minY, maxX, maxY float32) []entity.Entity {
	entities := []entity.Entity{}
	area := math.Rect{Min: math.Vector{X: minX, Y: minY}, Max: math.Vector{X: maxX, Y: maxY}}
	w.index.Query(area, func(entity entity.Entity, _ math.Rect) bool {
		entities = append(entities, entity)
		return true
	})
	slices.SortFunc(entities, func(a, b entity.Entity) int { return int(a.ID - b.ID) })

	return entities
}

func TestBodyIndexRefresh(t *testing.T) {
	w := newWorld()
	body1 := newBox(0, 0, 1, 1, 1)
	e1 := w.add(&PhysicsComponent{Body: body1})
	e2 := w.add(&PhysicsComponent{Body: newBox(10, 0, 1, 1, 0), CollisionsDisabled: true})
	e3 := w.add(&PhysicsComponent{Body: newBox(100, 100, 1, 1, 1)}) // outside the area

	assert.Empty(t, indexed(w, -50, -50, 200, 200), "nothing is found before the first refresh")

	w.index.Refresh()
	assert.Equal(t, []entity.Entity{e1, e2, e3}, indexed(w, -50, -50, 200, 200))
	assert.Equal(t, []entity.Entity{e1}, indexed(w, -2, -2, 2, 2))
	assert.Equal(t, []entity.Entity{e3}, indexed(w, 99, 99, 100, 100))

	// A body that moves is found where it was until the index looks again.
	body1.Position = math.Vector{X: -10}
	assert.Equal(t, []entity.Entity{e1}, indexed(w, -2, -2, 2, 2))
	w.index.Refresh()
	assert.Empty(t, indexed(w, -2, -2, 2, 2))
	assert.Equal(t, []entity.Entity{e1}, indexed(w, -12, -2, -8, 2))

	// A component that is given another body is found by the bounds of that one.
	component1, _ := w.physics.GetComponent(e1)
	component1.Body = newBox(10, 10, 1, 1, 1)
	w.index.Refresh()
	assert.Empty(t, indexed(w, -12, -2, -8, 2))
	assert.Equal(t, []entity.Entity{e1}, indexed(w, 8, 8, 12, 12))

	// A body without mass is where it was put when it joined, until the members of the
	// collection next change.
	component2, _ := w.physics.GetComponent(e2)
	component2.Body = newBox(10, 10, 1, 1, 0)
	w.index.Refresh()
	assert.Contains(t, indexed(w, 8, -2, 12, 2), e2)
	e5 := w.add(&PhysicsComponent{Body: newBox(-5, -5, 1, 1, 1)})
	w.index.Refresh()
	assert.NotContains(t, indexed(w, 8, -2, 12, 2), e2)
	assert.Contains(t, indexed(w, 8, 8, 12, 12), e2)

	// An entity that is removed, or loses its body, is dropped, and one that is added since
	// is found.
	w.entityManager.Remove(e1)
	w.physics.RemoveComponent(e3)
	e4 := w.add(&PhysicsComponent{Body: newBox(0, 0, 1, 1, 1)})
	w.index.Refresh()
	assert.Equal(t, []entity.Entity{e2, e5, e4}, indexed(w, -50, -50, 200, 200))
}

func TestBodyIndexQueryRadius(t *testing.T) {
	w := newWorld()
	e1 := w.add(&PhysicsComponent{Body: newBox(0, 0, 1, 1, 1)})
	w.add(&PhysicsComponent{Body: newBox(8, 0, 1, 1, 1)})
	w.index.Refresh()

	var entities []entity.Entity
	w.index.QueryRadius(math.Vector{X: -3}, 2.5, func(entity entity.Entity, _ math.Rect) bool {
		entities = append(entities, entity)
		return true
	})
	assert.Equal(t, []entity.Entity{e1}, entities)
}

// TestCollisionResolutionKeepsTheIndexCurrent checks that a system that runs after collision
// resolution finds a body where the resolution left it.
func TestCollisionResolutionKeepsTheIndexCurrent(t *testing.T) {
	w := newWorld()
	system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

	body := newBox(0, 0, 1, 1, 1)
	e := w.add(&PhysicsComponent{Body: body})
	w.add(&PhysicsComponent{Body: newBox(1.5, 0, 1, 4, 0)})

	system.Process(16)

	bounds, ok := w.index.Bounds(e)
	assert.True(t, ok)
	assert.Less(t, body.Position.X, float32(0), "the body was pushed off the wall")
	assert.Equal(t, body.CoverBound(), bounds)
}

// TestCollisionResolutionOrderOfContacts checks that bodies are resolved in the order of
// their entities whichever cells of the index they are listed in, by comparing a crowd
// resolved through an index of small cells with the same crowd through an index of one.
func TestCollisionResolutionOrderOfContacts(t *testing.T) {
	run := func(cellSize float32) []math.Vector {
		w := newWorld()
		area := math.Rect{Min: math.Vector{X: -16, Y: -16}, Max: math.Vector{X: 16, Y: 16}}
		w.index = NewBodyIndex(w.componentManager, w.collection, area, cellSize)
		system := NewCollisionResolutionSystem(w.componentManager, w.collection, w.index, &w.collided)

		var bodies []*Body
		for i := range 40 {
			density := float32(1)
			if i%5 == 0 {
				density = 0
			}

			// A spiral of boxes that each overlap a few of the others.
			angle := float32(i) * 0.7
			reach := 1 + float32(i)*0.3
			body := newBox(reach*math.Cos32(angle), reach*math.Sin32(angle), 1, 1, density)
			body.LinearVelocity = math.Vector{X: -body.Position.X / 100, Y: -body.Position.Y / 100}
			bodies = append(bodies, body)
			w.add(&PhysicsComponent{Body: body})
		}

		for range 20 {
			system.Process(16)
		}

		var positions []math.Vector
		for _, body := range bodies {
			positions = append(positions, body.Position)
		}

		return positions
	}

	assert.Equal(t, run(1000), run(2))
}
