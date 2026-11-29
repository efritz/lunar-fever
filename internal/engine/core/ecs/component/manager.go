package component

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

type Manager struct {
	entities             *entity.Manager
	componentsByEntityID map[int64]map[ComponentType]any
}

func NewManager(entities *entity.Manager) *Manager {
	m := &Manager{
		entities:             entities,
		componentsByEntityID: map[int64]map[ComponentType]any{},
	}

	entities.Removed.Subscribe(m.onEntityRemoved)
	return m
}

func (m *Manager) HasComponent(e entity.Entity, componentType ComponentType) bool {
	components, ok := m.componentsByEntityID[e.ID]
	if !ok {
		return false
	}

	_, ok = components[componentType]
	return ok
}

func (m *Manager) GetComponent(e entity.Entity, componentType ComponentType) (component any, _ bool) {
	components, ok := m.componentsByEntityID[e.ID]
	if !ok {
		return
	}

	component, ok = components[componentType]
	return component, ok
}

func (m *Manager) AddComponent(e entity.Entity, component any, componentType ComponentType) {
	components, ok := m.componentsByEntityID[e.ID]
	if !ok {
		components = map[ComponentType]any{}
		m.componentsByEntityID[e.ID] = components
	}

	if _, ok := components[componentType]; !ok {
		components[componentType] = component
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) RemoveComponent(e entity.Entity, componentType ComponentType) {
	components, ok := m.componentsByEntityID[e.ID]
	if !ok {
		return
	}

	if _, ok := components[componentType]; ok {
		delete(components, componentType)
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) onEntityRemoved(e entity.RemovedEvent) {
	delete(m.componentsByEntityID, e.Entity.ID)
}
