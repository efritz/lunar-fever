package component

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// Manager holds the components of every entity, a store for each type of component.
type Manager struct {
	entities *entity.Manager

	// stores holds the store of each type of component, and ordered holds them in the order
	// they were first asked for, so that what is done to every store is done in an order
	// that does not depend on a map.
	stores  map[ComponentType]*store
	ordered []*store
}

// store holds the components of one type, by the id of the entity each is on. Ids are
// handed out from one, in order, and never used again (entity.Manager), so a slice by id
// has a place for every entity and finding a component is reading one element of it.
type store struct {
	components []any
}

func (s *store) get(id int64) (any, bool) {
	if id < 0 || id >= int64(len(s.components)) {
		return nil, false
	}

	component := s.components[id]
	return component, component != nil
}

func (s *store) set(id int64, component any) {
	if id >= int64(len(s.components)) {
		s.components = append(s.components, make([]any, id+1-int64(len(s.components)))...)
	}

	s.components[id] = component
}

func NewManager(entities *entity.Manager) *Manager {
	m := &Manager{
		entities: entities,
		stores:   map[ComponentType]*store{},
	}

	entities.Removed.Subscribe(m.onEntityRemoved)
	return m
}

// storeOf returns the store of a type of component, which is made the first time it is
// asked for. Whatever asks often keeps the store (TypedManager), and does not ask again.
func (m *Manager) storeOf(componentType ComponentType) *store {
	s, ok := m.stores[componentType]
	if !ok {
		s = &store{}
		m.stores[componentType] = s
		m.ordered = append(m.ordered, s)
	}

	return s
}

func (m *Manager) HasComponent(e entity.Entity, componentType ComponentType) bool {
	_, ok := m.storeOf(componentType).get(e.ID)
	return ok
}

func (m *Manager) GetComponent(e entity.Entity, componentType ComponentType) (component any, _ bool) {
	return m.storeOf(componentType).get(e.ID)
}

// AddComponent puts a component on an entity that has none of its type, and announces that
// the entity changed. An entity that has one keeps it.
func (m *Manager) AddComponent(e entity.Entity, component any, componentType ComponentType) {
	m.add(m.storeOf(componentType), e, component)
}

func (m *Manager) add(s *store, e entity.Entity, component any) {
	if _, ok := s.get(e.ID); !ok {
		s.set(e.ID, component)
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) RemoveComponent(e entity.Entity, componentType ComponentType) {
	m.remove(m.storeOf(componentType), e)
}

func (m *Manager) remove(s *store, e entity.Entity) {
	if _, ok := s.get(e.ID); ok {
		s.set(e.ID, nil)
		m.entities.Changed.Publish(entity.ChangedEvent{Entity: e})
	}
}

func (m *Manager) onEntityRemoved(e entity.RemovedEvent) {
	for _, s := range m.ordered {
		if _, ok := s.get(e.Entity.ID); ok {
			s.set(e.Entity.ID, nil)
		}
	}
}
