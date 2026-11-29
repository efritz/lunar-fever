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

// PathLength returns the length of the path that starts at a point and goes through each of
// the waypoints in turn.
func PathLength(from Vector, waypoints []Vector) float32 {
	length := float32(0)
	for _, waypoint := range waypoints {
		length += waypoint.Sub(from).Len()
		from = waypoint
	}

	return length
}

// DistanceToPath returns how far a point is from the closest point of a path. A path of one
// point is that point. Legs of no length are skipped.
func DistanceToPath(point Vector, path []Vector) float32 {
	distance := point.Sub(path[0]).Len()
	for i := 1; i < len(path); i++ {
		if !path[i-1].Equal(path[i]) {
			distance = min(distance, PointToSegmentDistance(point, path[i-1], path[i]))
		}
	}

	return distance
}
