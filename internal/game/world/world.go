package world

import (
	"math/rand"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity/group"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity/tag"
	"github.com/efritz/lunar-fever/internal/engine/core/event"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
)

// World is the base and everything in it: the tile map and its navigation mesh, the entities
// and their components. It knows nothing of the window, the keyboard, or how any of it is
// drawn, so it can be run and tested without them.
type World struct {
	TileMap *maps.TileMap
	Base    *navmesh.Base

	// mesh answers questions about where on the base a body can walk, and laneMap says which
	// parts of it are too narrow for two bodies to pass. Both are worked out from the base
	// when the world is made, and again by a breach, which puts a new base in its place.
	mesh    *navmesh.Mesh
	laneMap *navmesh.LaneMap

	// navigation counts the times the mesh has been built again, for whatever remembers a
	// part of the mesh by its number to see that the numbers have changed.
	navigation int

	// routines are the routines of the roles of the level, in the order they were added.
	routines []Routine

	// clock is the game milliseconds the systems have been told, which Clock returns.
	clock int64

	// Rooms says which room every tile is in, and so which room a body is in.
	Rooms *rooms.Partition

	// nodeRooms holds the room that each triangle of the navigation graph is in, by the id
	// of its node. A doorway is in no room.
	nodeRooms []rooms.ID

	// lockedNodes says, by the id of its node, whether each doorway of the navigation graph
	// has a locked door in it. It is nil while no door is locked.
	lockedNodes []bool

	// locks counts the times a door has been locked or unlocked, for whatever remembers
	// a way through the doors to see that it may no longer be one.
	locks int

	// airLocks are the air locks of the base, in the order they were added, and airLockDoors
	// finds the one that a door is a door of by its edge. A breach that changes the rooms
	// takes away the air locks that are no longer one.
	airLocks     []*AirLock
	airLockDoors map[maps.EdgeRef]airLockDoor

	// airLockNodes says which doorway of air lock doors each doorway node of the navigation
	// graph is, by the first edge of the doorway, and is worked out when it is asked for after
	// the air locks or the mesh have changed (airLockNodesBuild is the build of the mesh it was
	// worked out for, and zero before it was).
	airLockNodes      map[int]maps.EdgeRef
	airLockNodesBuild int

	// switches are the controls of the operated doorways, in the order they were added.
	switches []Switch

	// roverDoors are the doorways that are rover doors, in the order they were added
	// (rover_door.go).
	roverDoors []*RoverDoor

	// lockers, terminals, and alarms are the set pieces that are worked at, in the order they were
	// added, and reading is what a terminal is showing the player.
	lockers   []*Locker
	terminals []Terminal
	alarms    []Alarm
	reading   *terminalReading

	// stores are the stores that belong to nothing else (AddStore), in the order they were added.
	stores []*SlotStore

	// vents are the vents of the base, in the order they were added.
	vents []Vent

	// ventPoints are the ends of each vent as points, for the motes.
	ventPoints []motes.Vent

	// Air is how much air each room holds and the bursts under way through the holes that
	// walls have left. What it offers is asked of the world: RoomState, Bursts, PressureForce.
	*air.Air

	// seed is what WithSeed was given (Seed), which the crew of the level is drawn from.
	seed int64

	// Tuning is the numbers the world runs on, which the world made with WithTuning has as it
	// was given them and the motes read through. It may be changed between updates.
	Tuning Tuning

	// Motes are the dust and poison that hang in the air of the whole base. They are made and
	// moved by the motes system, from the air above, and they draw on a source of randomness
	// that the world owns, seeded when it is made (WithSeed).
	Motes *motes.Motes

	// edgeBodies holds the entities of the wall or door on each edge of the map, which is
	// two where both of the tiles it stands between are floor.
	edgeBodies map[maps.EdgeRef][]entity.Entity

	// breaches are the holes that breaches have left and nothing has sealed, in the order
	// they were made.
	breaches []BreachedEdge

	EntityManager    *entity.Manager
	ComponentManager *component.Manager
	TagManager       *tag.Manager
	GroupManager     *group.Manager

	PhysicsComponentManager     *component.TypedManager[*physics.PhysicsComponent, physics.PhysicsComponentType]
	HealthComponentManager      *component.TypedManager[*HealthComponent, HealthComponentType]
	InteractionComponentManager *component.TypedManager[*InteractionComponent, InteractionComponentType]
	DoorComponentManager        *component.TypedManager[*DoorComponent, DoorComponentType]
	RoverComponentManager       *component.TypedManager[*RoverComponent, RoverComponentType]
	ObjectComponentManager      *component.TypedManager[*ObjectComponent, ObjectComponentType]
	InventoryComponentManager   *component.TypedManager[*InventoryComponent, InventoryComponentType]
	InfectedComponentManager    *component.TypedManager[*InfectedComponent, InfectedComponentType]
	RoutineComponentManager     *component.TypedManager[*RoutineComponent, RoutineComponentType]
	SuspicionComponentManager   *component.TypedManager[*SuspicionComponent, SuspicionComponentType]
	StrangeComponentManager     *component.TypedManager[*StrangeComponent, StrangeComponentType]
	RobotComponentManager       *component.TypedManager[*RobotComponent, RobotComponentType]
	IdentityComponentManager    *component.TypedManager[*IdentityComponent, IdentityComponentType]
	AnswerComponentManager      *component.TypedManager[*AnswerComponent, AnswerComponentType]

	PlayerCollection      *entity.Collection
	ScientistCollection   *entity.Collection
	NpcCollection         *entity.Collection
	RoverCollection       *entity.Collection
	DoorCollection        *entity.Collection
	AirLockDoorCollection *entity.Collection
	ObjectCollection      *entity.Collection
	RobotCollection       *entity.Collection

	// What happens in the world is announced on these.
	EntityMoved      event.Topic[physics.EntityMovedEvent]
	EntitiesCollided event.Topic[physics.EntitiesCollidedEvent]
	EntityDamaged    event.Topic[EntityDamagedEvent]
	EntityDied       event.Topic[EntityDeathEvent]
	EntityInfected   event.Topic[EntityInfectedEvent]
	EntityPossessed  event.Topic[EntityPossessedEvent]
	WallBreached     event.Topic[WallBreachedEvent]
	DoorOpened       event.Topic[DoorOpenedEvent]
	DoorShut         event.Topic[DoorShutEvent]
	DoorRefused      event.Topic[DoorRefusedEvent]
	SuitChanged      event.Topic[SuitChangedEvent]
	ChargeFuseTicked event.Topic[ChargeFuseTickedEvent]
	ChargeDetonated  event.Topic[ChargeDetonatedEvent]
	RoverBumped      event.Topic[RoverBumpedEvent]

	// GameWon and GameLost are each announced at most once for a world, by the outcome
	// system, on the update that the outcome stops being Playing.
	GameWon  event.Topic[GameWonEvent]
	GameLost event.Topic[GameLostEvent]

	InfectionStarted   event.Topic[InfectionStartedEvent]
	InfectionCompleted event.Topic[InfectionCompletedEvent]

	// NpcAlerted is announced when an npc begins to watch the controlled body, NpcWary when it
	// becomes wary of it, and NpcReacted when it takes a reaction to having become wary.
	NpcAlerted event.Topic[NpcAlertedEvent]
	NpcWary    event.Topic[NpcWaryEvent]
	NpcReacted event.Topic[NpcReactedEvent]

	// AlarmRaised is announced when a scientist raises an alarm that was not raised, and
	// AlarmAnswered when the answer of an npc sent to one ends.
	AlarmRaised   event.Topic[AlarmRaisedEvent]
	AlarmAnswered event.Topic[AlarmAnsweredEvent]

	// SceneStarted, SceneStepped, SceneEnded, and SceneLine are announced by the scene system
	// as a scene starts, begins a step, ends, and shows a line.
	SceneStarted event.Topic[SceneStartedEvent]
	SceneStepped event.Topic[SceneSteppedEvent]
	SceneEnded   event.Topic[SceneEndedEvent]
	SceneLine    event.Topic[SceneLineEvent]

	// Scenes are the scenes the world was given, and what of them is playing (scene.go).
	Scenes SceneState

	// infecting is the infection under way, which the infection system keeps and
	// Infecting returns; infectingNow says whether there is one.
	infecting    Infecting
	infectingNow bool

	// infectionTarget is who the controlled body has begun to infect (StartInfection), and
	// infectionChosen says whether it has begun on anyone.
	infectionTarget entity.Entity
	infectionChosen bool

	// sight is the scratch of what stands between two bodies (sight.go).
	sight sightScan

	// PhysicsCollection holds every entity with a physics component. Nothing has to add an
	// entity to it: giving the entity the component does.
	PhysicsCollection *entity.Collection

	// BodyIndex finds the entities whose bodies are near a place. The collision resolution
	// system keeps it up to date, so a system that runs after it asks the index for the
	// bodies in an area and does not look at every one.
	BodyIndex *physics.BodyIndex
}

// DefaultSeed is the seed of the world's source of randomness unless WithSeed says another.
const DefaultSeed = int64(1)

// Option changes how New makes a world.
type Option func(*options)

type options struct {
	seed   int64
	tuning Tuning
}

// WithSeed seeds the source of randomness of the world, which the motes draw on. Two worlds
// of one map, one seed, and the same updates are the same.
func WithSeed(seed int64) Option {
	return func(o *options) { o.seed = seed }
}

// Seed returns the seed that the world was made with (WithSeed, or DefaultSeed). The crew of a
// level is drawn from it with a source of its own, and not from the world's source of randomness,
// so that drawing it changes nothing that the update reads.
func (w *World) Seed() int64 {
	return w.seed
}

// WithTuning gives the world the numbers to run on, where it would have DefaultTuning. The
// world keeps a copy.
func WithTuning(tuning Tuning) Option {
	return func(o *options) { o.tuning = tuning }
}

func New(tileMap *maps.TileMap, base *navmesh.Base, opts ...Option) *World {
	settings := options{seed: DefaultSeed, tuning: DefaultTuning()}
	for _, opt := range opts {
		opt(&settings)
	}

	entityManager := entity.NewManager()
	componentManager := component.NewManager(entityManager)
	groupManager := group.NewManager(entityManager)
	tagManager := tag.NewManager(entityManager, groupManager)

	mesh := navmesh.NewMesh(base)
	physicsCollection := physics.NewCollection(entityManager, componentManager)

	// Walls and scientists are about the size of a tile, so a body is listed in a few cells
	// of an index whose cells are tiles.
	mapArea := math.Rect{Max: math.Vector{
		X: float32(tileMap.Width() * constants.TileSize),
		Y: float32(tileMap.Height() * constants.TileSize),
	}}

	partition := rooms.Build(tileMap)

	w := &World{
		Tuning:  settings.tuning,
		seed:    settings.seed,
		TileMap: tileMap,
		Base:    base,
		mesh:    mesh,
		laneMap: navmesh.NewLaneMap(mesh),
		Rooms:   partition,

		nodeRooms: roomsOfNodes(base, partition),

		edgeBodies: map[maps.EdgeRef][]entity.Entity{},

		EntityManager:    entityManager,
		ComponentManager: componentManager,
		TagManager:       tagManager,
		GroupManager:     groupManager,

		PhysicsComponentManager:     component.NewTypedManager[*physics.PhysicsComponent](componentManager),
		HealthComponentManager:      component.NewTypedManager[*HealthComponent](componentManager),
		InteractionComponentManager: component.NewTypedManager[*InteractionComponent](componentManager),
		DoorComponentManager:        component.NewTypedManager[*DoorComponent](componentManager),
		RoverComponentManager:       component.NewTypedManager[*RoverComponent](componentManager),
		ObjectComponentManager:      component.NewTypedManager[*ObjectComponent](componentManager),
		InventoryComponentManager:   component.NewTypedManager[*InventoryComponent](componentManager),
		InfectedComponentManager:    component.NewTypedManager[*InfectedComponent](componentManager),
		RoutineComponentManager:     component.NewTypedManager[*RoutineComponent](componentManager),
		SuspicionComponentManager:   component.NewTypedManager[*SuspicionComponent](componentManager),
		StrangeComponentManager:     component.NewTypedManager[*StrangeComponent](componentManager),
		RobotComponentManager:       component.NewTypedManager[*RobotComponent](componentManager),
		IdentityComponentManager:    component.NewTypedManager[*IdentityComponent](componentManager),
		AnswerComponentManager:      component.NewTypedManager[*AnswerComponent](componentManager),

		PlayerCollection:      entity.NewCollection(tag.NewEntityMatcher(tagManager, constants.TagPlayer), entityManager),
		ScientistCollection:   entity.NewCollection(group.NewEntityMatcher(groupManager, constants.KindScientist), entityManager),
		NpcCollection:         entity.NewCollection(group.NewEntityMatcher(groupManager, constants.GroupNpc), entityManager),
		RoverCollection:       entity.NewCollection(group.NewEntityMatcher(groupManager, constants.GroupRover), entityManager),
		DoorCollection:        entity.NewCollection(group.NewEntityMatcher(groupManager, constants.KindDoor), entityManager),
		AirLockDoorCollection: entity.NewCollection(group.NewEntityMatcher(groupManager, constants.GroupAirLockDoor), entityManager),
		ObjectCollection:      entity.NewCollection(group.NewEntityMatcher(groupManager, constants.KindObject), entityManager),
		RobotCollection:       entity.NewCollection(group.NewEntityMatcher(groupManager, constants.KindRobot), entityManager),
		PhysicsCollection:     physicsCollection,
		BodyIndex:             physics.NewBodyIndex(componentManager, physicsCollection, mapArea, constants.TileSize),
	}

	w.sight.init(w)
	w.Air = air.New(partition, &w.Tuning.Air)
	w.Motes = motes.New(w.atmosphere(), rand.New(rand.NewSource(settings.seed)), tileMap.Width(), tileMap.Height(), &w.Tuning.Motes)

	return w
}

// atmosphere is the air as the motes ask of it.
func (w *World) atmosphere() motes.Atmosphere {
	return motes.Atmosphere{
		Room: func(point math.Vector) int { return int(w.Rooms.AtPoint(point)) },

		// The outside, which is room zero, has none, nor has a room that the partition has
		// no more of
		Pressure: func(room int) float32 { return w.RoomState(rooms.ID(room)).Pressure },

		Force: w.PressureForce,

		// A fixture fills the tiles it covers: it holds a mote as a wall does, on every side
		Solid: func(tile maps.Tile) bool {
			_, covered := w.TileMap.FixtureCovering(tile.Row, tile.Col)
			return covered
		},

		// A wall holds a mote, and so does a door unless the air is going somewhere and
		// takes it through
		CanCross: func(tile maps.Tile, side maps.TileSide, flowing bool) bool {
			if !w.TileMap.HasBarrier(tile.Row, tile.Col, side) {
				return true
			}

			if !flowing {
				return false
			}

			edge := maps.EdgeOnSide(tile, side)
			return w.TileMap.EdgeIs(edge.Row, edge.Col, edge.Edge, maps.EdgeDoor)
		},
	}
}

// roomsOfNodes returns the room that each node of a navigation graph is in. The middle of a
// triangle is inside it, and so inside the room it was cut from.
func roomsOfNodes(base *navmesh.Base, partition *rooms.Partition) []rooms.ID {
	nodeRooms := make([]rooms.ID, len(base.NavigationGraph.Nodes))
	for i, node := range base.NavigationGraph.Nodes {
		if !node.Door {
			nodeRooms[i] = partition.AtPoint(node.Center)
		}
	}

	return nodeRooms
}

// Mesh answers questions about where on the base a body can walk. A breach puts a new one
// in its place, so it is asked for when it is needed and not kept.
func (w *World) Mesh() *navmesh.Mesh { return w.mesh }

// LaneMap says which parts of the mesh are too narrow for two bodies to pass. Like the mesh,
// it is replaced by a breach.
func (w *World) LaneMap() *navmesh.LaneMap { return w.laneMap }

// Navigation counts the times the mesh has been built again. Whatever remembers a part of
// the mesh by its number compares this with the count it saw last.
func (w *World) Navigation() int { return w.navigation }

// Locks counts the times a door has been locked or unlocked. Whatever remembers a way that
// was planned through the doors compares this with the count it saw last.
func (w *World) Locks() int { return w.locks }

// NodeRoom returns the room that a triangle of the navigation graph is in, by the id of its
// node. A doorway is in no room.
func (w *World) NodeRoom(node int) rooms.ID { return w.nodeRooms[node] }

// Fallen returns true if an entity has health and has run out of it. An entity without health
// cannot fall.
func (w *World) Fallen(e entity.Entity) bool {
	healthComponent, ok := w.HealthComponentManager.GetComponent(e)
	return ok && !healthComponent.Alive()
}

type (
	// EntityDamagedEvent says that an entity has lost health.
	EntityDamagedEvent struct{ Entity entity.Entity }

	// EntityDeathEvent says that an entity has run out of health. It is announced once.
	EntityDeathEvent struct{ Entity entity.Entity }
)
