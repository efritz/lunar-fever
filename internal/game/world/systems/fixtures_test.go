package systems

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/stretchr/testify/assert"
)

// The tests of this package run every system of the world, in the order the game and the
// simulator run them, and follow what one system does through the others. The tests beside
// each system call its helpers.

func v(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

func assertVectorNear(t *testing.T, expected, actual math.Vector, delta float32, msgAndArgs ...any) {
	t.Helper()
	assert.InDelta(t, expected.X, actual.X, float64(delta), msgAndArgs...)
	assert.InDelta(t, expected.Y, actual.Y, float64(delta), msgAndArgs...)
}

// testActor is an npc in a scene with the components the tests reach for.
type testActor struct {
	entity    entity.Entity
	component *physics.PhysicsComponent
	path      *npc.PathfindingComponent
}

type deathRecorder struct{ deaths []entity.Entity }

func (r *deathRecorder) onEntityDeath(e world.EntityDeathEvent) {
	r.deaths = append(r.deaths, e.Entity)
}

// testMapScene is a world over the test map with its walls and every system running.
type testMapScene struct {
	ctx     *world.World
	systems *system.Manager
}

func newTestMapScene() *testMapScene {
	tileMap := maps.NewTestMap()
	ctx := world.New(tileMap, navmesh.Construct(tileMap))
	world.CreateMapBodies(ctx)

	systems := system.NewManager()
	Add(systems, ctx)
	systems.Init()

	return &testMapScene{ctx: ctx, systems: systems}
}

func (s *testMapScene) run(ms int64) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.systems.Process(constants.StepMs)
	}
}
