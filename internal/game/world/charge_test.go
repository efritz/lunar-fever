package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAChargeOffersTakeAndArm(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, inventory := carrier(t, ctx)

	object := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	require.True(t, ok)

	target, ok := InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: true}, {Action: ActionArm, Enabled: true}, {Action: ActionLoad, Enabled: false}}, Choices(ctx, player, target))
	assert.Equal(t, "Arm", ActionArm.Label())

	require.True(t, Interact(ctx, player, target, ActionArm))
	assert.True(t, objectComponent.Armed)
	assert.Equal(t, ChargeFuseMs, objectComponent.FuseMs)

	// An armed charge is still there to be worked at, and offers nothing that can be done
	rest(ctx, player)
	target, ok = InteractableFor(ctx, player)
	require.True(t, ok)
	assert.Equal(t, []Choice{{Action: ActionPickUp, Enabled: false}, {Action: ActionArm, Enabled: false}, {Action: ActionLoad, Enabled: false}}, Choices(ctx, player, target))
	assert.False(t, Interact(ctx, player, target, ActionArm), "it is armed already")
	assert.False(t, Interact(ctx, player, target, ActionPickUp), "an armed charge is not taken back")
	assert.False(t, PickUp(ctx, player, object))
	assert.Empty(t, inventory.Items())
	assert.Equal(t, ChargeFuseMs, objectComponent.FuseMs, "arming it again did not start the fuse over")
}

func TestArmIsRefused(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	player, _ := carrier(t, ctx)

	assert.False(t, Arm(ctx, ctx.EntityManager.Create()), "not an object")

	carried := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	require.True(t, PickUp(ctx, player, carried))
	assert.False(t, CanArm(ctx, carried))
	assert.False(t, Arm(ctx, carried), "a charge is armed on the floor")
	assert.False(t, Detonate(ctx, carried), "and set off there")
}

func TestTheFuseOfAnArmedChargeRunsDownByTheTimeThatPasses(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	charges := NewChargeSystem(ctx)

	// In the middle of room A, where no wall is in reach
	armed := CreateObject(ctx, ObjectCharge, maps.TileCenter(3, 3))
	idle := CreateObject(ctx, ObjectCharge, maps.TileCenter(3, 2))
	armedComponent, ok := ctx.ObjectComponentManager.GetComponent(armed)
	require.True(t, ok)
	idleComponent, ok := ctx.ObjectComponentManager.GetComponent(idle)
	require.True(t, ok)

	charges.Process(1000)
	assert.False(t, armedComponent.Armed, "no fuse runs before a charge is armed")

	require.True(t, Arm(ctx, armed))
	charges.Process(1000)
	charges.Process(250)
	assert.Equal(t, ChargeFuseMs-1250, armedComponent.FuseMs)
	assert.Equal(t, int64(0), idleComponent.FuseMs)

	charges.Process(ChargeFuseMs - 1251)
	assert.True(t, ctx.ObjectComponentManager.HasComponent(armed), "a millisecond is left")

	charges.Process(1)
	assert.False(t, ctx.ObjectComponentManager.HasComponent(armed), "the charge is spent")
	assert.Equal(t, []entity.Entity{idle}, ctx.ObjectCollection.Entities())
	assert.Empty(t, ctx.Breaches(), "and breached nothing, with no wall by it")
}

func TestAChargeBreachesTheWallNearestIt(t *testing.T) {
	for _, test := range []struct {
		name     string
		position math.Vector
		edge     maps.EdgeRef
		found    bool
	}{
		{"the wall between rooms A and B", v(6*64-12, 1*64+40), maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}, true},
		{"the same wall from room B", v(6*64+12, 1*64+40), maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}, true},
		{"the door between rooms A and B", v(6*64-12, 3*64+32), maps.EdgeRef{Row: 3, Col: 5, Edge: maps.EastEdge}, true},
		{"the hull above room A, named by a tile that is not floor", v(64+32, 64+12), maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}, true},
		{"the hull, from outside it", v(64+32, 64-12), maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}, true},
		{"the nearer of two walls in a corner", v(64+20, 64+12), maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}, true},
		{"the first of two walls as near as each other", v(64+12, 64+12), maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}, true},
		{"a wall of the next tile along, round its end", v(5*64-4, 1*64+12), maps.EdgeRef{Row: 0, Col: 4, Edge: maps.SouthEdge}, true},
		{"nothing from the middle of a room", maps.TileCenter(3, 3), maps.EdgeRef{}, false},
		{"nothing from the far half of a tile", v(64+32, 64+40), maps.EdgeRef{}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			scene := newTestScene()
			ctx := scene.ctx

			edge, found := ChargeTarget(ctx, test.position)
			require.Equal(t, test.found, found)
			assert.Equal(t, test.edge, edge)

			object := CreateObject(ctx, ObjectCharge, test.position)
			require.True(t, Detonate(ctx, object), "a charge need not be armed to be set off")

			assert.Empty(t, ctx.ObjectCollection.Entities(), "the charge is gone")
			assert.False(t, ctx.PhysicsComponentManager.HasComponent(object))
			assert.False(t, Detonate(ctx, object), "and goes off once")

			if !test.found {
				assert.Empty(t, ctx.Breaches())
				return
			}

			require.Len(t, ctx.Breaches(), 1)
			assert.Equal(t, test.edge, ctx.Breaches()[0].EdgeRef)
			assert.False(t, ctx.TileMap.HasBarrier(test.edge.Row, test.edge.Col, test.edge.Edge.Side()))
		})
	}
}

// Two charges lie by the same wall and go off in the same update, in the order they were
// made. The first takes the wall. The second breaches the nearest wall that is still
// standing in its reach, which is the next one along.
func TestTwoChargesByOneWallGoOffTogether(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	charges := NewChargeSystem(ctx)

	for _, y := range []float32{1*64 + 24, 1*64 + 44} {
		require.True(t, Arm(ctx, CreateObject(ctx, ObjectCharge, v(6*64-12, y))))
	}

	charges.Process(ChargeFuseMs)

	assert.Empty(t, ctx.ObjectCollection.Entities())
	require.Len(t, ctx.Breaches(), 2)
	assert.Equal(t, maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}, ctx.Breaches()[0].EdgeRef)
	assert.Equal(t, maps.EdgeRef{Row: 2, Col: 5, Edge: maps.EastEdge}, ctx.Breaches()[1].EdgeRef)
}

func TestDetonateAnnouncesTheChargeBeforeTheBreach(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	var heard []string
	var at []math.Vector
	ctx.ChargeDetonated.Subscribe(func(e ChargeDetonatedEvent) {
		heard = append(heard, "detonated")
		at = append(at, e.Position)
	})
	ctx.WallBreached.Subscribe(func(WallBreachedEvent) { heard = append(heard, "breached") })

	// Against a wall, which it breaches
	position := math.Vector{X: 64 + 12, Y: 64 + 12}
	require.True(t, Detonate(ctx, CreateObject(ctx, ObjectCharge, position)))
	assert.Equal(t, []string{"detonated", "breached"}, heard)

	// Far from any, where it only goes off
	heard = nil
	middle := maps.TileCenter(3, 3)
	require.True(t, Detonate(ctx, CreateObject(ctx, ObjectCharge, middle)))
	assert.Equal(t, []string{"detonated"}, heard)
	assert.Equal(t, []math.Vector{position, middle}, at)

	// A charge that is carried is not set off, and says nothing
	player, _ := carrier(t, ctx)
	carried := CreateObject(ctx, ObjectCharge, maps.TileCenter(4, 4))
	require.True(t, PickUp(ctx, player, carried))
	heard = nil
	assert.False(t, Detonate(ctx, carried))
	assert.Empty(t, heard)
}

func TestAFuseTicksWhenItIsArmedAndOnEveryHalfSecondOfIt(t *testing.T) {
	// Whatever the size of the updates, since the game's are not the simulator's
	for _, stepMs := range []int64{1, 8, 17, 250, 1000} {
		scene := newTestScene()
		ctx := scene.ctx
		charges := NewChargeSystem(ctx)

		var ticks []math.Vector
		ctx.ChargeFuseTicked.Subscribe(func(e ChargeFuseTickedEvent) { ticks = append(ticks, e.Position) })

		position := maps.TileCenter(3, 3)
		charge := CreateObject(ctx, ObjectCharge, position)

		charges.Process(stepMs)
		assert.Empty(t, ticks, "an unarmed charge is silent")

		require.True(t, Arm(ctx, charge))
		assert.Equal(t, []math.Vector{position}, ticks, "it ticks as it is armed")

		for elapsed := int64(0); elapsed < ChargeFuseMs; elapsed += stepMs {
			charges.Process(min(stepMs, ChargeFuseMs-elapsed))
		}

		// As it is armed, and with 2500, 2000, 1500, 1000, and 500 ms of it left. The one at
		// the end of it is the charge going off, which is announced as that.
		if stepMs <= ChargeFuseTickMs {
			assert.Len(t, ticks, 6, "step of %d ms", stepMs)
		} else {
			assert.GreaterOrEqual(t, len(ticks), 2, "an update that spans ticks gives one for them all (step of %d ms)", stepMs)
		}
		assert.False(t, ctx.ObjectComponentManager.HasComponent(charge))
	}
}
