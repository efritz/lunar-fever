package gameplay

import (
	stdmath "math"
	"sort"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine"
	"github.com/efritz/lunar-fever/internal/engine/camera"
	"github.com/efritz/lunar-fever/internal/engine/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/ecs/system"
	"github.com/efritz/lunar-fever/internal/engine/input"
	"github.com/efritz/lunar-fever/internal/engine/physics"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

// SimulationStepMs matches the fixed update step of the real game loop.
const SimulationStepMs = int64(1000 / 120)

// Simulation runs the gameplay update systems without a window or renderer. It drives
// the same physics, collision, door, and npc movement systems as the real game. Targets
// are written to each npc directly, since a click in the real game targets every npc at once.
type Simulation struct {
	ctx       *GameContext
	systems   *system.Manager
	npc       *simulationActor // the scenario's own npc, which persists between runs
	obstacles []simulationObstacle
}

type simulationObstacle struct {
	component *physics.PhysicsComponent
}

type simulationActor struct {
	spec        SimulationActor
	entity      entity.Entity
	component   *physics.PhysicsComponent
	path        *PathfindingComponent // nil for scripted bodies
	inputs      []SimulationInput     // inputs not yet acted on
	destination *math.Vector          // where a scripted body is currently walking to
}

// SimulationInput directs a body to a world position. An npc is given the position as its
// target at the given time, replacing any target it already has. A scripted body walks to
// its positions in order, leaving for each one no earlier than the given time.
type SimulationInput struct {
	AtMs   int64
	Target math.Vector
}

// SimulationActor is a body sharing the map with the scenario's npc. It is either another
// npc or a scripted body standing in for the player: one that walks in straight lines, makes
// no attempt to avoid anything, and stands still once it runs out of inputs.
type SimulationActor struct {
	Name     string
	Start    math.Vector
	Inputs   []SimulationInput
	Scripted bool
	Behavior NpcBehavior // ignored by scripted bodies
}

type SimulationScenario struct {
	Name       string
	Start      math.Vector
	Inputs     []SimulationInput
	Behavior   NpcBehavior
	Others     []SimulationActor
	DurationMs int64

	// RemoveArrived takes an npc off the map once it has nowhere left to go: nothing collides
	// with it or keeps clear of it from then on. Comparing a run with and without it shows
	// how much of the trouble in the run comes from npcs standing where they arrived.
	RemoveArrived bool
}

// SimulationFrame is a snapshot of one body taken after each update step.
type SimulationFrame struct {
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
}

// SimulationTrack is the history of one body over a run.
type SimulationTrack struct {
	Actor  SimulationActor
	Frames []SimulationFrame

	// EndClearance is the distance from where the body ended up to the nearest obstacle. A
	// body in the middle of a one-tile corridor or a doorway is under 32 units from a wall.
	EndClearance float32

	// EndBlock is what stopped an npc that still had somewhere to go when the run ended.
	EndBlock SimulationBlock

	// EndQueueDepth is the number of npcs between this one and the body at the head of the
	// queue it ended in. It is zero for an npc stopped by that body directly.
	EndQueueDepth int
}

// SimulationBlock says what an npc that did not arrive was stopped by at the end of a run. An
// npc stopped by another stopped npc is traced back to whatever is at the head of the queue.
type SimulationBlock int

const (
	// SimulationBlockNone is an npc that arrived, or was never sent anywhere.
	SimulationBlockNone SimulationBlock = iota

	// SimulationBlockMoving is an npc that was not stopped by a body when the run ended. It
	// was still on its way, usually by a detour.
	SimulationBlockMoving

	// SimulationBlockIdle is an npc stopped by a body that had nowhere to go, or queued
	// behind one that was.
	SimulationBlockIdle

	// SimulationBlockDeadlock is an npc in, or queued behind, a ring of npcs that have each
	// stopped for the next.
	SimulationBlockDeadlock

	// SimulationBlockBusy is an npc stopped by, or queued behind, a body that still had
	// somewhere to go and was not itself stopped by a body.
	SimulationBlockBusy
)

func (b SimulationBlock) String() string {
	return [...]string{"none", "moving", "idle", "deadlock", "busy"}[b]
}

// endBlock traces what an actor is stopped by through the actors that are stopped in turn.
// The second value is the number of actors between this one and the head of its queue.
func endBlock(actor *simulationActor, actors []*simulationActor) (SimulationBlock, int) {
	if actor.path == nil || actor.target() == nil {
		return SimulationBlockNone, 0
	}
	if actor.path.BlockedMs == 0 {
		return SimulationBlockMoving, 0
	}

	first := actor
	seen := map[*simulationActor]struct{}{actor: {}}
	for depth := 0; ; depth++ {
		var blocker *simulationActor
		for _, other := range actors {
			if other.entity == actor.path.BlockedBy {
				blocker = other
			}
		}

		switch {
		case blocker == nil:
			return SimulationBlockBusy, depth
		case blocker.target() == nil:
			return SimulationBlockIdle, depth
		case blocker.path == nil || blocker.path.BlockedMs == 0:
			return SimulationBlockBusy, depth
		}

		if blocker == first {
			// The actor is part of the ring, not queued behind it
			return SimulationBlockDeadlock, 0
		}
		if _, ok := seen[blocker]; ok {
			return SimulationBlockDeadlock, depth + 1
		}
		seen[blocker] = struct{}{}
		actor = blocker
	}
}

type SimulationResult struct {
	Scenario SimulationScenario
	Tracks   []SimulationTrack // the scenario's own npc comes first
}

func NewSimulation(tileMap *maps.TileMap) *Simulation {
	engineCtx := &engine.Context{
		InputContext: input.Context{
			Keyboard: input.NewKeyboardState(),
			Mouse:    input.NewMouseState(),
		},
		Camera: camera.NewCamera(),
	}

	ctx := NewGameContext(engineCtx, tileMap, maps.ConstructBase(tileMap))

	systems := system.NewManager()
	systems.Add(physics.NewPhysicsComponentSystem(ctx.EventManager, ctx.ComponentManager), 0)
	systems.Add(physics.NewCollisionResolution(ctx.EventManager, ctx.ComponentManager), 0)
	systems.Add(NewDoorOpenerSystem(ctx), 0)
	systems.Add(NewNpcMovementSystem(ctx), 0)

	createWalls(ctx)
	createFixtures(ctx)
	systems.Init()

	var obstacles []simulationObstacle
	for _, entity := range ctx.PhysicsCollection.Entities() {
		if component, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok {
			obstacles = append(obstacles, simulationObstacle{component: component})
		}
	}

	s := &Simulation{
		ctx:       ctx,
		systems:   systems,
		obstacles: obstacles,
	}
	s.npc = s.addActor(SimulationActor{Name: "npc"})

	return s
}

// addActor creates a body with the same collider as every other scientist. A scripted body
// is a scientist that the npc movement system does not steer.
func (s *Simulation) addActor(spec SimulationActor) *simulationActor {
	existing := map[int64]struct{}{}
	for _, entity := range s.ctx.NpcCollection.Entities() {
		existing[entity.ID] = struct{}{}
	}

	createScientist(s.ctx, NpcSpawn{})

	for _, entity := range s.ctx.NpcCollection.Entities() {
		if _, ok := existing[entity.ID]; ok {
			continue
		}

		actor := &simulationActor{spec: spec, entity: entity}
		actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity)

		if spec.Scripted {
			s.ctx.GroupManager.RemoveGroup(entity, "npc")
			s.ctx.PathfindingComponentManager.RemoveComponent(entity)
		} else {
			actor.path, _ = s.ctx.PathfindingComponentManager.GetComponent(entity)
		}

		return actor
	}

	panic("scientist was not created")
}

func (a *simulationActor) reset() {
	body := a.component.Body
	body.Position = a.spec.Start
	body.LinearVelocity = math.Vector{}
	body.AngularVelocity = 0
	body.SetOrient(0)
	a.component.CollisionsDisabled = false

	a.inputs = a.spec.Inputs
	a.destination = nil
	if a.path != nil {
		a.path.Target = nil
		a.path.Waypoints = nil
		a.path.Behavior = a.spec.Behavior
		a.path.BlockedMs = 0
		a.path.StuckMs = 0
		a.path.destination = nil
		a.path.destinationCooldownMs = 0
		a.path.laneRetreat = -1
		a.path.blockedSpots = nil
		a.path.stepAside = nil
		a.path.stepAsideCooldownMs = 0
		a.path.stepAsideForLane = false
	}
}

func (a *simulationActor) target() *math.Vector {
	if a.path != nil {
		return a.path.Target
	}

	return a.destination
}

func (a *simulationActor) idle() bool {
	return len(a.inputs) == 0 && a.target() == nil
}

const (
	// These mirror the player movement system: a walking player blends toward its walking
	// speed, and an idle one brakes.
	scriptedWalkSpeed  = float32(0.35)
	scriptedWalkBlend  = float32(4)
	scriptedBrakeBlend = float32(8)

	// scriptedArrivalRadius is how close a scripted body gets to a position before moving on.
	scriptedArrivalRadius = float32(8)
)

// advance acts on the inputs that have come due, and steers a scripted body.
func (a *simulationActor) advance(timeMs int64) {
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

	dt := float32(SimulationStepMs) / 1000
	if a.destination == nil {
		body.LinearVelocity = body.LinearVelocity.Muls(1 - dt*scriptedBrakeBlend)
		body.AngularVelocity *= 1 - dt*scriptedBrakeBlend
		return
	}

	direction := a.destination.Sub(body.Position).Normalize()
	body.LinearVelocity = body.LinearVelocity.
		Muls(1 - dt*scriptedWalkBlend).
		Add(direction.Muls(scriptedWalkSpeed * dt * scriptedWalkBlend))
	body.SetOrient(math.Atan232(direction.Y, direction.X) + stdmath.Pi/2) // sprites face up at zero rotation
}

func (s *Simulation) Base() *maps.Base {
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

	sort.Slice(centroids, func(i, j int) bool {
		if centroids[i].X != centroids[j].X {
			return centroids[i].X < centroids[j].X
		}
		return centroids[i].Y < centroids[j].Y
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

func (s *Simulation) Run(scenario SimulationScenario) SimulationResult {
	s.npc.spec = SimulationActor{Name: "npc", Start: scenario.Start, Inputs: scenario.Inputs, Behavior: scenario.Behavior}

	actors := []*simulationActor{s.npc}
	for _, spec := range scenario.Others {
		actors = append(actors, s.addActor(spec))
	}
	defer func() {
		for _, actor := range actors[1:] {
			s.ctx.EntityManager.Remove(actor.entity)
		}
	}()

	result := SimulationResult{Scenario: scenario}
	for _, actor := range actors {
		actor.reset()
		result.Tracks = append(result.Tracks, SimulationTrack{Actor: actor.spec})
	}

	settledMs := int64(0)
	for timeMs := int64(0); timeMs < scenario.DurationMs; timeMs += SimulationStepMs {
		for _, actor := range actors {
			actor.advance(timeMs)
		}

		s.systems.Process(SimulationStepMs)

		settled := true
		for i, actor := range actors {
			result.Tracks[i].Frames = append(result.Tracks[i].Frames, s.snapshot(actor, actors, timeMs+SimulationStepMs))
			settled = settled && actor.idle()

			if scenario.RemoveArrived && actor.path != nil && len(actor.spec.Inputs) > 0 && actor.idle() {
				actor.component.CollisionsDisabled = true
			}
		}

		// Stop shortly after every body has settled at its final target
		if settled {
			settledMs += SimulationStepMs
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
				clearance = math.Min(clearance, pointToSegmentDistance(p, v, outline[(i+1)%len(outline)]))
			}
		}
	}

	return clearance
}

func (s *Simulation) snapshot(actor *simulationActor, actors []*simulationActor, timeMs int64) SimulationFrame {
	body := actor.component.Body

	frame := SimulationFrame{
		TimeMs:      timeMs,
		Position:    body.Position,
		Outline:     fixtureOutline(body, body.Fixtures[0]),
		OffMeshDist: s.offMeshDistance(body.Position),
		Speed:       body.LinearVelocity.Len(),
	}
	if actor.path != nil {
		frame.Waypoints = append([]math.Vector(nil), actor.path.Waypoints...)
		frame.BlockedMs = actor.path.BlockedMs
		frame.Avoiding = len(actor.path.blockedSpots)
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
			dist = pointToTriangleDistance(p, vertices[0], vertices[1], vertices[2])
		} else {
			// Door nodes are axis-aligned rectangles
			minX, minY, maxX, maxY := vertices[0].X, vertices[0].Y, vertices[0].X, vertices[0].Y
			for _, v := range vertices {
				minX, minY = math.Min(minX, v.X), math.Min(minY, v.Y)
				maxX, maxY = math.Max(maxX, v.X), math.Max(maxY, v.Y)
			}

			dx := math.Max(0, math.Max(minX-p.X, p.X-maxX))
			dy := math.Max(0, math.Max(minY-p.Y, p.Y-maxY))
			dist = math.Vector{X: dx, Y: dy}.Len()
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

// SimulationMetrics summarizes one body's part in a run so that two runs can be compared
// without looking at images.
type SimulationMetrics struct {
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
}

const (
	// A body moving slower than stuckSpeed for at least minStuckMs is stuck. An npc slows to
	// about 0.03 for a sharp corner and 0.045 before it reaches its target, and it takes a
	// moment to get moving.
	stuckSpeed = float32(0.02)
	minStuckMs = int64(250)
)

func (t SimulationTrack) Metrics() SimulationMetrics {
	metrics := SimulationMetrics{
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

	for _, frame := range t.Frames {
		metrics.DistanceTraveled += frame.Position.Sub(prev).Len()
		prev = frame.Position

		if frame.Target != nil && !hadTarget && metrics.PlannedDistance == 0 {
			from := frame.Position
			for _, waypoint := range frame.Waypoints {
				metrics.PlannedDistance += waypoint.Sub(from).Len()
				from = waypoint
			}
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

		if frame.Target != nil && frame.Speed < stuckSpeed {
			slowMs += SimulationStepMs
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
		metrics.MaxOffMeshDist = math.Max(metrics.MaxOffMeshDist, frame.OffMeshDist)

		if t.Actor.Scripted {
			metrics.Displacement = math.Max(metrics.Displacement, distanceToRoute(frame.Position, route))
		}
	}
	if slowMs >= minStuckMs {
		metrics.StuckMs += slowMs
	}

	metrics.RemainingDist = prev.Sub(route[len(route)-1]).Len()
	return metrics
}

func distanceToRoute(p math.Vector, route []math.Vector) float32 {
	dist := p.Sub(route[0]).Len()
	for i := 1; i < len(route); i++ {
		if !route[i-1].Equal(route[i]) {
			dist = math.Min(dist, pointToSegmentDistance(p, route[i-1], route[i]))
		}
	}

	return dist
}
