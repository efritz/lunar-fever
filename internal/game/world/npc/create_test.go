package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateJoinsTheCollectionsOfAnNpc(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	player := world.CreatePlayer(ctx, v(100, 100))
	npc := Create(ctx, Spawn{Position: v(50, 60), Behavior: BehaviorHold})

	assert.Equal(t, []entity.Entity{npc}, ctx.NpcCollection.Entities())
	assert.ElementsMatch(t, []entity.Entity{player, npc}, ctx.ScientistCollection.Entities())
	assert.ElementsMatch(t, []entity.Entity{player, npc}, ctx.PhysicsCollection.Entities())

	path, ok := NewComponents(ctx).GetComponent(npc)
	require.True(t, ok)
	assert.Equal(t, BehaviorHold, path.Behavior)

	body, ok := ctx.PhysicsComponentManager.GetComponent(npc)
	require.True(t, ok)
	assert.Equal(t, v(50, 60), body.Body.Position)

	_, ok = NewComponents(ctx).GetComponent(player)
	assert.False(t, ok, "the player is not steered")
}

func TestCreateGivesAnNpcAnInteractionComponentThatIsNotReaching(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	npc := Create(ctx, Spawn{Position: v(50, 60), Behavior: BehaviorHold})

	interaction, ok := ctx.InteractionComponentManager.GetComponent(npc)
	require.True(t, ok)
	assert.False(t, interaction.Interacting, "it is not drawn reaching until it acts")
	assert.Zero(t, interaction.CooldownTimer)
}
