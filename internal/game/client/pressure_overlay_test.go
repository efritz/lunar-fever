package client

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window"
	"github.com/efritz/lunar-fever/internal/engine/window/input"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForceArrowAlong(t *testing.T) {
	shape := forceArrowShape{scale: 10, minLength: 5, maxLength: 28}

	for _, tc := range []struct {
		name     string
		force    math.Vector
		expected math.Vector
	}{
		{"no force is no line", math.Vector{}, math.Vector{}},
		{"as long as the force is strong", math.Vector{X: 2}, math.Vector{X: 20}},
		{"up the screen", math.Vector{Y: -1.5}, math.Vector{Y: -15}},
		{"on a diagonal", math.Vector{X: 0.6, Y: 0.8}, math.Vector{X: 6, Y: 8}},
		{"no longer than the most", math.Vector{X: -40}, math.Vector{X: -28}},
		{"no longer than the most on a diagonal", math.Vector{X: 30, Y: -40}, math.Vector{X: 16.8, Y: -22.4}},
		{"no shorter than the least", math.Vector{Y: 0.01}, math.Vector{Y: 5}},
		{"no shorter than the least on a diagonal", math.Vector{X: -0.003, Y: -0.004}, math.Vector{X: -3, Y: -4}},
	} {
		along := shape.along(tc.force)
		assert.InDelta(t, tc.expected.X, along.X, 1e-4, tc.name)
		assert.InDelta(t, tc.expected.Y, along.Y, 1e-4, tc.name)
	}
}

// The arrow of a tile starts in the middle of it, so one under half a tile long ends on the
// tile, tip and all, whatever the force.
func TestFlowArrowStaysOnItsTile(t *testing.T) {
	shape := flowArrow()
	center := maps.TileCenter(3, 5)
	tile := math.Rect{Min: math.Vector{X: 5 * 64, Y: 3 * 64}, Max: math.Vector{X: 6 * 64, Y: 4 * 64}}

	for _, force := range []math.Vector{{X: 2}, {Y: -2}, {X: 100, Y: 100}, {X: -0.001}, {X: -3, Y: 4}} {
		along := shape.along(force)
		tip := forceArrowTip(center, along)

		assert.Less(t, along.Len(), float32(32), "force %+v", force)
		assert.True(t, tile.Contains(tip.Min) && tile.Contains(tip.Max), "force %+v", force)
	}

	// The force at a hole with a sealed room behind it is not cut short, so a weaker one
	// can be told from it
	assert.Less(t, shape.along(math.Vector{X: 1.9}).Len(), shape.along(math.Vector{X: 2}).Len())
	assert.Less(t, shape.along(math.Vector{X: 2}).Len(), shape.maxLength+1e-4)
}

func TestBodyForceArrowIsLongerThanTheArrowOfATile(t *testing.T) {
	for _, force := range []math.Vector{{X: 0.01}, {X: 1}, {X: 2}, {X: 10}} {
		assert.Greater(t, bodyForceArrow().along(force).Len(), flowArrow().along(force).Len(), "force %+v", force)
	}
}

func TestForceArrowTipIsCenteredOnTheEndOfTheLine(t *testing.T) {
	tip := forceArrowTip(math.Vector{X: 100, Y: 200}, math.Vector{X: 12, Y: -20})

	assert.Equal(t, math.Vector{X: 112, Y: 180}, tip.Center())
	assert.Equal(t, forceArrowTipSize, tip.Width())
	assert.Equal(t, forceArrowTipSize, tip.Height())
}

func TestTargetOnSide(t *testing.T) {
	north, south, west, east := maps.TileSides[0], maps.TileSides[1], maps.TileSides[2], maps.TileSides[3]

	for _, tc := range []struct {
		name     string
		tile     rooms.Tile
		side     maps.TileSide
		expected breachTarget
	}{
		{"north is the south edge of the tile above", rooms.Tile{Row: 4, Col: 7}, north, breachTarget{3, 7, maps.SouthEdge}},
		{"south is the tile's own", rooms.Tile{Row: 4, Col: 7}, south, breachTarget{4, 7, maps.SouthEdge}},
		{"west is the east edge of the tile to the left", rooms.Tile{Row: 4, Col: 7}, west, breachTarget{4, 6, maps.EastEdge}},
		{"east is the tile's own", rooms.Tile{Row: 4, Col: 7}, east, breachTarget{4, 7, maps.EastEdge}},
		{"north of the top row is off the map", rooms.Tile{Row: 0, Col: 2}, north, breachTarget{-1, 2, maps.SouthEdge}},
		{"west of the left column is off the map", rooms.Tile{Row: 2, Col: 0}, west, breachTarget{2, -1, maps.EastEdge}},
	} {
		target := targetOnSide(tc.tile, tc.side)
		assert.Equal(t, tc.expected, target, tc.name)

		// The edge is the one between the tile and its neighbor on that side
		row, col := tc.side.Neighbor(tc.tile.Row, tc.tile.Col)
		assert.Equal(t, target, targetOnSide(rooms.Tile{Row: row, Col: col}, tc.side.Opposite()), tc.name)
	}
}

func TestBurstHoleMarkAndLabel(t *testing.T) {
	north, south, west, east := maps.TileSides[0], maps.TileSides[1], maps.TileSides[2], maps.TileSides[3]
	tile := rooms.Tile{Row: 2, Col: 3}

	for _, tc := range []struct {
		name   string
		side   maps.TileSide
		mark   math.Vector
		label  math.Vector
		across bool
	}{
		{"north", north, math.Vector{X: 3*64 + 32, Y: 2 * 64}, math.Vector{X: 3*64 + 32, Y: 2*64 - burstLabelOffset}, true},
		{"south", south, math.Vector{X: 3*64 + 32, Y: 3 * 64}, math.Vector{X: 3*64 + 32, Y: 3*64 + burstLabelOffset}, true},
		{"west", west, math.Vector{X: 3 * 64, Y: 2*64 + 32}, math.Vector{X: 3*64 - burstLabelOffset, Y: 2*64 + 32}, false},
		{"east", east, math.Vector{X: 4 * 64, Y: 2*64 + 32}, math.Vector{X: 4*64 + burstLabelOffset, Y: 2*64 + 32}, false},
	} {
		mark := burstHoleMark(tile, tc.side)
		assert.Equal(t, tc.mark, mark.Center(), tc.name)

		// The mark lies along the edge and across it
		if tc.across {
			assert.Equal(t, portalThickness, mark.Height(), tc.name)
			assert.Greater(t, mark.Width(), mark.Height(), tc.name)
		} else {
			assert.Equal(t, portalThickness, mark.Width(), tc.name)
			assert.Greater(t, mark.Height(), mark.Width(), tc.name)
		}

		// The label is on the far side of the hole, in the tile the air goes to
		label := burstLabelCenter(tile, tc.side)
		assert.Equal(t, tc.label, label, tc.name)

		row, col := tc.side.Neighbor(tile.Row, tile.Col)
		assert.Equal(t, row, int(label.Y)/64, tc.name)
		assert.Equal(t, col, int(label.X)/64, tc.name)
	}
}

func TestPercentLabel(t *testing.T) {
	assert.Equal(t, "100%", percentLabel(100))
	assert.Equal(t, "7%", percentLabel(7))
	assert.Equal(t, "0%", percentLabel(0))
}

// A hole in the hull of a running game is drawn from what the world says of it: the mark is
// on the edge that was breached, the arrows of the tiles lead round the wall to it, and the
// room reads less and is tinted darker as its air goes.
//
// The hole is in the north hull of the tile at row 0, col 1 of the breach test map. The
// tile to its west is behind a wall, so its air goes south, east, and north.
func TestPressureOverlayFollowsABurst(t *testing.T) {
	engineCtx := &window.Context{
		InputContext: input.Context{Keyboard: input.NewKeyboardState(), Mouse: input.NewMouseState()},
	}
	g := newGameplay(engineCtx, nil, world.Level{TileMap: breachTestMap(), Player: math.Vector{X: 32, Y: 96}})
	g.updateSystemManager.Init()

	room := g.Rooms.At(0, 1)
	assert.Equal(t, 100, pressurePercent(g.RoomState(room).Pressure))
	assert.Equal(t, math.Vector{}, flowArrow().along(g.PressureForce(maps.TileCenter(0, 1))), "no arrows before a breach")

	require.True(t, world.Breach(g.World, -1, 1, maps.SouthEdge))
	require.Len(t, g.Bursts, 1)
	burst := g.Bursts[0]

	assert.Equal(t, breachTarget{-1, 1, maps.SouthEdge}.mark(), burstHoleMark(burst.Tile, burst.Side))
	assert.Less(t, burstLabelCenter(burst.Tile, burst.Side).Y, float32(0), "the label is outside the hull")
	assert.Equal(t, 100, pressurePercent(burst.Strength))

	for _, tc := range []struct {
		name     string
		row, col int
		x, y     float32
	}{
		{"at the hole, out through it", 0, 1, 0, -1},
		{"below the hole, up to it", 1, 1, 0, -1},
		{"round the corner, east along the bottom row", 1, 0, 1, 0},
		{"behind the wall, south to get round it", 0, 0, 0, 1},
	} {
		along := flowArrow().along(g.PressureForce(maps.TileCenter(tc.row, tc.col)))
		require.NotZero(t, along.Len(), tc.name)

		direction := along.Normalize()
		assert.InDelta(t, tc.x, direction.X, 1e-4, tc.name)
		assert.InDelta(t, tc.y, direction.Y, 1e-4, tc.name)
	}

	// The nearer the hole, the longer the arrow
	atHole := flowArrow().along(g.PressureForce(maps.TileCenter(0, 1))).Len()
	farthest := flowArrow().along(g.PressureForce(maps.TileCenter(0, 0))).Len()
	assert.Greater(t, atHole, farthest)

	// The player stands on the tile round the corner, and is pushed along the bottom row
	player, ok := g.PhysicsComponentManager.GetComponent(g.PlayerCollection.Entities()[0])
	require.True(t, ok)
	assert.Greater(t, bodyForceArrow().along(g.PressureForce(player.Body.Position)).X, float32(0))

	full := roomTint(room, g.RoomState(room).Pressure)
	for range 10 {
		g.Update(8, true)
	}
	require.Len(t, g.Bursts, 1)

	venting := g.RoomState(room).Pressure
	assert.Less(t, pressurePercent(venting), 100)
	assert.Equal(t, pressurePercent(venting), pressurePercent(g.Bursts[0].Strength))
	assert.Greater(t, roomTint(room, venting).A, full.A)

	// When the air is gone so is the burst, and with it every arrow
	for range 2000 {
		g.Update(8, true)
	}
	assert.Empty(t, g.Bursts)
	assert.Equal(t, 0, pressurePercent(g.RoomState(room).Pressure))
	assert.Equal(t, vacuumTint(), roomTint(room, g.RoomState(room).Pressure))
	assert.Equal(t, math.Vector{}, flowArrow().along(g.PressureForce(maps.TileCenter(0, 1))))
}
