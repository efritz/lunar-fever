package component

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/event"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	positionType struct{}
	velocityType struct{}

	position struct{ X, Y float32 }
	velocity struct{ DX, DY float32 }
)

func (*position) ComponentType() positionType { return positionType{} }
func (*velocity) ComponentType() velocityType { return velocityType{} }

type changeCounter struct{ changed []int64 }

func (c *changeCounter) OnEntityChanged(e entity.EntityChangedEvent) {
	c.changed = append(c.changed, e.Entity.ID)
}

func setup() (*event.Manager, *entity.Manager, *Manager, *changeCounter) {
	eventManager := event.NewManager()
	counter := &changeCounter{}
	entity.NewEntityChangedEventManager(eventManager).AddListener(counter)
	return eventManager, entity.NewManager(eventManager), NewManager(eventManager), counter
}

func TestManagerAddGetRemove(t *testing.T) {
	_, entities, m, counter := setup()
	a := entities.Create()
	b := entities.Create()

	assert.False(t, m.HasComponent(a, positionType{}))
	_, ok := m.GetComponent(a, positionType{})
	assert.False(t, ok)

	p := &position{X: 1, Y: 2}
	m.AddComponent(a, p, positionType{})
	assert.True(t, m.HasComponent(a, positionType{}))
	assert.False(t, m.HasComponent(a, velocityType{}))
	assert.False(t, m.HasComponent(b, positionType{}))
	_, ok = m.GetComponent(a, velocityType{})
	assert.False(t, ok)

	got, ok := m.GetComponent(a, positionType{})
	require.True(t, ok)
	assert.Same(t, p, got)
	assert.Equal(t, []int64{a.ID}, counter.changed)

	// Adding a component of a type the entity already has keeps the existing one.
	m.AddComponent(a, &position{X: 9}, positionType{})
	got, _ = m.GetComponent(a, positionType{})
	assert.Same(t, p, got)
	assert.Equal(t, []int64{a.ID}, counter.changed)

	counter.changed = nil
	m.RemoveComponent(a, positionType{})
	m.RemoveComponent(a, positionType{})
	m.RemoveComponent(a, velocityType{})
	m.RemoveComponent(b, positionType{})
	assert.False(t, m.HasComponent(a, positionType{}))
	assert.Equal(t, []int64{a.ID}, counter.changed, "only an actual removal dispatches")
}

func TestEntityRemovalClearsComponents(t *testing.T) {
	_, entities, m, counter := setup()
	a := entities.Create()
	b := entities.Create()
	m.AddComponent(a, &position{}, positionType{})
	m.AddComponent(a, &velocity{}, velocityType{})
	m.AddComponent(b, &position{}, positionType{})

	counter.changed = nil
	entities.Remove(a)
	assert.False(t, m.HasComponent(a, positionType{}))
	assert.False(t, m.HasComponent(a, velocityType{}))
	assert.True(t, m.HasComponent(b, positionType{}))
	assert.Empty(t, counter.changed)
}

func TestEntityMatcher(t *testing.T) {
	_, entities, m, _ := setup()
	a := entities.Create()

	tests := []struct {
		name  string
		types []ComponentType
		want  bool
	}{
		{"no types", nil, true},
		{"present", []ComponentType{positionType{}}, true},
		{"missing", []ComponentType{velocityType{}}, false},
		{"one missing", []ComponentType{positionType{}, velocityType{}}, false},
	}

	m.AddComponent(a, &position{}, positionType{})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NewEntityMatcher(m, tt.types...).Matches(a))
		})
	}

	m.AddComponent(a, &velocity{}, velocityType{})
	assert.True(t, NewEntityMatcher(m, positionType{}, velocityType{}).Matches(a))
}

func TestTypedManager(t *testing.T) {
	eventManager, entities, m, counter := setup()
	positions := NewTypedManager[*position, positionType](m, eventManager)
	velocities := NewTypedManager[*velocity, velocityType](m, eventManager)
	a := entities.Create()

	assert.False(t, positions.HasComponent(a))
	got, ok := positions.GetComponent(a)
	assert.False(t, ok)
	assert.Nil(t, got)

	p := &position{X: 3, Y: 4}
	positions.AddComponent(a, p)
	assert.True(t, positions.HasComponent(a))
	assert.False(t, velocities.HasComponent(a))
	assert.True(t, m.HasComponent(a, positionType{}))

	got, ok = positions.GetComponent(a)
	require.True(t, ok)
	assert.Same(t, p, got)
	_, ok = velocities.GetComponent(a)
	assert.False(t, ok)
	assert.Equal(t, []int64{a.ID}, counter.changed)

	positions.RemoveComponent(a)
	assert.False(t, positions.HasComponent(a))
	assert.Equal(t, []int64{a.ID, a.ID}, counter.changed)
}

func TestTypedManagerPanicsOnMismatchedComponent(t *testing.T) {
	eventManager, entities, m, _ := setup()
	positions := NewTypedManager[*position, positionType](m, eventManager)
	a := entities.Create()

	m.AddComponent(a, &velocity{}, positionType{})
	require.PanicsWithValue(t, "malformed component manager", func() { positions.GetComponent(a) })
}

func TestComponentCollection(t *testing.T) {
	eventManager, entities, m, _ := setup()
	positions := NewTypedManager[*position, positionType](m, eventManager)
	velocities := NewTypedManager[*velocity, velocityType](m, eventManager)
	c := entity.NewCollection(NewEntityMatcher(m, positionType{}, velocityType{}), eventManager)

	a := entities.Create()
	b := entities.Create()
	positions.AddComponent(b, &position{})
	velocities.AddComponent(b, &velocity{})
	positions.AddComponent(a, &position{})
	assert.Equal(t, []entity.Entity{b}, c.Entities())

	velocities.AddComponent(a, &velocity{})
	assert.Equal(t, []entity.Entity{a, b}, c.Entities())

	velocities.RemoveComponent(b)
	assert.Equal(t, []entity.Entity{a}, c.Entities())

	entities.Remove(a)
	assert.Empty(t, c.Entities())
}
