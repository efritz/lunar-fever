package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLaneReservations(t *testing.T) {
	a, b := entity.Entity{ID: 1}, entity.Entity{ID: 2}

	lanes := world.DefaultLanesTuning()
	r := newLaneReservations(&lanes)
	r.advance()

	leg := navmesh.LaneLeg{Lane: 7, Enters: true, In: v(0, 0), Leaves: true, Out: v(0, 100)}
	r.claim(a, v(0, -20), navmesh.LaneCrossing{Entry: v(0, 0), Legs: []navmesh.LaneLeg{leg}})
	assert.True(t, r.holds(a, 7))
	assert.False(t, r.holds(b, 7))
	assert.False(t, r.holds(a, 8))

	// Inside the lane the npc remembers where it came in
	r.advance()
	inside := navmesh.LaneLeg{Lane: 7, Leaves: true, Out: v(0, 100)}
	r.claim(a, v(0, 30), navmesh.LaneCrossing{Inside: true, Legs: []navmesh.LaneLeg{inside}})

	retreat, ok := r.retreat(a, 7, v(0, 30))
	require.True(t, ok)
	assert.InDelta(t, 30, retreat, 1e-4)

	_, ok = r.retreat(b, 7, v(0, 30))
	assert.False(t, ok, "does not hold the lane")

	// A claim lasts for the update after the one it was made on and no longer
	r.advance()
	assert.True(t, r.holds(a, 7))
	r.advance()
	assert.False(t, r.holds(a, 7))
}

func TestLaneReservationsRetreatFromStart(t *testing.T) {
	lanes := world.DefaultLanesTuning()
	r := newLaneReservations(&lanes)
	r.advance()

	r.claim(entity.Entity{ID: 1}, v(0, 50), navmesh.LaneCrossing{Inside: true, Legs: []navmesh.LaneLeg{{Lane: 3, Leaves: true, Out: v(0, 100)}}})
	_, ok := r.retreat(entity.Entity{ID: 1}, 3, v(0, 50))
	assert.False(t, ok, "an npc that started in the lane did not come in anywhere")
}

func TestLaneReservationsOpposingAndAhead(t *testing.T) {
	lanes := world.DefaultLanesTuning()
	r := newLaneReservations(&lanes)
	r.advance()

	north, south := v(0, 0), v(0, 200)
	everyone := func(entity.Entity) bool { return true }
	nobody := func(entity.Entity) bool { return false }

	southbound := navmesh.LaneLeg{Lane: 5, Enters: true, In: north, Leaves: true, Out: south}
	northbound := navmesh.LaneLeg{Lane: 5, Enters: true, In: south, Leaves: true, Out: north}

	coming, following, me := entity.Entity{ID: 1}, entity.Entity{ID: 2}, entity.Entity{ID: 3}
	r.claim(coming, v(0, 220), navmesh.LaneCrossing{Entry: south, Legs: []navmesh.LaneLeg{northbound}})
	r.claim(following, v(0, -40), navmesh.LaneCrossing{Entry: north, Legs: []navmesh.LaneLeg{southbound}})

	myCrossing := navmesh.LaneCrossing{Entry: north, Legs: []navmesh.LaneLeg{southbound}}

	other, ok := r.opposing(me, v(0, -20), myCrossing, everyone)
	require.True(t, ok)
	assert.Equal(t, coming, other)

	_, ok = r.opposing(me, v(0, -20), myCrossing, nobody)
	assert.False(t, ok)

	other, ok = r.ahead(me, v(0, -20), myCrossing, everyone)
	require.True(t, ok)
	assert.Equal(t, following, other)

	// The one coming the other way is going the other way, so is never ahead
	_, ok = r.ahead(following, v(0, -40), myCrossing, func(e entity.Entity) bool { return e == coming })
	assert.False(t, ok)

	// One that has gone in is no longer waiting ahead
	r.claim(following, v(0, 20), navmesh.LaneCrossing{Inside: true, Legs: []navmesh.LaneLeg{{Lane: 5, Leaves: true, Out: south}}})
	_, ok = r.ahead(me, v(0, -20), myCrossing, everyone)
	assert.False(t, ok)
}

func TestSameLanePoint(t *testing.T) {
	lanes := world.DefaultLanesTuning()
	r := newLaneReservations(&lanes)

	assert.True(t, r.same(v(0, 0), v(lanes.PointTolerance, 0)))
	assert.False(t, r.same(v(0, 0), v(lanes.PointTolerance+1, 0)))

	lanes.PointTolerance = 40
	assert.True(t, r.same(v(0, 0), v(lanes.PointTolerance, 0)), "a change is seen at once")
}

func TestNpcsLetGoOfLanesWhenTheMeshIsBuiltAgain(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	s := newMovementSystem(ctx)
	lanes := s.lanes
	scene.npc.path.laneRetreat = 12

	s.Process(8)
	assert.Same(t, lanes, s.lanes)

	require.True(t, world.Breach(ctx, 1, 5, maps.EastEdge))
	s.Process(8)

	assert.NotSame(t, lanes, s.lanes)
	assert.Equal(t, float32(-1), scene.npc.path.laneRetreat)
}
