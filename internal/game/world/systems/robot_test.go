package systems_test

import (
	"slices"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A robot is no scientist: it is not counted by the objective, cannot be infected, by poison
// or by Infect, and cannot be entered.
func TestARobotIsNoScientist(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	player := world.CreatePlayer(ctx, maps.TileCenter(2, 8))
	world.Infect(ctx, player)
	robot := scene.AddRobot(maps.TileCenter(4, 3))

	assert.Equal(t, 1, ctx.Hosts().Total(), "the robot is not a host")
	assert.False(t, world.CanInfect(ctx, robot.Entity))
	assert.False(t, world.Infect(ctx, robot.Entity))
	assert.False(t, world.CanPossess(ctx, player, robot.Entity))

	world.Emit(ctx, motes.Poison, robot.Body().Position, 40)
	scene.Run(2000)

	assert.False(t, ctx.Infected(robot.Entity), "poison passes it by")
	assert.Equal(t, world.Won, ctx.Outcome(), "and the game is won with a robot uninfected")
}

// visits returns, after each update, the tiles of the map that the robot's middle has been in.
func visits(robot *worldtest.Actor, seen map[maps.Tile]bool) func() {
	return func() { seen[maps.TileAt(robot.Body().Position)] = true }
}

// A robot in room A of the test map sweeps it: its middle passes through every tile of the room,
// and then it goes on to other rooms, room B among them, through the door that opens for it.
func TestARobotSweepsTheRoomItIsInAndGoesOn(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	robot := scene.AddRobot(maps.TileCenter(4, 3))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	roomA := ctx.Rooms.At(4, 3)
	seen := map[maps.Tile]bool{}
	cleaned := map[rooms.ID]bool{}
	var cleanedAtMs int64 = -1
	elapsed := int64(0)

	scene.Run(60000, visits(robot, seen), func() {
		elapsed += constants.StepMs
		for _, room := range component.Cleaned {
			cleaned[room] = true
		}
		if cleanedAtMs < 0 && cleaned[roomA] {
			cleanedAtMs = elapsed
		}
	})

	require.GreaterOrEqual(t, cleanedAtMs, int64(0), "room A was cleaned")
	for row := 1; row <= 5; row++ {
		for col := 1; col <= 5; col++ {
			assert.True(t, seen[maps.Tile{Row: row, Col: col}], "the robot passed over (%d, %d)", row, col)
		}
	}

	assert.Greater(t, len(cleaned), 1, "and cleaned another room after it")
	assert.True(t, cleaned[ctx.Rooms.At(3, 8)], "room B among them, through the door that opens for it")
	assert.Less(t, cleanedAtMs, int64(30000), "in good time")
}

// A scientist stands at the top of a column of room B that the robot sweeps. The robot is
// stopped by it, goes round it, and sweeps the room to the end.
func TestABlockedRobotGoesRoundAndSweepsOn(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	robot := scene.AddRobot(maps.TileCenter(1, 6))
	blocker := scene.AddNpc(maps.TileCenter(1, 8))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	roomB := ctx.Rooms.At(1, 6)
	seen := map[maps.Tile]bool{}
	scene.Run(60000, visits(robot, seen))

	assert.Contains(t, component.Cleaned, roomB, "room B was cleaned")
	assert.True(t, seen[maps.Tile{Row: 1, Col: 10}], "past the scientist, to the last column")
	assert.Less(t, blocker.Body().Position.Sub(maps.TileCenter(1, 8)).Len(), float32(constants.TileSize), "which stood where it was")
}

// Two scientists stand on tiles in the middle of room B. The robot that sweeps it leaves out the
// tiles they stand on and goes on to the next of its snake, and does not stand trying for one: no
// stop of its sweep holds it long, and it finishes the room in good time, over the far corner.
func TestARobotLeavesOutTheTilesThatScientistsStandOn(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	robot := scene.AddRobot(maps.TileCenter(1, 6))
	scene.AddNpc(maps.TileCenter(3, 7))
	scene.AddNpc(maps.TileCenter(3, 9))
	component, ok := ctx.RobotComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)
	routine, ok := ctx.RoutineComponentManager.GetComponent(robot.Entity)
	require.True(t, ok)

	roomB := ctx.Rooms.At(1, 6)
	seen := map[maps.Tile]bool{}
	taken, onStopMs, longestMs, cleanedAtMs, elapsed := int64(-1), int64(0), int64(0), int64(-1), int64(0)
	scene.Run(60000, visits(robot, seen), func() {
		elapsed += constants.StepMs
		if component.Room == roomB && component.Sweeping {
			if routine.Taken != taken {
				taken, onStopMs = routine.Taken, 0
			}
			onStopMs += constants.StepMs
			longestMs = max(longestMs, onStopMs)
		}
		if cleanedAtMs < 0 && slices.Contains(component.Cleaned, roomB) {
			cleanedAtMs = elapsed
		}
	})

	require.GreaterOrEqual(t, cleanedAtMs, int64(0), "room B was cleaned")
	assert.Less(t, cleanedAtMs, int64(35000), "in good time")
	assert.Less(t, longestMs, int64(2500), "and no stop held it long")
	assert.True(t, seen[maps.Tile{Row: 5, Col: 10}], "it went on past them to the far corner")
}

// A robot is always suspicious of the body the player controls, at the most there is, and it
// watches nobody and alerts nobody for it.
func TestARobotIsAlwaysSuspiciousOfThePlayer(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	world.CreatePlayer(ctx, maps.TileCenter(12, 10))
	robot := scene.AddRobot(maps.TileCenter(4, 3))

	alerted := 0
	ctx.NpcAlerted.Subscribe(func(world.NpcAlertedEvent) { alerted++ })
	scene.Run(1000)

	assert.Equal(t, int64(world.SuspicionMax), world.Suspicion(ctx, robot.Entity), "though it cannot see the player")
	_, watching := world.Watching(ctx, robot.Entity)
	assert.False(t, watching)
	assert.Zero(t, alerted)
}

// A scientist who is infected but is not the body the player controls is not fled, and nor is one
// who is not infected.
func TestARobotFleesNoOtherScientist(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	world.Infect(ctx, world.CreatePlayer(ctx, maps.TileCenter(12, 10)))
	robot := scene.AddRobot(maps.TileCenter(3, 9))
	patient := scene.AddNpc(maps.TileCenter(3, 7))
	world.Infect(ctx, patient.Entity)
	scene.AddNpc(maps.TileCenter(2, 9))

	scene.Run(3000, func() {
		_, fleeing := world.Fleeing(ctx, robot.Entity)
		require.False(t, fleeing)
	})
}
