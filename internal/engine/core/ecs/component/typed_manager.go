package component

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"

// TypedManager is the components of one type. It keeps the store of its type, so that
// finding a component is reading one element of a slice and nothing is looked up in a map.
// Two made for the same type over one Manager hold the same components.
type TypedManager[C Component[T], T ComponentType] struct {
	manager *Manager
	store   *store
}

func NewTypedManager[C Component[T], T ComponentType](manager *Manager) *TypedManager[C, T] {
	var componentType T // Infer component type value from type param

	return &TypedManager[C, T]{
		manager: manager,
		store:   manager.storeOf(componentType),
	}
}

func (m *TypedManager[C, T]) HasComponent(e entity.Entity) bool {
	_, ok := m.store.get(e.ID)
	return ok
}

func (m *TypedManager[C, T]) GetComponent(e entity.Entity) (component C, _ bool) {
	rawComponent, ok := m.store.get(e.ID)
	if !ok {
		return
	}

	component, ok = rawComponent.(C)
	if !ok {
		panic("malformed component manager")
	}

	return component, true
}

func (m *TypedManager[C, T]) AddComponent(e entity.Entity, component Component[T]) {
	m.manager.add(m.store, e, component)
}

func (m *TypedManager[C, T]) RemoveComponent(e entity.Entity) {
	m.manager.remove(m.store, e)
}
