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

	// bound is what coverBound last worked out, for the body where it then lay.
	bound       math.Rect
	position    math.Vector
	orientation float32
	bounded     bool
}

// coverBound returns the bounds of the body in the world. Nearly every obstacle is a wall
// that never moves, so they are worked out again only for a body that has moved or turned.
func (b *staticBody) coverBound() math.Rect {
	body := b.component.Body
	if !b.bounded || b.position != body.Position || b.orientation != body.Orient {
		b.bound, b.position, b.orientation, b.bounded = body.CoverBound(), body.Position, body.Orient, true
	}

	return b.bound
}

func New(tileMap *maps.TileMap) *Simulation {
	ctx, manager := systems.NewWorld(tileMap)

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

	// A body touches very few of the obstacles of a map, and working out a contact is most
	// of what a run costs, so one is asked for only where the bounds of the two overlap.
	// Shapes that touch have bounds that do, so nothing that was a contact is passed over.
	bound := body.CoverBound()

	for i := range s.obstacles {
		obstacle := &s.obstacles[i]
		if obstacle.component.CollisionsDisabled || !bound.Intersects(obstacle.coverBound()) {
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
