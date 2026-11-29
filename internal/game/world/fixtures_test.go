package world

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

// testWorld returns a world over an empty map with a player in it.
func testWorld(t *testing.T) (*World, entity.Entity) {
	t.Helper()

	tileMap := maps.NewTileMap(4, 4)
	ctx := New(tileMap, navmesh.Construct(tileMap))

	player := CreatePlayer(ctx, v(100, 100))
	require.Equal(t, []entity.Entity{player}, ctx.PlayerCollection.Entities())

	return ctx, player
}

// testScene is a world over the test map (maps.NewTestMap) with the bodies of its walls and
// one npc in it. It runs no systems: tests call the helpers of a system directly.
type testScene struct {
	ctx *World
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
	ctx := New(tileMap, navmesh.Construct(tileMap))
	CreateMapBodies(ctx)

	scene := &testScene{ctx: ctx}
	scene.npc = scene.addNpc()
	return scene
}

// addNpc creates an npc at the origin that has not been sent anywhere.
func (s *testScene) addNpc() *testActor {
	entity := CreateScientist(s.ctx, NpcSpawn{})

	actor := &testActor{entity: entity}
	actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity)
	actor.path, _ = s.ctx.PathfindingComponentManager.GetComponent(entity)
	return actor
}

// offMeshDistance returns how far a point is from the navigation mesh.
func (s *testScene) offMeshDistance(p math.Vector) float32 {
	closest, ok := s.ctx.mesh.ClosestPoint(p)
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
	return scene, &npcMovementSystem{World: scene.ctx, lanes: newLaneReservations()}
}

// placeNpc moves an npc to a position and returns its entity and pathfinding component.
func placeNpc(actor *testActor, position math.Vector) (entity.Entity, *PathfindingComponent) {
	actor.component.Body.Position = position
	actor.component.Body.LinearVelocity = math.Vector{}
	return actor.entity, actor.path
}
