package navmesh

import (
	"github.com/efritz/lunar-fever/internal/common/math"
)

type nodeInfo struct {
	id     int
	parent int         // Parent node in the path
	point  math.Vector // Where the path enters this node
	g      float32     // Length of the path from the start to that point
	h      float32     // Heuristic estimate from that point to the goal
}

type neighborInfo struct {
	id       int
	crossing Edge
}

// adjacency returns the nodes next to each node of a navigation graph, by id and in the
// order of the graph's edges, with the segment along which each pair touches. A mesh works
// it out once.
func adjacency(navigationGraph *NavigationGraph) [][]neighborInfo {
	neighbors := make([][]neighborInfo, len(navigationGraph.Nodes))
	for _, edge := range navigationGraph.Edges {
		neighbors[edge.From] = append(neighbors[edge.From], neighborInfo{id: edge.To, crossing: edge.Crossing})
		neighbors[edge.To] = append(neighbors[edge.To], neighborInfo{id: edge.From, crossing: edge.Crossing})
	}

	return neighbors
}

// islands numbers the parts of a graph that have no way between them, and returns the number
// of the part that each node is in.
func islands(neighbors [][]neighborInfo) []int {
	numbers := make([]int, len(neighbors))
	for i := range numbers {
		numbers[i] = -1
	}

	var queue []int
	for start := range neighbors {
		if numbers[start] >= 0 {
			continue
		}

		numbers[start] = start
		queue = append(queue[:0], start)

		for head := 0; head < len(queue); head++ {
			for _, neighbor := range neighbors[queue[head]] {
				if numbers[neighbor.id] < 0 {
					numbers[neighbor.id] = start
					queue = append(queue, neighbor.id)
				}
			}
		}
	}

	return numbers
}

// searcher finds ways through a navigation graph, and holds what a search writes down as
// it goes so that the next one allocates nothing but the path it returns. It is kept by
// the mesh whose graph it searches, and is not for two searches at once.
type searcher struct {
	// search numbers the searches. What is written of a node belongs to the search whose
	// number is in seen, so nothing has to be cleared between one search and the next.
	search uint32
	seen   []uint32

	// closed is true for a node whose way has been settled, and info what is known of
	// the way to a node that is open or closed.
	closed []bool
	info   []nodeInfo

	// open orders the nodes that have been reached and not yet settled. A node whose way
	// has been bettered since it was put in is in it more than once, and only the entry
	// with the cost it has now counts.
	open []openNode
}

// openNode is a node waiting to be settled, with the cost it had when it was put in the
// open list: the length of the way to it and the estimate of what is left.
type openNode struct {
	cost float32
	id   int
}

// before returns true if a node is settled ahead of another: the cheaper first, and of two
// equally cheap the lower id, so that the same search always gives the same path.
func (n openNode) before(other openNode) bool {
	return n.cost < other.cost || (n.cost == other.cost && n.id < other.id)
}

// push puts a node in the open list, which is a binary heap.
func (s *searcher) push(node openNode) {
	s.open = append(s.open, node)

	for i := len(s.open) - 1; i > 0; {
		parent := (i - 1) / 2
		if !s.open[i].before(s.open[parent]) {
			break
		}

		s.open[i], s.open[parent] = s.open[parent], s.open[i]
		i = parent
	}
}

// pop takes the node that is settled next out of the open list.
func (s *searcher) pop() openNode {
	first := s.open[0]
	last := len(s.open) - 1
	s.open[0] = s.open[last]
	s.open = s.open[:last]

	for i := 0; ; {
		left, right, least := 2*i+1, 2*i+2, i
		if left < last && s.open[left].before(s.open[least]) {
			least = left
		}
		if right < last && s.open[right].before(s.open[least]) {
			least = right
		}
		if least == i {
			break
		}

		s.open[i], s.open[least] = s.open[least], s.open[i]
		i = least
	}

	return first
}

// begin readies the searcher for a search of a graph of the given number of nodes.
func (s *searcher) begin(nodes int) {
	if len(s.seen) != nodes {
		s.seen = make([]uint32, nodes)
		s.closed = make([]bool, nodes)
		s.info = make([]nodeInfo, nodes)
		s.search = 0
	}

	s.search++
	if s.search == 0 {
		// The numbers have come round, and one written long ago could be taken for this
		clear(s.seen)
		s.search = 1
	}

	s.open = s.open[:0]
}

// reach writes down the first way found to a node, and puts it in the open list.
func (s *searcher) reach(info nodeInfo) {
	s.seen[info.id], s.closed[info.id] = s.search, false
	s.info[info.id] = info
	s.push(openNode{cost: info.g + info.h, id: info.id})
}

// find finds a sequence of adjacent nodes leading from the node containing startPoint to the
// node containing goalPoint.
//
// Costs are measured along the path itself: from the point where it enters one node to the
// point where it crosses into the next. Triangles of the mesh are often long slivers whose
// centers are far from where a path would actually cross them, so distances between centers
// are a poor estimate of the distance traveled.
//
// The path stays clear of the obstructions, and of the nodes that enter returns false for,
// if it is given. No path is returned if that leaves no way to the goal.
func (s *searcher) find(neighbors [][]neighborInfo, from, to int, startPoint, goalPoint math.Vector, blocked []Obstruction, enter func(node int) bool) []int {
	s.begin(len(neighbors))
	s.reach(nodeInfo{id: from, parent: -1, point: startPoint, g: 0, h: goalPoint.Sub(startPoint).Len()})

	for len(s.open) > 0 {
		// The cheapest node that is open, and the lower id of two equally cheap. One
		// that has been settled, or whose way has been bettered since this entry was
		// made, is passed over: the entry with its cost as it is now is in the list too.
		next := s.pop()
		currentID := next.id
		current := &s.info[currentID]
		if s.closed[currentID] || next.cost != current.g+current.h {
			continue
		}

		if currentID == to && !legBlocked(current.point, goalPoint, blocked) {
			return s.path(currentID)
		}

		s.closed[currentID] = true

		for _, neighborInfo := range neighbors[currentID] {
			neighborID := neighborInfo.id
			reached := s.seen[neighborID] == s.search
			if reached && s.closed[neighborID] {
				continue
			}
			if enter != nil && !enter(neighborID) {
				continue
			}

			point, ok := clearCrossingPoint(current.point, goalPoint, neighborInfo.crossing, blocked)
			if !ok {
				continue
			}

			tentativeG := current.g + point.Sub(current.point).Len()

			if !reached {
				s.reach(nodeInfo{id: neighborID, parent: currentID, point: point, g: tentativeG, h: goalPoint.Sub(point).Len()})
			} else if neighbor := &s.info[neighborID]; tentativeG+goalPoint.Sub(point).Len() < neighbor.g+neighbor.h {
				// A better way to a node that is already open
				neighbor.g = tentativeG
				neighbor.h = goalPoint.Sub(point).Len()
				neighbor.point = point
				neighbor.parent = currentID
				s.push(openNode{cost: neighbor.g + neighbor.h, id: neighborID})
			}
		}
	}

	// No path exists
	return nil
}

// path returns the nodes on the way that was found to a node, from the start.
func (s *searcher) path(goal int) []int {
	length := 1
	for id := goal; s.info[id].parent != -1; id = s.info[id].parent {
		length++
	}

	path := make([]int, length)
	for i, id := length-1, goal; i >= 0; i, id = i-1, s.info[id].parent {
		path[i] = id
	}

	return path
}

// clearCrossingPoint returns the point at which to cross the given segment on the way from
// one point to another. This is the point that makes the path shortest, unless walking to
// it would bring an npc within reach of a blocked spot. In that case it is the best of a
// few points spread along the segment that can be walked to, if there are any.
func clearCrossingPoint(from, to math.Vector, crossing Edge, blocked []Obstruction) (math.Vector, bool) {
	point := crossingPoint(from, to, crossing)
	if !legBlocked(from, point, blocked) {
		return point, true
	}

	best, bestLength, found := math.Vector{}, float32(0), false
	span := crossing.To.Sub(crossing.From)

	for i := 0; i <= clearCrossingSamples; i++ {
		candidate := crossing.From.Add(span.Muls(float32(i) / clearCrossingSamples))
		if legBlocked(from, candidate, blocked) {
			continue
		}

		if length := candidate.Sub(from).Len() + to.Sub(candidate).Len(); !found || length < bestLength {
			best, bestLength, found = candidate, length, true
		}
	}

	return best, found
}

// clearCrossingSamples is the number of intervals a crossing is divided into when looking
// for a point on it that can be walked to.
const clearCrossingSamples = 8

// crossingPoint returns the point on the given segment that a path from one point to another
// would pass through if it were as short as possible.
//
// The length of the path through a point of the segment's line is least where the path is
// straight, and a path that has to bend (both ends on one side of the line) is straight when
// one end is reflected across the line. Either way the point divides the segment in the ratio
// of the two ends' distances from the line, the far end's distance weighing the near end's
// place along it. The line's point is then held to the segment, since the length is convex
// along it and so least at the nearest end when the best point is past one.
func crossingPoint(from, to math.Vector, crossing Edge) math.Vector {
	if crossing.From.Equal(crossing.To) {
		return crossing.From
	}

	span := crossing.To.Sub(crossing.From)
	lengthSquared := span.Dot(span)

	a, b := from.Sub(crossing.From), to.Sub(crossing.From)
	along := [2]float32{a.Dot(span) / lengthSquared, b.Dot(span) / lengthSquared}
	away := [2]float32{math.Abs32(a.Cross(span)), math.Abs32(b.Cross(span))}

	// Both ends on the line: any point between them is as short, so take the middle.
	t := (along[0] + along[1]) / 2
	if total := away[0] + away[1]; total > 0 {
		t = (along[0]*away[1] + along[1]*away[0]) / total
	}

	return crossing.From.Add(span.Muls(min(max(t, 0), 1)))
}
