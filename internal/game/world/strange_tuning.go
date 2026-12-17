package world

// StrangenessTuning is the numbers of how a host that the player has left grows strange, as a
// group of the world's Tuning (strange.go). Strangeness is a number of points from 0 to
// StrangenessMax that a host keeps; a rate is in points per second, and the world counts it in
// thousandths of a point, as suspicion is, so that a step of 8 ms and a step of 16 ms reach the
// same level. The numbers are chosen, not tuned.
type StrangenessTuning struct {
	// DriftPerSecond is how fast a left host grows strange with nobody attending to it.
	DriftPerSecond int64

	// InViewPerSecond is how fast it falls while the held body sees it, and NearPerSecond while it
	// is within NearReach of the held body, in units. It falls by the larger of the two that apply.
	InViewPerSecond int64
	NearPerSecond   int64
	NearReach       float32

	// WorkedAt is the points it falls at once when the player chooses something from its radial menu.
	WorkedAt int64

	// StrangeAt is the level, in points, from which a host is strange.
	StrangeAt int64
}

// StrangenessMax is the most strangeness a host has, in points.
const StrangenessMax = 1000

// DefaultStrangenessTuning returns the numbers as they were chosen: a host left alone is strange
// after a minute, and is at its most after a hundred seconds.
func DefaultStrangenessTuning() StrangenessTuning {
	return StrangenessTuning{
		DriftPerSecond:  10,
		InViewPerSecond: 20,
		NearPerSecond:   50,
		NearReach:       3 * 64,
		WorkedAt:        500,
		StrangeAt:       600,
	}
}
