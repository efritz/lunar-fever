package world

import (
	"reflect"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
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
	component.destination.position = &target
	component.destination.target = target
	component.destination.cooldownMs = 99
	component.laneRetreat = 12
	component.blockedSpots = []blockedSpot{{Obstruction: navmesh.Obstruction{Position: target}}}
	component.stepAside.position = &target
	component.stepAside.cooldownMs = 99
	component.stepAside.forLane = true

	component.Reset()

	expected := newPathfindingComponent(NpcBehaviorWait)
	expected.Patience = 250
	assert.Equal(t, expected, component)
}

func TestNpcProgressStoppedBy(t *testing.T) {
	first, second := entity.Entity{ID: 1}, entity.Entity{ID: 2}
	var progress NpcProgress

	assert.Equal(t, int64(0), progress.stoppedBy(first, 16))
	assert.Equal(t, int64(16), progress.stoppedBy(first, 16))
	assert.Equal(t, int64(32), progress.BlockedMs)
	assert.Equal(t, first, progress.BlockedBy)

	assert.Equal(t, int64(0), progress.stoppedBy(second, 16), "a different body starts the count over")
	assert.Equal(t, int64(16), progress.BlockedMs)
	assert.Equal(t, second, progress.BlockedBy)
}

func TestNpcProgressTrack(t *testing.T) {
	start := math.Vector{100, 100}
	var progress NpcProgress

	progress.track(start, true, 16)
	assert.Equal(t, int64(0), progress.StuckMs, "an npc with a new place to go is not stuck")

	progress.track(start.Add(math.Vector{stuckRadius / 2, 0}), false, 16)
	progress.track(start.Add(math.Vector{0, stuckRadius / 2}), false, 16)
	assert.Equal(t, int64(32), progress.StuckMs, "shuffling about where it was does not count as getting somewhere")

	away := start.Add(math.Vector{stuckRadius + 1, 0})
	progress.track(away, false, 16)
	assert.Equal(t, int64(0), progress.StuckMs)

	progress.track(away.Add(math.Vector{-stuckRadius / 2, 0}), false, 16)
	assert.Equal(t, int64(16), progress.StuckMs, "the distance is measured from where it last got to")

	progress.track(away, true, 16)
	assert.Equal(t, int64(0), progress.StuckMs)
}

func TestDestinationState(t *testing.T) {
	target, other, place := math.Vector{10, 20}, math.Vector{30, 40}, math.Vector{12, 20}
	var destination destinationState

	assert.False(t, destination.chosenFor(target))
	assert.False(t, destination.chosenFor(math.Vector{}), "no place has been chosen for the zero target either")

	destination.choose(place, target)
	assert.Equal(t, place, *destination.position)
	assert.Equal(t, destinationCooldownMs, destination.cooldownMs)
	assert.True(t, destination.chosenFor(target))
	assert.False(t, destination.chosenFor(other))

	destination.position = nil
	assert.False(t, destination.chosenFor(target), "an npc that lost its target chooses again for the same one")
}

func TestPathfindingComponentPatience(t *testing.T) {
	component := &PathfindingComponent{}
	assert.Equal(t, DefaultNpcPatienceMs, component.patience())
	assert.False(t, component.Blocked())
	assert.False(t, component.Stuck())

	component.BlockedMs = DefaultNpcPatienceMs
	component.StuckMs = DefaultNpcPatienceMs - 1
	assert.True(t, component.Blocked())
	assert.False(t, component.Stuck())

	component = &PathfindingComponent{Patience: 100, NpcProgress: NpcProgress{BlockedMs: 99, StuckMs: 100}}
	assert.Equal(t, int64(100), component.patience())
	assert.False(t, component.Blocked())
	assert.True(t, component.Stuck())
}
