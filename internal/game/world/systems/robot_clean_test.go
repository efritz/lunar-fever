package systems_test

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stillDust returns a scene of the test map whose motes last for good and do not wander or spread
// from where they are made, so that what takes them away is the robot.
func stillDust() *worldtest.Scene {
	tuning := world.DefaultTuning()
	tuning.Motes.DustLifeSec, tuning.Motes.PoisonLifeSec, tuning.Motes.LifeSpread = 3600, 3600, 0
	tuning.Motes.Drift, tuning.Motes.EmitSpeed = 0, 0

	return worldtest.NewScene(maps.NewTestMap(), world.WithTuning(tuning))
}

// motesInRoom counts the motes in the tiles of a room.
func motesInRoom(ctx *world.World, room int) int {
	n := 0
	for _, mote := range ctx.Motes.All() {
		if tile := maps.TileAt(mote.Pos); int(ctx.Rooms.At(tile.Row, tile.Col)) == room {
			n++
		}
	}

	return n
}

// A robot that sweeps room A takes up the motes, dust and poison, that lie in its path, and leaves
// those that are out of its reach. Motes push no body, so a robot goes the same way with motes as
// without: the path is that of a run with none, and motes are put down on it at the start of a
// second run, and on the tiles of the room whose middles it never comes within a tile of, and in the
// sealed closet.
func TestARobotTakesUpTheMotesInItsPathAndNoOthers(t *testing.T) {
	const runMs = 30000

	var trail []math.Vector
	{
		scene := stillDust()
		robot := scene.AddRobot(maps.TileCenter(4, 3))
		scene.Run(runMs, func() { trail = append(trail, robot.Body().Position) })
	}

	scene := stillDust()
	ctx := scene.World
	roomA := ctx.Rooms.At(3, 3)

	// A point of the path every second, after the first, so that the robot comes to it moving
	var path []math.Vector
	for i := 50; i < len(trail); i += 50 {
		if tile := maps.TileAt(trail[i]); ctx.Rooms.At(tile.Row, tile.Col) == roomA {
			path = append(path, trail[i])
		}
	}
	require.NotEmpty(t, path)

	nearest := func(point math.Vector) float32 {
		best := float32(-1)
		for _, at := range trail {
			if d := at.Sub(point).Len(); best < 0 || d < best {
				best = d
			}
		}
		return best
	}

	// A door that opens or shuts puffs the motes near it about, so none is put down there
	byDoor := func(point math.Vector) bool {
		for _, portal := range ctx.Rooms.Portals() {
			if (portal.A == roomA || portal.B == roomA) && portal.Center().Sub(point).Len() < 2.5*constants.TileSize {
				return true
			}
		}
		return false
	}

	// Points of the room a little out of its reach of every point of the path, every eighth of a
	// tile, and the closet
	var far []math.Vector
	reach := ctx.Tuning.Robot.CleanReach
	for y := float32(constants.TileSize); y < 6*constants.TileSize; y += constants.TileSize / 8 {
		for x := float32(constants.TileSize); x < 6*constants.TileSize; x += constants.TileSize / 8 {
			point := math.Vector{X: x, Y: y}
			if tile := maps.TileAt(point); ctx.Rooms.At(tile.Row, tile.Col) == roomA && ctx.TileMap.CanHoldItem(tile.Row, tile.Col) && nearest(point) > reach+8 && !byDoor(point) {
				far = append(far, point)
			}
		}
	}
	require.NotEmpty(t, far, "the robot leaves some of the room out of its reach")
	far = append(far, maps.TileCenter(11, 1), maps.TileCenter(12, 1))

	for _, point := range path {
		require.Equal(t, 1, world.Emit(ctx, motes.Poison, point, 1))
	}
	for _, point := range far {
		require.Equal(t, 1, world.Emit(ctx, motes.Dust, point, 1))
	}

	scene.AddRobot(maps.TileCenter(4, 3))
	scene.Run(runMs)

	assert.Zero(t, ctx.Motes.Count(motes.Poison), "every mote of the path is taken up")
	assert.Equal(t, len(far), ctx.Motes.Count(motes.Dust), "and every one out of its reach is left")
}

// After every update no mote is within the reach of a robot, whatever it is doing: on its way to a
// room, sweeping it, and fleeing the player.
func TestARobotTakesUpTheMotesWhereverItGoes(t *testing.T) {
	tuning := world.DefaultTuning()
	tuning.Motes.DustDensity = 2.2
	scene := worldtest.NewScene(maps.NewTestMap(), world.WithTuning(tuning))
	ctx := scene.World

	robot := scene.AddRobot(maps.TileCenter(3, 9))
	player := world.CreatePlayer(ctx, maps.TileCenter(3, 7))
	world.Infect(ctx, player)

	reach := ctx.Tuning.Robot.CleanReach
	near := func() int {
		n := 0
		ctx.Motes.Within(robot.Body().Position, reach, func(int) { n++ })
		return n
	}

	fled, swept := false, false
	scene.Run(20000, func() {
		component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
		require.True(t, ok)
		fled = fled || component.Fleeing
		swept = swept || component.Sweeping
		require.Zero(t, near(), "fleeing %v, sweeping %v", component.Fleeing, component.Sweeping)

		// The player is taken away once the robot has fled, so that it goes back to its work
		if component.Fleeing {
			if body, ok := ctx.PhysicsComponentManager.GetComponent(player); ok {
				body.Body.Position = maps.TileCenter(12, 10)
			}
		}
	})

	assert.True(t, fled, "the robot fled")
	assert.True(t, swept, "and swept")
}

// The same run twice leaves the same motes.
func TestARobotThatCleansTwiceLeavesTheSameMotes(t *testing.T) {
	run := func() []motes.Mote {
		scene := stillDust()
		ctx := scene.World
		for row := 1; row <= 5; row++ {
			world.Emit(ctx, motes.Dust, maps.TileCenter(row, 3), 30)
		}
		scene.AddRobot(maps.TileCenter(4, 3))
		scene.Run(10000)

		return slices.Clone(ctx.Motes.All())
	}

	assert.Equal(t, run(), run())
}
