package simulation

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// RobotEvent is something a robot of a run did, and when: it went to a room ("goes to room 4"),
// began to sweep one ("sweeps room 4"), finished one ("cleaned room 4"), fled a body ("flees
// carrier"), or was calm again ("calm").
type RobotEvent struct {
	What string
	AtMs int64
}

// RobotRecord says what a robot of a run did, in order, and the longest it was stopped by a body
// in its way (PathfindingComponent.BlockedMs) before it went round.
type RobotRecord struct {
	Actor            string
	Events           []RobotEvent
	LongestBlockedMs int64
}

// robotWatch notes what each robot of a run does, by what its component says at the end of each
// update.
type robotWatch struct {
	ctx     *world.World
	actors  []*actorState
	at      []int
	records []RobotRecord

	// was is what each robot's component said at the end of the update before.
	was []world.RobotComponent
}

func newRobotWatch(ctx *world.World, actors []*actorState) *robotWatch {
	w := &robotWatch{ctx: ctx, actors: actors}
	for i, actor := range actors {
		if actor.spec.Robot {
			w.at = append(w.at, i)
			w.records = append(w.records, RobotRecord{Actor: actor.spec.Name})
			w.was = append(w.was, world.RobotComponent{})
		}
	}

	return w
}

// watch notes what each robot did in the update that ended at a time.
func (w *robotWatch) watch(timeMs int64) {
	for j, i := range w.at {
		actor := w.actors[i]
		component, ok := w.ctx.RobotComponentManager.GetComponent(actor.entity)
		if !ok {
			continue
		}

		record, was := &w.records[j], &w.was[j]
		note := func(what string) { record.Events = append(record.Events, RobotEvent{What: what, AtMs: timeMs}) }

		if len(component.Cleaned) > len(was.Cleaned) {
			note(fmt.Sprintf("cleaned room %d", component.Cleaned[len(component.Cleaned)-1]))
		}
		if component.Room != rooms.Outside && (component.Room != was.Room || component.Sweeping != was.Sweeping) {
			if component.Sweeping {
				note(fmt.Sprintf("sweeps room %d", component.Room))
			} else {
				note(fmt.Sprintf("goes to room %d", component.Room))
			}
		}
		if component.Fleeing && !was.Fleeing {
			note("flees " + w.nameOf(component))
		}
		if !component.Fleeing && was.Fleeing {
			note("calm")
		}

		if actor.path != nil {
			record.LongestBlockedMs = max(record.LongestBlockedMs, actor.path.BlockedMs)
		}

		*was = *component
		was.Cleaned = append(was.Cleaned[:0], component.Cleaned...)
	}
}

// nameOf returns the name of the actor that a robot flees, or "someone" for a body that is none.
func (w *robotWatch) nameOf(component *world.RobotComponent) string {
	for _, actor := range w.actors {
		if actor.entity == component.FleeingFrom {
			return actor.spec.Name
		}
	}

	return "someone"
}

// RobotScenarios returns the scenarios of a robot vacuum on the map built by maps.NewTestMap. In the
// first it begins in room A and sweeps it, goes through the door to room B and sweeps that, where a scientist
// stands in the first row it sweeps, which it goes round, and an infected carrier comes up the
// corridor from room C into room B while it sweeps, which it flees, and goes back down, after which
// the robot is calm and goes on. In the second a body stands in the doorway from room A to room B,
// and the robot goes round by room C. They are kept apart from the fixed scenarios for the reason the
// poison scenarios are. cmd/simulate -robot runs them.
func RobotScenarios() []Scenario {
	// The carrier walks up the corridor of column 8 into room B, stands there, and walks back
	carrier := Actor{
		Name: "carrier", Start: maps.TileCenter(8, 8), Scripted: true, Carrier: true,
		Inputs: []Input{
			{AtMs: 24000, Target: maps.TileCenter(6, 8)},
			{AtMs: 24000, Target: maps.TileCenter(4, 8)},
			{AtMs: 30000, Target: maps.TileCenter(6, 8)},
			{AtMs: 30000, Target: maps.TileCenter(9, 8)},
			{AtMs: 30000, Target: maps.TileCenter(11, 10)},
		},
		Facing: math.Vector{Y: -1},
	}

	return []Scenario{
		{
			Name: "robot-sweeps", Start: maps.TileCenter(12, 4), DurationMs: 60000,
			Others: []Actor{
				{Name: "robot", Start: maps.TileCenter(4, 3), Robot: true},
				{Name: "blocker", Start: maps.TileCenter(1, 8)},
				carrier,
			},
		},

		// A scripted body stands in the doorway between rooms A and B, which it holds open and
		// fills: the robot that has swept room A is blocked there, and goes round by the corridors
		// and room C to get into room B
		{
			Name: "robot-reroutes", Start: maps.TileCenter(12, 4), DurationMs: 60000,
			Others: []Actor{
				{Name: "robot", Start: maps.TileCenter(4, 3), Robot: true},
				{Name: "doorman", Start: maps.TileCenter(3, 5).Add(math.Vector{X: constants.TileSize / 2}), Scripted: true},
			},
		},
	}
}
