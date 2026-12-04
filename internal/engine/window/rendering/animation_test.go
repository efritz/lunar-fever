package rendering

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFrameQueue(t *testing.T) {
	a, b := Texture{ID: 1}, Texture{ID: 2}
	q := NewFrameQueue[Texture](100)

	assert.True(t, q.Empty())
	_, ok := q.Next(1000)
	assert.False(t, ok, "nothing to show")

	// The first frame is due at once, and the next an interval later
	q.Load([]Texture{a, b})
	frame, ok := q.Next(0)
	assert.True(t, ok)
	assert.Equal(t, a, frame)

	_, ok = q.Next(60)
	assert.False(t, ok)
	frame, ok = q.Next(60)
	assert.True(t, ok)
	assert.Equal(t, b, frame)
	assert.True(t, q.Empty())

	q.Load([]Texture{a, b})
	q.Reset()
	assert.True(t, q.Empty())
}
