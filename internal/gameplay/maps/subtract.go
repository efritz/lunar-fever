package maps

import (
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/engelsjk/polygol"
)

const (
	// AgentRadius is the furthest a scientist's collider reaches from its center. The collider
	// is an octagon with a 24 unit apothem, so its vertices sit just under 26 units out.
	AgentRadius = float32(26)

	// wallProtrusion is how far a wall's physical body extends past the tile edge it sits on.
	wallProtrusion = float32(3)

	// obstacleExtents is how far the navigation mesh is kept from the tile edge of every wall,
	// so that an agent whose center is anywhere on the mesh does not touch a wall. A one-tile
	// corridor is 64 units wide, which leaves a navigable strip 4 units wide down its middle.
	obstacleExtents = AgentRadius + wallProtrusion + 1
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
			minX = math.Min(minX, vertex.X)
			minY = math.Min(minY, vertex.Y)
			maxX = math.Max(maxX, vertex.X)
			maxY = math.Max(maxY, vertex.Y)
		}

		obstacleBounds = append(obstacleBounds, newBound(
			math.Vector{minX - obstacleExtents, minY - obstacleExtents},
			math.Vector{maxX + obstacleExtents, minY - obstacleExtents},
			math.Vector{maxX + obstacleExtents, maxY + obstacleExtents},
			math.Vector{minX - obstacleExtents, maxY + obstacleExtents},
		))
	}

	for _, obstacle := range obstacleBounds {
		var newBounds []Bound
		for _, bound := range bounds {
			newBounds = append(newBounds, diff(bound, obstacle)...)
		}

		bounds = newBounds
	}

	// return obstacleBounds
	return bounds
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
		minX, maxX = math.Min(minX, v.X), math.Max(maxX, v.X)
		minY, maxY = math.Min(minY, v.Y), math.Max(maxY, v.Y)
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
		minX, maxX = math.Min(minX, v.X), math.Max(maxX, v.X)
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
