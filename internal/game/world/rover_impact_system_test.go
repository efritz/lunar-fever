package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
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
