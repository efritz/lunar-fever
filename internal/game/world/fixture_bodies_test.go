package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A fixture has a body as large as the tiles it covers, with its middle at the middle of them,
// whatever size it is.
func TestFixtureBodiesAreAtTheMiddleOfTheTilesTheyCover(t *testing.T) {
	tileMap := maps.NewTileMap(8, 8)
	for row := 0; row < 8; row++ {
		for col := 0; col < 8; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	tileMap.PlaceFixture(1, 1, maps.Fixtures[maps.FixtureCrate])      // 1 by 1
	tileMap.PlaceFixture(1, 3, maps.Fixtures[maps.FixtureTable])      // 1 by 2
	tileMap.PlaceFixture(4, 4, maps.Fixtures[maps.FixtureGiantThing]) // 2 by 2

	ctx := New(tileMap, navmesh.Construct(tileMap))
	createFixtures(ctx)

	size := float32(constants.TileSize)
	want := []struct {
		name       string
		x, y, w, h float32
	}{
		{"crate", 1.5 * size, 1.5 * size, size, size},
		{"table", 3.5 * size, 2 * size, size, 2 * size},
		{"giant thing", 5 * size, 5 * size, 2 * size, 2 * size},
	}

	entities := ctx.PhysicsCollection.Entities()
	require.Len(t, entities, len(want))

	for i, w := range want {
		component, ok := ctx.PhysicsComponentManager.GetComponent(entities[i])
		require.True(t, ok)

		bounds := component.Body.CoverBound()
		assert.InDelta(t, w.x, component.Body.Position.X, 1e-3, w.name)
		assert.InDelta(t, w.y, component.Body.Position.Y, 1e-3, w.name)
		assert.InDelta(t, w.w, bounds.Width(), 1e-3, w.name)
		assert.InDelta(t, w.h, bounds.Height(), 1e-3, w.name)
	}
}
