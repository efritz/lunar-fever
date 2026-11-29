package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/gameplay/maps"
)

const (
	// LaneWidth is the least width of navigation mesh in which two walkers can pass one
	// another. A stretch of mesh narrower than this is a lane: it can be gone through only in
	// single file, so two that enter from opposite ends cannot get past each other.
	LaneWidth = 2 * maps.AgentRadius

	// laneProbeStep is the spacing of the points used to measure the width of the mesh.
	laneProbeStep = float32(4)
)

// LaneMap divides the narrow parts of a navigation graph into lanes. Each doorway is a lane,
// and so is each set of connected triangles that are too narrow for two npcs to pass, such
// as those of a one-tile corridor.
type LaneMap struct {
	graph     *NavigationGraph
	laneOf    map[int]int
	crossings map[[2]int]Edge
}

// NewLaneMap finds the lanes of a mesh.
func NewLaneMap(mesh *Mesh) *LaneMap {
	graph := mesh.graph

	walkable := func(point math.Vector) bool {
		return OnMesh(mesh.triangles, point)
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
	laneOf := map[int]int{}
	for id, node := range graph.Nodes { //nolint:simulation_determinism // each node is judged by itself and written under its own id
		if node.Door || (len(node.Bound.Vertices) == 3 && narrow(node.Center)) {
			laneOf[id] = id
		}
	}

	// Give connected narrow triangles the same lane, named for the smallest of their ids. A
	// doorway stays a lane of its own, so that npcs going through it into a corridor do not
	// hold up those passing the far end of the corridor.
	crossings := map[[2]int]Edge{}
	for _, edge := range graph.Edges {
		crossings[[2]int{edge.From, edge.To}] = edge.Crossing
		crossings[[2]int{edge.To, edge.From}] = edge.Crossing
	}
	for changed := true; changed; {
		changed = false
		for _, edge := range graph.Edges {
			from, fromOk := laneOf[edge.From]
			to, toOk := laneOf[edge.To]
			if fromOk && toOk && from != to && !graph.Nodes[edge.From].Door && !graph.Nodes[edge.To].Door {
				for id, lane := range laneOf { //nolint:simulation_determinism // relabels every matching entry, whatever order they come in
					if lane == max(from, to) {
						laneOf[id] = min(from, to)
					}
				}
				changed = true
			}
		}
	}

	return &LaneMap{graph: graph, laneOf: laneOf, crossings: crossings}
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

// Next returns the first lanes that a route through the navigation graph passes through.
func (m *LaneMap) Next(route []int) (LaneCrossing, bool) {
	for i, id := range route {
		if _, ok := m.laneOf[id]; !ok {
			continue
		}

		crossing := LaneCrossing{Inside: i == 0}
		if i > 0 {
			crossing.Entry = m.crossingPoint(route[i-1], id)
		}

		for j := i; j < len(route); j++ {
			lane, ok := m.laneOf[route[j]]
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
				if next, ok := m.laneOf[route[j+1]]; !ok || next != lane {
					leg := &crossing.Legs[len(crossing.Legs)-1]
					leg.Leaves = true
					leg.Out = m.crossingPoint(route[j], route[j+1])
				}
			}
		}

		return crossing, true
	}

	return LaneCrossing{}, false
}

// crossingPoint returns the middle of the segment along which two adjacent nodes touch.
func (m *LaneMap) crossingPoint(from, to int) math.Vector {
	crossing := m.crossings[[2]int{from, to}]
	return crossing.From.Add(crossing.To).Divs(2)
}
