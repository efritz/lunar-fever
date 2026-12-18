package report

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/air"
	"github.com/efritz/lunar-fever/internal/game/world/simulation"
)

// The text of a run is compared before and after a change to npc movement, so what each of
// these says is part of what the simulator is for.

// Metrics says how an npc got on over a run.
func Metrics(m simulation.Metrics) string {
	arrived := fmt.Sprintf("never arrived (ended %.0f away)", m.RemainingDist)
	if m.ArrivedAtMs >= 0 {
		arrived = fmt.Sprintf("arrived %dms", m.ArrivedAtMs)
	}

	contactFrames, bodyContactFrames := 0, 0
	for _, count := range m.ContactFrames {
		contactFrames += count
	}
	for _, count := range m.BodyContactFrames {
		bodyContactFrames += count
	}

	return fmt.Sprintf(
		"%s | obstacle contact %d frames in %d episodes | body contact %d frames in %d episodes | stuck %dms | blocked up to %dms, rerouted %d times | %d off-mesh frames (max %.1f) | traveled %.0f, planned %.0f",
		arrived, contactFrames, m.ContactEpisodes, bodyContactFrames, m.BodyContactEpisodes, m.StuckMs, m.MaxBlockedMs, m.Reroutes, m.OffMeshFrames, m.MaxOffMeshDist, m.DistanceTraveled, m.PlannedDistance,
	)
}

// Scripted summarizes a scripted body, which plans no path and is not kept on the mesh.
func Scripted(m simulation.Metrics) string {
	status := "standing"
	if !m.Stationary {
		status = fmt.Sprintf("never arrived (ended %.0f away)", m.RemainingDist)
		if m.ArrivedAtMs >= 0 {
			status = fmt.Sprintf("arrived %dms", m.ArrivedAtMs)
		}
	}

	return fmt.Sprintf("%s | pushed up to %.0f off its route | stuck %dms | traveled %.0f", status, m.Displacement, m.StuckMs, m.DistanceTraveled)
}

// Air says what the air of the base did over a run with a breach: the rooms that lost
// some, how many bodies ended outside, and the fastest that a burst carried any of them.
func Air(r simulation.Result) string {
	lost := "no room lost air"
	if len(r.Vented) > 0 {
		var vented []string
		for _, room := range r.Vented {
			vented = append(vented, fmt.Sprintf("room %d at %.2f", room.ID, room.Pressure))
		}
		lost = strings.Join(vented, ", ")
	}

	peak := float32(0)
	for _, track := range r.Tracks {
		peak = max(peak, track.Metrics().PeakSweptSpeed)
	}

	return fmt.Sprintf("%s | %d of %d bodies outside | peak swept speed %.3f", lost, r.Outside(), len(r.Tracks), peak)
}

// Poison says what poison did over a run in which some was let go: how much, when, and how many
// of the bodies it infected.
func Poison(r simulation.Result) string {
	var released []string
	for _, record := range r.Releases {
		if record.Made > 0 {
			released = append(released, fmt.Sprintf("%d at %dms", record.Made, record.TimeMs))
		}
	}

	return fmt.Sprintf("released %s | %d of %d bodies infected", strings.Join(released, ", "), len(r.Infections), len(r.Tracks))
}

// Hosts says how many scientists a run ended with infected, uninfected, and dead.
func Hosts(r simulation.Result) string {
	return r.Hosts.Progress()
}

// Outcome says how the game of a run that had a player stood at the end: won or lost and
// when, or still being played, and what the hosts were.
func Outcome(r simulation.Result) string {
	switch r.Outcome {
	case world.Won:
		return fmt.Sprintf("the fever won at %dms | %s", r.OutcomeAtMs, r.Hosts.Progress())
	case world.Lost:
		return fmt.Sprintf("the fever lost at %dms | %s", r.OutcomeAtMs, r.Hosts.Progress())
	default:
		return fmt.Sprintf("the game was still being played | %s", r.Hosts.Progress())
	}
}

// VentArrival says when poison turned up in the room at the far end of a vent.
func VentArrival(r simulation.VentArrival) string {
	return fmt.Sprintf("vent %d: poison in the room of its second end at %dms", r.Vent+1, r.TimeMs)
}

// Infection says which body was infected, and when.
func Infection(r simulation.InfectionRecord) string {
	return fmt.Sprintf("%s at %dms", r.Actor, r.TimeMs)
}

// Swept says how a burst of air moved one body, which must have been swept.
func Swept(m simulation.Metrics) string {
	ended := fmt.Sprintf("ended in room %d", m.EndRoom)
	if m.EndedOutside {
		ended = "ended outside"
	}

	return fmt.Sprintf("%dms | displaced %.0f | peak speed %.3f | %s", m.SweptMs, m.SweptDisplacement, m.PeakSweptSpeed, ended)
}

func edgeName(edge maps.TileEdge) string {
	if edge == maps.EastEdge {
		return "east"
	}

	return "south"
}

// Breach says what became of one breach of a scenario.
func Breach(r simulation.BreachRecord) string {
	at := fmt.Sprintf("%dms (%d,%d) %s", r.TimeMs, r.Row, r.Col, edgeName(r.Edge))
	if !r.Applied {
		return at + " | nothing on that edge"
	}

	side := func(side air.Side) string {
		if side.Room == rooms.Outside {
			return "outside"
		}

		return fmt.Sprintf("room %d at %.2f", side.Room, side.Pressure)
	}

	merged := "no rooms merged"
	if len(r.Merges) > 0 {
		var merges []string
		for _, merge := range r.Merges {
			merges = append(merges, fmt.Sprintf("room %d into room %d", merge.From, merge.Into))
		}
		merged = strings.Join(merges, ", ")
	}

	return fmt.Sprintf("%s | %s / %s | %s | %d rooms", at, side(r.Sides[0]), side(r.Sides[1]), merged, r.Rooms)
}

// Summary says how the npcs of a number of runs behaved, a line to each count.
func Summary(s simulation.Summary) string {
	var b strings.Builder

	// The first line follows each scenario's own npc, and the second every npc
	fmt.Fprintf(&b, "%d scenarios, %d arrived after %dms on average\n", s.Scenarios, s.Arrived, s.MeanArrivalMs())
	fmt.Fprintf(
		&b,
		"%d npcs, %d arrived, %d obstacle contact frames, %d body contact frames, %dms stuck in total\n",
		s.Npcs, s.NpcsArrived, s.ObstacleContactFrames, s.BodyContactFrames, s.StuckMs,
	)
	fmt.Fprintf(
		&b,
		"%d npcs ended blocked within %.0f units of an obstacle, %d ended blocked in the open\n",
		s.BlockedConfined, simulation.BlockedConfinedClearance, s.BlockedOpen,
	)
	fmt.Fprintf(
		&b,
		"of those: %d behind an idle body (%d queued), %d deadlocked (%d queued), %d behind a busy body (%d queued), %d still moving\n",
		s.Blocked[simulation.BlockIdle], s.Queued[simulation.BlockIdle],
		s.Blocked[simulation.BlockDeadlock], s.Queued[simulation.BlockDeadlock],
		s.Blocked[simulation.BlockBusy], s.Queued[simulation.BlockBusy],
		s.Blocked[simulation.BlockMoving],
	)
	fmt.Fprintf(&b, "%d update steps\n", s.Steps)

	// Runs without a breach print what they always have, so that their text can be compared
	if s.Breaches > 0 {
		fmt.Fprintf(&b, "%d breaches, %d bodies ended outside\n", s.Breaches, s.Outside)
	}
	if s.Releases > 0 {
		fmt.Fprintf(&b, "%d releases of poison, %d bodies infected\n", s.Releases, s.Infected)
	}
	if s.Played > 0 {
		fmt.Fprintf(&b, "%d games with a player: %d won, %d lost, %d still being played\n", s.Played, s.Won, s.Lost, s.Played-s.Won-s.Lost)
	}

	return b.String()
}

// Routine says which steps a body that keeps a routine took, and when it began each.
func Routine(r simulation.RoutineRecord) string {
	var steps []string
	for _, step := range r.Steps {
		steps = append(steps, fmt.Sprintf("%s %dms", step.Stop, step.BeganMs))
	}

	return fmt.Sprintf("%s: %s", r.Actor, strings.Join(steps, ", "))
}

// Alarm says who raised an alarm, where, and when.
func Alarm(r simulation.AlarmRecord) string {
	return fmt.Sprintf("%s raised the alarm at row %d, column %d at %dms", r.Actor, r.Tile.Row, r.Tile.Col, r.TimeMs)
}

// Answer says who answered an alarm, when it was sent, arrived, and ended its answer, and whether it
// cleared the alarm.
func Answer(r simulation.AnswerRecord) string {
	line := fmt.Sprintf("%s answered the alarm at row %d, column %d, sent at %dms", r.Actor, r.Tile.Row, r.Tile.Col, r.SentMs)
	if r.ArrivedMs >= 0 {
		line += fmt.Sprintf(", arrived at %dms", r.ArrivedMs)
	}

	switch {
	case r.EndedMs < 0:
		return line + ", and was answering still"
	case r.Cleared:
		return line + fmt.Sprintf(", and cleared it at %dms", r.EndedMs)
	default:
		return line + fmt.Sprintf(", and left it raised at %dms", r.EndedMs)
	}
}

// Suspicion says how suspicious an npc got of the body the player controlled, and when it began to
// watch it, if it did.
func Suspicion(r simulation.SuspicionRecord) string {
	if r.WatchAtMs < 0 {
		return fmt.Sprintf("%s: peak %d points, never watched", r.Actor, r.PeakPoints)
	}

	return fmt.Sprintf("%s: peak %d points, watched from %dms", r.Actor, r.PeakPoints, r.WatchAtMs)
}

// Robot says what a robot did and when, and the longest it was blocked.
func Robot(r simulation.RobotRecord) string {
	var events []string
	for _, event := range r.Events {
		events = append(events, fmt.Sprintf("%s %dms", event.What, event.AtMs))
	}

	return fmt.Sprintf("%s: %s; longest blocked %dms", r.Actor, strings.Join(events, ", "), r.LongestBlockedMs)
}
