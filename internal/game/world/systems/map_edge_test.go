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

// Past the floor of the map the regolith goes on: a rover driven flat out at each edge of the map
// from the open ground crosses it and drives on, and nothing of the world stops it.
func TestARoverDrivenAtTheEdgeOfTheMapDrivesOnOverTheRegolith(t *testing.T) {
	const size = mapEdgeSize * constants.TileSize

	for name, test := range map[string]struct {
		heading float32
		start   maps.Tile
		past    func(x, y float32) float32 // how far past the edge it was sent at the middle is
	}{
		"east":  {stdmath.Pi / 2, maps.Tile{Row: 4, Col: 4}, func(x, _ float32) float32 { return x - size }},
		"west":  {-stdmath.Pi / 2, maps.Tile{Row: 4, Col: 15}, func(x, _ float32) float32 { return -x }},
		"north": {0, maps.Tile{Row: 15, Col: 4}, func(_, y float32) float32 { return -y }},
		"south": {stdmath.Pi, maps.Tile{Row: 4, Col: 4}, func(_, y float32) float32 { return y - size }},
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
			assert.Greater(t, test.past(position.X, position.Y), float32(3*constants.TileSize), "it went on past the edge")
		})
	}
}

// A scientist on foot is not stopped at the edge of the map either.
func TestAScientistWalkingAtTheEdgeOfTheMapWalksOnToTheRegolith(t *testing.T) {
	scene := newMapEdgeScene()

	actor := scene.AddNpc(maps.TileCenter(4, 4))
	for i := 0; i < 2000; i++ {
		actor.Body().LinearVelocity = worldtest.V(-0.2, -0.2)
		scene.Run(constants.StepMs)
	}

	assert.Less(t, actor.Body().Position.X, float32(0))
	assert.Less(t, actor.Body().Position.Y, float32(0))
}

// The map has no bodies but its walls, doors, and fixtures.
func TestTheMapHasNoBodiesRoundIt(t *testing.T) {
	scene := newMapEdgeScene()

	for _, e := range scene.World.PhysicsCollection.Entities() {
		component, ok := scene.World.PhysicsComponentManager.GetComponent(e)
		require.True(t, ok)
		assert.NotEqual(t, "boundary", component.Body.Name)
	}
}
