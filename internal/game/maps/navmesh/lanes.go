package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

const (
	// LaneWidth is the least width of navigation mesh in which two walkers can pass one
	// another. A stretch of mesh narrower than this is a lane: it can be gone through only in
	// single file, so two that enter from opposite ends cannot get past each other.
	LaneWidth = 2 * constants.AgentRadius

	// laneProbeStep is the spacing of the points used to measure the width of the mesh.
	laneProbeStep = float32(4)
)

// LaneMap divides the narrow parts of a navigation graph into lanes. Each doorway is a lane,
// and so is each set of connected triangles that are too narrow for two npcs to pass, such
// as those of a one-tile corridor.
type LaneMap struct {
	// laneOf is the lane of each node of the graph, by id, or noLane.
	laneOf    []int
	neighbors [][]neighborInfo
}

// noLane is the lane of a node wide enough for two to pass.
const noLane = -1

// NewLaneMap finds the lanes of a mesh.
func NewLaneMap(mesh *Mesh) *LaneMap {
	graph := mesh.graph

	// The grid says what OnMesh says of every triangle, from those filed near the point
	walkable := func(point math.Vector) bool {
		return mesh.grid.any(point, constants.WalkableTolerance)
	}

	// Maps are made of square tiles, so the mesh is narrowest along one of the two axes
	narrow := func(point math.Vector) bool {
		for _, axis := range []math.Vector{{X: 1}, {Y: 1}} {
			width := float32(0)
			for _, side := range []float32{+1, -1} {
				for reach := laneProbeStep; reach <= LaneWidth && walkable(point.Add(axis.Muls(side*reach))); reach += laneProbeStep {
					width += laneProbeStep
				}
			}

			if width < LaneWidth {
				return true
			}
		}

		return false
	}

	// Triangles do not straddle the mouth of a corridor, so one is as narrow as its middle
	laneOf := make([]int, len(graph.Nodes))
	for id, node := range graph.Nodes {
		laneOf[id] = noLane
		if node.Door || (len(node.Bound.Vertices) == 3 && narrow(node.Center)) {
			laneOf[id] = id
		}
	}

	// Give connected narrow triangles the same lane, named for the smallest of their ids. A
	// doorway stays a lane of its own, so that npcs going through it into a corridor do not
	// hold up those passing the far end of the corridor.
	for changed := true; changed; {
		changed = false
		for _, edge := range graph.Edges {
			from, to := laneOf[edge.From], laneOf[edge.To]
			if from != noLane && to != noLane && from != to && !graph.Nodes[edge.From].Door && !graph.Nodes[edge.To].Door {
				for id, lane := range laneOf {
					if lane == max(from, to) {
						laneOf[id] = min(from, to)
					}
				}
				changed = true
			}
		}
	}

	return &LaneMap{laneOf: laneOf, neighbors: mesh.neighbors}
}

// LaneCrossing is the part of a route that passes through one or more lanes in a row, with
// nowhere between them for an npc to stand aside.
type LaneCrossing struct {
	// Inside is true if the route starts in a lane. Otherwise Entry is where it enters one.
	Inside bool
	Entry  math.Vector

	Legs []LaneLeg
}

// LaneLeg is the part of a route that passes through a single lane.
type LaneLeg struct {
	Lane int

	// Enters is false if the route starts in the lane. Otherwise In is where it enters.
	Enters bool
	In     math.Vector

	// Leaves is false if the route ends in the lane. Otherwise Out is where it leaves.
	Leaves bool
	Out    math.Vector
}

// lane returns the lane that a node of the graph is part of, if it is part of one.
func (m *LaneMap) lane(id int) (int, bool) {
	lane := m.laneOf[id]
	return lane, lane != noLane
}

// Next returns the first lanes that a route through the navigation graph passes through.
// The legs of the crossing are held in the storage of the given slice, whatever was in it,
// so that a caller that is done with one crossing before it asks for the next allocates
// nothing.
func (m *LaneMap) Next(route []int, legs []LaneLeg) (LaneCrossing, bool) {
	for i, id := range route {
		if _, ok := m.lane(id); !ok {
			continue
		}

		crossing := LaneCrossing{Inside: i == 0, Legs: legs[:0]}
		if i > 0 {
			crossing.Entry = m.crossingPoint(route[i-1], id)
		}

		for j := i; j < len(route); j++ {
			lane, ok := m.lane(route[j])
			if !ok {
				break
			}

			if n := len(crossing.Legs); n == 0 || crossing.Legs[n-1].Lane != lane {
				leg := LaneLeg{Lane: lane}
				if j > 0 {
					leg.Enters = true
					leg.In = m.crossingPoint(route[j-1], route[j])
				}
				crossing.Legs = append(crossing.Legs, leg)
			}

			if j+1 < len(route) {
				if next, ok := m.lane(route[j+1]); !ok || next != lane {
					leg := &crossing.Legs[len(crossing.Legs)-1]
					leg.Leaves = true
					leg.Out = m.crossingPoint(route[j], route[j+1])
				}
			}
		}

		return crossing, true
	}

	return LaneCrossing{Legs: legs[:0]}, false
}

// crossingPoint returns the middle of the segment along which two adjacent nodes touch.
func (m *LaneMap) crossingPoint(from, to int) math.Vector {
	for _, neighbor := range m.neighbors[from] {
		if neighbor.id == to {
			return neighbor.crossing.Middle()
		}
	}

	return math.Vector{}
}
