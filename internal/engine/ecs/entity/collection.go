package entity

import (
	"sort"

	"github.com/efritz/lunar-fever/internal/engine/event"
)

// Collection is the set of entities accepted by a matcher. The entities are kept ordered by
// id so that systems process them in the same order on every update and on every run.
type Collection struct {
	matcher  Matcher
	entities []Entity
}

func NewCollection(matcher Matcher, eventManager *event.Manager) *Collection {
	c := &Collection{
		matcher: matcher,
	}

	entityChangedEventManager := NewEntityChangedEventManager(eventManager)
	entityChangedEventManager.AddListener(c)
	entityRemovedEventManager := NewEntityRemovedEventManager(eventManager)
	entityRemovedEventManager.AddListener(c)
	return c
}

// Entities returns a copy, so the collection may change while the caller iterates over it.
func (c *Collection) Entities() []Entity {
	return append(make([]Entity, 0, len(c.entities)), c.entities...)
}

func (c *Collection) OnEntityChanged(e EntityChangedEvent) {
	if c.matcher.Matches(e.Entity) {
		c.add(e.Entity)
	} else {
		c.remove(e.Entity)
	}
}

func (c *Collection) OnEntityRemoved(e EntityRemovedEvent) {
	c.remove(e.Entity)
}

func (c *Collection) add(entity Entity) {
	if i, ok := c.find(entity); !ok {
		c.entities = append(c.entities, Entity{})
		copy(c.entities[i+1:], c.entities[i:])
		c.entities[i] = entity
	}
}

func (c *Collection) remove(entity Entity) {
	if i, ok := c.find(entity); ok {
		c.entities = append(c.entities[:i], c.entities[i+1:]...)
	}
}

// find returns the index of the entity, or the index it would be inserted at.
func (c *Collection) find(entity Entity) (int, bool) {
	i := sort.Search(len(c.entities), func(i int) bool { return c.entities[i].ID >= entity.ID })
	return i, i < len(c.entities) && c.entities[i].ID == entity.ID
}
