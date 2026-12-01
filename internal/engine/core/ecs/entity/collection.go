package entity

import "sort"

// Collection is the set of entities accepted by a matcher. The entities are kept ordered by
// id so that systems process them in the same order on every update and on every run.
type Collection struct {
	matcher  Matcher
	entities []Entity
	version  uint64

	// shared is true once the slice has been handed to a caller (Entities). A change to the
	// collection then writes a slice of its own and leaves that one as it was.
	shared bool
}

func NewCollection(matcher Matcher, entities *Manager) *Collection {
	c := &Collection{
		matcher: matcher,
	}

	entities.Changed.Subscribe(c.onEntityChanged)
	entities.Removed.Subscribe(c.onEntityRemoved)
	return c
}

// Entities returns the entities of the collection, ordered by id, as they are now. The
// collection may change while the caller iterates over them: a change writes another slice
// and leaves this one as it was, so the caller goes on over what the collection held when
// it asked. Nothing is copied to hand them out, and the caller does not write to them.
func (c *Collection) Entities() []Entity {
	c.shared = true
	return c.entities
}

// own gives the collection a slice that no caller holds, before it is written to.
func (c *Collection) own() {
	if c.shared {
		c.entities = append(make([]Entity, 0, len(c.entities)+1), c.entities...)
		c.shared = false
	}
}

// Version returns a number that changes whenever an entity joins or leaves the collection.
// Something that keeps what it worked out from the entities keeps the version with it, and
// works it out again only once the version has changed.
func (c *Collection) Version() uint64 {
	return c.version
}

func (c *Collection) onEntityChanged(e ChangedEvent) {
	if c.matcher.Matches(e.Entity) {
		c.add(e.Entity)
	} else {
		c.remove(e.Entity)
	}
}

func (c *Collection) onEntityRemoved(e RemovedEvent) {
	c.remove(e.Entity)
}

func (c *Collection) add(entity Entity) {
	if i, ok := c.find(entity); !ok {
		c.own()
		c.entities = append(c.entities, Entity{})
		copy(c.entities[i+1:], c.entities[i:])
		c.entities[i] = entity
		c.version++
	}
}

func (c *Collection) remove(entity Entity) {
	if i, ok := c.find(entity); ok {
		c.own()
		c.entities = append(c.entities[:i], c.entities[i+1:]...)
		c.version++
	}
}

// find returns the index of the entity, or the index it would be inserted at.
func (c *Collection) find(entity Entity) (int, bool) {
	i := sort.Search(len(c.entities), func(i int) bool { return c.entities[i].ID >= entity.ID })
	return i, i < len(c.entities) && c.entities[i].ID == entity.ID
}
