package world

import (
	"github.com/efritz/lunar-fever/internal/engine/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity/group"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity/tag"
	"github.com/efritz/lunar-fever/internal/engine/event"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// World is the base and everything in it: the tile map and its navigation mesh, the entities
// and their components. It knows nothing of the window, the keyboard, or how any of it is
// drawn, so it can be run and tested without them.
type World struct {
	TileMap *maps.TileMap
	Base    *maps.Base

	// mesh answers questions about where on the base a body can walk
	mesh *navMesh

	EventManager     *event.Manager
	EntityManager    *entity.Manager
	ComponentManager *component.Manager
	TagManager       *tag.Manager
	GroupManager     *group.Manager

	PhysicsComponentManager     *component.TypedManager[*physics.PhysicsComponent, physics.PhysicsComponentType]
	PathfindingComponentManager *component.TypedManager[*PathfindingComponent, PathfindingComponentType]
	HealthComponentManager      *component.TypedManager[*HealthComponent, HealthComponentType]
	InteractionComponentManager *component.TypedManager[*InteractionComponent, InteractionComponentType]

	PlayerCollection    *entity.Collection
	ScientistCollection *entity.Collection
	NpcCollection       *entity.Collection
	RoverCollection     *entity.Collection
	DoorCollection      *entity.Collection

	// PhysicsCollection holds every entity with a physics component. Nothing has to add an
	// entity to it: giving the entity the component does.
	PhysicsCollection *entity.Collection
}

func New(tileMap *maps.TileMap, base *maps.Base) *World {
	eventManager := event.NewManager()
	entityManager := entity.NewManager(eventManager)
	componentManager := component.NewManager(eventManager)
	tagManager := tag.NewManager(eventManager)
	groupManager := group.NewManager(eventManager)

	return &World{
		TileMap: tileMap,
		Base:    base,
		mesh:    newNavMesh(base),

		EventManager:     eventManager,
		EntityManager:    entityManager,
		ComponentManager: componentManager,
		TagManager:       tagManager,
		GroupManager:     groupManager,

		PhysicsComponentManager:     component.NewTypedManager[*physics.PhysicsComponent](componentManager, eventManager),
		PathfindingComponentManager: component.NewTypedManager[*PathfindingComponent](componentManager, eventManager),
		HealthComponentManager:      component.NewTypedManager[*HealthComponent](componentManager, eventManager),
		InteractionComponentManager: component.NewTypedManager[*InteractionComponent](componentManager, eventManager),

		PlayerCollection:    entity.NewCollection(tag.NewEntityMatcher(tagManager, "player"), eventManager),
		ScientistCollection: entity.NewCollection(group.NewEntityMatcher(groupManager, "scientist"), eventManager),
		NpcCollection:       entity.NewCollection(group.NewEntityMatcher(groupManager, "npc"), eventManager),
		RoverCollection:     entity.NewCollection(tag.NewEntityMatcher(tagManager, "rover"), eventManager),
		DoorCollection:      entity.NewCollection(group.NewEntityMatcher(groupManager, "door"), eventManager),
		PhysicsCollection:   physics.NewCollection(eventManager, componentManager),
	}
}
