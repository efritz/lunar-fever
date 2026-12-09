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

func TestCreateGivesEveryNpcABadgeAndAKeycardToThoseThatCarryOne(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	plain := Create(ctx, Spawn{Position: v(50, 60)})
	guard := Create(ctx, Spawn{Position: v(80, 60), Carries: []world.ObjectKind{world.ObjectKeycard}})

	role, ok := world.RoleOf(ctx, plain)
	require.True(t, ok)
	assert.Equal(t, world.RoleScientist, role)
	assert.False(t, world.HasKeycard(ctx, plain))

	_, ok = world.RoleOf(ctx, guard)
	assert.True(t, ok, "whoever carries a keycard has a badge too")
	assert.True(t, world.HasKeycard(ctx, guard))

	inventory, ok := ctx.InventoryComponentManager.GetComponent(guard)
	require.True(t, ok)
	assert.Len(t, inventory.Items(), 2)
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

func TestAnNpcKeepsASuspicionAndThePlayerDoesNot(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	player := world.CreatePlayer(ctx, v(100, 100))
	npc := Create(ctx, Spawn{Position: v(50, 60)})

	assert.True(t, ctx.SuspicionComponentManager.HasComponent(npc))
	assert.False(t, ctx.SuspicionComponentManager.HasComponent(player))
	assert.Zero(t, world.Suspicion(ctx, npc))

	assert.True(t, world.SetSuspicion(ctx, npc, 450))
	assert.Equal(t, int64(450), world.Suspicion(ctx, npc))
	assert.True(t, world.SetSuspicion(ctx, npc, 5000))
	assert.Equal(t, int64(world.SuspicionMax), world.Suspicion(ctx, npc), "clamped to the most")
	assert.True(t, world.SetSuspicion(ctx, npc, -3))
	assert.Zero(t, world.Suspicion(ctx, npc), "and to nothing")

	assert.False(t, world.SetSuspicion(ctx, player, 500), "the player's body keeps none")
	assert.Zero(t, world.Suspicion(ctx, player))

	_, watching := world.Watching(ctx, npc)
	assert.False(t, watching)
}

func TestCreateGivesAnNpcOfARoleItsBadgeAndTheStepItBeginsAt(t *testing.T) {
	tileMap := maps.NewTileMap(4, 4)
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	scientist := Create(ctx, Spawn{Position: v(50, 60)})
	handler := Create(ctx, Spawn{Position: v(90, 60), Role: world.RoleFreightHandler, StartStep: 2})

	role, ok := world.RoleOf(ctx, handler)
	require.True(t, ok)
	assert.Equal(t, world.RoleFreightHandler, role)

	component, ok := ctx.RoutineComponentManager.GetComponent(handler)
	require.True(t, ok)
	assert.Equal(t, []int{2}, component.Cursor)

	_, ok = ctx.RoutineComponentManager.GetComponent(scientist)
	assert.False(t, ok, "a scientist keeps no routine today")
}
