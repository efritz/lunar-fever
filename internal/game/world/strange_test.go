package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// strangeScene is the test map with the player, who is infected, in room A and a second host
// two tiles from them, who faces them and is left.
type strangeScene struct {
	t      *testing.T
	ctx    *World
	player entity.Entity
	host   entity.Entity
	system interface{ Process(int64) }
}

func newStrangeScene(t *testing.T) *strangeScene {
	t.Helper()

	ctx := newTestScene().ctx
	player := CreatePlayer(ctx, maps.TileCenter(4, 1))
	require.True(t, Infect(ctx, player))
	host := patient(t, ctx)

	scene := &strangeScene{t: t, ctx: ctx, player: player, host: host, system: NewStrangenessSystem(ctx)}
	scene.put(maps.TileCenter(4, 3))
	facing(t, ctx, player, maps.TileCenter(4, 3))
	ctx.BodyIndex.Refresh()

	return scene
}

func (s *strangeScene) put(at math.Vector) {
	component, ok := s.ctx.PhysicsComponentManager.GetComponent(s.host)
	require.True(s.t, ok)
	component.Body.Position = at
}

// lookAway has the player face away from the host, which is not in view then.
func (s *strangeScene) lookAway() {
	facing(s.t, s.ctx, s.player, maps.TileCenter(4, -3))
}

// farOff puts the host beyond the reach of the player's sight and of nearness.
func (s *strangeScene) farOff() {
	s.ctx.Tuning.Strangeness.NearReach = 1
	s.ctx.Tuning.Suspicion.SightReach = 1
}

func (s *strangeScene) run(ms, stepMs int64) int64 {
	elapsed := int64(0)
	for ; elapsed < ms; elapsed += stepMs {
		s.system.Process(stepMs)
	}

	return elapsed
}

func (s *strangeScene) level() int64 {
	component, ok := s.ctx.StrangeComponentManager.GetComponent(s.host)
	require.True(s.t, ok)
	return component.Level
}

func TestAHostLeftAloneIsStrangeAtAMinuteAtAnyStep(t *testing.T) {
	for _, step := range []int64{8, 16, 33} {
		s := newStrangeScene(t)
		s.farOff()

		elapsed := s.run(59_000, step)
		assert.False(t, IsStrange(s.ctx, s.host), "not before a minute, at %d ms", step)
		assert.Equal(t, elapsed*s.ctx.Tuning.Strangeness.DriftPerSecond, s.level(), "the level is the drift times the time, at %d ms", step)

		s.run(1_100, step)
		assert.True(t, IsStrange(s.ctx, s.host), "strange by a minute, at %d ms", step)
	}
}

func TestAHostInViewOrNearFallsByTheLargestAttention(t *testing.T) {
	tuning := DefaultStrangenessTuning()

	// In view and not near: it rises by the drift less the sight, which is a fall
	s := newStrangeScene(t)
	s.ctx.Tuning.Strangeness.NearReach = 1
	require.True(t, SetStrangeness(s.ctx, s.host, 500))
	elapsed := s.run(2_000, 16)
	assert.Equal(t, int64(500_000)+elapsed*(tuning.DriftPerSecond-tuning.InViewPerSecond), s.level())

	// Near as well: nearness is the larger
	s = newStrangeScene(t)
	require.True(t, SetStrangeness(s.ctx, s.host, 500))
	elapsed = s.run(2_000, 16)
	assert.Equal(t, int64(500_000)+elapsed*(tuning.DriftPerSecond-tuning.NearPerSecond), s.level())

	// Behind the player and far: nobody attends, and it drifts
	s = newStrangeScene(t)
	s.lookAway()
	s.ctx.Tuning.Strangeness.NearReach = 1
	require.True(t, SetStrangeness(s.ctx, s.host, 500))
	elapsed = s.run(2_000, 16)
	assert.Equal(t, int64(500_000)+elapsed*tuning.DriftPerSecond, s.level())
}

func TestAHostTheHeldBodyIsIsNeverStrange(t *testing.T) {
	s := newStrangeScene(t)
	require.True(t, SetStrangeness(s.ctx, s.host, 900))
	require.True(t, Possess(s.ctx, s.player, s.host))

	s.run(16, 16)
	assert.Zero(t, s.level())
	s.run(10_000, 16)
	assert.Zero(t, s.level())
}

func TestAHostFallsOnceWhenTheMenuIsChosenFrom(t *testing.T) {
	s := newStrangeScene(t)
	require.True(t, SetStrangeness(s.ctx, s.host, 800))

	WorkAtHost(s.ctx, s.host)
	assert.Equal(t, int64(300_000), s.level())
	WorkAtHost(s.ctx, s.host)
	WorkAtHost(s.ctx, s.host)
	assert.Zero(t, s.level(), "it does not fall below nothing")

	// A choice from the menu of the host falls it once, and a second while the player waits does not
	require.True(t, SetStrangeness(s.ctx, s.host, 900))
	s.put(maps.TileCenter(4, 2))
	s.ctx.BodyIndex.Refresh()
	target, ok := InteractableFor(s.ctx, s.player)
	require.True(t, ok)
	require.Equal(t, s.host, target.Entity)
	require.True(t, Interact(s.ctx, s.player, target, ActionTakeControl))
	assert.Equal(t, int64(400_000), s.level())
	assert.False(t, Interact(s.ctx, s.player, target, ActionTakeControl), "no second choice in the cooldown")
	assert.Equal(t, int64(400_000), s.level())
}

func TestAFallenHostKeepsItsStrangeness(t *testing.T) {
	s := newStrangeScene(t)
	s.farOff()
	require.True(t, SetStrangeness(s.ctx, s.host, 100))
	health, _ := s.ctx.HealthComponentManager.GetComponent(s.host)
	health.Health = 0

	s.run(5_000, 16)
	assert.Equal(t, int64(100_000), s.level())
	assert.Zero(t, Strangeness(s.ctx, entity.Entity{ID: 999}), "an entity with none has none")
}
