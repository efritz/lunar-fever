package lookups

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/component"

type body struct{ x float32 }

type other struct{}

func (other) GetComponent(entity int) (*body, bool) { return nil, false }

func lookups(manager *component.TypedManager[*body], entity int) float32 {
	checked, ok := manager.GetComponent(entity)
	if !ok {
		return 0
	}

	var later *body
	var found bool
	later, found = manager.GetComponent(entity)
	if !found {
		return 0
	}

	_, has := manager.GetComponent(entity)
	_, _ = manager.GetComponent(entity)
	_ = manager.HasComponent(entity)

	// A method of the same name on another type is not a component lookup.
	unrelated, _ := other{}.GetComponent(entity)
	_, _ = has, unrelated

	unchecked, _ := manager.GetComponent(entity) // want `discards whether the entity has the component`
	later, _ = manager.GetComponent(entity)      // want `discards whether the entity has the component`

	return checked.x + later.x + unchecked.x
}
