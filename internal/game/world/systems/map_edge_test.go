package systems_test

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mapEdgeSize is the tiles each way of the map of the tests below, which has a little floor in
// the middle and the regolith round it.
const mapEdgeSize = 20

func newMapEdgeScene(opts ...world.Option) *worldtest.Scene {
	tileMap := maps.NewTileMap(mapEdgeSize, mapEdgeSize)
	for row := 8; row <= 12; row++ {
		for col := 8; col <= 12; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	return worldtest.NewScene(tileMap, opts...)
}

// A rover driven flat out at each edge of the map from the regolith stops at it, and stays in
// the map however long it is held against it. Without a boundary it drove on for good.
func TestARoverDrivenAtTheEdgeOfTheMapStopsAtIt(t *testing.T) {
	const size = mapEdgeSize * constants.TileSize

	for name, test := range map[string]struct {
		heading float32
		start   maps.Tile
		reached func(x, y float32) float32 // how far the middle is from the edge it was sent at
	}{
		"east":  {stdmath.Pi / 2, maps.Tile{Row: 4, Col: 4}, func(x, _ float32) float32 { return size - x }},
		"west":  {-stdmath.Pi / 2, maps.Tile{Row: 4, Col: 15}, func(x, _ float32) float32 { return x }},
		"north": {0, maps.Tile{Row: 15, Col: 4}, func(_, y float32) float32 { return y }},
		"south": {stdmath.Pi, maps.Tile{Row: 4, Col: 4}, func(_, y float32) float32 { return size - y }},
	} {
		t.Run(name, func(t *testing.T) {
			scene := newMapEdgeScene()

			player := world.CreatePlayer(scene.World, worldtest.V(0, 0))
			rover := world.CreateRover(scene.World, maps.TileCenter(test.start.Row, test.start.Col))
			require.True(t, world.EnterRover(scene.World, player, rover))

			roverComponent, ok := scene.World.RoverComponentManager.GetComponent(rover)
			require.True(t, ok)
			roverPhysics, ok := scene.World.PhysicsComponentManager.GetComponent(rover)
			require.True(t, ok)
			roverPhysics.Body.SetOrient(test.heading)
			roverComponent.Throttle = 1

			// Long enough to cross the whole map several times over
			scene.Run(30000)

			position := roverPhysics.Body.Position
			bounds := roverPhysics.Body.CoverBound()
			assert.GreaterOrEqual(t, bounds.Min.X, float32(-1), "the whole rover is in the map, to a unit")
			assert.GreaterOrEqual(t, bounds.Min.Y, float32(-1), "the whole rover is in the map, to a unit")
			assert.LessOrEqual(t, bounds.Max.X, float32(size+1), "the whole rover is in the map, to a unit")
			assert.LessOrEqual(t, bounds.Max.Y, float32(size+1), "the whole rover is in the map, to a unit")
			assert.Greater(t, test.reached(position.X, position.Y), float32(0))
			assert.Less(t, test.reached(position.X, position.Y), float32(3*constants.TileSize), "it drove up to the edge")
		})
	}
}

// A scientist on foot is stopped by the boundary as well: nothing leaves the map.
func TestAScientistWalkingAtTheEdgeOfTheMapIsStoppedByIt(t *testing.T) {
	scene := newMapEdgeScene()

	actor := scene.AddNpc(maps.TileCenter(4, 4))
	actor.Body().LinearVelocity = worldtest.V(-0.2, -0.2)
	for i := 0; i < 2000; i++ {
		actor.Body().LinearVelocity = worldtest.V(-0.2, -0.2)
		scene.Run(constants.StepMs)
	}

	assert.GreaterOrEqual(t, actor.Body().Position.X, float32(0))
	assert.GreaterOrEqual(t, actor.Body().Position.Y, float32(0))
}

// The margin is a number of the tuning: a boundary that stands a tile further out leaves a rover a
// tile more of regolith.
func TestTheBoundaryStandsWhereTheTuningPutsIt(t *testing.T) {
	const margin = float32(2 * constants.TileSize)

	tuning := world.DefaultTuning()
	tuning.Boundary.MarginUnits = margin
	scene := newMapEdgeScene(world.WithTuning(tuning))

	player := world.CreatePlayer(scene.World, worldtest.V(0, 0))
	rover := world.CreateRover(scene.World, maps.TileCenter(4, 4))
	require.True(t, world.EnterRover(scene.World, player, rover))

	roverComponent, ok := scene.World.RoverComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics, ok := scene.World.PhysicsComponentManager.GetComponent(rover)
	require.True(t, ok)
	roverPhysics.Body.SetOrient(-stdmath.Pi / 2)
	roverComponent.Throttle = 1
	scene.Run(20000)

	bounds := roverPhysics.Body.CoverBound()
	assert.Less(t, bounds.Min.X, float32(0), "it went past the edge of the map")
	assert.GreaterOrEqual(t, bounds.Min.X, -margin-1, "and no further than the margin")
}
