package rooms_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
)

func TestRoute(t *testing.T) {
	// Room A is 1, the closet 2, room C with both corridors 3, and room B 4.
	p := rooms.Build(maps.NewTestMap())
	inA, inB, inC, inCloset := maps.TileCenter(1, 1), maps.TileCenter(1, 10), maps.TileCenter(12, 10), maps.TileCenter(11, 1)

	route := func(from, to math.Vector, enter func(rooms.ID) bool) []rooms.ID {
		found, ok := p.Route(from, to, enter)
		if !ok {
			return nil
		}
		return found
	}
	not := func(barred rooms.ID) func(rooms.ID) bool {
		return func(id rooms.ID) bool { return id != barred }
	}

	assert.Equal(t, []rooms.ID{1}, route(inA, maps.TileCenter(5, 5), nil), "within a room")
	assert.Equal(t, []rooms.ID{1, 4}, route(inA, inB, nil), "through the door between them")
	assert.Equal(t, []rooms.ID{4, 1}, route(inB, inA, nil))
	assert.Equal(t, []rooms.ID{1, 3}, route(inA, inC, nil), "by the nearer of two ways")
	assert.Equal(t, []rooms.ID{4, 3}, route(inB, inC, nil))

	assert.Nil(t, route(inA, inCloset, nil), "nothing leads to the closet")
	assert.Nil(t, route(inCloset, inA, nil))
	assert.Nil(t, route(inA, math.Vector{X: 10, Y: 10}, nil), "or to the outside")
	assert.Nil(t, route(math.Vector{X: -5, Y: 10}, inA, nil))

	assert.Equal(t, []rooms.ID{4, 3}, route(inB, maps.TileCenter(8, 3), not(0)), "not by room A, which is one room more and further")
	assert.Nil(t, route(inA, inB, not(4)), "a room that may not be entered is not gone to")
	assert.Equal(t, []rooms.ID{3, 1}, route(maps.TileCenter(8, 8), inA, not(4)), "nor gone through")
	assert.Equal(t, []rooms.ID{4, 1}, route(inB, inA, not(4)), "but may be left")

	// With the door between A and B walled up, the way is round by room C.
	m := maps.NewTestMap()
	m.SetEdge(3, 5, maps.EastEdge, maps.EdgeWall)
	found, ok := rooms.Build(m).Route(inA, inB, nil)
	assert.True(t, ok)
	assert.Equal(t, []rooms.ID{1, 3, 4}, found)
}

func TestPortalCenter(t *testing.T) {
	assert.Equal(t, math.Vector{X: 6 * 64, Y: 3*64 + 32}, rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}}.Center())
	assert.Equal(t, math.Vector{X: 2*64 + 32, Y: 6 * 64}, rooms.Portal{EdgeRef: maps.EdgeRef{Row: 5, Col: 2, Edge: maps.SouthEdge}}.Center())
}
