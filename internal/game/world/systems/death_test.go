package systems

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/common/math/mathtest"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// deathScene is a world over one open room, updated by every system of the world in the
// order the game and the simulator run them. The tests of each system call its helpers; these
// follow a death through all of them: the damage, the health system that lays the body down,
// the physics that the body then takes part in, and the npcs that move around it.
type deathScene struct {
	ctx     *world.World
	systems *system.Manager
	deaths  *deathRecorder
}

func newDeathScene(t *testing.T) *deathScene {
	t.Helper()

	tileMap := maps.NewTileMap(14, 14)
	for row := 1; row <= 12; row++ {
		for col := 1; col <= 12; col++ {
			tileMap.AddFloor(row, col)
		}
	}

	ctx := world.New(tileMap, navmesh.Construct(tileMap))
	world.CreateMapBodies(ctx)

	systems := system.NewManager()
	Add(systems, ctx)
	systems.Init()

	deaths := &deathRecorder{}
	ctx.EntityDied.Subscribe(deaths.onEntityDeath)

	return &deathScene{ctx: ctx, systems: systems, deaths: deaths}
}

func (s *deathScene) addNpc(position math.Vector) *testActor {
	entity := npc.Create(s.ctx, npc.Spawn{Position: position})

	actor := &testActor{entity: entity}
	actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity)
	actor.path, _ = npc.NewComponents(s.ctx).GetComponent(entity)
	return actor
}

// run updates the world for a length of time, and calls each after every update.
func (s *deathScene) run(ms int64, each ...func()) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.systems.Process(constants.StepMs)
		for _, f := range each {
			f()
		}
	}
}

func TestNpcThatDiesOnItsWayStaysWhereItFell(t *testing.T) {
	scene := newDeathScene(t)
	actor := scene.addNpc(v(150, 400))

	npc.SendTo(scene.ctx, v(650, 400))
	scene.run(1000)
	require.Greater(t, actor.component.Body.Position.X, float32(200), "the npc set off")
	require.Greater(t, actor.component.Body.LinearVelocity.Len(), float32(0))

	world.Damage(scene.ctx, actor.entity, 60)
	scene.run(500)
	assert.Empty(t, scene.deaths.deaths)
	assert.Equal(t, constants.KindScientist, actor.component.Body.Name, "a hurt npc walks on")
	assert.NotNil(t, actor.path.Target)

	world.Damage(scene.ctx, actor.entity, 60)
	require.Equal(t, constants.BodyFallenScientist, actor.component.Body.Name)
	fell := actor.component.Body.Position

	scene.run(3000)
	mathtest.AssertVectorNear(t, fell, actor.component.Body.Position, 1e-3, "the body lies where it fell")
	assert.Equal(t, math.Vector{}, actor.component.Body.LinearVelocity)
	assert.Nil(t, actor.path.Target, "it has given up where it was going")
	assert.Empty(t, actor.path.Waypoints)
	assert.Zero(t, actor.path.StuckMs, "an npc that is going nowhere is not stuck")

	// It does not answer to being sent somewhere else, or to being hit again
	npc.SendTo(scene.ctx, v(150, 700))
	world.Damage(scene.ctx, actor.entity, 60)
	scene.run(3000)
	mathtest.AssertVectorNear(t, fell, actor.component.Body.Position, 1e-3)
	assert.Nil(t, actor.path.Target)
	assert.Len(t, scene.deaths.deaths, 1, "the death is announced once")

	bounds, ok := scene.ctx.BodyIndex.Bounds(actor.entity)
	require.True(t, ok)
	assert.Equal(t, actor.component.Body.CoverBound(), bounds, "the bodies around it are found against the body lying down")
}

func TestNpcWalksAroundAFallenScientist(t *testing.T) {
	scene := newDeathScene(t)
	fallen := scene.addNpc(v(400, 400))
	walker := scene.addNpc(v(150, 400))
	target := v(650, 400)

	scene.run(100)
	world.Damage(scene.ctx, fallen.entity, 200)
	require.Equal(t, constants.BodyFallenScientist, fallen.component.Body.Name)
	fell := fallen.component.Body.Position

	// The body lies across the straight line from the walker to where it is sent
	lying := fallen.component.Body.CoverBound()
	require.Less(t, lying.Min.Y, float32(400))
	require.Greater(t, lying.Max.Y, float32(400))

	farthestFromLine := float32(0)
	deepestOverlap := float32(0)
	npc.SendTo(scene.ctx, target)
	scene.run(15000, func() {
		position := walker.component.Body.Position
		farthestFromLine = max(farthestFromLine, position.Y-400, 400-position.Y)

		// How far the walker's collider reaches into the bounds of the body
		lying := fallen.component.Body.CoverBound()
		reach := min(position.X+constants.AgentApothem-lying.Min.X, lying.Max.X-(position.X-constants.AgentApothem))
		if position.Y > lying.Min.Y && position.Y < lying.Max.Y {
			deepestOverlap = max(deepestOverlap, reach)
		}
	})

	assert.Less(t, walker.component.Body.Position.Sub(target).Len(), float32(constants.TileSize), "the walker got to where it was sent")
	assert.Nil(t, walker.path.Target)
	assert.Greater(t, farthestFromLine, float32(constants.AgentApothem), "it left the straight line to get there")
	assert.Less(t, deepestOverlap, float32(constants.AgentApothem)/2, "it did not walk through the body")

	assert.Less(t, fallen.component.Body.Position.Sub(fell).Len(), float32(constants.AgentApothem)/2, "the body was not pushed along")
	assert.Equal(t, constants.BodyFallenScientist, fallen.component.Body.Name)
	assert.Len(t, scene.deaths.deaths, 1)
}
