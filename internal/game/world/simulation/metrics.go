package simulation

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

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
	EndHealth         float32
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
		metrics.EndHealth = frame.Health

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
