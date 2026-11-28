package group

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/event"
	"github.com/stretchr/testify/assert"
)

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

func TestAddAndRemoveGroup(t *testing.T) {
	_, entities, m, counter := setup()
	a := entities.Create()
	b := entities.Create()

	assert.False(t, m.HasGroup(a, "enemies"))

	m.AddGroup(a, "enemies")
	m.AddGroup(a, "flying")
	m.AddGroup(a, "enemies")
	assert.True(t, m.HasGroup(a, "enemies"))
	assert.True(t, m.HasGroup(a, "flying"))
	assert.False(t, m.HasGroup(b, "enemies"))
	assert.Equal(t, []int64{a.ID, a.ID}, counter.changed, "re-adding a group does not dispatch")

	m.AddGroup(b, "enemies")
	assert.True(t, m.HasGroup(b, "enemies"))

	counter.changed = nil
	m.RemoveGroup(a, "enemies")
	m.RemoveGroup(a, "enemies")
	m.RemoveGroup(a, "unknown")
	m.RemoveGroup(entity.Entity{ID: 99}, "enemies")
	assert.False(t, m.HasGroup(a, "enemies"))
	assert.True(t, m.HasGroup(a, "flying"))
	assert.True(t, m.HasGroup(b, "enemies"))
	assert.Equal(t, []int64{a.ID}, counter.changed, "only an actual removal dispatches")
}

func TestEntityRemovalClearsGroups(t *testing.T) {
	_, entities, m, counter := setup()
	a := entities.Create()
	b := entities.Create()
	m.AddGroup(a, "enemies")
	m.AddGroup(b, "enemies")

	counter.changed = nil
	entities.Remove(a)
	assert.False(t, m.HasGroup(a, "enemies"))
	assert.True(t, m.HasGroup(b, "enemies"))
	assert.Empty(t, counter.changed)
}

func TestEntityMatcherWithCollection(t *testing.T) {
	eventManager, entities, m, _ := setup()
	matcher := NewEntityMatcher(m, "enemies")
	c := entity.NewCollection(matcher, eventManager)

	a := entities.Create()
	b := entities.Create()
	assert.False(t, matcher.Matches(a))

	m.AddGroup(b, "enemies")
	m.AddGroup(a, "enemies")
	m.AddGroup(a, "other")
	assert.True(t, matcher.Matches(a))
	assert.Equal(t, []entity.Entity{a, b}, c.Entities())

	m.RemoveGroup(a, "enemies")
	assert.False(t, matcher.Matches(a))
	assert.Equal(t, []entity.Entity{b}, c.Entities())

	entities.Remove(b)
	assert.Empty(t, c.Entities())
}
