package systems_test

import (
	"fmt"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/worldtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An object lies in the middle of the corridor from room B of the test map down to room C,
// which is one tile wide, and an npc is sent through it. The object is light, so the npc
// pushes it along and aside, and gets where it was going.
func TestAnObjectOnTheFloorStopsNobody(t *testing.T) {
	scene := worldtest.NewTestMapScene()
	ctx := scene.World

	actor := scene.AddNpc(maps.TileCenter(4, 8))
	object := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(7, 8))
	objectPhysics, ok := ctx.PhysicsComponentManager.GetComponent(object)
	require.True(t, ok)
	start := objectPhysics.Body.Position

	target := maps.TileCenter(10, 8)
	npc.SendTo(ctx, target)
	scene.Run(8000)

	assert.Less(t, actor.Body().Position.Sub(target).Len(), float32(constants.TileSize), "the npc arrived")
	assert.NotEqual(t, start, objectPhysics.Body.Position, "and pushed the object out of its way")
	assert.True(t, ctx.TileMap.GetBit(maps.TileAt(objectPhysics.Body.Position).Row, maps.TileAt(objectPhysics.Body.Position).Col, maps.FloorBit), "which is still on the floor")
}

// A hole in the hull of room A of the test map carries the objects of the room out through
// it, faster than it carries a scientist, who is heavier and braces against it. However
// long the updates are, an object leaves by the hole and not through a wall: the hull
// along the top of the room is at y = 64, and the hole in it runs from x = 64 to x = 128.
func TestABurstCarriesObjectsOutThroughTheHole(t *testing.T) {
	for _, stepMs := range []int64{1, constants.StepMs, 16, 33} {
		t.Run(fmt.Sprintf("updates of %dms", stepMs), func(t *testing.T) {
			scene := worldtest.NewTestMapScene()
			ctx := scene.World

			actor := scene.AddNpc(maps.TileCenter(4, 4))

			var objects []*physics.PhysicsComponent
			for _, tile := range []maps.Tile{{Row: 1, Col: 3}, {Row: 2, Col: 1}, {Row: 4, Col: 5}, {Row: 5, Col: 1}, {Row: 3, Col: 4}} {
				object := world.CreateObject(ctx, world.ObjectCharge, maps.TileCenter(tile.Row, tile.Col))
				component, ok := ctx.PhysicsComponentManager.GetComponent(object)
				require.True(t, ok)
				objects = append(objects, component)
			}

			starts := make([]math.Vector, len(objects))
			for i, object := range objects {
				starts[i] = object.Body.Position
			}

			require.True(t, world.Breach(ctx, 0, 1, maps.SouthEdge))

			var fastestObject, fastestScientist float32
			for elapsedMs := int64(0); elapsedMs < 12000; elapsedMs += stepMs {
				before := make([]float32, len(objects))
				for i, object := range objects {
					before[i] = object.Body.Position.Y
				}

				scene.Systems.Process(stepMs)

				fastestScientist = max(fastestScientist, actor.Body().LinearVelocity.Len())
				for i, object := range objects {
					at := object.Body.Position
					fastestObject = max(fastestObject, object.Body.LinearVelocity.Len())

					if before[i] >= 64 && at.Y < 64 {
						require.Greater(t, at.X, float32(64), "object %d left the room by the hole", i)
						require.Less(t, at.X, float32(128), "object %d left the room by the hole", i)
					}
					if at.Y >= 64 {
						require.Equal(t, rooms.ID(1), ctx.Rooms.AtPoint(at), "object %d is in no other room", i)
					}
				}
			}

			// The blast is over in a second or two, so what is near the hole is flung out
			// through it, and what is far from it is thrown all the same and left where it comes
			// to rest, in the room or out of it, and not dragged on for as long as air is left.
			for i, object := range objects {
				assert.Greater(t, object.Body.Position.Sub(starts[i]).Len(), float32(constants.TileSize/2), "object %d was thrown", i)
				assert.Less(t, object.Body.LinearVelocity.Len(), float32(0.01), "object %d is at rest", i)
			}
			for _, i := range []int{0, 1} {
				assert.Equal(t, rooms.Outside, ctx.Rooms.AtPoint(objects[i].Body.Position), "object %d, near the hole, was carried outside", i)
			}
			assert.Greater(t, fastestObject, 2*fastestScientist, "an object is carried faster than a scientist")
		})
	}
}
