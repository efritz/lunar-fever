package entity

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/event"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type setMatcher map[int64]bool

func (m setMatcher) Matches(e Entity) bool { return m[e.ID] }

type createdRecorder struct{ created []Entity }

func (r *createdRecorder) OnEntityCreated(e EntityCreatedEvent) {
	r.created = append(r.created, e.Entity)
}

type removedRecorder struct{ removed []Entity }

func (r *removedRecorder) OnEntityRemoved(e EntityRemovedEvent) {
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
	eventManager := event.NewManager()
	created := &createdRecorder{}
	NewEntityCreatedEventManager(eventManager).AddListener(created)

	m := NewManager(eventManager)
	a := m.Create()
	b := m.Create()
	c := m.Create()

	assert.Equal(t, []int64{1, 2, 3}, ids([]Entity{a, b, c}))
	assert.Equal(t, []Entity{a, b, c}, created.created)
}

func TestManagerRemoveDispatches(t *testing.T) {
	eventManager := event.NewManager()
	removed := &removedRecorder{}
	NewEntityRemovedEventManager(eventManager).AddListener(removed)

	m := NewManager(eventManager)
	a := m.Create()
	m.Remove(a)
	assert.Equal(t, []Entity{a}, removed.removed)
}

func TestManagersHaveIndependentIDs(t *testing.T) {
	a := NewManager(event.NewManager())
	b := NewManager(event.NewManager())
	assert.Equal(t, int64(1), a.Create().ID)
	assert.Equal(t, int64(1), b.Create().ID)
}

func TestCollectionTracksMatchingEntities(t *testing.T) {
	eventManager := event.NewManager()
	matcher := setMatcher{}
	c := NewCollection(matcher, eventManager)
	changed := NewEntityChangedEventManager(eventManager)
	m := NewManager(eventManager)

	entities := []Entity{m.Create(), m.Create(), m.Create(), m.Create(), m.Create()}
	assert.Empty(t, c.Entities(), "creation alone does not add to the collection")

	// Changes arrive out of id order; the collection stays sorted by id.
	for _, i := range []int{3, 0, 4, 1} {
		matcher[entities[i].ID] = true
		changed.Dispatch(EntityChangedEvent{Entity: entities[i]})
	}
	assert.Equal(t, []int64{1, 2, 4, 5}, ids(c.Entities()))

	// A change for an already-matching entity does not duplicate it.
	changed.Dispatch(EntityChangedEvent{Entity: entities[0]})
	assert.Equal(t, []int64{1, 2, 4, 5}, ids(c.Entities()))

	// A change for an entity that no longer matches removes it.
	matcher[entities[3].ID] = false
	changed.Dispatch(EntityChangedEvent{Entity: entities[3]})
	assert.Equal(t, []int64{1, 2, 5}, ids(c.Entities()))

	// A change for a non-matching entity that is absent is a no-op.
	changed.Dispatch(EntityChangedEvent{Entity: entities[2]})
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

func TestCollectionEntitiesReturnsCopy(t *testing.T) {
	eventManager := event.NewManager()
	matcher := setMatcher{1: true, 2: true}
	c := NewCollection(matcher, eventManager)
	changed := NewEntityChangedEventManager(eventManager)
	changed.Dispatch(EntityChangedEvent{Entity: Entity{ID: 1}})
	changed.Dispatch(EntityChangedEvent{Entity: Entity{ID: 2}})

	snapshot := c.Entities()
	require.Len(t, snapshot, 2)
	snapshot[0] = Entity{ID: 99}
	NewEntityRemovedEventManager(eventManager).Dispatch(EntityRemovedEvent{Entity: Entity{ID: 1}})

	assert.Equal(t, []int64{99, 2}, ids(snapshot))
	assert.Equal(t, []int64{2}, ids(c.Entities()))
}

type fakeDelegate struct {
	inits, exits int
	processed    []int64
	elapsed      []int64
	onProcess    func(e Entity)
}

func (d *fakeDelegate) Init() { d.inits++ }
func (d *fakeDelegate) Exit() { d.exits++ }
func (d *fakeDelegate) Process(e Entity, elapsedMs int64) {
	d.processed = append(d.processed, e.ID)
	d.elapsed = append(d.elapsed, elapsedMs)
	if d.onProcess != nil {
		d.onProcess(e)
	}
}

func TestSystemDelegates(t *testing.T) {
	eventManager := event.NewManager()
	matcher := setMatcher{1: true, 2: true, 3: true}
	c := NewCollection(matcher, eventManager)
	changed := NewEntityChangedEventManager(eventManager)
	for _, id := range []int64{3, 1, 2} {
		changed.Dispatch(EntityChangedEvent{Entity: Entity{ID: id}})
	}

	d := &fakeDelegate{}
	s := NewSystem(d, c)
	s.Init()
	s.Process(16)
	s.Exit()

	assert.Equal(t, 1, d.inits)
	assert.Equal(t, 1, d.exits)
	assert.Equal(t, []int64{1, 2, 3}, d.processed)
	assert.Equal(t, []int64{16, 16, 16}, d.elapsed)
}

func TestSystemToleratesRemovalDuringProcess(t *testing.T) {
	eventManager := event.NewManager()
	matcher := setMatcher{1: true, 2: true, 3: true}
	c := NewCollection(matcher, eventManager)
	changed := NewEntityChangedEventManager(eventManager)
	for _, id := range []int64{1, 2, 3} {
		changed.Dispatch(EntityChangedEvent{Entity: Entity{ID: id}})
	}

	removed := NewEntityRemovedEventManager(eventManager)
	d := &fakeDelegate{onProcess: func(e Entity) { removed.Dispatch(EntityRemovedEvent{Entity: e}) }}
	NewSystem(d, c).Process(1)

	assert.Equal(t, []int64{1, 2, 3}, d.processed)
	assert.Empty(t, c.Entities())
}
