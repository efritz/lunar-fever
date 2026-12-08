package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateObject(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	at := maps.TileCenter(4, 4)
	object := CreateObject(ctx, ObjectCharge, at)

	assert.Equal(t, []entity.Entity{object}, ctx.ObjectCollection.Entities())
	assert.True(t, ctx.GroupManager.HasGroup(object, constants.KindObject))

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	require.True(t, ok)
	assert.Equal(t, &ObjectComponent{Kind: ObjectCharge}, objectComponent)
	assert.Equal(t, "Charge", objectComponent.Kind.Name())

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(object)
	require.True(t, ok)
	assert.Equal(t, at, physicsComponent.Body.Position)
	assert.Equal(t, constants.KindObject, physicsComponent.Body.Name)
	assert.False(t, physicsComponent.Body.Static(), "an object can be pushed")
	assert.Equal(t, 2*ObjectHalfSize, physicsComponent.Body.CoverBound().Width())

	// It is neither a scientist nor anything with health
	assert.Empty(t, ctx.ScientistCollection.Entities())
	assert.False(t, ctx.HealthComponentManager.HasComponent(object))
}

func TestOnlyTheCrateIsLarge(t *testing.T) {
	kinds := ObjectKinds()
	require.Contains(t, kinds, ObjectCrate)

	for _, kind := range kinds {
		assert.NotEmpty(t, kind.Name())

		if kind == ObjectCrate {
			assert.Equal(t, SizeLarge, kind.Size())
			assert.Equal(t, CrateHalfSize, kind.HalfSize())
		} else {
			assert.Equal(t, SizeSmall, kind.Size(), kind.Name())
			assert.Equal(t, ObjectHalfSize, kind.HalfSize(), kind.Name())
		}
	}
}

func TestACrateHasABodyOfItsOwnSize(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	crate := CreateObject(ctx, ObjectCrate, maps.TileCenter(4, 4))
	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(crate)
	require.True(t, ok)
	assert.Equal(t, 2*CrateHalfSize, physicsComponent.Body.CoverBound().Width())
}

func TestACrateCannotBeCarriedOrStocked(t *testing.T) {
	ctx, player := testWorld(t)

	crate := CreateObject(ctx, ObjectCrate, v(100, 100))
	assert.False(t, CanPickUp(ctx, player, crate), "there is room, and it is still too big")
	assert.False(t, PickUp(ctx, player, crate))
	assert.True(t, ctx.PhysicsComponentManager.HasComponent(crate), "it stays on the floor")

	_, ok := CreateCarriedObject(ctx, ObjectCrate, player)
	assert.False(t, ok)

	assert.True(t, CanPickUp(ctx, player, CreateObject(ctx, ObjectCase, v(100, 100))))
}

func TestACrateDoesNotFitInALocker(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	require.NoError(t, ctx.AddLocker(lockerTile))

	assert.False(t, ctx.Stock(lockerTile, ObjectCrate))
	assert.Empty(t, ctx.LockerHolds(lockerTile))
	assert.True(t, ctx.Stock(lockerTile, ObjectCase))
}

func TestACrateIsHeavierThanACase(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx

	crate, _ := ctx.PhysicsComponentManager.GetComponent(CreateObject(ctx, ObjectCrate, maps.TileCenter(4, 4)))
	small, _ := ctx.PhysicsComponentManager.GetComponent(CreateObject(ctx, ObjectCase, maps.TileCenter(4, 5)))

	// The same shove moves a crate less than a tenth as fast as a case
	shove := v(1, 0)
	crate.Body.ApplyImpulse(shove, math.Vector{}, false)
	small.Body.ApplyImpulse(shove, math.Vector{}, false)
	assert.Less(t, 10*crate.Body.LinearVelocity.X, small.Body.LinearVelocity.X)
}
