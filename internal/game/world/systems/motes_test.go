package systems_test

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// motesIn counts the motes of a kind that are in a room.
func motesIn(ctx *world.World, kind motes.Kind, row, col int) int {
	room := ctx.Rooms.At(row, col)

	n := 0
	for _, mote := range ctx.Motes.All() {
		if mote.Kind == kind && ctx.Rooms.AtPoint(mote.Pos) == room {
			n++
		}
	}

	return n
}

// dustyScene is the test map in a world whose rooms have dust hanging in them, which the game
// leaves out by default.
func dustyScene() *worldtest.Scene {
	tuning := world.DefaultTuning()
	tuning.Motes.DustDensity = 2.2

	return worldtest.NewScene(maps.NewTestMap(), world.WithTuning(tuning))
}

func TestTheWorldHasNoDustInItsRoomsUntilSomethingMakesSome(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	scene.Run(2000)
	assert.Empty(t, ctx.Motes.All(), "the air of a base is clean")
}

func TestRoomsHaveDustWhereTheTuningGivesItFromTheFirstUpdate(t *testing.T) {
	scene := dustyScene()
	ctx := scene.World
	require.Empty(t, ctx.Motes.All())

	scene.Run(20)

	assert.Greater(t, motesIn(ctx, motes.Dust, 1, 1), 20, "room A has dust")
	assert.Greater(t, motesIn(ctx, motes.Dust, 10, 5), 20, "and so does room C, out of anyone's sight")
	assert.Zero(t, motesIn(ctx, motes.Poison, 1, 1))
}

func TestDustGoesOutThroughAHoleWithTheAir(t *testing.T) {
	scene := dustyScene()
	ctx := scene.World
	scene.Run(100)

	room := ctx.Rooms.At(1, 1)
	before := motesIn(ctx, motes.Dust, 1, 1)
	require.Greater(t, before, 20)

	require.True(t, world.Breach(ctx, 0, 1, maps.SouthEdge))
	require.Len(t, ctx.Rooms.Openings(), 1)

	scene.Run(10000)
	assert.Zero(t, ctx.RoomState(room).Pressure)
	assert.Zero(t, motesIn(ctx, motes.Dust, 1, 1), "the room has no air, so no dust")
	assert.Greater(t, motesIn(ctx, motes.Dust, 10, 5), 20, "and the rest of the base still has it")
}

// A wall that is destroyed leaves dust along it, from all its parts, in the room on each side, and
// it hangs for a while and goes.
func TestAWallThatIsDestroyedLeavesDustAlongIt(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	scene.Run(100)
	require.Empty(t, ctx.Motes.All())

	// The wall between rooms A and B runs along the east side of a column of tiles
	require.True(t, world.Breach(ctx, 3, 5, maps.EastEdge))
	scene.Run(200)

	dust := ctx.Motes.Count(motes.Dust)
	assert.Greater(t, dust, 30, "a wall of a tile is dust all along it")

	from, to := maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}.Ends()
	near := 0
	for _, mote := range ctx.Motes.All() {
		if mote.Pos.Y > from.Y-48 && mote.Pos.Y < to.Y+48 && mote.Pos.X > from.X-96 && mote.Pos.X < from.X+96 {
			near++
		}
	}
	assert.Greater(t, near, dust/2, "most of it is about the wall")

	scene.Run(30000)
	assert.Zero(t, ctx.Motes.Count(motes.Dust), "and it settles")
}

// A charge that goes off leaves a puff of dust where it was, whether or not there is a wall to breach.
func TestAChargeLeavesDustWhereItGoesOff(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	scene.Run(100)

	charge := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(8, 8))
	ctx.BodyIndex.Refresh()
	require.True(t, world.Detonate(ctx, charge))

	assert.GreaterOrEqual(t, ctx.Motes.Count(motes.Dust), 40)
}

func TestPoisonThatIsReleasedInARoomIsCarriedOutThroughAHole(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	scene.Run(100)

	// A puff beside the top row of room A, which the wall above it is about to lose
	point := maps.TileCenter(1, 1)
	require.Equal(t, 40, ctx.Motes.Emit(motes.Poison, point, 40))

	require.True(t, world.Breach(ctx, 0, 1, maps.SouthEdge))

	scene.Run(1000)
	outside := 0
	for _, mote := range ctx.Motes.All() {
		if mote.Kind == motes.Poison && ctx.Rooms.AtPoint(mote.Pos) == 0 {
			outside++
		}
	}
	assert.Greater(t, outside, 5, "the air takes some of it out through the hole")

	scene.Run(10000)
	assert.Zero(t, ctx.Motes.Count(motes.Poison), "and what is left is gone with the air")
}

func TestTheSameSeedMakesTheSameMotesInTheWorld(t *testing.T) {
	run := func(seed int64) []motes.Mote {
		ctx, manager := systems.NewWorld(maps.NewTestMap(), world.WithSeed(seed))
		ctx.Motes.Emit(motes.Poison, maps.TileCenter(2, 2), 10)

		for range 120 {
			manager.Process(16)
		}

		return append([]motes.Mote(nil), ctx.Motes.All()...)
	}

	assert.Equal(t, run(7), run(7))
	assert.NotEqual(t, run(7), run(8))
}

func TestAWalkerStirsTheMotesInItsWay(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	scene.Run(100)

	// A scientist walks from the middle of room A toward its east side, past a puff
	// of poison that was ahead of it
	start := maps.TileCenter(3, 2)
	actor := scene.AddNpc(start)
	npc.SendTo(ctx, maps.TileCenter(3, 5))
	puff := start.Add(worldtest.V(100, 8))
	ctx.Motes.Emit(motes.Poison, puff, 10)

	fastest := float32(0)
	scene.Run(1500, func() {
		for _, mote := range ctx.Motes.All() {
			if mote.Kind == motes.Poison {
				fastest = max(fastest, mote.Vel.X)
			}
		}
	})

	require.Greater(t, actor.Body().Position.X, start.X+50, "the walker set off")
	assert.Greater(t, fastest, float32(30), "and dragged the poison along")
}

// A door that opens or shuts stirs the motes beside it, and a mote far from it is left.
func TestADoorMovingPuffsTheMotesBesideIt(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World
	scene.Run(2)

	door := maps.EdgeRef{Row: 2, Col: 3, Edge: maps.EastEdge}
	from, to := door.Ends()
	middle := from.Add(to).Divs(2)

	for len(ctx.Motes.All()) > 0 {
		ctx.Motes.Remove(0)
	}
	ctx.Motes.Emit(motes.Poison, middle.Add(math.Vector{X: 20}), 1)
	ctx.Motes.Emit(motes.Poison, middle.Add(math.Vector{X: 400}), 1)
	for i := range ctx.Motes.All() {
		ctx.Motes.All()[i].Vel = math.Vector{}
	}

	ctx.DoorOpened.Publish(world.DoorOpenedEvent{EdgeRef: door})
	all := ctx.Motes.All()
	require.Len(t, all, 2)
	assert.Greater(t, all[0].Vel.Len(), float32(20), "pushed from the door")
	assert.Zero(t, all[1].Vel, "and the mote far from it is left")
}

// A world made with a tuning runs on it, on a copy of its own, and one made with none runs on the
// defaults.
func TestTheWorldRunsOnTheTuningItWasMadeWith(t *testing.T) {
	plain := dustyScene()
	assert.Equal(t, plain.World.Tuning.Motes.DustDensity, float32(2.2))

	tuning := world.DefaultTuning()
	tuning.Motes.DustDensity = 0
	scene := worldtest.NewScene(maps.NewTestMap(), world.WithTuning(tuning))
	assert.Equal(t, tuning, scene.World.Tuning)

	tuning.Motes.DustDensity = 5
	assert.Zero(t, scene.World.Tuning.Motes.DustDensity, "the world keeps a copy")
	assert.Same(t, &scene.World.Tuning.Motes, scene.World.Motes.Tuning(), "and the motes run on that one")

	scene.Run(200)
	plain.Run(200)
	assert.Empty(t, scene.World.Motes.All(), "with no dust to come there is none")
	assert.NotEmpty(t, plain.World.Motes.All())

	// A number changed while the world runs is seen by the next update
	scene.World.Tuning.Motes.DustDensity = 2.2
	scene.Run(1000)
	assert.NotEmpty(t, scene.World.Motes.All(), "dust comes again, though the first step that fills the base is past")
}
