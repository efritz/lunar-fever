package world

import (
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
