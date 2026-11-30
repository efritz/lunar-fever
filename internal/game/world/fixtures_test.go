package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

// testWorld returns a world over an empty map with a player in it.
func testWorld(t *testing.T) (*World, entity.Entity) {
	t.Helper()

	tileMap := maps.NewTileMap(4, 4)
	ctx := New(tileMap, navmesh.Construct(tileMap))

	player := CreatePlayer(ctx, v(100, 100))
	require.Equal(t, []entity.Entity{player}, ctx.PlayerCollection.Entities())

	return ctx, player
}

// testScene is a world over the test map (maps.NewTestMap) with the bodies of its walls. It
// runs no systems: tests call what they test directly.
type testScene struct {
	ctx *World
}

func newTestScene() *testScene {
	tileMap := maps.NewTestMap()
	ctx := New(tileMap, navmesh.Construct(tileMap))
	CreateMapBodies(ctx)

	return &testScene{ctx: ctx}
}
