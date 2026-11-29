// Package component is a stub of the game's component package.
package component

type TypedManager[C any] struct{}

func (m *TypedManager[C]) GetComponent(entity int) (component C, _ bool) { return component, false }

func (m *TypedManager[C]) HasComponent(entity int) bool { return false }
