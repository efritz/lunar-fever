// Package worldtest builds a world with every system of the world running, for the tests of
// the packages that follow what one system does through the others. The tests beside a
// system, which call its helpers and run nothing, build what they need themselves: they are
// in the package of the system, which this package imports.
package worldtest

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
)

// V is a vector, written short for the positions a test places things at.
func V(x, y float32) math.Vector { return math.Vector{X: x, Y: y} }

// Scene is a world over a map with the bodies of its walls, and every system of the world
// in the order the game and the simulator run them. Nobody is in it until a test adds them.
type Scene struct {
	World   *world.World
	Systems *system.Manager
}

// NewScene returns a scene over a tile map. It takes the options of world.New.
func NewScene(tileMap *maps.TileMap, opts ...world.Option) *Scene {
	ctx, manager := systems.NewWorld(tileMap, opts...)
	return &Scene{World: ctx, Systems: manager}
}

// NewTestMapScene returns a scene over the test map (maps.NewTestMap).
func NewTestMapScene() *Scene {
	return NewScene(maps.NewTestMap())
}

// Run updates the world in whole steps until a length of time has passed, as the game and
// the simulator do, and calls each after every update.
func (s *Scene) Run(ms int64, each ...func()) {
	for elapsed := int64(0); elapsed < ms; elapsed += constants.StepMs {
		s.Systems.Process(constants.StepMs)
		for _, f := range each {
			f()
		}
	}
}

// Actor is an npc in a scene with the components the tests reach for.
type Actor struct {
	Entity    entity.Entity
	Component *physics.PhysicsComponent
	Path      *npc.PathfindingComponent
}

// Body is the body of the npc.
func (a *Actor) Body() *physics.Body {
	return a.Component.Body
}

// AddNpc creates an npc at a position that has not been sent anywhere.
func (s *Scene) AddNpc(position math.Vector) *Actor {
	entity := npc.Create(s.World, npc.Spawn{Position: position})

	actor := &Actor{Entity: entity}
	actor.Component, _ = s.World.PhysicsComponentManager.GetComponent(entity) //nolint:component_lookup // npc.Create adds it on the line above
	actor.Path, _ = npc.NewComponents(s.World).GetComponent(entity)           //nolint:component_lookup // npc.Create adds it on the line above
	return actor
}

// AddRobot creates a robot vacuum at a position.
func (s *Scene) AddRobot(position math.Vector) *Actor {
	entity := npc.CreateRobot(s.World, position)

	actor := &Actor{Entity: entity}
	actor.Component, _ = s.World.PhysicsComponentManager.GetComponent(entity) //nolint:component_lookup // npc.CreateRobot adds it on the line above
	actor.Path, _ = npc.NewComponents(s.World).GetComponent(entity)           //nolint:component_lookup // npc.CreateRobot adds it on the line above
	return actor
}
