package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type setMatcher map[int64]bool

func (m setMatcher) Matches(e Entity) bool { return m[e.ID] }

type createdRecorder struct{ created []Entity }

func (r *createdRecorder) onEntityCreated(e CreatedEvent) {
	r.created = append(r.created, e.Entity)
}

type removedRecorder struct{ removed []Entity }

func (r *removedRecorder) onEntityRemoved(e RemovedEvent) {
	r.removed = append(r.removed, e.Entity)
}

func ids(entities []Entity) []int64 {
	out := []int64{}
	for _, e := range entities {
		out = append(out, e.ID)
	}
	return out
}

func TestManagerCreateAssignsIncreasingIDs(t *testing.T) {
	created := &createdRecorder{}
	m := NewManager()
	m.Created.Subscribe(created.onEntityCreated)

	a := m.Create()
	b := m.Create()
	c := m.Create()

	assert.Equal(t, []int64{1, 2, 3}, ids([]Entity{a, b, c}))
	assert.Equal(t, []Entity{a, b, c}, created.created)
}

func TestManagerRemoveDispatches(t *testing.T) {
	removed := &removedRecorder{}
	m := NewManager()
	m.Removed.Subscribe(removed.onEntityRemoved)

	a := m.Create()
	m.Remove(a)
	assert.Equal(t, []Entity{a}, removed.removed)
}

func TestManagersHaveIndependentIDs(t *testing.T) {
	a := NewManager()
	b := NewManager()
	assert.Equal(t, int64(1), a.Create().ID)
	assert.Equal(t, int64(1), b.Create().ID)
}

func TestCollectionTracksMatchingEntities(t *testing.T) {
	m := NewManager()
	matcher := setMatcher{}
	c := NewCollection(matcher, m)

	entities := []Entity{m.Create(), m.Create(), m.Create(), m.Create(), m.Create()}
	assert.Empty(t, c.Entities(), "creation alone does not add to the collection")

	// Changes arrive out of id order; the collection stays sorted by id.
	for _, i := range []int{3, 0, 4, 1} {
		matcher[entities[i].ID] = true
		m.Changed.Publish(ChangedEvent{Entity: entities[i]})
	}
	assert.Equal(t, []int64{1, 2, 4, 5}, ids(c.Entities()))

	// A change for an already-matching entity does not duplicate it.
	m.Changed.Publish(ChangedEvent{Entity: entities[0]})
	assert.Equal(t, []int64{1, 2, 4, 5}, ids(c.Entities()))

	// A change for an entity that no longer matches removes it.
	matcher[entities[3].ID] = false
	m.Changed.Publish(ChangedEvent{Entity: entities[3]})
	assert.Equal(t, []int64{1, 2, 5}, ids(c.Entities()))

	// A change for a non-matching entity that is absent is a no-op.
	m.Changed.Publish(ChangedEvent{Entity: entities[2]})
	assert.Equal(t, []int64{1, 2, 5}, ids(c.Entities()))

	// Removing the entity removes it from the collection even if it still matches.
	m.Remove(entities[0])
	assert.Equal(t, []int64{2, 5}, ids(c.Entities()))
	m.Remove(entities[4])
	assert.Equal(t, []int64{2}, ids(c.Entities()))

	// Removing an absent entity is a no-op.
	m.Remove(entities[2])
	assert.Equal(t, []int64{2}, ids(c.Entities()))
}

// What a caller was handed is what the collection held when it asked, whatever joins or
// leaves while the caller iterates over it, and handing it out copies nothing.
func TestCollectionEntitiesAreAsTheyWereWhenAsked(t *testing.T) {
	m := NewManager()
	matcher := setMatcher{1: true, 2: true, 3: true, 4: true}
	c := NewCollection(matcher, m)
	m.Changed.Publish(ChangedEvent{Entity: Entity{ID: 1}})
	m.Changed.Publish(ChangedEvent{Entity: Entity{ID: 2}})
	m.Changed.Publish(ChangedEvent{Entity: Entity{ID: 4}})

	asked := c.Entities()
	require.Equal(t, []int64{1, 2, 4}, ids(asked))

	// Every entity is seen once, though the first leaves and another joins as they are seen
	var seen []int64
	for _, entity := range asked {
		seen = append(seen, entity.ID)
		m.Removed.Publish(RemovedEvent{Entity: Entity{ID: 1}})
		m.Changed.Publish(ChangedEvent{Entity: Entity{ID: 3}})
	}
	assert.Equal(t, []int64{1, 2, 4}, seen)
	assert.Equal(t, []int64{1, 2, 4}, ids(asked))
	assert.Equal(t, []int64{2, 3, 4}, ids(c.Entities()))

	// A later change leaves what was handed out in between as it was, too
	between := c.Entities()
	m.Removed.Publish(RemovedEvent{Entity: Entity{ID: 4}})
	assert.Equal(t, []int64{2, 3, 4}, ids(between))
	assert.Equal(t, []int64{2, 3}, ids(c.Entities()))

	assert.Zero(t, testing.AllocsPerRun(100, func() { _ = c.Entities() }), "asking copies nothing")
}

func TestCollectionVersion(t *testing.T) {
	manager := NewManager()
	matcher := setMatcher{}
	collection := NewCollection(matcher, manager)

	version := collection.Version()
	changed := func() bool {
		previous := version
		version = collection.Version()
		return version != previous
	}

	e := manager.Create()
	matcher[e.ID] = true
	manager.Changed.Publish(ChangedEvent{Entity: e})
	assert.True(t, changed(), "an entity joined")

	manager.Changed.Publish(ChangedEvent{Entity: e})
	assert.False(t, changed(), "an entity that is in the collection changed and still matches")

	matcher[e.ID] = false
	manager.Changed.Publish(ChangedEvent{Entity: e})
	assert.True(t, changed(), "an entity left")

	manager.Changed.Publish(ChangedEvent{Entity: e})
	manager.Remove(e)
	assert.False(t, changed(), "an entity that is not in the collection changed and was removed")
}
