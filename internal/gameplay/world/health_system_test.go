package world

import (
	"math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
	"github.com/efritz/lunar-fever/internal/gameplay/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testWorld returns a world over an empty map with a player in it.
func testWorld(t *testing.T) (*World, entity.Entity) {
	t.Helper()

	tileMap := maps.NewTileMap(4, 4, constants.TileSize)
	ctx := New(tileMap, navmesh.Construct(tileMap))

	player := CreatePlayer(ctx, v(100, 100))
	require.Equal(t, []entity.Entity{player}, ctx.PlayerCollection.Entities())

	return ctx, player
}

type deathRecorder struct{ deaths []entity.Entity }

func (r *deathRecorder) OnEntityDeath(e EntityDeathEvent) { r.deaths = append(r.deaths, e.Entity) }

type damageRecorder struct{ damaged []entity.Entity }

func (r *damageRecorder) OnEntityDamaged(e EntityDamagedEvent) {
	r.damaged = append(r.damaged, e.Entity)
}

func TestDamage(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))

	damage := &damageRecorder{}
	NewEntityDamagedEventManager(ctx.EventManager).AddListener(damage)
	deaths := &deathRecorder{}
	NewEntityDeathEventManager(ctx.EventManager).AddListener(deaths)

	health, ok := ctx.HealthComponentManager.GetComponent(player)
	require.True(t, ok)

	Damage(ctx, player, 15)
	assert.Equal(t, float32(85), health.Health)
	assert.Equal(t, []entity.Entity{player}, damage.damaged)
	assert.Empty(t, deaths.deaths)

	// Seven hits take the player from 100 to below zero, and only the last one kills
	for i := 0; i < 6; i++ {
		Damage(ctx, player, 15)
	}
	assert.Equal(t, float32(100-7*15), health.Health)
	assert.Len(t, damage.damaged, 7)
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)

	// Hitting a dead player does not kill it again
	Damage(ctx, player, 15)
	assert.Len(t, damage.damaged, 8)
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)
}

func TestDamageEntityWithoutHealth(t *testing.T) {
	ctx, _ := testWorld(t)
	system.Init(NewHealthSystem(ctx))

	damage := &damageRecorder{}
	NewEntityDamagedEventManager(ctx.EventManager).AddListener(damage)

	Damage(ctx, ctx.EntityManager.Create(), 15)
	assert.Empty(t, damage.damaged)
}

func TestHealthSystemOnEntityDamaged(t *testing.T) {
	ctx, player := testWorld(t)
	s := newHealthSystem(ctx)

	deaths := &deathRecorder{}
	NewEntityDeathEventManager(ctx.EventManager).AddListener(deaths)

	s.OnEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Empty(t, deaths.deaths, "still healthy")

	health, _ := ctx.HealthComponentManager.GetComponent(player)
	health.Health = 0
	s.OnEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)

	s.OnEntityDamaged(EntityDamagedEvent{Entity: entity.Entity{ID: 99999}})
	assert.Len(t, deaths.deaths, 1, "an entity without health does not die")
}

func TestDeathLaysAScientistDown(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))
	rover := CreateRover(ctx, v(300, 300))

	standing, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)
	standing.Body.SetOrient(math.Pi / 2) // facing right
	position := standing.Body.Position

	Damage(ctx, player, 50)
	assert.Equal(t, constants.BodyScientist, standing.Body.Name, "a hurt scientist stays standing")

	Damage(ctx, player, 50)
	fallen := standing.Body
	assert.Equal(t, constants.BodyFallenScientist, fallen.Name)
	assert.InDelta(t, math.Pi/2, fallen.Orient, 1e-6)
	assert.InDelta(t, position.X+constants.AgentApothem, fallen.Position.X, 1e-3, "the body lies back from where it stood")
	assert.InDelta(t, position.Y, fallen.Position.Y, 1e-3)

	x1, y1, x2, y2 := fallen.NonorientedBound()
	assert.InDelta(t, 2*constants.AgentApothem, x2-x1, 1e-3)
	assert.InDelta(t, 4*constants.AgentApothem, y2-y1, 1e-3)

	// Further hits leave the fallen body alone, and nothing but a scientist is laid down
	Damage(ctx, player, 50)
	assert.Same(t, fallen, standing.Body)

	roverBody, _ := ctx.PhysicsComponentManager.GetComponent(rover)
	before := roverBody.Body
	ctx.HealthComponentManager.AddComponent(rover, &HealthComponent{Health: 1})
	Damage(ctx, rover, 5)
	assert.Same(t, before, roverBody.Body)
}

func TestCreateEntitiesJoinTheirCollections(t *testing.T) {
	ctx, player := testWorld(t)
	npc := CreateScientist(ctx, NpcSpawn{Position: v(50, 60), Behavior: NpcBehaviorHold})
	rover := CreateRover(ctx, v(10, 20))

	assert.Equal(t, []entity.Entity{npc}, ctx.NpcCollection.Entities())
	assert.ElementsMatch(t, []entity.Entity{player, npc}, ctx.ScientistCollection.Entities())
	assert.Equal(t, []entity.Entity{rover}, ctx.RoverCollection.Entities())
	assert.ElementsMatch(t, []entity.Entity{player, npc, rover}, ctx.PhysicsCollection.Entities())

	path, ok := ctx.PathfindingComponentManager.GetComponent(npc)
	require.True(t, ok)
	assert.Equal(t, NpcBehaviorHold, path.Behavior)

	body, ok := ctx.PhysicsComponentManager.GetComponent(npc)
	require.True(t, ok)
	assert.Equal(t, v(50, 60), body.Body.Position)

	_, ok = ctx.PathfindingComponentManager.GetComponent(player)
	assert.False(t, ok, "the player is not steered")
}
