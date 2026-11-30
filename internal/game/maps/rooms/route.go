package rooms

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Center returns the middle of the door of a portal, in the world.
func (p Portal) Center() math.Vector {
	const tile, half = constants.TileSize, constants.TileSize / 2

	if p.Edge == maps.EastEdge {
		return math.Vector{X: float32((p.Col + 1) * tile), Y: float32(p.Row*tile + half)}
	}

	return math.Vector{X: float32(p.Col*tile + half), Y: float32((p.Row + 1) * tile)}
}

// Route returns the rooms to go through, in order, on the way from one point to another:
// first the room of the one, and last the room of the other. It is the way that is
// shortest measured from door to door in straight lines, which is not always the way that
// is shortest on foot, so it says which rooms a journey is likely to cross and how the
// rooms are joined, and the navigation mesh says where to walk.
//
// The way passes only through rooms that enter returns true for, apart from the one it
// starts in. A nil enter lets it in everywhere. The flag is false if either point is
// outside, or there is no such way.
func (p *Partition) Route(from, to math.Vector, enter func(ID) bool) ([]ID, bool) {
	first, last := p.AtPoint(from), p.AtPoint(to)
	if first == Outside || last == Outside || (enter != nil && first != last && !enter(last)) {
		return nil, false
	}
	if first == last {
		return []ID{first}, true
	}

	// A step is the crossing of a portal into the room on one side of it. There are two for
	// every portal, at twice its index for the crossing into B and one more for that into A.
	type step struct {
		length float32
		before int
		seen   bool
		done   bool
	}

	steps := make([]step, 2*len(p.portals))
	into := func(i int) ID {
		if i%2 == 0 {
			return p.portals[i/2].B
		}
		return p.portals[i/2].A
	}
	out := func(i int) ID { return into(i ^ 1) }

	reach := func(i int, length float32, before int) {
		if room := into(i); out(i) == room || (enter != nil && !enter(room)) {
			return
		}
		if !steps[i].seen || length < steps[i].length {
			steps[i] = step{length: length, before: before, seen: true}
		}
	}

	for i := range steps {
		if out(i) == first {
			reach(i, p.portals[i/2].Center().Sub(from).Len(), -1)
		}
	}

	best, bestLength := -1, float32(0)
	for {
		// The nearest step not yet gone on from, and the first of two equally near.
		current := -1
		for i := range steps {
			if steps[i].seen && !steps[i].done && (current < 0 || steps[i].length < steps[current].length) {
				current = i
			}
		}
		if current < 0 || (best >= 0 && steps[current].length >= bestLength) {
			break
		}
		steps[current].done = true

		center := p.portals[current/2].Center()
		if into(current) == last {
			if length := steps[current].length + to.Sub(center).Len(); best < 0 || length < bestLength {
				best, bestLength = current, length
			}
			continue
		}

		for i := range steps {
			if !steps[i].done && out(i) == into(current) {
				reach(i, steps[current].length+p.portals[i/2].Center().Sub(center).Len(), current)
			}
		}
	}

	if best < 0 {
		return nil, false
	}

	var route []ID
	for i := best; i >= 0; i = steps[i].before {
		route = append(route, into(i))
	}
	route = append(route, first)

	for i, j := 0, len(route)-1; i < j; i, j = i+1, j-1 {
		route[i], route[j] = route[j], route[i]
	}

	return route, true
}
