package simulation

import (
	"cmp"
	stdmath "math"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/navmesh"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
)

// Simulation runs the gameplay update systems without a window or renderer. It drives
// the same physics, collision, door, and npc movement systems as the real game. Targets
// are written to each npc directly, since a click in the real game targets every npc at once.
type Simulation struct {
	// tileMap is the map every scenario starts from. A scenario without a breach runs on
	// it and leaves it as it was.
	tileMap *maps.TileMap

	ctx       *world.World
	systems   *system.Manager
	npc       *actorState // the scenario's own npc, which persists between runs
	obstacles []staticBody

	// breached is what the world last said of a breach.
	breached *world.WallBreachedEvent
}

type staticBody struct {
	entity    entity.Entity
	component *physics.PhysicsComponent
}

type actorState struct {
	spec        Actor
	entity      entity.Entity
	component   *physics.PhysicsComponent
	path        *npc.PathfindingComponent // nil for scripted bodies
	inputs      []Input                   // inputs not yet acted on
	destination *math.Vector              // where a scripted body is currently walking to
}

// Input directs a body to a world position. An npc is given the position as its
// target at the given time, replacing any target it already has. A scripted body walks to
// its positions in order, leaving for each one no earlier than the given time.
type Input struct {
	AtMs   int64
	Target math.Vector
}

// Actor is a body sharing the map with the scenario's npc. It is either another
// npc or a scripted body standing in for the player: one that walks in straight lines, makes
// no attempt to avoid anything, and stands still once it runs out of inputs.
type Actor struct {
	Name     string
	Start    math.Vector
	Inputs   []Input
	Scripted bool
	Behavior npc.Behavior // ignored by scripted bodies
}

type Scenario struct {
	Name       string
	Start      math.Vector
	Inputs     []Input
	Behavior   npc.Behavior
	Others     []Actor
	DurationMs int64

	// Breaches are the walls and doors that go during the run. A scenario with any is run
	// on a map and a world of its own, so nothing of it is left for the next scenario.
	Breaches []Breach

	// RemoveArrived takes an npc off the map once it has nowhere left to go: nothing collides
	// with it or keeps clear of it from then on. Comparing a run with and without it shows
	// how much of the trouble in the run comes from npcs standing where they arrived.
	RemoveArrived bool
}

// Frame is a snapshot of one body taken after each update step.
type Frame struct {
	TimeMs         int64
	Position       math.Vector
	Outline        []math.Vector // collider vertices in world space
	Waypoints      []math.Vector
	Target         *math.Vector
	Touching       []string // names of obstacle bodies overlapping the collider
	TouchingBodies []string // names of the other actors overlapping the collider
	OffMeshDist    float32  // distance from the body's center to the navigation mesh
	Speed          float32
	BlockedMs      int64 // how long an npc has been stopped by another body
	Avoiding       int   // number of spots an npc is avoiding because it found them blocked
	Swept          bool  // true if a burst of air is pushing on the body
	Room           rooms.ID
}

// Track is the history of one body over a run.
type Track struct {
	Actor  Actor
	Frames []Frame

	// EndClearance is the distance from where the body ended up to the nearest obstacle. A
	// body in the middle of a one-tile corridor or a doorway is under 32 units from a wall.
	EndClearance float32

	// EndBlock is what stopped an npc that still had somewhere to go when the run ended.
	EndBlock Block

	// EndQueueDepth is the number of npcs between this one and the body at the head of the
	// queue it ended in. It is zero for an npc stopped by that body directly.
	EndQueueDepth int
}

// Block says what an npc that did not arrive was stopped by at the end of a run. An
// npc stopped by another stopped npc is traced back to whatever is at the head of the queue.
type Block int

const (
	// BlockNone is an npc that arrived, or was never sent anywhere.
	BlockNone Block = iota

	// BlockMoving is an npc that was not stopped by a body when the run ended. It
	// was still on its way, usually by a detour.
	BlockMoving

	// BlockIdle is an npc stopped by a body that had nowhere to go, or queued
	// behind one that was.
	BlockIdle

	// BlockDeadlock is an npc in, or queued behind, a ring of npcs that have each
	// stopped for the next.
	BlockDeadlock

	// BlockBusy is an npc stopped by, or queued behind, a body that still had
	// somewhere to go and was not itself stopped by a body.
	BlockBusy
)

func (b Block) String() string {
	return [...]string{"none", "moving", "idle", "deadlock", "busy"}[b]
}

// endBlock traces what an actor is stopped by through the actors that are stopped in turn.
// The second value is the number of actors between this one and the head of its queue.
func endBlock(actor *actorState, actors []*actorState) (Block, int) {
	if actor.path == nil || actor.target() == nil {
		return BlockNone, 0
	}
	if actor.path.BlockedMs == 0 {
		return BlockMoving, 0
	}

	first := actor
	seen := map[*actorState]struct{}{actor: {}}
	for depth := 0; ; depth++ {
		var blocker *actorState
		for _, other := range actors {
			if other.entity == actor.path.BlockedBy {
				blocker = other
			}
		}

		switch {
		case blocker == nil:
			return BlockBusy, depth
		case blocker.target() == nil:
			return BlockIdle, depth
		case blocker.path == nil || blocker.path.BlockedMs == 0:
			return BlockBusy, depth
		}

		if blocker == first {
			// The actor is part of the ring, not queued behind it
			return BlockDeadlock, 0
		}
		if _, ok := seen[blocker]; ok {
			return BlockDeadlock, depth + 1
		}
		seen[blocker] = struct{}{}
		actor = blocker
	}
}

type Result struct {
	Scenario Scenario
	Tracks   []Track // the scenario's own npc comes first

	// Breaches says what became of each breach of the scenario that came due, in the order
	// they were made. Vented are the rooms left with less air than a sealed room.
	Breaches []BreachRecord
	Vented   []RoomEnd

	// world is the simulation that a scenario with a breach was run on. Its map, mesh, and
	// walls are as the run left them, which is what an image of the run is drawn over.
	world *Simulation
}

func New(tileMap *maps.TileMap) *Simulation {
	ctx := world.New(tileMap, navmesh.Construct(tileMap))

	manager := system.NewManager()
	systems.Add(manager, ctx)
	world.CreateMapBodies(ctx)
	manager.Init()

	var obstacles []staticBody
	for _, entity := range ctx.PhysicsCollection.Entities() {
		if component, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok {
			obstacles = append(obstacles, staticBody{entity: entity, component: component})
		}
	}

	s := &Simulation{
		tileMap:   tileMap,
		ctx:       ctx,
		systems:   manager,
		obstacles: obstacles,
	}
	s.npc = s.addActor(Actor{Name: "npc"})
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { s.breached = &e })

	return s
}

// addActor creates a body with the same collider as every other scientist. A scripted body
// is a scientist that the npc movement system does not steer.
func (s *Simulation) addActor(spec Actor) *actorState {
	entity := npc.Create(s.ctx, npc.Spawn{})

	actor := &actorState{spec: spec, entity: entity}
	actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity) //nolint:component_lookup // npc.Create adds it on the line above

	if spec.Scripted {
		s.ctx.GroupManager.RemoveGroup(entity, constants.GroupNpc)
		npc.NewComponents(s.ctx).RemoveComponent(entity)
	} else {
		actor.path, _ = npc.NewComponents(s.ctx).GetComponent(entity) //nolint:component_lookup // npc.Create adds it above
	}

	return actor
}

func (a *actorState) reset() {
	body := a.component.Body
	body.Position = a.spec.Start
	body.LinearVelocity = math.Vector{}
	body.AngularVelocity = 0
	body.SetOrient(0)
	a.component.CollisionsDisabled = false

	a.inputs = a.spec.Inputs
	a.destination = nil
	if a.path != nil {
		a.path.Behavior = a.spec.Behavior
		a.path.Reset()
	}
}

func (a *actorState) target() *math.Vector {
	if a.path != nil {
		return a.path.Target
	}

	return a.destination
}

func (a *actorState) idle() bool {
	return len(a.inputs) == 0 && a.target() == nil
}

// scriptedArrivalRadius is how close a scripted body gets to a position before moving on.
const scriptedArrivalRadius = float32(8)

// advance acts on the inputs that have come due, and steers a scripted body.
func (a *actorState) advance(timeMs int64) {
	if a.path != nil {
		for len(a.inputs) > 0 && a.inputs[0].AtMs <= timeMs {
			target := a.inputs[0].Target
			a.path.Target = &target
			a.inputs = a.inputs[1:]
		}

		return
	}

	body := a.component.Body
	if a.destination != nil && a.destination.Sub(body.Position).Len() < scriptedArrivalRadius {
		a.destination = nil
	}
	if a.destination == nil && len(a.inputs) > 0 && a.inputs[0].AtMs <= timeMs {
		destination := a.inputs[0].Target
		a.destination = &destination
		a.inputs = a.inputs[1:]
	}

	// A scripted body is steered the way the player movement system steers the player
	if a.destination == nil {
		world.BrakeBody(body, constants.StepMs)
		return
	}

	direction := a.destination.Sub(body.Position).Normalize()
	world.SteerBody(body, direction, constants.StepMs)
	body.SetOrient(world.Facing(direction))
}

func (s *Simulation) Base() *navmesh.Base {
	return s.ctx.Base
}

// MeshCentroids returns the center of every triangle of the navigation mesh in a stable order.
func (s *Simulation) MeshCentroids() []math.Vector {
	var centroids []math.Vector
	for _, node := range s.ctx.Base.NavigationGraph.Nodes {
		if !node.Door {
			centroids = append(centroids, node.Center)
		}
	}

	slices.SortFunc(centroids, func(a, b math.Vector) int {
		return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
	})

	return centroids
}

// IsClear returns true if the npc collider would not overlap any obstacle at the given position.
func (s *Simulation) IsClear(position math.Vector) bool {
	body := s.npc.component.Body
	previous := body.Position
	defer func() { body.Position = previous }()

	body.Position = position
	return len(s.snapshot(s.npc, nil, 0).Touching) == 0
}

// ObstacleOutlines returns the world-space collider outline of every static body.
func (s *Simulation) ObstacleOutlines() (outlines [][]math.Vector, names []string) {
	for _, obstacle := range s.obstacles {
		body := obstacle.component.Body
		for _, fixture := range body.Fixtures {
			outlines = append(outlines, fixtureOutline(body, fixture))
			names = append(names, body.Name)
		}
	}

	return outlines, names
}

func (s *Simulation) Run(scenario Scenario) Result {
	// A breach changes the tile map, and with it the walls, the rooms, their air, and the
	// mesh. None of that can be put back, so the scenario gets a world of its own, built
	// from a copy of the map as it was, and this one is never breached.
	if len(scenario.Breaches) > 0 {
		fork := New(s.tileMap.Clone())
		result := fork.run(scenario)
		result.world = fork

		return result
	}

	return s.run(scenario)
}

func (s *Simulation) run(scenario Scenario) Result {
	s.npc.spec = Actor{Name: "npc", Start: scenario.Start, Inputs: scenario.Inputs, Behavior: scenario.Behavior}

	actors := []*actorState{s.npc}
	for _, spec := range scenario.Others {
		actors = append(actors, s.addActor(spec))
	}
	defer func() {
		for _, actor := range actors[1:] {
			s.ctx.EntityManager.Remove(actor.entity)
		}
	}()

	result := Result{Scenario: scenario}
	for _, actor := range actors {
		actor.reset()
		result.Tracks = append(result.Tracks, Track{Actor: actor.spec})
	}

	pending := slices.Clone(scenario.Breaches)
	slices.SortStableFunc(pending, func(a, b Breach) int { return cmp.Compare(a.AtMs, b.AtMs) })
	breached := false

	settledMs := int64(0)
	for timeMs := int64(0); timeMs < scenario.DurationMs; timeMs += constants.StepMs {
		for len(pending) > 0 && pending[0].AtMs <= timeMs {
			record := s.breach(pending[0], timeMs)
			result.Breaches = append(result.Breaches, record)
			breached = breached || record.Applied
			pending = pending[1:]
		}

		for _, actor := range actors {
			actor.advance(timeMs)
		}

		s.systems.Process(constants.StepMs)

		// A run with a breach still to come, or air still on the move, is not over
		settled := len(pending) == 0 && len(s.ctx.Bursts) == 0
		for i, actor := range actors {
			frame := s.snapshot(actor, actors, timeMs+constants.StepMs)
			result.Tracks[i].Frames = append(result.Tracks[i].Frames, frame)
			settled = settled && actor.idle()

			// A burst leaves the bodies it carried moving, and where they come to rest
			// is part of what the run shows
			if breached && frame.Speed >= constants.RestingSpeed {
				settled = false
			}

			if scenario.RemoveArrived && actor.path != nil && len(actor.spec.Inputs) > 0 && actor.idle() {
				actor.component.CollisionsDisabled = true
			}
		}

		// Stop shortly after every body has settled at its final target
		if settled {
			settledMs += constants.StepMs
			if settledMs > 300 {
				break
			}
		} else {
			settledMs = 0
		}
	}

	for i, actor := range actors {
		result.Tracks[i].EndClearance = s.clearance(actor.component.Body.Position)
		result.Tracks[i].EndBlock, result.Tracks[i].EndQueueDepth = endBlock(actor, actors)
	}
	if breached {
		result.Vented = s.vented()
	}

	return result
}

// clearance returns the distance from a point to the outline of the nearest obstacle.
func (s *Simulation) clearance(p math.Vector) float32 {
	clearance := float32(stdmath.MaxFloat32)
	for _, obstacle := range s.obstacles {
		body := obstacle.component.Body
		for _, fixture := range body.Fixtures {
			outline := fixtureOutline(body, fixture)
			for i, v := range outline {
				clearance = min(clearance, math.PointToSegmentDistance(p, v, outline[(i+1)%len(outline)]))
			}
		}
	}

	return clearance
}

func (s *Simulation) snapshot(actor *actorState, actors []*actorState, timeMs int64) Frame {
	body := actor.component.Body

	frame := Frame{
		TimeMs:      timeMs,
		Position:    body.Position,
		Outline:     fixtureOutline(body, body.Fixtures[0]),
		OffMeshDist: s.offMeshDistance(body.Position),
		Speed:       body.LinearVelocity.Len(),
		Swept:       s.ctx.Swept(body.Position),
		Room:        s.ctx.Rooms.AtPoint(body.Position),
	}
	if actor.path != nil {
		frame.Waypoints = append([]math.Vector(nil), actor.path.Waypoints...)
		frame.BlockedMs = actor.path.BlockedMs
		frame.Avoiding = len(actor.path.BlockedSpots())
	}
	if target := actor.target(); target != nil {
		target := *target
		frame.Target = &target
	}

	for _, obstacle := range s.obstacles {
		if obstacle.component.CollisionsDisabled {
			continue
		}

		for _, fixture := range obstacle.component.Body.Fixtures {
			if physics.NewContact(body.Fixtures[0], body, fixture, obstacle.component.Body) != nil {
				frame.Touching = append(frame.Touching, obstacle.component.Body.Name)
				break
			}
		}
	}

	for _, other := range actors {
		if other == actor || other.component.CollisionsDisabled || actor.component.CollisionsDisabled {
			continue
		}

		otherBody := other.component.Body
		if physics.NewContact(body.Fixtures[0], body, otherBody.Fixtures[0], otherBody) != nil {
			frame.TouchingBodies = append(frame.TouchingBodies, other.spec.Name)
		}
	}

	return frame
}

func (s *Simulation) offMeshDistance(p math.Vector) float32 {
	minDist := float32(-1)
	for _, node := range s.ctx.Base.NavigationGraph.Nodes {
		vertices := node.Bound.Vertices

		var dist float32
		if len(vertices) == 3 {
			dist = node.Bound.DistanceTo(p)
		} else {
			// Door nodes are axis-aligned rectangles
			dist = math.BoundsOf(vertices...).DistanceTo(p)
		}

		if minDist < 0 || dist < minDist {
			minDist = dist
		}
	}

	return minDist
}

func fixtureOutline(body *physics.Body, fixture physics.Fixture) []math.Vector {
	outline := make([]math.Vector, 0, len(fixture.Vertices))
	for i := range fixture.Vertices {
		outline = append(outline, fixture.VertexInWorldSpace(body, i))
	}

	return outline
}

//
//

// Metrics summarizes one body's part in a run so that two runs can be compared
// without looking at images.
type Metrics struct {
	Stationary          bool    // true if the body was never sent anywhere
	ArrivedAtMs         int64   // -1 if the body still had somewhere to go when the run ended
	RemainingDist       float32 // distance from where the body ended up to the last position it was sent to
	ContactFrames       map[string]int
	ContactEpisodes     int
	BodyContactFrames   map[string]int // frames spent overlapping each of the other actors
	BodyContactEpisodes int
	StuckMs             int64 // time spent nearly stationary while it had somewhere to go
	OffMeshFrames       int   // frames where the body's center is more than 0.5 units outside the mesh
	MaxOffMeshDist      float32
	DistanceTraveled    float32
	PlannedDistance     float32 // length of the first planned path
	Displacement        float32 // furthest a scripted body was moved from the route it was given
	MaxBlockedMs        int64   // longest an npc was stopped by one body
	Reroutes            int     // number of times an npc started avoiding a spot it found blocked

	// What a burst of air did to the body. Displacement is in a straight line, from where
	// the body was when a burst first pushed on it to where it was when one last did.
	SweptMs           int64
	SweptDisplacement float32
	PeakSweptSpeed    float32
	EndRoom           rooms.ID
	EndedOutside      bool // true if the body ended the run off the floor of the base
}

const (
	// A body moving slower than constants.RestingSpeed for at least minStuckMs is stuck. An npc
	// slows to about 0.03 for a sharp corner and 0.045 before it reaches its target, and it
	// takes a moment to get moving.
	minStuckMs = int64(250)
)

func (t Track) Metrics() Metrics {
	metrics := Metrics{
		Stationary:        len(t.Actor.Inputs) == 0,
		ArrivedAtMs:       -1,
		ContactFrames:     map[string]int{},
		BodyContactFrames: map[string]int{},
	}

	route := []math.Vector{t.Actor.Start}
	for _, input := range t.Actor.Inputs {
		route = append(route, input.Target)
	}

	hadTarget := false
	touching, touchingBodies := false, false
	slowMs := int64(0)
	avoiding := 0
	prev := t.Actor.Start
	sweptFrom := prev

	for _, frame := range t.Frames {
		if frame.Swept {
			if metrics.SweptMs == 0 {
				sweptFrom = prev
			}
			metrics.SweptMs += constants.StepMs
			metrics.SweptDisplacement = frame.Position.Sub(sweptFrom).Len()
			metrics.PeakSweptSpeed = max(metrics.PeakSweptSpeed, frame.Speed)
		}
		metrics.EndRoom = frame.Room
		metrics.EndedOutside = frame.Room == rooms.Outside

		metrics.DistanceTraveled += frame.Position.Sub(prev).Len()
		prev = frame.Position

		if frame.Target != nil && !hadTarget && metrics.PlannedDistance == 0 {
			metrics.PlannedDistance = math.PathLength(frame.Position, frame.Waypoints)
		}
		if frame.Target == nil && hadTarget {
			metrics.ArrivedAtMs = frame.TimeMs
		}
		if frame.Target != nil {
			metrics.ArrivedAtMs = -1
		}
		hadTarget = frame.Target != nil

		for _, name := range frame.Touching {
			metrics.ContactFrames[name]++
		}
		if len(frame.Touching) > 0 && !touching {
			metrics.ContactEpisodes++
		}
		touching = len(frame.Touching) > 0

		for _, name := range frame.TouchingBodies {
			metrics.BodyContactFrames[name]++
		}
		if len(frame.TouchingBodies) > 0 && !touchingBodies {
			metrics.BodyContactEpisodes++
		}
		touchingBodies = len(frame.TouchingBodies) > 0

		if frame.Target != nil && frame.Speed < constants.RestingSpeed {
			slowMs += constants.StepMs
		} else {
			if slowMs >= minStuckMs {
				metrics.StuckMs += slowMs
			}
			slowMs = 0
		}

		metrics.MaxBlockedMs = max(metrics.MaxBlockedMs, frame.BlockedMs)
		if frame.Avoiding > avoiding {
			metrics.Reroutes++
		}
		avoiding = frame.Avoiding

		if frame.OffMeshDist > 0.5 {
			metrics.OffMeshFrames++
		}
		metrics.MaxOffMeshDist = max(metrics.MaxOffMeshDist, frame.OffMeshDist)

		if t.Actor.Scripted {
			metrics.Displacement = max(metrics.Displacement, math.DistanceToPath(frame.Position, route))
		}
	}
	if slowMs >= minStuckMs {
		metrics.StuckMs += slowMs
	}

	metrics.RemainingDist = prev.Sub(route[len(route)-1]).Len()
	return metrics
}
