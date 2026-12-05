package report

import (
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
	"github.com/stretchr/testify/assert"
)

// The text of a simulator run is compared before and after a change to npc movement, so
// what a line says of an npc is part of what the simulator is for.
func TestMetrics(t *testing.T) {
	metrics := simulation.Metrics{
		ArrivedAtMs:         4200,
		ContactFrames:       map[string]int{constants.KindWall: 3, constants.KindDoor: 2},
		ContactEpisodes:     2,
		BodyContactFrames:   map[string]int{"npc-2": 7},
		BodyContactEpisodes: 1,
		StuckMs:             250,
		MaxBlockedMs:        1500,
		Reroutes:            2,
		OffMeshFrames:       4,
		MaxOffMeshDist:      1.26,
		DistanceTraveled:    410.4,
		PlannedDistance:     399.6,
	}
	assert.Equal(t,
		"arrived 4200ms | obstacle contact 5 frames in 2 episodes | body contact 7 frames in 1 episodes | stuck 250ms | blocked up to 1500ms, rerouted 2 times | 4 off-mesh frames (max 1.3) | traveled 410, planned 400",
		Metrics(metrics),
	)

	metrics.ArrivedAtMs = -1
	metrics.RemainingDist = 87.6
	assert.Contains(t, Metrics(metrics), "never arrived (ended 88 away) | obstacle contact 5 frames")

	// An npc that arrives the moment the run begins has arrived
	metrics.ArrivedAtMs = 0
	assert.Contains(t, Metrics(metrics), "arrived 0ms | ")
}

func TestScripted(t *testing.T) {
	metrics := simulation.Metrics{Stationary: true, ArrivedAtMs: -1, Displacement: 12.4, StuckMs: 0, DistanceTraveled: 3.2}
	assert.Equal(t, "standing | pushed up to 12 off its route | stuck 0ms | traveled 3", Scripted(metrics))

	metrics = simulation.Metrics{ArrivedAtMs: 2500, Displacement: 0.2, StuckMs: 500, DistanceTraveled: 192}
	assert.Equal(t, "arrived 2500ms | pushed up to 0 off its route | stuck 500ms | traveled 192", Scripted(metrics))

	metrics = simulation.Metrics{ArrivedAtMs: -1, RemainingDist: 64.2, DistanceTraveled: 100}
	assert.Equal(t, "never arrived (ended 64 away) | pushed up to 0 off its route | stuck 0ms | traveled 100", Scripted(metrics))
}

func TestBreach(t *testing.T) {
	record := simulation.BreachRecord{
		Breach:  simulation.Breach{AtMs: 7000, EdgeRef: maps.EdgeRef{Row: 1, Col: 5, Edge: maps.EastEdge}},
		TimeMs:  7000,
		Applied: true,
		Sides:   [2]air.Side{{Room: 1, Pressure: 0}, {Room: 4, Pressure: 1}},
		Merges:  []rooms.Merge{{From: 4, Into: 1}},
		Rooms:   3,
	}
	assert.Equal(t, "7000ms (1,5) east | room 1 at 0.00 / room 4 at 1.00 | room 4 into room 1 | 3 rooms", Breach(record))

	record = simulation.BreachRecord{
		Breach:  simulation.Breach{AtMs: 500, EdgeRef: maps.EdgeRef{Row: 0, Col: 1, Edge: maps.SouthEdge}},
		TimeMs:  504,
		Applied: true,
		Sides:   [2]air.Side{{Room: rooms.Outside}, {Room: 1, Pressure: 1}},
		Rooms:   4,
	}
	assert.Equal(t, "504ms (0,1) south | outside / room 1 at 1.00 | no rooms merged | 4 rooms", Breach(record))

	record.Applied = false
	assert.Equal(t, "504ms (0,1) south | nothing on that edge", Breach(record))
}

func TestSwept(t *testing.T) {
	metrics := simulation.Metrics{SweptMs: 1288, SweptDisplacement: 117.6, PeakSweptSpeed: 0.1864, EndedOutside: true}
	assert.Equal(t, "1288ms | displaced 118 | peak speed 0.186 | ended outside", Swept(metrics))

	metrics.EndedOutside, metrics.EndRoom = false, 3
	assert.Equal(t, "1288ms | displaced 118 | peak speed 0.186 | ended in room 3", Swept(metrics))
}

func TestSummary(t *testing.T) {
	summary := simulation.Summary{
		Scenarios:             3,
		Arrived:               2,
		TotalArrivalMs:        9000,
		Npcs:                  7,
		NpcsArrived:           4,
		ObstacleContactFrames: 5,
		BodyContactFrames:     11,
		StuckMs:               750,
		BlockedConfined:       2,
		BlockedOpen:           1,
		Blocked:               map[simulation.Block]int{simulation.BlockIdle: 1, simulation.BlockDeadlock: 1, simulation.BlockMoving: 1},
		Queued:                map[simulation.Block]int{simulation.BlockDeadlock: 1},
		Steps:                 4200,
	}
	whole := "3 scenarios, 2 arrived after 4500ms on average\n" +
		"7 npcs, 4 arrived, 5 obstacle contact frames, 11 body contact frames, 750ms stuck in total\n" +
		"2 npcs ended blocked within 32 units of an obstacle, 1 ended blocked in the open\n" +
		"of those: 1 behind an idle body (0 queued), 1 deadlocked (1 queued), 0 behind a busy body (0 queued), 1 still moving\n" +
		"4200 update steps\n"
	assert.Equal(t, whole, Summary(summary))

	// The totals of runs without a breach are compared before and after a change, so only a
	// run with one adds a line to them
	summary.Breaches, summary.Outside = 1, 2
	assert.Equal(t, whole+"1 breaches, 2 bodies ended outside\n", Summary(summary))
}

func TestAir(t *testing.T) {
	result := simulation.Result{Tracks: make([]simulation.Track, 2)}
	assert.Equal(t, "no room lost air | 0 of 2 bodies outside | peak swept speed 0.000", Air(result))

	result.Vented = []simulation.RoomEnd{{ID: 1, Pressure: 0}, {ID: 4, Pressure: 0.5}}
	assert.Equal(t, "room 1 at 0.00, room 4 at 0.50 | 0 of 2 bodies outside | peak swept speed 0.000", Air(result))
}

func TestPoison(t *testing.T) {
	result := simulation.Result{
		Tracks: make([]simulation.Track, 5),
		Releases: []simulation.ReleaseRecord{
			{Release: simulation.Release{Count: 80}, TimeMs: 504, Made: 80},
			{Release: simulation.Release{Count: 40}, TimeMs: 2000, Made: 12},
			{Release: simulation.Release{Count: 5}, TimeMs: 3000},
		},
		Infections: []simulation.InfectionRecord{{Actor: "npc-2", TimeMs: 1088}, {Actor: "npc-3", TimeMs: 1176}},
	}

	assert.Equal(t, "released 80 at 504ms, 12 at 2000ms | 2 of 5 bodies infected", Poison(result))
	assert.Equal(t, "npc-2 at 1088ms", Infection(result.Infections[0]))
}

func TestSummaryOfPoison(t *testing.T) {
	summary := simulation.Summary{Releases: 3, Infected: 4}

	// Only a run with poison adds a line, so that the totals of the others stay what they were
	assert.Equal(t, Summary(simulation.Summary{})+"3 releases of poison, 4 bodies infected\n", Summary(summary))
}
