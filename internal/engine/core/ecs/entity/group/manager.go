package group

import (
	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// Manager keeps the groups each entity is in. A group is a name that any number of entities
// may carry.
type Manager struct {
	entities         *entity.Manager
	groupsByEntityID map[int64]datastructures.Set[string]
}

func NewManager(entities *entity.Manager) *Manager {
	m := &Manager{
		entities:         entities,
		groupsByEntityID: map[int64]datastructures.Set[string]{},
	}

	entities.Removed.Subscribe(m.onEntityRemoved)
	return m
}

func (m *Manager) HasGroup(e entity.Entity, group string) bool {
	_, ok := m.groupsByEntityID[e.ID][group]
	return ok
}

func (m *Manager) AddGroup(e entity.Entity, group string) {
	groups, ok := m.groupsByEntityID[e.ID]
	if !ok {
		groups = datastructures.Set[string]{}
		m.groupsByEntityID[e.ID] = groups
	}

	if _, ok := groups[group]; !ok {
		groups[group] = struct{}{}
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) RemoveGroup(e entity.Entity, group string) {
	groups, ok := m.groupsByEntityID[e.ID]
	if !ok {
		return
	}

	if _, ok := groups[group]; ok {
		delete(groups, group)
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) onEntityRemoved(e entity.RemovedEvent) {
	delete(m.groupsByEntityID, e.Entity.ID)
}
