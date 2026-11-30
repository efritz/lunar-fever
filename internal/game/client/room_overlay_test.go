package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
)

func TestRoomLabel(t *testing.T) {
	assert.Equal(t, "3 (39) 100%", roomLabel(roomLabelFields{ID: 3, Tiles: 39, Percent: 100}))
	assert.Equal(t, "12 (1) 0%", roomLabel(roomLabelFields{ID: 12, Tiles: 1}))
	assert.Equal(t, "7 (120) 42%", roomLabel(roomLabelFields{ID: 7, Tiles: 120, Percent: 42}))
}

func TestPressurePercent(t *testing.T) {
	for _, tc := range []struct {
		pressure float32
		expected int
	}{
		{1, 100},
		{0, 0},
		{0.5, 50},
		{0.994, 99},
		{0.996, 100},
		{0.004, 0},
		{0.02, 2},
		{1.3, 100},
		{-0.2, 0},
	} {
		assert.Equal(t, tc.expected, pressurePercent(tc.pressure), "pressure %v", tc.pressure)
	}
}

// The fields of a label are what its cache compares, so pressures that read the same have
// to make the same fields, or a venting room would get a new label on every frame.
func TestRoomLabelFieldsAreEqualForPressuresThatReadTheSame(t *testing.T) {
	fields := func(pressure float32) roomLabelFields {
		return roomLabelFields{ID: 3, Tiles: 39, Percent: pressurePercent(pressure)}
	}

	assert.Equal(t, fields(0.731), fields(0.734))
	assert.NotEqual(t, fields(0.731), fields(0.741))
}

func TestRoomTintIsTranslucentAndDiffersBetweenNeighboringIDs(t *testing.T) {
	first, second := roomTint(1, 1), roomTint(2, 1)

	assert.Equal(t, roomTintAlpha, first.A)
	assert.Less(t, first.A, float32(0.5))
	assert.NotEqual(t, first, second)
	assert.Equal(t, first, roomTint(1, 1))
}

func TestRoomTintDarkensTowardTheSameColorAsARoomLosesItsAir(t *testing.T) {
	for _, id := range []rooms.ID{1, 2, 3, 8} {
		full, half, empty := roomTint(id, 1), roomTint(id, 0.5), roomTint(id, 0)

		// A room with no air is the same color whichever room it is
		assert.Equal(t, vacuumTint(), empty, "room %d", id)
		assert.Less(t, empty.A, float32(0.5))

		// Half the air is halfway there, in every channel
		assert.InDelta(t, (full.R+empty.R)/2, half.R, 1e-5, "room %d", id)
		assert.InDelta(t, (full.G+empty.G)/2, half.G, 1e-5, "room %d", id)
		assert.InDelta(t, (full.B+empty.B)/2, half.B, 1e-5, "room %d", id)
		assert.InDelta(t, (full.A+empty.A)/2, half.A, 1e-5, "room %d", id)

		// The tint lies heavier and darker the less air there is
		assert.Greater(t, half.A, full.A)
		assert.Greater(t, empty.A, half.A)
		assert.Less(t, empty.R+empty.G+empty.B, half.R+half.G+half.B)
		assert.Less(t, half.R+half.G+half.B, full.R+full.G+full.B)
	}

	// A pressure out of range is taken as the nearest one in it
	assert.Equal(t, roomTint(1, 1), roomTint(1, 1.5))
	assert.Equal(t, roomTint(1, 0), roomTint(1, -1))
}

func TestPortalRectOfASouthEdgeLiesAlongTheBottomOfTheTile(t *testing.T) {
	mark := portalRect(rooms.Portal{Row: 5, Col: 2, Edge: maps.SouthEdge})

	assert.Equal(t, math.Rect{
		Min: math.Vector{X: 2*64 + portalInset, Y: 6*64 - portalThickness/2},
		Max: math.Vector{X: 3*64 - portalInset, Y: 6*64 + portalThickness/2},
	}, mark)
}

func TestPortalRectOfAnEastEdgeLiesAlongTheRightOfTheTile(t *testing.T) {
	mark := portalRect(rooms.Portal{Row: 3, Col: 5, Edge: maps.EastEdge})

	assert.Equal(t, math.Rect{
		Min: math.Vector{X: 6*64 - portalThickness/2, Y: 3*64 + portalInset},
		Max: math.Vector{X: 6*64 + portalThickness/2, Y: 4*64 - portalInset},
	}, mark)
}

// The mark of every portal of a map straddles the two tiles its door is between.
func TestPortalRectsOfTheTestMapTouchBothRooms(t *testing.T) {
	p := rooms.Build(maps.NewTestMap())

	for _, portal := range p.Portals() {
		mark := portalRect(portal)
		center := mark.Center()

		nearSide := center
		farSide := center
		if portal.Edge == maps.EastEdge {
			nearSide.X = mark.Min.X
			farSide.X = mark.Max.X
		} else {
			nearSide.Y = mark.Min.Y
			farSide.Y = mark.Max.Y
		}

		assert.Equal(t, portal.A, p.AtPoint(nearSide), "portal %+v", portal)
		assert.Equal(t, portal.B, p.AtPoint(farSide), "portal %+v", portal)
	}
}

func TestVisibleTiles(t *testing.T) {
	view := func(x1, y1, x2, y2 float32) math.Rect {
		return math.Rect{Min: math.Vector{X: x1, Y: y1}, Max: math.Vector{X: x2, Y: y2}}
	}

	// A tile that the view reaches any part of is in the range.
	assert.Equal(t, tileRange{startRow: 1, endRow: 4, startCol: 0, endCol: 3}, visibleTiles(view(10, 64, 130, 200), 20, 20))

	// The range stops at the sides of the map.
	assert.Equal(t, tileRange{startRow: 0, endRow: 5, startCol: 0, endCol: 4}, visibleTiles(view(-500, -500, 5000, 5000), 4, 5))

	// A view off the map has no tiles.
	off := visibleTiles(view(-500, -500, -100, -100), 4, 5)
	assert.LessOrEqual(t, off.endRow, off.startRow)
	assert.LessOrEqual(t, off.endCol, off.startCol)
}
