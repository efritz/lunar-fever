package npc

import (
	stdmath "math"
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/walking"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// watchScene is the test scene with a player to watch, and the systems that move an npc: the
// movement of bodies and the npc movement system.
type watchScene struct {
	t       *testing.T
	scene   *testScene
	player  *physics.PhysicsComponent
	systems []system.System
}

func newWatchScene(t *testing.T) *watchScene {
	t.Helper()

	scene, movement := testMovementSystem(t)
	ctx := scene.ctx

	player := world.CreatePlayer(ctx, maps.TileCenter(4, 5))
	playerBody, ok := ctx.PhysicsComponentManager.GetComponent(player)
	require.True(t, ok)

	return &watchScene{
		t:      t,
		scene:  scene,
		player: playerBody,
		systems: []system.System{
			movement,
			physics.NewMovementSystem(ctx.ComponentManager, ctx.PhysicsCollection, &ctx.EntityMoved),
		},
	}
}

// run updates the systems for a length of time.
func (w *watchScene) run(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		for _, s := range w.systems {
			s.Process(constants.StepMs)
		}
	}
}

// watch makes the npc watch the player, or calm.
func (w *watchScene) watch(watching bool) {
	component, ok := w.scene.ctx.SuspicionComponentManager.GetComponent(w.scene.npc.entity)
	require.True(w.t, ok)

	component.Watching = watching
	component.Subject = entity.Entity{}
	if watching {
		component.Subject, _ = w.scene.ctx.Controlled()
	}
}

// facingError is how far an npc is turned from facing a point, in radians.
func facingError(body *physics.Body, point math.Vector) float32 {
	toward := walking.Facing(point.Sub(body.Position))
	return float32(stdmath.Abs(float64(math.ShortestAngleDiff(body.Orient, toward))))
}

func TestAWatchingNpcStopsAndFacesTheSubjectAndGoesOnWhenCalm(t *testing.T) {
	w := newWatchScene(t)
	actor := w.scene.npc
	body := actor.component.Body

	body.Position = maps.TileCenter(4, 1)
	goal := maps.TileCenter(4, 4)
	actor.path.Target = &goal

	w.run(400)
	require.Greater(t, body.LinearVelocity.Len(), float32(0.05), "it is walking")

	w.watch(true)
	w.run(2000)

	stopped := body.Position
	assert.Less(t, body.LinearVelocity.Len(), float32(0.001), "it stands")
	assert.Less(t, facingError(body, w.player.Body.Position), float32(0.05), "turned toward the subject")
	assert.NotNil(t, actor.path.Target, "its order is kept")
	assert.Less(t, stopped.Sub(goal).Len(), maps.TileCenter(4, 1).Sub(goal).Len(), "and it had begun")
	assert.Greater(t, stopped.Sub(goal).Len(), float32(20), "short of where it was going")

	w.run(1000)
	assert.Equal(t, stopped, body.Position, "it stays where it is for as long as it watches")

	w.watch(false)
	w.run(6000)
	assert.Less(t, body.Position.Sub(goal).Len(), float32(30), "and when calm goes on to arrive")
	assert.Nil(t, actor.path.Target)
}

func TestAWatchingNpcTurnsNoFasterThanTheSteeringTurns(t *testing.T) {
	w := newWatchScene(t)
	actor := w.scene.npc
	body := actor.component.Body

	body.Position = maps.TileCenter(4, 3)
	body.SetOrient(walking.Facing(math.Vector{X: -1}))
	w.player.Body.Position = maps.TileCenter(4, 5)
	w.watch(true)

	before := body.Orient
	w.run(constants.StepMs)

	step := w.scene.ctx.Tuning.Steering.MaxTurnRate * float32(constants.StepMs) / 1000
	assert.InDelta(t, step, float32(stdmath.Abs(float64(math.ShortestAngleDiff(before, body.Orient)))), 1e-4)
}

func TestAWatchingNpcDoesTheWorkItWasToldToOnceCalm(t *testing.T) {
	w := newWatchScene(t)
	ctx := w.scene.ctx
	actor := w.scene.npc

	tile := maps.Tile{Row: 2, Col: 4}
	require.NoError(t, ctx.AddLocker(tile))
	require.True(t, ctx.Stock(tile, world.ObjectCase))

	actor.component.Body.Position = maps.TileCenter(4, 2)
	target := world.Interactable{Kind: world.InteractableLocker, Position: maps.TileCenter(tile.Row, tile.Col), Tile: tile}
	require.True(t, Tell(ctx, actor.entity, target, world.ActionRetrieve))

	w.watch(true)
	w.run(15000)
	assert.Equal(t, WorkWalking, actor.path.Work.State, "the work waits, and does not time out, while it watches")
	assert.Len(t, ctx.LockerHolds(tile), 1)

	w.watch(false)
	w.run(15000)
	assert.Equal(t, WorkDone, actor.path.Work.State)
	assert.Empty(t, ctx.LockerHolds(tile), "it took the case out")
}

func TestAWatchingNpcIsAStandingBodyInTheWayOfOthers(t *testing.T) {
	w := newWatchScene(t)
	watcher := w.scene.npc
	other := w.scene.addNpc()

	watcher.component.Body.Position = maps.TileCenter(4, 3)
	other.component.Body.Position = maps.TileCenter(4, 1)
	goal := maps.TileCenter(4, 5)
	other.path.Target = &goal

	w.watch(true)
	w.run(3000)

	assert.Equal(t, maps.TileCenter(4, 3), watcher.component.Body.Position, "it does not step aside")
}

func TestANpcWatchingForASubjectThatIsGoneStillStands(t *testing.T) {
	w := newWatchScene(t)
	actor := w.scene.npc

	actor.component.Body.Position = maps.TileCenter(4, 2)
	w.watch(true)
	component, _ := w.scene.ctx.SuspicionComponentManager.GetComponent(actor.entity)
	component.Subject = entity.Entity{ID: 99999}

	assert.NotPanics(t, func() { w.run(100) })
	assert.Less(t, actor.component.Body.LinearVelocity.Len(), float32(0.001))
}

func TestAnNpcThatHasFallenIsNotWatching(t *testing.T) {
	w := newWatchScene(t)
	actor := w.scene.npc
	w.watch(true)

	health, ok := w.scene.ctx.HealthComponentManager.GetComponent(actor.entity)
	require.True(t, ok)
	health.Health = 0

	_, watching := newMovementSystem(w.scene.ctx).watching(actor.entity)
	assert.False(t, watching)
}

// An update of an npc that watches allocates nothing, as one that walks does not.
func TestAWatchingNpcAllocatesNothing(t *testing.T) {
	w := newWatchScene(t)
	w.scene.npc.component.Body.Position = maps.TileCenter(4, 2)
	w.watch(true)
	w.run(100)

	allocations := testing.AllocsPerRun(50, func() { w.run(constants.StepMs) })
	assert.Zero(t, allocations)
}

// distanceToPlayer is how far the npc of the scene is from the player.
func (w *watchScene) distanceToPlayer() float32 {
	return w.scene.npc.component.Body.Position.Sub(w.player.Body.Position).Len()
}

func TestAWatcherWithinKeepAwayBacksAwayFacingTheSubject(t *testing.T) {
	w := newWatchScene(t)
	body := w.scene.npc.component.Body
	keepAway := w.scene.ctx.Tuning.Suspicion.KeepAway

	body.Position = maps.TileCenter(4, 4)
	w.watch(true)

	before := w.distanceToPlayer()
	require.Less(t, before, keepAway)

	w.run(1000)
	assert.Greater(t, w.distanceToPlayer(), before+30, "it is further after a second")
	assert.Less(t, body.Position.X, maps.TileCenter(4, 4).X, "along the line from the subject through it")
	assert.Less(t, facingError(body, w.player.Body.Position), float32(0.05), "and faces the subject while it backs")

	w.run(3000)
	assert.InDelta(t, keepAway, w.distanceToPlayer(), 8, "it stops once it is KeepAway off")
	assert.Less(t, body.LinearVelocity.Len(), float32(0.001))
}

func TestAWatcherBacksSlowerThanTheSubjectWalks(t *testing.T) {
	w := newWatchScene(t)
	body := w.scene.npc.component.Body

	body.Position = w.player.Body.Position.Add(math.Vector{X: -10})
	w.watch(true)
	w.run(500)
	require.Less(t, w.distanceToPlayer(), w.scene.ctx.Tuning.Suspicion.KeepAway, "still backing")

	// A walking body settles at two thirds of WalkSpeed; a watcher backs at BackAwayFactor of that
	speed := body.LinearVelocity.Len()
	walk := constants.WalkSpeed * 2 / 3
	assert.Less(t, speed, walk, "slower than a walk, so a body that walks at it gains on it")
	assert.Greater(t, speed, walk/2, "and not so slow that it is not seen to go")
}

func TestAWatcherBeyondKeepAwayStands(t *testing.T) {
	w := newWatchScene(t)
	body := w.scene.npc.component.Body

	body.Position = maps.TileCenter(4, 2)
	w.watch(true)
	w.run(1000)

	assert.Equal(t, maps.TileCenter(4, 2), body.Position, "three tiles off, it does not move")
}

func TestACalmNpcNearTheSubjectDoesNotBackAway(t *testing.T) {
	w := newWatchScene(t)
	body := w.scene.npc.component.Body

	body.Position = maps.TileCenter(4, 4)
	w.run(1000)

	assert.Equal(t, maps.TileCenter(4, 4), body.Position)
}

// withCollisions has the scene resolve collisions too, so that a wall stops a body.
func (w *watchScene) withCollisions() {
	ctx := w.scene.ctx
	w.systems = append(w.systems, physics.NewCollisionResolutionSystem(ctx.ComponentManager, ctx.BodyIndex, &ctx.EntitiesCollided))
	ctx.BodyIndex.Refresh()
}

func TestAWatcherWithItsBackToAWallStepsAlongIt(t *testing.T) {
	w := newWatchScene(t)
	w.withCollisions()
	body := w.scene.npc.component.Body

	// Room B ends at column 10, so straight away from a subject to the west is into the wall: it
	// goes along the wall instead, and out of reach
	w.player.Body.Position = maps.TileCenter(3, 9)
	body.Position = maps.TileCenter(3, 10)
	w.watch(true)
	w.run(4000)

	assert.Less(t, body.Position.X, float32(11*constants.TileSize), "it is stopped by the wall")
	assert.Greater(t, w.distanceToPlayer(), world.InfectionReach, "and goes along it, out of reach")
}

func TestAWatcherInACornerGetsOutAlongAWall(t *testing.T) {
	w := newWatchScene(t)
	w.withCollisions()
	body := w.scene.npc.component.Body

	// The south east corner of room B, with the subject on the diagonal: straight away is into the
	// corner
	w.player.Body.Position = maps.TileCenter(4, 9)
	body.Position = maps.TileCenter(5, 10)
	w.watch(true)
	w.run(4000)

	assert.Greater(t, w.distanceToPlayer(), world.InfectionReach, "it gets out of the corner, out of reach")
}

func TestAWatcherAtTheEndOfADeadEndIsCornered(t *testing.T) {
	w := newWatchScene(t)
	w.withCollisions()
	body := w.scene.npc.component.Body

	// The sealed closet is one tile wide: with the subject at its mouth, every way that does not go
	// toward it is a wall
	w.player.Body.Position = maps.TileCenter(11, 1)
	body.Position = maps.TileCenter(12, 1)
	w.watch(true)
	w.run(3000)

	assert.Less(t, w.distanceToPlayer(), world.InfectionReach, "it is still in reach of an infection")
}

func TestABackingWatcherAllocatesNothing(t *testing.T) {
	w := newWatchScene(t)
	w.scene.npc.component.Body.Position = maps.TileCenter(4, 4)
	w.watch(true)
	w.run(100)

	allocations := testing.AllocsPerRun(20, func() { w.run(constants.StepMs) })
	assert.Zero(t, allocations)
}
