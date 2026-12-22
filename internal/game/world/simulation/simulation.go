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
	"github.com/efritz/lunar-fever/internal/game/world/crew"
	"github.com/efritz/lunar-fever/internal/game/world/level"
	"github.com/efritz/lunar-fever/internal/game/world/motes"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
	"github.com/efritz/lunar-fever/internal/game/world/playstats"
	"github.com/efritz/lunar-fever/internal/game/world/systems"
)

// Simulation runs the gameplay update systems without a window or renderer. It drives
// the same physics, collision, door, and npc movement systems as the real game. Targets
// are written to each npc directly, since a click in the real game targets every npc at once.
type Simulation struct {
	// level is the level every scenario starts from. A scenario without a breach or a
	// release of poison runs on it and leaves it as it was.
	level level.Level

	// problems are what is wrong with the level that does not stop it being run.
	problems []error

	// options are what the world was made with, and what the world of a scenario of its own is
	// made with.
	options []world.Option

	ctx       *world.World
	systems   *system.Manager
	npc       *actorState // the scenario's own npc, which persists between runs
	obstacles []staticBody

	// breached is what the world last said of a breach.
	breached *world.WallBreachedEvent

	// infected are the scientists that the world has said were infected, which a run takes
	// the record of after each update.
	infected []entity.Entity

	// raised are the alarms that the world has said were raised, and answered the answers to them
	// that it has said ended, which a run takes the record of after each update.
	raised   []world.AlarmRaisedEvent
	answered []world.AlarmAnsweredEvent

	// ended is how the world last said the game ended, which a run clears when it starts.
	ended world.Outcome

	// statsEveryMs is how often a run takes a play stats sample (SampleStats), and zero when it
	// takes none. counter is what takes them, made with the world the first time a run asks.
	statsEveryMs int64
	counter      *playstats.Counter

	// actorAt is where each body of the scenario being run is among its actors.
	actorAt map[entity.Entity]int

	// near is scratch space for the entities whose bounds overlap those of the body being
	// measured, and nearActors for the actors among them, by their place among the actors.
	// gather adds what the body index visits to near, and is made once so that asking the
	// index allocates nothing.
	near       []entity.Entity
	nearActors []int
	gather     func(entity entity.Entity, bounds math.Rect) bool
}

// staticBody is a body that was on the map before anyone was put on it: a wall, a door, or
// a fixture.
type staticBody struct {
	entity    entity.Entity
	component *physics.PhysicsComponent
}

// OnMap returns a simulation of a map with nothing placed on it: New of a level that is its
// tiles alone.
func OnMap(tileMap *maps.TileMap, options ...world.Option) *Simulation {
	return New(level.Level{TileMap: tileMap}, options...)
}

// New returns a simulation of a level: its tiles and its base, which is everything the level
// places but for who is in it (level.PlaceBase). The simulator has actors of its own, and a
// scenario names them. The options are those of world.New, such as the seed that the motes of
// its world draw on. What is wrong with the level that does not stop it being run is
// Problems.
func New(lvl level.Level, options ...world.Option) *Simulation {
	var problems []error
	ctx, manager := systems.NewWorldWith(lvl.TileMap, func(w *world.World) { problems = level.PlaceBase(w, lvl) }, options...)

	var obstacles []staticBody
	for _, entity := range ctx.PhysicsCollection.Entities() {
		if component, ok := ctx.PhysicsComponentManager.GetComponent(entity); ok {
			obstacles = append(obstacles, staticBody{entity: entity, component: component})
		}
	}

	s := &Simulation{
		level:     lvl,
		problems:  problems,
		options:   options,
		ctx:       ctx,
		systems:   manager,
		obstacles: obstacles,
		actorAt:   map[entity.Entity]int{},
	}
	s.gather = func(entity entity.Entity, _ math.Rect) bool {
		s.near = append(s.near, entity)
		return true
	}
	s.npc = s.addActor(Actor{Name: "npc"})
	ctx.WallBreached.Subscribe(func(e world.WallBreachedEvent) { s.breached = &e })
	ctx.GameWon.Subscribe(func(world.GameWonEvent) { s.ended = world.Won })
	ctx.GameLost.Subscribe(func(world.GameLostEvent) { s.ended = world.Lost })
	ctx.EntityInfected.Subscribe(func(e world.EntityInfectedEvent) { s.infected = append(s.infected, e.Entity) })
	ctx.AlarmRaised.Subscribe(func(e world.AlarmRaisedEvent) { s.raised = append(s.raised, e) })
	ctx.AlarmAnswered.Subscribe(func(e world.AlarmAnsweredEvent) { s.answered = append(s.answered, e) })

	return s
}

// SampleStats has every run from now on take a play stats sample of the world every so many
// milliseconds of the run, and one more when it ends, into Result.Stats. Zero takes none.
func (s *Simulation) SampleStats(everyMs int64) {
	s.statsEveryMs = everyMs
}

// addActor creates a body with the same collider as every other scientist. A scripted body
// is a scientist that the npc movement system does not steer.
func (s *Simulation) addActor(spec Actor) *actorState {
	var entity entity.Entity
	if spec.Robot {
		entity = npc.CreateRobot(s.ctx, spec.Start)
	} else {
		entity = npc.Create(s.ctx, npc.Spawn{Role: spec.Role, StartStep: spec.StartStep})
	}

	actor := &actorState{spec: spec, entity: entity}
	actor.component, _ = s.ctx.PhysicsComponentManager.GetComponent(entity) //nolint:component_lookup // npc.Create adds it on the line above

	if spec.Carrier {
		s.ctx.TagManager.SetTag(entity, constants.TagPlayer)
		world.Infect(s.ctx, entity)
	}

	if spec.Scripted {
		s.ctx.GroupManager.RemoveGroup(entity, constants.GroupNpc)
		npc.NewComponents(s.ctx).RemoveComponent(entity)
	} else {
		actor.path, _ = npc.NewComponents(s.ctx).GetComponent(entity) //nolint:component_lookup // npc.Create adds it above
	}

	return actor
}

// Problems returns what is wrong with the level that does not stop it being run: an air lock
// that is not between two doorways, a vent with one end, and the rest of what
// level.PlaceBase reports.
func (s *Simulation) Problems() []error {
	return s.problems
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

	// The index is brought up to date while the npc is where it belongs, so that it is not
	// left holding the npc at a place it was only tried at.
	s.ctx.BodyIndex.Refresh()

	body.Position = position
	return len(s.snapshot(s.npc, nil, 0).Touching) == 0
}

// breathable returns true if a scientist at the given position has air to breathe.
func (s *Simulation) breathable(position math.Vector) bool {
	return s.ctx.RoomState(s.ctx.Rooms.AtPoint(position)).Pressure >= world.BreathablePressure
}

// ObstacleOutlines returns the world-space collider outline of every static body.
func (s *Simulation) ObstacleOutlines() (outlines [][]math.Vector, names []string) {
	for _, obstacle := range s.obstacles {
		body := obstacle.component.Body
		for _, fixture := range body.Fixtures {
			outlines = append(outlines, fixtureOutline(fixture))
			names = append(names, body.Name)
		}
	}

	return outlines, names
}

func (s *Simulation) Run(scenario Scenario) Result {
	// A breach changes the tile map, and with it the walls, the rooms, their air, and the
	// mesh. A carrier infects the npc of the simulation, and nothing cures it. Poison is left in the air, and infects whoever is in it later. None of that can
	// be put back, so the scenario gets a world of its own, built from a copy of the map as
	// it was, and this one is never breached or poisoned.
	if len(scenario.Breaches) > 0 || scenario.placesBase() || len(scenario.Releases) > 0 || scenario.hasCarrier() {
		options := slices.Clone(s.options)
		if scenario.Seed != 0 {
			options = append(options, world.WithSeed(scenario.Seed))
		}

		fork := New(scenario.laidOver(s.level, s.level.TileMap.Clone()), options...)
		fork.statsEveryMs = s.statsEveryMs
		if scenario.Setup != nil {
			scenario.Setup(fork.ctx)
		}
		result := fork.run(scenario)
		result.Problems = fork.Problems()
		result.world = fork

		return result
	}

	return s.run(scenario)
}

// name gives the scientists among the actors an identity from the crew of the seed of the
// world, in the order of the scenario, except that the carrier, who is the player's body, is the
// first of the crew and has the title of Patient Zero. A robot has none. Nothing the update
// reads depends on it.
func (s *Simulation) name(actors []*actorState) {
	people := crew.Draw(s.ctx.Seed(), len(actors))

	next := 0
	for _, actor := range actors {
		if actor.spec.Carrier {
			world.GiveIdentity(s.ctx, actor.entity, people[next], world.TitlePatientZero)
			next++
			break
		}
	}

	for _, actor := range actors {
		if actor.spec.Robot || actor.spec.Carrier {
			continue
		}

		world.GiveIdentity(s.ctx, actor.entity, people[next], "")
		next++
	}
}

func (s *Simulation) run(scenario Scenario) Result {
	s.npc.spec = Actor{Name: "npc", Start: scenario.Start, Inputs: scenario.Inputs, Behavior: scenario.Behavior, Wears: scenario.Wears, Suspicion: scenario.Suspicion}

	actors := []*actorState{s.npc}
	for _, spec := range scenario.Others {
		actors = append(actors, s.addActor(spec))
	}
	defer func() {
		for _, actor := range actors[1:] {
			s.ctx.EntityManager.Remove(actor.entity)
		}
	}()

	clear(s.actorAt)
	for i, actor := range actors {
		s.actorAt[actor.entity] = i
	}
	s.name(actors)

	result := Result{}
	arrivals := newVentWatch(s.ctx)
	suspicions := newSuspicionWatch(s.ctx, actors)
	routines := newRoutineWatch(s.ctx, actors)
	robots := newRobotWatch(s.ctx, actors)
	answers := newAnswerWatch(s.ctx, actors)

	for _, actor := range actors {
		actor.reset(s.ctx)
		result.Tracks = append(result.Tracks, Track{Actor: actor.spec})
	}

	pending := slices.Clone(scenario.Breaches)
	slices.SortStableFunc(pending, func(a, b Breach) int { return cmp.Compare(a.AtMs, b.AtMs) })
	breached := false

	releases := slices.Clone(scenario.Releases)
	slices.SortStableFunc(releases, func(a, b Release) int { return cmp.Compare(a.AtMs, b.AtMs) })
	s.infected = s.infected[:0]
	s.raised = s.raised[:0]
	s.answered = s.answered[:0]
	s.ended = world.Playing
	result.OutcomeAtMs = -1

	stats := s.statsCounter()
	nextStatsMs := s.statsEveryMs

	settledMs := int64(0)
	for timeMs := int64(0); timeMs < scenario.DurationMs; timeMs += constants.StepMs {
		for len(pending) > 0 && pending[0].AtMs <= timeMs {
			record := s.breach(pending[0], timeMs)
			result.Breaches = append(result.Breaches, record)
			breached = breached || record.Applied
			pending = pending[1:]
		}

		for len(releases) > 0 && releases[0].AtMs <= timeMs {
			result.Releases = append(result.Releases, s.release(releases[0], timeMs))
			releases = releases[1:]
		}

		for _, actor := range actors {
			actor.advance(timeMs)
			s.infect(actor, actors)
			s.raise(actor)
		}

		s.systems.Process(constants.StepMs)
		result.Infections = append(result.Infections, s.infections(actors, timeMs+constants.StepMs)...)
		result.Alarms = append(result.Alarms, s.alarms(actors, timeMs+constants.StepMs)...)
		answering := answers.watch(s.answered, timeMs+constants.StepMs)
		s.answered = s.answered[:0]

		if s.ended != world.Playing && result.OutcomeAtMs < 0 {
			result.Outcome, result.OutcomeAtMs = s.ended, timeMs+constants.StepMs
		}

		if stats != nil && timeMs+constants.StepMs >= nextStatsMs {
			result.Stats = append(result.Stats, stats.Take())
			nextStatsMs += s.statsEveryMs
		}

		result.VentArrivals = arrivals.watch(result.VentArrivals, timeMs+constants.StepMs)
		suspicious := suspicions.watch(timeMs + constants.StepMs)
		routines.watch(timeMs + constants.StepMs)
		robots.watch(timeMs + constants.StepMs)

		if scenario.Each != nil {
			scenario.Each(s.ctx, timeMs+constants.StepMs)
		}

		for _, lock := range s.ctx.AirLocks() {
			if s.ctx.DoorwayOpen(lock, 0) && s.ctx.DoorwayOpen(lock, 1) {
				result.OpenTogetherMs += constants.StepMs
			}
		}

		// A run with a breach or a release still to come, air still on the move, or poison
		// still in it, is not over
		// An infection under way is not over either
		_, infecting := s.ctx.Infecting()
		// Nor is one in which an npc is still suspicious, which falls in time, or answers an alarm
		settled := len(pending) == 0 && len(releases) == 0 && len(s.ctx.Bursts) == 0 && s.ctx.Motes.Count(motes.Poison) == 0 && !infecting && !suspicious && !answering

		// The npcs were turned after the collision system last looked at the bodies, and
		// what is measured below is asked of the index.
		s.ctx.BodyIndex.Refresh()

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

	// The end of a run is sampled as the end of a game is, unless it fell on a sample
	if stats != nil && (len(result.Stats) == 0 || result.Stats[len(result.Stats)-1].ClockMs != s.ctx.Clock()) {
		result.Stats = append(result.Stats, stats.Take())
	}

	result.Hosts = s.ctx.Hosts()
	_, result.HasPlayer = s.ctx.Controlled()
	result.Suspicions = suspicions.records()
	result.Routines = routines.recordsOf()
	result.Robots = robots.records
	result.Answers = answers.records

	return result
}

// statsCounter returns the counter of the world's play stats with its counts cleared, so that what
// an earlier run on the world did is not counted in this one, and nil if no samples are asked for.
func (s *Simulation) statsCounter() *playstats.Counter {
	if s.statsEveryMs <= 0 {
		return nil
	}

	if s.counter == nil {
		s.counter = playstats.NewCounter(s.ctx)
	}
	s.counter.Take()

	return s.counter
}

// infect has a carrier that is to infect an actor begin on them, if nobody is being infected and it
// can.
func (s *Simulation) infect(carrier *actorState, actors []*actorState) {
	if carrier.spec.Infects == "" {
		return
	}

	if _, infecting := s.ctx.Infecting(); infecting {
		return
	}

	for _, target := range actors {
		if target.spec.Name == carrier.spec.Infects {
			world.StartInfection(s.ctx, carrier.entity, target.entity)
			return
		}
	}
}

// raise has a carrier that is to raise an alarm raise it, once, when it is within reach of it.
func (s *Simulation) raise(carrier *actorState) {
	if carrier.spec.Raises == nil || carrier.raised {
		return
	}

	tile := *carrier.spec.Raises
	alarm, ok := s.ctx.AlarmOn(tile)
	if !ok {
		return
	}

	target := world.Interactable{Kind: world.InteractableAlarm, Position: alarm.Position, Tile: tile}
	if world.InReachOf(s.ctx, carrier.entity, target) && world.Interact(s.ctx, carrier.entity, target, world.ActionRaiseAlarm) {
		carrier.raised = true
	}
}

// clearance returns the distance from a point to the outline of the nearest obstacle.
func (s *Simulation) clearance(p math.Vector) float32 {
	clearance := float32(stdmath.MaxFloat32)
	for _, obstacle := range s.obstacles {
		body := obstacle.component.Body
		for _, fixture := range body.Fixtures {
			outline := fixtureOutline(fixture)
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
		Outline:     fixtureOutline(body.Fixtures[0]),
		OffMeshDist: s.offMeshDistance(body.Position),
		Speed:       body.LinearVelocity.Len(),
		Swept:       s.ctx.Swept(body.Position),
		Room:        s.ctx.Rooms.AtPoint(body.Position),
	}
	if healthComponent, ok := s.ctx.HealthComponentManager.GetComponent(actor.entity); ok {
		frame.Health = healthComponent.Health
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

	// A body touches very few of the bodies of a map, and working out a contact is most of
	// what a run costs, so one is asked for only where the bounds of the two overlap, which
	// the body index finds without looking at every body. Shapes that touch have bounds
	// that do, so nothing that is a contact is passed over. The index holds every other
	// body where it is: only the body being measured may have been moved since it looked
	// (IsClear), and the bounds asked about are worked out from where that body is now.
	s.near, s.nearActors = s.near[:0], s.nearActors[:0]
	s.ctx.BodyIndex.Query(body.CoverBound(), s.gather)

	// What is touched is listed in the order of the obstacles and then of the actors,
	// which is not the order the index visits them in.
	slices.SortFunc(s.near, func(a, b entity.Entity) int { return cmp.Compare(a.ID, b.ID) })

	for _, near := range s.near {
		if i, ok := s.actorAt[near]; ok {
			if actors != nil && near != actor.entity {
				s.nearActors = append(s.nearActors, i)
			}

			continue
		}

		// The obstacles are in the order of their ids, as the collection they were read
		// from is. An entity that is neither an actor nor an obstacle is something put on
		// the map since, which is not measured against.
		i, ok := slices.BinarySearchFunc(s.obstacles, near.ID, func(obstacle staticBody, id int64) int {
			return cmp.Compare(obstacle.entity.ID, id)
		})
		if !ok || s.obstacles[i].component.CollisionsDisabled {
			continue
		}

		obstacle := s.obstacles[i].component.Body
		for _, fixture := range obstacle.Fixtures {
			if _, ok := physics.NewContact(body.Fixtures[0], fixture); ok {
				frame.Touching = append(frame.Touching, obstacle.Name)
				break
			}
		}
	}

	slices.Sort(s.nearActors)

	for _, i := range s.nearActors {
		other := actors[i]
		if other.component.CollisionsDisabled || actor.component.CollisionsDisabled {
			continue
		}

		if _, ok := physics.NewContact(body.Fixtures[0], other.component.Body.Fixtures[0]); ok {
			frame.TouchingBodies = append(frame.TouchingBodies, other.spec.Name)
		}
	}

	return frame
}

// offMeshDistance returns how far a point is from the navigation mesh and its doorways.
func (s *Simulation) offMeshDistance(p math.Vector) float32 {
	return s.ctx.Mesh().Distance(p)
}

func fixtureOutline(fixture physics.Fixture) []math.Vector {
	outline := make([]math.Vector, 0, len(fixture.Vertices))
	for i := range fixture.Vertices {
		outline = append(outline, fixture.VertexInWorldSpace(i))
	}

	return outline
}
