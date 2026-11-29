package world

import (
	"math/rand"
	"time"
)

// Tests may read the clock and the shared random source.
func helper(health map[int]int) (time.Time, float32) {
	for id := range health {
		_ = id
	}

	return time.Now(), rand.Float32()
}
