package client

import (
	"strconv"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// forceArrowShape is how a force is drawn as a line: how long the line is for each unit of
// force, and the least and the most it is drawn.
type forceArrowShape struct {
	scale     float32
	minLength float32
	maxLength float32
}

// flowArrow returns the shape of the arrow drawn on a tile that a burst empties. The force
// at a hole with a sealed room behind it is two units, which this draws most of the way to
// the edge of the tile. The arrow stays under half a tile so that it never reaches into the
// next tile, however many bursts push the same way, and it is never so short that which way
// it points is lost, since the way the air goes is what the arrows are there to show.
func flowArrow() forceArrowShape {
	return forceArrowShape{scale: 14, minLength: 6, maxLength: constants.TileSize/2 - 4}
}

// bodyForceArrow returns the shape of the line drawn from a body that a burst pushes. It is
// longer for the same force than the arrow of a tile, so that it reaches out from under the
// sprite of the body.
func bodyForceArrow() forceArrowShape {
	return forceArrowShape{scale: 32, minLength: 12, maxLength: 96}
}

// along returns the line that a force is drawn as, from its start to its tip. It points the
// way the force does. No force is no line.
func (a forceArrowShape) along(force math.Vector) math.Vector {
	magnitude := force.Len()
	if magnitude == 0 {
		return math.Vector{}
	}

	return force.Muls(min(max(magnitude*a.scale, a.minLength), a.maxLength) / magnitude)
}

// forceArrowTipSize is the side of the square drawn at the tip of an arrow, which is what
// tells the tip from the start.
const forceArrowTipSize = float32(5)

// forceArrowTip returns the square drawn at the tip of an arrow that starts at a point.
func forceArrowTip(from, along math.Vector) math.Rect {
	tip := from.Add(along)

	return math.Rect{
		Min: tip.Subs(forceArrowTipSize / 2),
		Max: tip.Adds(forceArrowTipSize / 2),
	}
}

// burstHoleMark returns where the hole of a burst is drawn: over the edge that the air
// leaves its tile through, which is where a breach target or a portal on that edge is drawn.
func burstHoleMark(tile rooms.Tile, side maps.TileSide) math.Rect {
	return targetOnSide(tile, side).mark()
}

// burstLabelOffset is how far past the hole the middle of its label is.
const burstLabelOffset = float32(18)

// burstLabelCenter returns the middle of the label of a burst. It lies across the hole from
// the tile the air leaves, where no arrow of the burst is drawn, since the burst does not
// empty that side.
func burstLabelCenter(tile rooms.Tile, side maps.TileSide) math.Vector {
	dRow, dCol := side.Neighbor(0, 0)
	out := math.Vector{X: float32(dCol), Y: float32(dRow)}

	return burstHoleMark(tile, side).Center().Add(out.Muls(burstLabelOffset))
}

// percentLabel returns a whole percent as it is written on the overlay.
func percentLabel(percent int) string {
	return strconv.Itoa(percent) + "%"
}
