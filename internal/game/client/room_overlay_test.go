package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/stretchr/testify/assert"
)

func TestRoomLabel(t *testing.T) {
	assert.Equal(t, "3 (39)", roomLabel(roomLabelFields{ID: 3, Tiles: 39}))
	assert.Equal(t, "12 (1)", roomLabel(roomLabelFields{ID: 12, Tiles: 1}))
}

func TestRoomTintIsTranslucentAndDiffersBetweenNeighboringIDs(t *testing.T) {
	first, second := roomTint(1), roomTint(2)

	assert.Equal(t, roomTintAlpha, first.A)
	assert.Less(t, first.A, float32(0.5))
	assert.NotEqual(t, first, second)
	assert.Equal(t, first, roomTint(1))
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
