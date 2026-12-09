package render

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/sprites"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// objectIconInset is how far the sprite of an object stands in from the edge of the box it is
// drawn in. The sprite has a rim of its own, so it is less than the inset of a square.
const objectIconInset = float32(2)

// drawObjectSprite draws the sprite of a kind of object in a box, the same sprite that the floor
// and the editor show, and returns true. It returns false, and draws nothing, for a kind that has
// none (the beacon) or where there is no atlas, which the caller draws as a square of the color
// of the kind and its letter.
func drawObjectSprite(sb *rendering.SpriteBatch, set *sprites.Set, kind world.ObjectKind, box math.Rect) bool {
	item, ok := objectItem(kind)
	if !ok {
		return false
	}

	texture, ok := set.Item(item)
	if !ok {
		return false
	}

	sb.Draw(texture, box.Min.X+objectIconInset, box.Min.Y+objectIconInset, box.Width()-2*objectIconInset, box.Height()-2*objectIconInset)

	return true
}
