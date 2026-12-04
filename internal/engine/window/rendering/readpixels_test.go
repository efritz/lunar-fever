package rendering

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFlipRowsTurnsAnImageUpsideDown(t *testing.T) {
	pix := []uint8{
		1, 1,
		2, 2,
		3, 3,
	}

	flipRows(pix, 2, 3)
	assert.Equal(t, []uint8{3, 3, 2, 2, 1, 1}, pix)

	flipRows(pix, 2, 3)
	assert.Equal(t, []uint8{1, 1, 2, 2, 3, 3}, pix, "twice is not at all")
}

func TestFlipRowsOfNothingDoesNothing(t *testing.T) {
	flipRows[uint8](nil, 0, 0)
	flipRows([]uint8{7, 7}, 2, 1)
}
