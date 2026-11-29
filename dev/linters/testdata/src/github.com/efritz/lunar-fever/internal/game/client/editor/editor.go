// Package editor is part of the windowed game, which is not held to determinism.
package editor

import (
	"math/rand"
	"time"
)

func blink(tools map[string]bool) (time.Time, float32) {
	for name := range tools {
		_ = name
	}

	return time.Now(), rand.Float32()
}
