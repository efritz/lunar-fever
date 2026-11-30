package npc

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/stretchr/testify/assert"
)

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

// testScene is a world over the test map (maps.NewTestMap) with the bodies of its walls and
// one npc in it. It runs no systems: tests call the helpers of a system directly.
type testScene struct {
	ctx *world.World
	npc *testActor
}

// testActor is an npc in a test scene with the components the tests reach for.
type testActor struct {
	entity    entity.Entity
	component *physics.PhysicsComponent
	path      *PathfindingComponent
}

func newTestScene() *testScene {
	tileMap := maps.NewTestMap()
	ctx := world.New(tileMap, navmesh.Construct(tileMap))
	world.CreateMapBodies(ctx)

	scene := &testScene{ctx: ctx}
	scene.npc = scene.addNpc()
	return scene
}

// addNpc creates an npc at the origin that has not been sent anywhere.
func (s *testScene) addNpc() *testActor {
	entity := Create(s.ctx, Spawn{})

	actor := &testActor{entity: entity}
	actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity)
	actor.path, _ = NewComponents(s.ctx).GetComponent(entity)
	return actor
}

// offMeshDistance returns how far a point is from the navigation mesh.
func (s *testScene) offMeshDistance(p math.Vector) float32 {
	closest, ok := s.ctx.Mesh().ClosestPoint(p)
	if !ok {
		return -1
	}

	return closest.Sub(p).Len()
}

// testMovementSystem returns a scene of the test map and an npc movement system over the
// same world, for calling the system's helpers directly.
func testMovementSystem(t *testing.T) (*testScene, *npcMovementSystem) {
	t.Helper()

	scene := newTestScene()
	return scene, newMovementSystem(scene.ctx)
}

// placeNpc moves an npc to a position and returns its entity and pathfinding component.
func placeNpc(actor *testActor, position math.Vector) (entity.Entity, *PathfindingComponent) {
	actor.component.Body.Position = position
	actor.component.Body.LinearVelocity = math.Vector{}
	return actor.entity, actor.path
}
