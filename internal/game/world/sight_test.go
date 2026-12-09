package world

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// facing turns a body to face a point.
func facing(t *testing.T, ctx *World, e entity.Entity, toward math.Vector) {
	t.Helper()

	component, ok := ctx.PhysicsComponentManager.GetComponent(e)
	require.True(t, ok)

	d := toward.Sub(component.Body.Position)
	component.Body.SetOrient(float32(stdmath.Atan2(float64(d.Y), float64(d.X))) + stdmath.Pi/2)
}

// What stands between two bodies, how far, and which way the observer faces decide whether it sees.
// seesAfterRefresh asks Sees once the body index has the bodies where the test put them.
func seesAfterRefresh(ctx *World, observer, subject entity.Entity, reach, half float32) bool {
	ctx.BodyIndex.Refresh()
	return ctx.Sees(observer, subject, reach, half)
}

func TestAnObserverSeesWhatIsInFrontOfItAndInReachWithNothingBetween(t *testing.T) {
	const reach, half = float32(320), float32(100 * stdmath.Pi / 180)

	scene := newTestScene()
	ctx := scene.ctx
	subject := CreatePlayer(ctx, maps.TileCenter(4, 1))
	observer := otherScientist(ctx)

	place := func(e entity.Entity, at math.Vector) {
		component, ok := ctx.PhysicsComponentManager.GetComponent(e)
		require.True(t, ok)
		component.Body.Position = at
	}

	// Room A is rows 1 to 5, columns 1 to 5
	place(subject, maps.TileCenter(4, 1))
	place(observer, maps.TileCenter(4, 3))
	facing(t, ctx, observer, maps.TileCenter(4, 1))
	assert.True(t, seesAfterRefresh(ctx, observer, subject, reach, half), "in the open, in front")

	place(observer, maps.TileCenter(4, 3).Add(v(0, 0)))
	facing(t, ctx, observer, maps.TileCenter(4, 5))
	assert.False(t, seesAfterRefresh(ctx, observer, subject, reach, half), "behind the observer's back")
	assert.True(t, seesAfterRefresh(ctx, observer, subject, reach, 2*stdmath.Pi), "with no cone, anywhere")

	facing(t, ctx, observer, maps.TileCenter(4, 1))
	// Two and a bit tiles to the left of the observer, in column 1
	place(subject, maps.TileCenter(4, 3).Add(v(-150, 0)))
	assert.False(t, seesAfterRefresh(ctx, observer, subject, 149, half), "past the reach")
	assert.True(t, seesAfterRefresh(ctx, observer, subject, 150, half), "at the edge of the reach")

	// The wall stub under row 2, columns 1 to 3, is between rows 2 and 3
	place(subject, maps.TileCenter(1, 2))
	place(observer, maps.TileCenter(3, 2))
	facing(t, ctx, observer, maps.TileCenter(1, 2))
	assert.False(t, seesAfterRefresh(ctx, observer, subject, reach, half), "behind a wall")

	// The wall between rooms A and B, with a door in row 3
	place(subject, maps.TileCenter(1, 6))
	place(observer, maps.TileCenter(1, 4))
	facing(t, ctx, observer, maps.TileCenter(1, 6))
	assert.False(t, seesAfterRefresh(ctx, observer, subject, reach, half), "behind the wall between the rooms")

	place(subject, maps.TileCenter(3, 6))
	place(observer, maps.TileCenter(3, 4))
	facing(t, ctx, observer, maps.TileCenter(3, 6))
	assert.False(t, seesAfterRefresh(ctx, observer, subject, reach, half), "behind a shut door")

	openDoors(ctx)
	assert.True(t, seesAfterRefresh(ctx, observer, subject, reach, half), "and through the same door open")
}

func TestAFallenScientistAndAnObjectDoNotBlockTheView(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	subject := CreatePlayer(ctx, maps.TileCenter(4, 1))
	observer := otherScientist(ctx)
	middle := otherScientist(ctx)

	for e, at := range map[entity.Entity]math.Vector{subject: maps.TileCenter(4, 1), observer: maps.TileCenter(4, 4), middle: maps.TileCenter(4, 2)} {
		component, ok := ctx.PhysicsComponentManager.GetComponent(e)
		require.True(t, ok)
		component.Body.Position = at
	}
	facing(t, ctx, observer, maps.TileCenter(4, 1))

	newHealthSystem(ctx).Init()
	Damage(ctx, middle, 1000)
	require.True(t, ctx.Fallen(middle))
	CreateObject(ctx, ObjectCase, maps.TileCenter(4, 3))

	assert.True(t, seesAfterRefresh(ctx, observer, subject, 320, 2), "a body on the floor and an object are looked over")
}

func TestABodyThatIsNotThereIsNotSeen(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	subject := CreatePlayer(ctx, maps.TileCenter(4, 1))

	assert.False(t, ctx.Sees(entity.Entity{ID: 9999}, subject, 320, 2))
	assert.False(t, ctx.Sees(subject, entity.Entity{ID: 9999}, 320, 2))
}

// openDoors turns off the collisions of every door, as the door opener does for one that is
// opened.
func openDoors(ctx *World) {
	for _, door := range ctx.DoorCollection.Entities() {
		if component, ok := ctx.PhysicsComponentManager.GetComponent(door); ok {
			component.CollisionsDisabled = true
		}
	}
}
