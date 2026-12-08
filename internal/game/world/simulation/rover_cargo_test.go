package simulation

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cargoRun is what a scientist told to load a crate by a parked rover, and then, with the rover
// moved by the script, to unload it, leaves behind.
type cargoRun struct {
	crateStart, crateEnd math.Vector
	loaded, unloaded     npc.WorkState
	cargoAfterLoad       int
}

// runCargo runs the scenario on the garage of the default map: a rover on its bay, a crate
// lying by it, and a scientist who loads it, waits while the script moves the rover a bay away,
// and unloads it there.
func runCargo(t *testing.T) cargoRun {
	t.Helper()

	var (
		hall     = cargoHall()
		parked   = maps.TileCenter(6, 4)
		moved    = maps.TileCenter(6, 9)
		cratePos = parked.Add(math.Vector{X: -(110 + world.CrateHalfSize + 4)})
		run      cargoRun

		scientist, crate, rover entity.Entity
		phase                   int
	)

	sim := OnMap(hall)
	result := sim.Run(Scenario{
		Name:       "rover cargo",
		Start:      maps.TileCenter(10, 2),
		DurationMs: 60000,
		Inputs:     keepRunning,
		Base: level.Level{
			Rovers:  []math.Vector{parked},
			Objects: []level.ObjectSpawn{{Kind: world.ObjectCrate, Position: cratePos}},
		},
		Each: func(ctx *world.World, timeMs int64) {
			if timeMs == 0 || scientist == (entity.Entity{}) {
				scientist = ctx.NpcCollection.Entities()[0]
				crate = ctx.ObjectCollection.Entities()[0]
				rover = ctx.RoverCollection.Entities()[0]

				crateTarget, ok := world.InteractableOf(ctx, crate)
				require.True(t, ok)
				run.crateStart = crateTarget.Position
				require.True(t, npc.Tell(ctx, scientist, crateTarget, world.ActionLoad))
				return
			}

			path, _ := npc.NewComponents(ctx).GetComponent(scientist)
			switch {
			case phase == 0 && path.Work.State != npc.WorkWalking:
				run.loaded = path.Work.State
				run.cargoAfterLoad = len(world.Cargo(ctx, rover))

				// The script drives the rover a bay away, and the scientist is told to unload it
				physics, _ := ctx.PhysicsComponentManager.GetComponent(rover)
				physics.Body.Position = moved
				ctx.BodyIndex.Refresh()

				target, ok := world.InteractableOf(ctx, rover)
				require.True(t, ok)
				require.True(t, npc.Tell(ctx, scientist, target, world.ActionUnload))
				phase = 1
			case phase == 1 && path.Work.State != npc.WorkWalking:
				run.unloaded = path.Work.State
				if physics, ok := ctx.PhysicsComponentManager.GetComponent(crate); ok {
					run.crateEnd = physics.Body.Position
				}
				phase = 2
			}
		},
	})

	require.Empty(t, result.Problems)
	require.Equal(t, 2, phase, "both orders were answered")

	return run
}

func TestAScientistLoadsACrateAndUnloadsItWhereTheRoverWent(t *testing.T) {
	run := runCargo(t)

	assert.Equal(t, npc.WorkDone, run.loaded)
	assert.Equal(t, 1, run.cargoAfterLoad)
	assert.Equal(t, npc.WorkDone, run.unloaded)

	assert.Greater(t, run.crateEnd.Sub(run.crateStart).Len(), float32(4*64), "the crate ended where the rover went")
	assert.Less(t, run.crateEnd.Sub(maps.TileCenter(6, 9)).Len(), float32(110+2*world.CrateHalfSize+60), "beside the rover")
}

func TestACargoRunIsTheSameEveryTime(t *testing.T) {
	assert.Equal(t, runCargo(t), runCargo(t))
}

// A scientist told to load a crate into a rover with no slot free is refused, and is free to be
// told something else: the order does not stand for ever.
func TestALoadIntoAFullRoverIsRefusedAndDoesNotStall(t *testing.T) {
	parked := maps.TileCenter(6, 4)
	var (
		state     = npc.WorkWalking
		told      bool
		scientist entity.Entity
	)

	sim := OnMap(cargoHall())
	result := sim.Run(Scenario{
		Name:       "full rover",
		Start:      maps.TileCenter(10, 2),
		DurationMs: 60000,
		Inputs:     keepRunning,
		Base: level.Level{
			Rovers:  []math.Vector{parked},
			Objects: []level.ObjectSpawn{{Kind: world.ObjectCrate, Position: parked.Add(math.Vector{X: -(110 + world.CrateHalfSize + 4)})}},
		},
		Each: func(ctx *world.World, _ int64) {
			if !told {
				ctx.Tuning.Rover.CargoSlots = 0
				scientist = ctx.NpcCollection.Entities()[0]
				target, ok := world.InteractableOf(ctx, ctx.ObjectCollection.Entities()[0])
				require.True(t, ok)
				require.True(t, npc.Tell(ctx, scientist, target, world.ActionLoad))
				told = true
				return
			}

			if path, ok := npc.NewComponents(ctx).GetComponent(scientist); ok && state == npc.WorkWalking {
				state = path.Work.State
			}
		},
	})

	require.Empty(t, result.Problems)
	assert.Equal(t, npc.WorkRefused, state)
}

// keepRunning is an input, long after the orders of the tests are answered, which keeps a run
// from ending when the scientist stops: the run is over only when no body has an input or a
// target left.
var keepRunning = []Input{click(50000, 10, 2)}

// cargoHall is a closed room of floor, twelve tiles square, with air in it: a place to park a
// rover and walk round it.
func cargoHall() *maps.TileMap {
	hall := maps.NewTileMap(14, 14)
	for row := 1; row <= 12; row++ {
		for col := 1; col <= 12; col++ {
			hall.AddFloor(row, col)
		}
	}

	return hall
}
