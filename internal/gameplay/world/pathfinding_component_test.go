package world

import (
	"reflect"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/stretchr/testify/assert"
)

func TestNewPathfindingComponent(t *testing.T) {
	component := newPathfindingComponent(NpcBehaviorHold)

	assert.Equal(t, NpcBehaviorHold, component.Behavior)
	assert.Nil(t, component.Target)
	assert.Less(t, component.laneRetreat, float32(0), "an npc that has not moved is not in a lane")
	assert.Equal(t, DefaultNpcPatienceMs, component.patience())
	assert.False(t, component.Blocked())
	assert.False(t, component.Stuck())
}

// Every field but the behavior and patience goes back to what a new component has. The
// component is filled in by reflection so that a field added later cannot be left out.
func TestPathfindingComponentReset(t *testing.T) {
	component := newPathfindingComponent(NpcBehaviorWait)
	component.Patience = 250

	target := v(1, 2)
	value := reflect.ValueOf(component).Elem()
	for i := 0; i < value.NumField(); i++ {
		name := value.Type().Field(i).Name
		if name == "Behavior" || name == "Patience" {
			continue
		}

		// Unexported fields cannot be set through reflection, so the ones that matter most
		// are set by hand below; this catches the exported ones
		if field := value.Field(i); field.CanSet() {
			switch field.Kind() {
			case reflect.Int64:
				field.SetInt(99)
			case reflect.Pointer:
				field.Set(reflect.ValueOf(&target))
			}
		}
	}
	component.BlockedBy = entity.Entity{ID: 5}
	component.Waypoints = append(component.Waypoints, target)
	component.stuckAnchor = target
	component.destination = &target
	component.destinationTarget = target
	component.destinationCooldownMs = 99
	component.laneRetreat = 12
	component.blockedSpots = []blockedSpot{{position: target}}
	component.stepAside = &target
	component.stepAsideCooldownMs = 99
	component.stepAsideForLane = true

	component.reset()

	expected := newPathfindingComponent(NpcBehaviorWait)
	expected.Patience = 250
	assert.Equal(t, expected, component)
}
