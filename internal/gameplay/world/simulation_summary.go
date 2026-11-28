package world

import (
	"fmt"
	"strings"
)

// blockedConfinedClearance is how close to an obstacle an npc that ended a run blocked must
// be for there to have been no space to go around. A body in the middle of a one-tile
// corridor or a doorway is under this far from a wall.
const blockedConfinedClearance = float32(32)

// SimulationSummary adds up how the npcs of a number of runs behaved.
type SimulationSummary struct {
	// Scenarios counts the runs, and Arrived those whose own npc got where it was sent.
	// TotalArrivalMs is how long those npcs took between them.
	Scenarios      int
	Arrived        int
	TotalArrivalMs int64

	// The rest count every npc of every run. Scripted bodies are left out, since these
	// describe how npcs behave.
	Npcs                  int
	NpcsArrived           int
	ObstacleContactFrames int
	BodyContactFrames     int
	StuckMs               int64

	// An npc that set out and did not arrive was stopped by another body. Where it ended up
	// says whether there was space to go around, and Blocked says what stopped it. Queued
	// counts those of them that other npcs were waiting behind.
	BlockedConfined int
	BlockedOpen     int
	Blocked         map[SimulationBlock]int
	Queued          map[SimulationBlock]int

	Steps int
}

// Add counts the npcs of one run.
func (s *SimulationSummary) Add(result SimulationResult) {
	if s.Blocked == nil {
		s.Blocked = map[SimulationBlock]int{}
		s.Queued = map[SimulationBlock]int{}
	}

	s.Steps += len(result.Tracks[0].Frames)

	s.Scenarios++
	if metrics := result.Tracks[0].Metrics(); metrics.ArrivedAtMs >= 0 {
		s.Arrived++
		s.TotalArrivalMs += metrics.ArrivedAtMs
	}

	for _, track := range result.Tracks {
		if track.Actor.Scripted {
			continue
		}
		metrics := track.Metrics()

		// One with nowhere to go may still have moved, to get out of the way of another
		if metrics.ArrivedAtMs < 0 && metrics.DistanceTraveled > 1 && track.EndBlock != SimulationBlockNone {
			if track.EndClearance < blockedConfinedClearance {
				s.BlockedConfined++
			} else {
				s.BlockedOpen++
			}

			s.Blocked[track.EndBlock]++
			if track.EndQueueDepth > 0 {
				s.Queued[track.EndBlock]++
			}
		}

		s.Npcs++
		if metrics.ArrivedAtMs >= 0 {
			s.NpcsArrived++
		}
		for _, count := range metrics.ContactFrames {
			s.ObstacleContactFrames += count
		}
		for _, count := range metrics.BodyContactFrames {
			s.BodyContactFrames += count
		}
		s.StuckMs += metrics.StuckMs
	}
}

// MeanArrivalMs is how long the runs' own npcs that arrived took on average.
func (s SimulationSummary) MeanArrivalMs() int64 {
	if s.Arrived == 0 {
		return 0
	}

	return s.TotalArrivalMs / int64(s.Arrived)
}

func (s SimulationSummary) String() string {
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
		s.BlockedConfined, blockedConfinedClearance, s.BlockedOpen,
	)
	fmt.Fprintf(
		&b,
		"of those: %d behind an idle body (%d queued), %d deadlocked (%d queued), %d behind a busy body (%d queued), %d still moving\n",
		s.Blocked[SimulationBlockIdle], s.Queued[SimulationBlockIdle],
		s.Blocked[SimulationBlockDeadlock], s.Queued[SimulationBlockDeadlock],
		s.Blocked[SimulationBlockBusy], s.Queued[SimulationBlockBusy],
		s.Blocked[SimulationBlockMoving],
	)
	fmt.Fprintf(&b, "%d update steps\n", s.Steps)

	return b.String()
}
