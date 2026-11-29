package component

type ComponentType any

type Component[T ComponentType] interface {
	ComponentType() T
}
