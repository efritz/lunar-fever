package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoverImpact(t *testing.T) {
	const fast = float32(0.2)

	for _, tc := range []struct {
		name          string
		roverVelocity math.Vector
		otherVelocity math.Vector
		expected      float32 // the health taken
	}{
		{"rover drives into a scientist who is standing", v(fast, 0), v(0, 0), fast * roverImpactDamagePerSpeed},
		{"slower blow hurts less", v(fast/2, 0), v(0, 0), fast / 2 * roverImpactDamagePerSpeed},
		{"scientist walking into the rover is hurt by the rover's speed alone", v(fast, 0), v(-fast, 0), fast * roverImpactDamagePerSpeed},
		{"scientist walking away is hurt by the speed the rover gains on it", v(fast, 0), v(fast/2, 0), fast / 2 * roverImpactDamagePerSpeed},
		{"rover that only slides past", v(0, fast), v(0, 0), 0},
		{"rover that nudges", v(roverImpactMinSpeed/2, 0), v(0, 0), 0},
		{"rover that pushes a scientist along", v(fast, 0), v(fast, 0), 0},
		{"rover that is parked", v(0, 0), v(-fast, 0), 0},
		{"rover that is driving away", v(-fast/2, 0), v(-fast, 0), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, roverFirst := range []bool{true, false} {
				ctx, player := testWorld(t)
				system.Init(NewHealthSystem(ctx))
				s := newRoverImpactSystem(ctx)
				rover := CreateRover(ctx, v(300, 300))

				// The scientist is to the right of the rover, whichever is named first
				e := physics.EntitiesCollidedEvent{Entity1: rover, Entity2: player, Normal: v(1, 0), Velocity1: tc.roverVelocity, Velocity2: tc.otherVelocity}
				if !roverFirst {
					e = physics.EntitiesCollidedEvent{Entity1: player, Entity2: rover, Normal: v(-1, 0), Velocity1: tc.otherVelocity, Velocity2: tc.roverVelocity}
				}
				s.onEntitiesCollided(e)

				health, ok := ctx.HealthComponentManager.GetComponent(player)
				require.True(t, ok)
				assert.InDelta(t, 100-tc.expected, health.Health, 1e-3, "rover first: %v", roverFirst)
			}
		})
	}
}

func TestRoverImpactHurtsOnlyLivingScientists(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))
	s := newRoverImpactSystem(ctx)
	rover := CreateRover(ctx, v(300, 300))

	damage := &damageRecorder{}
	ctx.EntityDamaged.Subscribe(damage.onEntityDamaged)

	blow := func(entity1, entity2 entity.Entity) {
		s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: entity1, Entity2: entity2, Normal: v(1, 0), Velocity1: v(0.2, 0)})
	}

	// Two scientists that run into one another are not hurt, and neither is a thing with
	// health that is no scientist
	other := ctx.EntityManager.Create()
	ctx.HealthComponentManager.AddComponent(other, &HealthComponent{Health: 100})
	blow(player, other)
	blow(other, player)
	blow(rover, other)
	assert.Empty(t, damage.damaged)

	blow(rover, player)
	assert.Equal(t, []entity.Entity{player}, damage.damaged)

	// A scientist that has died is hit no more, however long it has been
	Damage(ctx, player, 200)
	s.Process(10 * roverImpactGapMs)
	blow(rover, player)
	assert.Len(t, damage.damaged, 2)
}

func TestRoverImpactHurtsOnceInAContact(t *testing.T) {
	ctx, player := testWorld(t)
	system.Init(NewHealthSystem(ctx))
	s := newRoverImpactSystem(ctx)
	system.Init(s)
	rover := CreateRover(ctx, v(300, 300))

	damage := &damageRecorder{}
	ctx.EntityDamaged.Subscribe(damage.onEntityDamaged)

	touch := func(speed float32) {
		s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: player, Normal: v(1, 0), Velocity1: v(speed, 0)})
	}

	// A rover that goes on pushing a scientist meets it at speed on every update
	touch(0.2)
	for range 100 {
		s.Process(8)
		touch(0.2)
	}
	assert.Len(t, damage.damaged, 1, "one collision is one blow")

	// Knocked on and caught up again within the gap, the scientist is in the same contact,
	// and a touch too slow to hurt keeps it going as well
	s.Process(roverImpactGapMs)
	touch(0.2)
	s.Process(roverImpactGapMs)
	touch(roverImpactMinSpeed / 2)
	s.Process(roverImpactGapMs)
	touch(0.2)
	assert.Len(t, damage.damaged, 1)

	// Once the two have been apart for longer, the rover hits it afresh
	s.Process(roverImpactGapMs + 8)
	touch(0.2)
	assert.Len(t, damage.damaged, 2)

	// A touch that did not hurt starts no contact
	s.Process(roverImpactGapMs + 8)
	touch(roverImpactMinSpeed / 2)
	s.Process(8)
	touch(0.2)
	assert.Len(t, damage.damaged, 3)

	// Nothing is kept of a scientist that is gone
	require.Contains(t, s.struckMs, player.ID)
	ctx.EntityManager.Remove(player)
	assert.Empty(t, s.struckMs)
}

// wallOf returns the first entity of the scene whose body is a wall.
func wallOf(t *testing.T, ctx *World) entity.Entity {
	t.Helper()

	for _, e := range ctx.PhysicsCollection.Entities() {
		if physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(e); ok && physicsComponent.Body.Name == "wall" {
			return e
		}
	}

	require.FailNow(t, "the scene has no wall")
	return entity.Entity{}
}

func TestARoverThatHitsAWallRaisesDustAtTheWallInProportionToTheBlow(t *testing.T) {
	for _, tc := range []struct {
		name  string
		speed float32
		dust  int
	}{
		{"flat out", 0.33, 59},
		{"half as hard", 0.165, 29},
		{"a nudge", roverBumpDustMinSpeed / 2, 0},
		{"far too hard is capped", 5, roverBumpDustMost},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scene := newTestScene()
			ctx := scene.ctx
			wall := wallOf(t, ctx)
			wallBody, _ := ctx.PhysicsComponentManager.GetComponent(wall)
			s := newRoverImpactSystem(ctx)

			rover := CreateRover(ctx, wallBody.Body.Position.Add(v(-120, 0)))
			s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: wall, Normal: v(1, 0), Velocity1: v(tc.speed, 0)})

			assert.InDelta(t, tc.dust, ctx.Motes.Count(motes.Dust), 1)
		})
	}
}

func TestADustBumpHappensOnceInAContactAndNotForAScientist(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	wall := wallOf(t, ctx)
	wallBody, _ := ctx.PhysicsComponentManager.GetComponent(wall)
	s := newRoverImpactSystem(ctx)
	rover := CreateRover(ctx, wallBody.Body.Position.Add(v(-120, 0)))

	hit := physics.EntitiesCollidedEvent{Entity1: rover, Entity2: wall, Normal: v(1, 0), Velocity1: v(0.3, 0)}
	s.onEntitiesCollided(hit)
	first := ctx.Motes.Count(motes.Dust)
	require.Positive(t, first)

	// The rover pressed against it raises no more, until they have been apart a while
	s.Process(100)
	s.onEntitiesCollided(hit)
	assert.Equal(t, first, ctx.Motes.Count(motes.Dust))
	s.Process(roverImpactGapMs + 100)
	s.onEntitiesCollided(hit)
	assert.Greater(t, ctx.Motes.Count(motes.Dust), first, "a new contact raises more")

	// A scientist is no wall: the blow hurts it and raises nothing
	before := ctx.Motes.Count(motes.Dust)
	scientist := createScientist(ctx, wallBody.Body.Position.Add(v(-60, 0)))
	s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: scientist, Normal: v(1, 0), Velocity1: v(0.3, 0)})
	assert.Equal(t, before, ctx.Motes.Count(motes.Dust))
}

func TestABumpIsAnnouncedWithWhereItWasAndWhichWayAwayFromTheWall(t *testing.T) {
	scene := newTestScene()
	ctx := scene.ctx
	wall := wallOf(t, ctx)
	wallBody, _ := ctx.PhysicsComponentManager.GetComponent(wall)
	s := newRoverImpactSystem(ctx)

	var bumps []RoverBumpedEvent
	ctx.RoverBumped.Subscribe(func(e RoverBumpedEvent) { bumps = append(bumps, e) })

	// The rover is named first and is to the left of the wall, which it drives into
	rover := CreateRover(ctx, wallBody.Body.Position.Add(v(-120, 0)))
	s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: wall, Normal: v(1, 0), Velocity1: v(0.3, 0)})
	require.Len(t, bumps, 1)
	assert.Equal(t, v(-1, 0), bumps[0].Away, "away from the wall is to the left")
	assert.InDelta(t, 0.3, bumps[0].Speed, 1e-6)

	// Named second, the normal points the other way and away is still to the left
	s.Process(roverImpactGapMs * 3)
	s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: wall, Entity2: rover, Normal: v(-1, 0), Velocity2: v(0.3, 0)})
	require.Len(t, bumps, 2)
	assert.Equal(t, v(-1, 0), bumps[1].Away)

	// A nudge announces nothing
	s.Process(roverImpactGapMs * 3)
	s.onEntitiesCollided(physics.EntitiesCollidedEvent{Entity1: rover, Entity2: wall, Normal: v(1, 0), Velocity1: v(roverBumpDustMinSpeed/2, 0)})
	assert.Len(t, bumps, 2)
}
