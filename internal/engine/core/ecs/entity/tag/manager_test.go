package tag

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity/group"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type changeCounter struct{ changed []int64 }

func (c *changeCounter) onEntityChanged(e entity.ChangedEvent) {
	c.changed = append(c.changed, e.Entity.ID)
}

func setup() (*entity.Manager, *Manager, *changeCounter) {
	entities := entity.NewManager()
	counter := &changeCounter{}
	entities.Changed.Subscribe(counter.onEntityChanged)
	return entities, NewManager(entities, group.NewManager(entities)), counter
}

func TestSetAndRemoveTag(t *testing.T) {
	entities, m, counter := setup()
	a := entities.Create()
	b := entities.Create()

	assert.False(t, m.HasTag(a, "player"))

	m.SetTag(a, "player")
	m.SetTag(b, "rover")
	assert.True(t, m.HasTag(a, "player"))
	assert.False(t, m.HasTag(a, "rover"))
	assert.True(t, m.HasTag(b, "rover"))
	assert.Equal(t, []int64{a.ID, b.ID}, counter.changed)

	counter.changed = nil
	m.RemoveTag(a)
	m.RemoveTag(a)
	m.RemoveTag(entity.Entity{ID: 99})
	assert.False(t, m.HasTag(a, "player"))
	assert.True(t, m.HasTag(b, "rover"))
	assert.Equal(t, []int64{a.ID}, counter.changed, "only an actual removal dispatches")
}

func TestSetTagPanicsWhenTagInUse(t *testing.T) {
	entities, m, _ := setup()
	a := entities.Create()
	b := entities.Create()

	m.SetTag(a, "player")
	require.PanicsWithValue(t, "tag already set", func() { m.SetTag(b, "player") })
	assert.True(t, m.HasTag(a, "player"))
	assert.False(t, m.HasTag(b, "player"))
}

func TestRemovedTagCanBeReused(t *testing.T) {
	entities, m, _ := setup()
	a := entities.Create()
	b := entities.Create()
	c := entities.Create()

	m.SetTag(a, "player")
	m.RemoveTag(a)
	require.NotPanics(t, func() { m.SetTag(b, "player") })
	assert.True(t, m.HasTag(b, "player"))

	// Removing the entity frees its tag too.
	entities.Remove(b)
	assert.False(t, m.HasTag(b, "player"))
	require.NotPanics(t, func() { m.SetTag(c, "player") })
	assert.True(t, m.HasTag(c, "player"))
}

func TestRetaggedEntityReleasesOldTag(t *testing.T) {
	entities, m, _ := setup()
	a := entities.Create()
	b := entities.Create()
	m.SetTag(a, "old")
	m.SetTag(a, "new")
	assert.NotPanics(t, func() { m.SetTag(b, "old") })
	assert.True(t, m.HasTag(a, "new"))
	assert.True(t, m.HasTag(b, "old"))
	assert.False(t, m.HasTag(a, "old"))
}

func TestSetSameTagAgainIsNoop(t *testing.T) {
	entities, m, _ := setup()
	a := entities.Create()
	m.SetTag(a, "player")
	assert.NotPanics(t, func() { m.SetTag(a, "player") })
	assert.True(t, m.HasTag(a, "player"))
}

func TestEntityMatcherWithCollection(t *testing.T) {
	entities, m, _ := setup()
	matcher := NewEntityMatcher(m, "player")
	c := entity.NewCollection(matcher, entities)

	a := entities.Create()
	b := entities.Create()
	assert.False(t, matcher.Matches(a))

	m.SetTag(b, "rover")
	m.SetTag(a, "player")
	assert.True(t, matcher.Matches(a))
	assert.False(t, matcher.Matches(b))
	assert.Equal(t, []entity.Entity{a}, c.Entities())

	m.RemoveTag(a)
	assert.Empty(t, c.Entities())

	m.SetTag(a, "player")
	entities.Remove(a)
	assert.Empty(t, c.Entities())
}

func TestUntaggedEntityDoesNotHaveEmptyTag(t *testing.T) {
	entities, m, _ := setup()
	a := entities.Create()
	assert.False(t, m.HasTag(a, ""))
}
