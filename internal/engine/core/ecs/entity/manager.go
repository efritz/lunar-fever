package entity

import (
	"sync/atomic"

	"github.com/efritz/lunar-fever/internal/engine/core/event"
)

type (
	// CreatedEvent says that an entity has been created. It has nothing attached to it yet.
	CreatedEvent struct{ Entity Entity }

	// ChangedEvent says that what is attached to an entity has changed: a component, a group,
	// or a tag was added to it or taken from it. Whatever attaches things publishes it.
	ChangedEvent struct{ Entity Entity }

	// RemovedEvent says that an entity is gone. Everything keeps what it knows about the
	// entity until it hears this.
	RemovedEvent struct{ Entity Entity }
)

// Manager hands out entities, and is where what happens to them is announced.
type Manager struct {
	id int64

	Created event.Topic[CreatedEvent]
	Changed event.Topic[ChangedEvent]
	Removed event.Topic[RemovedEvent]
}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) Create() Entity {
	id := atomic.AddInt64(&m.id, 1)
	entity := Entity{ID: id}
	m.Created.Publish(CreatedEvent{Entity: entity})
	return entity
}

func (m *Manager) Remove(entity Entity) {
	m.Removed.Publish(RemovedEvent{Entity: entity})
}
