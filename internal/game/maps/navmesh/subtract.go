package navmesh

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/engelsjk/polygol"
)

func expandWallEdge(wall Edge, doorEndpoints map[math.Vector]any) Bound {
	if wall.To.X == wall.From.X {
		if wall.From.Y > wall.To.Y {
			// sanity check
			panic("wall is not top to bottom")
		}

		top := wall.From.Y
		if _, ok := doorEndpoints[wall.From]; !ok {
			top -= obstacleExtents
		}

		bottom := wall.To.Y
		if _, ok := doorEndpoints[wall.To]; !ok {
			bottom += obstacleExtents
		}

		return newBound(
			math.Vector{wall.From.X - obstacleExtents, top},
			math.Vector{wall.To.X + obstacleExtents, top},
			math.Vector{wall.To.X + obstacleExtents, bottom},
			math.Vector{wall.From.X - obstacleExtents, bottom},
		)
	} else if wall.To.Y == wall.From.Y {
		if wall.From.X > wall.To.X {
			// sanity check
			panic("wall is not left to right")
		}

		left := wall.From.X
		if _, ok := doorEndpoints[wall.From]; !ok {
			left -= obstacleExtents
		}

		right := wall.To.X
		if _, ok := doorEndpoints[wall.To]; !ok {
			right += obstacleExtents
		}

		return newBound(
			math.Vector{left, wall.From.Y - obstacleExtents},
			math.Vector{right, wall.From.Y - obstacleExtents},
			math.Vector{right, wall.To.Y + obstacleExtents},
			math.Vector{left, wall.To.Y + obstacleExtents},
		)
	}

	panic("malformed edge")
}

func expandDoorEdge(obstacle Edge) Bound {
	if obstacle.To.X == obstacle.From.X {
		if obstacle.From.Y > obstacle.To.Y {
			// sanity check
			panic("door is not top to bottom")
		}

		return newBound(
			math.Vector{obstacle.From.X - obstacleExtents, obstacle.From.Y},
			math.Vector{obstacle.To.X + obstacleExtents, obstacle.From.Y},
			math.Vector{obstacle.To.X + obstacleExtents, obstacle.To.Y},
			math.Vector{obstacle.From.X - obstacleExtents, obstacle.To.Y},
		)
	} else if obstacle.To.Y == obstacle.From.Y {
		if obstacle.From.X > obstacle.To.X {
			// sanity check
			panic("door is not left to right")
		}

		return newBound(
			math.Vector{obstacle.From.X, obstacle.From.Y - obstacleExtents},
			math.Vector{obstacle.To.X, obstacle.From.Y - obstacleExtents},
			math.Vector{obstacle.To.X, obstacle.To.Y + obstacleExtents},
			math.Vector{obstacle.From.X, obstacle.To.Y + obstacleExtents},
		)
	}

	panic("malformed edge")
}

func subtract(bounds []Bound, walls []Edge, doors []Edge, fixtures []Bound) []Bound {
	doorEndpoints := map[math.Vector]any{}
	for _, door := range doors {
		doorEndpoints[door.From] = nil
		doorEndpoints[door.To] = nil
	}

	var obstacleBounds []Bound
	for _, wall := range walls {
		obstacleBounds = append(obstacleBounds, expandWallEdge(wall, doorEndpoints))
	}
	for _, door := range doors {
		obstacleBounds = append(obstacleBounds, expandDoorEdge(door))
	}

	for _, fixture := range fixtures {
		minX, minY := float32(+stdmath.MaxFloat32), float32(+stdmath.MaxFloat32)
		maxX, maxY := float32(-stdmath.MaxFloat32), float32(-stdmath.MaxFloat32)

		for _, vertex := range fixture.Vertices {
			minX = min(minX, vertex.X)
			minY = min(minY, vertex.Y)
			maxX = max(maxX, vertex.X)
			maxY = max(maxY, vertex.Y)
		}

		obstacleBounds = append(obstacleBounds, newBound(
			math.Vector{minX - obstacleExtents, minY - obstacleExtents},
			math.Vector{maxX + obstacleExtents, minY - obstacleExtents},
			math.Vector{maxX + obstacleExtents, maxY + obstacleExtents},
			math.Vector{minX - obstacleExtents, maxY + obstacleExtents},
		))
	}

	// Every obstacle is taken out of a bound at once where that leaves one polygon (diffAll),
	// and otherwise one at a time, as follows.
	//
	// Most obstacles are nowhere near most bounds, and one whose box shares no area with the
	// box around a bound takes nothing from it, so the pair is passed over. That holds only
	// for a bound that polygol has written: it lists a polygon from its leftmost corner
	// whatever was taken from it, and hands back unchanged one that it listed itself. A bound
	// as it was given is listed some other way, so it goes through once, near or not.
	type piece struct {
		bound   Bound
		box     box
		written bool
	}

	obstacleBoxes := make([]box, len(obstacleBounds))
	for i, obstacle := range obstacleBounds {
		obstacleBoxes[i] = boxAround(obstacle.Vertices)
	}

	var result []Bound
	for _, bound := range bounds {
		if whole, ok := diffAll(bound, obstacleBounds, obstacleBoxes); ok {
			result = append(result, whole)
			continue
		}

		// One obstacle at a time, which says what becomes of a bound that the obstacles
		// divide or leave a hole in
		pieces := []piece{{bound: bound}}
		var next []piece

		for i, obstacle := range obstacleBounds {
			next = next[:0]

			for _, p := range pieces {
				if p.written && !p.box.overlaps(obstacleBoxes[i]) {
					next = append(next, p)
					continue
				}

				for _, bound := range diff(p.bound, obstacle) {
					next = append(next, piece{bound: bound, box: boxAround(bound.Vertices), written: true})
				}
			}

			pieces, next = next, pieces
		}

		for _, p := range pieces {
			result = append(result, p.bound)
		}
	}

	return result
}

// diffAll returns what is left of a bound once every obstacle has been taken out of it, if
// that is one polygon with no hole in it, and false if it is anything else. It takes them
// all out at once, which costs one pass over the bound and not one for each obstacle.
//
// What is left is the same polygon whichever way it is come by: polygol lists a polygon
// from its leftmost corner, without the corners that lie along a straight side, whatever
// was taken out and in whatever order. Only the obstacles whose boxes share area with the
// box around the bound are taken out, as the rest take nothing from it. A bound that none
// of them is near still goes through with the first of them, to be listed that way.
func diffAll(bound Bound, obstacles []Bound, obstacleBoxes []box) (Bound, bool) {
	if len(obstacles) == 0 {
		return bound, true
	}

	boundBox := boxAround(bound.Vertices)

	var near []polygol.Geom
	for i, obstacle := range obstacles {
		if boundBox.overlaps(obstacleBoxes[i]) {
			near = append(near, toGeom(obstacle))
		}
	}
	if len(near) == 0 {
		near = append(near, toGeom(obstacles[0]))
	}

	difference, err := polygol.Difference(toGeom(bound), near...)
	if err != nil {
		panic(err.Error())
	}
	if len(difference) != 1 || len(difference[0]) != 1 {
		return Bound{}, false
	}

	return fromGeom(difference)[0], true
}

// diff returns the parts of a that lie outside of b, as bounds without holes.
func diff(a, b Bound) []Bound {
	difference, err := polygol.Difference(toGeom(a), toGeom(b))
	if err != nil {
		panic(err.Error())
	}

	for _, polygon := range difference {
		if len(polygon) > 1 {
			// b lies wholly inside a, so the difference has a hole that a bound cannot
			// represent. Cut a in two through b, so that b reaches the edge of both halves,
			// and take b out of each half instead.
			var bs []Bound
			for _, half := range splitAtX(a, centerX(b)) {
				bs = append(bs, diff(half, b)...)
			}

			return bs
		}
	}

	return fromGeom(difference)
}

// splitAtX returns the parts of a on either side of the vertical line through x.
func splitAtX(a Bound, x float32) []Bound {
	minY, maxY := a.Vertices[0].Y, a.Vertices[0].Y
	minX, maxX := a.Vertices[0].X, a.Vertices[0].X
	for _, v := range a.Vertices[1:] {
		minX, maxX = min(minX, v.X), max(maxX, v.X)
		minY, maxY = min(minY, v.Y), max(maxY, v.Y)
	}

	var bs []Bound
	for _, side := range []Bound{
		newBound(math.Vector{minX - 1, minY - 1}, math.Vector{x, minY - 1}, math.Vector{x, maxY + 1}, math.Vector{minX - 1, maxY + 1}),
		newBound(math.Vector{x, minY - 1}, math.Vector{maxX + 1, minY - 1}, math.Vector{maxX + 1, maxY + 1}, math.Vector{x, maxY + 1}),
	} {
		intersection, err := polygol.Intersection(toGeom(a), toGeom(side))
		if err != nil {
			panic(err.Error())
		}

		bs = append(bs, fromGeom(intersection)...)
	}

	return bs
}

func centerX(b Bound) float32 {
	minX, maxX := b.Vertices[0].X, b.Vertices[0].X
	for _, v := range b.Vertices[1:] {
		minX, maxX = min(minX, v.X), max(maxX, v.X)
	}

	return (minX + maxX) / 2
}

func toGeom(b Bound) polygol.Geom {
	ring := [][]float64{}
	for _, v := range b.Vertices {
		ring = append(ring, []float64{float64(v.X), float64(v.Y)})
	}
	ring = append(ring, ring[0])

	return polygol.Geom{{ring}}
}

// fromGeom converts the outer ring of each polygon of g into a bound.
func fromGeom(g polygol.Geom) []Bound {
	var bs []Bound
	for _, polygon := range g {
		var vx []math.Vector
		for _, v := range polygon[0] {
			vx = append(vx, math.Vector{float32(v[0]), float32(v[1])})
		}

		// Rings are returned closed; drop the repeated vertex so that it does not
		// produce a zero-area triangle later.
		if n := len(vx); n > 1 && vx[0].Equal(vx[n-1]) {
			vx = vx[:n-1]
		}

		bs = append(bs, newBound(vx...))
	}

	return bs
}
