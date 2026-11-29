package physics

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/event"
	"github.com/stretchr/testify/assert"
)

const delta = 1e-4

// newBox returns a body with a single box fixture of the given half-extents centered on
// the body, placed at (x, y). A density of zero makes the body static.
func newBox(x, y, hw, hh, density float32) *Body {
	body := NewBody("box", []Fixture{NewBasicFixture(0, 0, hw, hh, density, 0, 0, 0)})
	body.Position = math.Vector{X: x, Y: y}
	return body
}

func newBoxWithMaterial(x, y, hw, hh, density, restitution, staticFriction, dynamicFriction float32) *Body {
	body := NewBody("box", []Fixture{NewBasicFixture(0, 0, hw, hh, density, restitution, staticFriction, dynamicFriction)})
	body.Position = math.Vector{X: x, Y: y}
	return body
}

func assertVectorInDelta(t *testing.T, expected, actual math.Vector, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, delta, msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, delta, msgAndArgs...)
}

// world wires up an event manager, entity manager, and component manager the way the game
// does so that the physics systems can be driven end to end.
type world struct {
	eventManager     *event.Manager
	entityManager    *entity.Manager
	componentManager *component.Manager
	physics          *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	collection       *entity.Collection
}

func newWorld() *world {
	eventManager := event.NewManager()
	componentManager := component.NewManager(eventManager)

	return &world{
		eventManager:     eventManager,
		entityManager:    entity.NewManager(eventManager),
		componentManager: componentManager,
		physics:          component.NewTypedManager[*PhysicsComponent](componentManager, eventManager),
		collection:       NewCollection(eventManager, componentManager),
	}
}

func (w *world) add(c *PhysicsComponent) entity.Entity {
	e := w.entityManager.Create()
	w.physics.AddComponent(e, c)
	return e
}

type movedRecorder struct {
	moved []entity.Entity
}

func (r *movedRecorder) OnEntityMoved(e EntityMovedEvent) {
	r.moved = append(r.moved, e.Entity)
}
