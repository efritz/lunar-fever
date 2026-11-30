package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The rooms of the test map: the closet has no door, and room C includes both corridors.
const (
	testRoomA      = rooms.ID(1)
	testRoomCloset = rooms.ID(2)
	testRoomC      = rooms.ID(3)
	testRoomB      = rooms.ID(4)
)

func TestRoomNodeStandsOnTheAnchorTileClearOfTheLabel(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	for _, id := range []rooms.ID{testRoomA, testRoomCloset, testRoomC, testRoomB} {
		room, ok := p.Room(id)
		require.True(t, ok, "room %d", id)

		node := roomNode(room)
		center := maps.TileCenter(room.Anchor.Row, room.Anchor.Col)

		assert.Equal(t, maps.Tile{Row: int(node.Y) / 64, Col: int(node.X) / 64}, room.Anchor, "room %d", id)
		assert.Equal(t, center.X, node.X, "room %d", id)

		// The bottom of the node is above the top of the plate behind the label
		assert.Less(t, node.Y+roomNodeSize/2, center.Y-roomLabelHeight/2, "room %d", id)
	}
}

func TestPortalLinksOfTheTestMap(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	node := func(id rooms.ID) math.Vector {
		room, ok := p.Room(id)
		require.True(t, ok, "room %d", id)
		return roomNode(room)
	}

	expected := []roomLink{
		{A: node(testRoomA), Door: math.Vector{X: 2*64 + 32, Y: 6 * 64}, B: node(testRoomC)},
		{A: node(testRoomA), Door: math.Vector{X: 6 * 64, Y: 3*64 + 32}, B: node(testRoomB)},
		{A: node(testRoomB), Door: math.Vector{X: 8*64 + 32, Y: 6 * 64}, B: node(testRoomC)},
	}

	require.Len(t, p.Portals(), len(expected))
	for i, portal := range p.Portals() {
		link, ok := portalLink(p, portal)
		assert.True(t, ok, "portal %+v", portal)
		assert.Equal(t, expected[i], link, "portal %+v", portal)
	}
}

func TestPortalLinkIsNoneForAPortalThatJoinsNothing(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	for _, tc := range []struct {
		name   string
		portal rooms.Portal
	}{
		{"a door inside one room", rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: testRoomA, B: testRoomA}},
		{"a room that is gone on the near side", rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: 9, B: testRoomB}},
		{"a room that is gone on the far side", rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: testRoomA, B: 9}},
		{"the outside", rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, A: testRoomA, B: rooms.Outside}},
	} {
		_, ok := portalLink(p, tc.portal)
		assert.False(t, ok, tc.name)
	}
}

// Once the wall between rooms A and B is gone, the door that was between them joins
// nothing, and the two doors that are left link the one room to room C.
func TestPortalLinksAfterRoomsMerge(t *testing.T) {
	tileMap := maps.NewTestMap()
	p := rooms.Build(tileMap)

	tileMap.SetEdge(1, 5, maps.EastEdge, maps.EdgeOpen)
	require.NotEmpty(t, p.Update(tileMap))

	links := 0
	for _, portal := range p.Portals() {
		link, ok := portalLink(p, portal)
		assert.Equal(t, portal.A != portal.B, ok, "portal %+v", portal)

		if ok {
			links++
			assert.Equal(t, link.A, portalLinkEnd(t, p, portal.A), "portal %+v", portal)
			assert.Equal(t, link.B, portalLinkEnd(t, p, portal.B), "portal %+v", portal)
		}
	}

	assert.Equal(t, 2, links)
}

func portalLinkEnd(t *testing.T, p *rooms.Partition, id rooms.ID) math.Vector {
	t.Helper()

	room, ok := p.Room(id)
	require.True(t, ok, "room %d", id)
	return roomNode(room)
}

func TestFirstLinkOf(t *testing.T) {
	portals := []rooms.Portal{
		{A: 1, B: 1},
		{A: 1, B: 3},
		{A: 1, B: 4},
		{A: 4, B: 3},
	}

	for _, tc := range []struct {
		name     string
		index    int
		id       rooms.ID
		expected bool
	}{
		{"the first portal of a room", 1, 1, true},
		{"the first portal of the room on its far side", 1, 3, true},
		{"a later portal of a room on its near side", 2, 1, false},
		{"the first portal of a room that comes later", 2, 4, true},
		{"a later portal of a room on its far side", 3, 3, false},
		{"a later portal of a room that was on a far side", 3, 4, false},
	} {
		assert.Equal(t, tc.expected, firstLinkOf(portals, tc.index, tc.id), tc.name)
	}

	// Each room with a link has its node drawn with exactly one portal
	p := rooms.Build(maps.NewTestMap())
	drawn := map[rooms.ID]int{}
	for i, portal := range p.Portals() {
		for _, id := range []rooms.ID{portal.A, portal.B} {
			if firstLinkOf(p.Portals(), i, id) {
				drawn[id]++
			}
		}
	}

	assert.Equal(t, map[rooms.ID]int{testRoomA: 1, testRoomC: 1, testRoomB: 1}, drawn)
}

func TestRoutePortal(t *testing.T) {
	// Two rooms side by side with three doors between them down one wall, and a third room
	// below the first.
	north := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 1, Col: 2, Edge: maps.EastEdge}, A: 1, B: 2}
	middle := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 3, Col: 2, Edge: maps.EastEdge}, A: 1, B: 2}
	south := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 5, Col: 2, Edge: maps.EastEdge}, A: 1, B: 2}
	inside := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 2, Col: 1, Edge: maps.EastEdge}, A: 1, B: 1}
	below := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 6, Col: 1, Edge: maps.SouthEdge}, A: 1, B: 3}
	portals := []rooms.Portal{inside, north, below, middle, south}

	for _, tc := range []struct {
		name     string
		from, to rooms.ID
		previous math.Vector
		expected rooms.Portal
		ok       bool
	}{
		{"the only portal between two rooms", 1, 3, math.Vector{X: 500, Y: 0}, below, true},
		{"the nearest of several", 1, 2, math.Vector{X: 100, Y: 5*64 + 20}, south, true},
		{"the nearest of several from the far room", 2, 1, math.Vector{X: 300, Y: 3 * 64}, middle, true},
		{"the nearest from the far side of the wall", 1, 2, math.Vector{X: 400, Y: 64}, north, true},
		{"the first of two as near", 1, 2, math.Vector{X: 100, Y: 2*64 + 32}, north, true},
		{"the first of two as near, the other way", 2, 1, math.Vector{X: 100, Y: 4*64 + 32}, middle, true},
		{"a portal standing where the last point is", 1, 2, middle.Center(), middle, true},
		{"rooms with no portal between them", 2, 3, math.Vector{X: 100, Y: 100}, rooms.Portal{}, false},
		{"a door inside a room joins it to nothing", 1, 1, inside.Center(), rooms.Portal{}, false},
	} {
		portal, ok := routePortal(portals, tc.from, tc.to, tc.previous)
		assert.Equal(t, tc.ok, ok, tc.name)
		assert.Equal(t, tc.expected, portal, tc.name)
	}

	_, ok := routePortal(nil, 1, 2, math.Vector{})
	assert.False(t, ok)
}

func TestAppendRoutePointsOnTheTestMap(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	var (
		doorAC = math.Vector{X: 2*64 + 32, Y: 6 * 64}
		doorAB = math.Vector{X: 6 * 64, Y: 3*64 + 32}
		doorBC = math.Vector{X: 8*64 + 32, Y: 6 * 64}

		inA = maps.TileCenter(1, 1)
		inB = maps.TileCenter(1, 10)
		inC = maps.TileCenter(12, 10)
	)

	for _, tc := range []struct {
		name     string
		from, to math.Vector
		enter    func(rooms.ID) bool
		rooms    []rooms.ID
		expected []math.Vector
	}{
		{
			name: "within one room", from: inA, to: maps.TileCenter(5, 5),
			rooms:    []rooms.ID{testRoomA},
			expected: []math.Vector{inA, maps.TileCenter(5, 5)},
		},
		{
			name: "to the room next door", from: inA, to: inB,
			rooms:    []rooms.ID{testRoomA, testRoomB},
			expected: []math.Vector{inA, doorAB, inB},
		},
		{
			name: "back the other way", from: inB, to: inA,
			rooms:    []rooms.ID{testRoomB, testRoomA},
			expected: []math.Vector{inB, doorAB, inA},
		},
		{
			name: "through a room on the way", from: maps.TileCenter(3, 5), to: maps.TileCenter(8, 8),
			rooms:    []rooms.ID{testRoomA, testRoomB, testRoomC},
			expected: []math.Vector{maps.TileCenter(3, 5), doorAB, doorBC, maps.TileCenter(8, 8)},
		},
		{
			name: "around a room it may not enter", from: inA, to: inC,
			enter:    func(id rooms.ID) bool { return id != testRoomB },
			rooms:    []rooms.ID{testRoomA, testRoomC},
			expected: []math.Vector{inA, doorAC, inC},
		},
	} {
		route, ok := p.Route(tc.from, tc.to, tc.enter)
		require.True(t, ok, tc.name)
		require.Equal(t, tc.rooms, route, tc.name)

		assert.Equal(t, tc.expected, appendRoutePoints(nil, p.Portals(), route, tc.from, tc.to), tc.name)
	}
}

func TestAppendRoutePoints(t *testing.T) {
	near := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 1, Col: 2, Edge: maps.EastEdge}, A: 1, B: 2}
	far := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 5, Col: 2, Edge: maps.EastEdge}, A: 1, B: 2}
	onward := rooms.Portal{EdgeRef: maps.EdgeRef{Row: 5, Col: 5, Edge: maps.EastEdge}, A: 2, B: 3}
	portals := []rooms.Portal{near, far, onward}

	from, target := math.Vector{X: 40, Y: 5 * 64}, math.Vector{X: 500, Y: 100}

	// Each door is the one nearest the point before it, which for the first is the body
	assert.Equal(t,
		[]math.Vector{from, far.Center(), onward.Center(), target},
		appendRoutePoints(nil, portals, []rooms.ID{1, 2, 3}, from, target),
	)

	// The line is added to what the slice holds, and to nothing else of it
	kept := []math.Vector{{X: 1, Y: 1}}
	assert.Equal(t,
		[]math.Vector{{X: 1, Y: 1}, from, far.Center(), target},
		appendRoutePoints(kept, portals, []rooms.ID{1, 2}, from, target),
	)

	// Rooms with no door between them leave the line to go straight on
	assert.Equal(t,
		[]math.Vector{from, onward.Center(), target},
		appendRoutePoints(nil, portals, []rooms.ID{1, 4, 2, 3}, from, target),
	)

	// With no route there is still the line from the body to its target
	assert.Equal(t, []math.Vector{from, target}, appendRoutePoints(nil, portals, nil, from, target))
}

func TestAppendForbiddenRooms(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	not := func(forbidden ...rooms.ID) func(rooms.ID) bool {
		return func(id rooms.ID) bool {
			for _, f := range forbidden {
				if f == id {
					return false
				}
			}
			return true
		}
	}

	for _, tc := range []struct {
		name     string
		canEnter func(rooms.ID) bool
		expected []rooms.ID
	}{
		{"may enter every room", not(), nil},
		{"one room, once for all its doors", not(testRoomC), []rooms.ID{testRoomC}},
		{"in the order the portals come to them", not(testRoomB, testRoomA), []rooms.ID{testRoomA, testRoomB}},
		{"every room with a door", not(testRoomA, testRoomCloset, testRoomC, testRoomB), []rooms.ID{testRoomA, testRoomC, testRoomB}},
		{"a room with no door is left out", not(testRoomCloset), nil},
	} {
		assert.Equal(t, tc.expected, appendForbiddenRooms(nil, p.Portals(), tc.canEnter), tc.name)
	}

	// The rooms are added to what the slice holds, even a room it holds already
	assert.Equal(t,
		[]rooms.ID{testRoomC, testRoomC},
		appendForbiddenRooms([]rooms.ID{testRoomC}, p.Portals(), not(testRoomC)),
	)

	// A door inside one room is not a way into it
	inside := []rooms.Portal{{A: 5, B: 5}}
	assert.Empty(t, appendForbiddenRooms(nil, inside, not(5)))
}

func TestRoomGraphColorsAreDistinctFromTheRestOfTheOverlay(t *testing.T) {
	graph, route := roomGraphColor(), roomRouteColor()

	assert.NotEqual(t, graph, route)
	assert.Less(t, graph.A, route.A)
	assert.Greater(t, roomRouteThickness, float32(2))
}
