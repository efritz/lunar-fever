package math

// A path is a line through a series of points, each joined to the next by a straight leg.

// DistanceAlongPath returns how far along a path, from its first point, the point of it
// closest to the given point is.
func DistanceAlongPath(path []Vector, point Vector) float32 {
	best, bestDistance := float32(0), float32(-1)
	traveled := float32(0)

	for i := 1; i < len(path); i++ {
		closest := ClosestPointOnSegment(point, path[i-1], path[i])
		if distance := closest.Sub(point).Len(); bestDistance < 0 || distance < bestDistance {
			best, bestDistance = traveled+closest.Sub(path[i-1]).Len(), distance
		}

		traveled += path[i].Sub(path[i-1]).Len()
	}

	return best
}

// TruncatePath returns the waypoints of the part of a path that is within the given distance
// of its start. The path's first point is where whatever follows it stands, and is not a
// waypoint; it is all that is returned for a path that goes nowhere.
func TruncatePath(path []Vector, length float32) []Vector {
	var waypoints []Vector
	for i := 1; i < len(path); i++ {
		leg := path[i].Sub(path[i-1])
		if legLength := leg.Len(); legLength >= length {
			if legLength > 0 {
				return append(waypoints, path[i-1].Add(leg.Muls(length/legLength)))
			}
			break
		} else {
			length -= legLength
		}

		waypoints = append(waypoints, path[i])
	}

	if len(waypoints) == 0 {
		return []Vector{path[0]}
	}

	return waypoints
}
