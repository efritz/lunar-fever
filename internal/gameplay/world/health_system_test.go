package world

import (
	"math"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type deathRecorder struct{ deaths []entity.Entity }

func (r *deathRecorder) onEntityDeath(e EntityDeathEvent) { r.deaths = append(r.deaths, e.Entity) }

type damageRecorder struct{ damaged []entity.Entity }

func (r *damageRecorder) onEntityDamaged(e EntityDamagedEvent) {
	r.damaged = append(r.damaged, e.Entity)
}

func TestDamage(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))

	damage := &damageRecorder{}
	ctx.EntityDamaged.Subscribe(damage.onEntityDamaged)
	deaths := &deathRecorder{}
	ctx.EntityDied.Subscribe(deaths.onEntityDeath)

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
	ctx.EntityDamaged.Subscribe(damage.onEntityDamaged)

	Damage(ctx, ctx.EntityManager.Create(), 15)
	assert.Empty(t, damage.damaged)
}

func TestHealthSystemOnEntityDamaged(t *testing.T) {
	ctx, player := testWorld(t)
	s := newHealthSystem(ctx)

	deaths := &deathRecorder{}
	ctx.EntityDied.Subscribe(deaths.onEntityDeath)

	s.onEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Empty(t, deaths.deaths, "still healthy")

	health, _ := ctx.HealthComponentManager.GetComponent(player)
	health.Health = 0
	s.onEntityDamaged(EntityDamagedEvent{Entity: player})
	assert.Equal(t, []entity.Entity{player}, deaths.deaths)

	s.onEntityDamaged(EntityDamagedEvent{Entity: entity.Entity{ID: 99999}})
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
	assert.Equal(t, constants.KindScientist, standing.Body.Name, "a hurt scientist stays standing")

	Damage(ctx, player, 50)
	fallen := standing.Body
	assert.Equal(t, constants.BodyFallenScientist, fallen.Name)
	assert.InDelta(t, math.Pi/2, fallen.Orient, 1e-6)
	assert.InDelta(t, position.X+constants.AgentApothem, fallen.Position.X, 1e-3, "the body lies back from where it stood")
	assert.InDelta(t, position.Y, fallen.Position.Y, 1e-3)

	bounds := fallen.NonorientedBound()
	assert.InDelta(t, 2*constants.AgentApothem, bounds.Width(), 1e-3)
	assert.InDelta(t, 4*constants.AgentApothem, bounds.Height(), 1e-3)

	// Further hits leave the fallen body alone, and nothing but a scientist is laid down
	Damage(ctx, player, 50)
	assert.Same(t, fallen, standing.Body)

	roverBody, _ := ctx.PhysicsComponentManager.GetComponent(rover)
	before := roverBody.Body
	ctx.HealthComponentManager.AddComponent(rover, &HealthComponent{Health: 1})
	Damage(ctx, rover, 5)
	assert.Same(t, before, roverBody.Body)
}
