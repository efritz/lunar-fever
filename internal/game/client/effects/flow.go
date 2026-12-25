package effects

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world/air"
)

// pastHoleShare is how much of the force at a hole is the wind on the tile across it, which
// the burst does not push but the air still goes through.
const pastHoleShare = float32(0.6)

// pastHoleReach is how many tiles past the hole of a burst the air is drawn going out. Its
// force falls in a straight line from the share of the first of them to nothing at the tile
// after the last, so that the wind fades out and does not stop.
const pastHoleReach = 7

// windDecaySec is how long the wind takes to ease down to nothing once the burst that made it
// is over, because the rooms are no longer joined: a door shut, a hole sealed. It is the wind
// that is drawn that eases, in a straight line; the pressure it is drawn from is the world's, and
// is already settled.
const windDecaySec = float32(1)

// flowGrid is the way the air goes on each tile of the map, as the force that a burst puts on
// a body there: two numbers a tile, in rows from the top. It is what the wind is drawn from.
//
// It is rebuilt on every frame that a burst is under way, at full strength with no lag. When
// the last burst ends the grid it had is eased to zero over windDecaySec, and then not touched
// again, so that a base that nothing has breached costs nothing.
type flowGrid struct {
	width, height int
	values        []float32

	// live is the grid of the last frame that a burst was under way, and strength how much of
	// it is drawn: one while a burst is under way, and less each frame after the last ends,
	// until it is nothing.
	live     []float32
	strength float32

	// set is true if values holds anything but zero.
	set bool
}

func newFlowGrid(width, height int) *flowGrid {
	return &flowGrid{width: width, height: height, values: make([]float32, width*height*2), live: make([]float32, width*height*2)}
}

// fill works the grid out again from the force at the middle of each tile, and returns true
// if it is not what it was: there are bursts, or there were, and the wind is yet to die away.
// elapsedMs is the time since the last frame, which eases the wind once the bursts are over. The tile across the hole of a
// burst is not one that it empties, so no force is put on a body there, but the air goes out
// through it, and it is given a share of the force at the hole.
func (g *flowGrid) fill(force func(math.Vector) math.Vector, bursts []*air.Burst, elapsedMs int64) bool {
	if len(bursts) == 0 {
		if !g.set {
			return false
		}

		g.strength -= float32(elapsedMs) / 1000 / windDecaySec
		if g.strength <= 0 {
			clear(g.values)
			clear(g.live)
			g.strength = 0
			g.set = false
			return true
		}

		for i, v := range g.live {
			g.values[i] = v * g.strength
		}

		return true
	}

	for row := 0; row < g.height; row++ {
		for col := 0; col < g.width; col++ {
			f := force(maps.TileCenter(row, col))
			g.values[(row*g.width+col)*2] = f.X
			g.values[(row*g.width+col)*2+1] = f.Y
		}
	}

	for _, burst := range bursts {
		atHole := force(maps.TileCenter(burst.Tile.Row, burst.Tile.Col)).Len()
		dir := burst.Side.Direction()
		row, col := burst.Tile.Row, burst.Tile.Col

		// The air goes out through the hole and on into the low-pressure space beyond it,
		// fading with each tile to nothing, so that the wind is seen well past the hole
		for i := 0; i < pastHoleReach; i++ {
			row, col = burst.Side.Neighbor(row, col)
			if row < 0 || row >= g.height || col < 0 || col >= g.width {
				break
			}

			// Another burst, or the push of this one, is already there
			j := (row*g.width + col) * 2
			if g.values[j] == 0 && g.values[j+1] == 0 {
				share := pastHoleShare * (1 - float32(i)/pastHoleReach)
				out := dir.Muls(atHole * share)
				g.values[j], g.values[j+1] = out.X, out.Y
			}
		}
	}

	copy(g.live, g.values)
	g.strength = 1
	g.set = true
	return true
}

// FlowField is the grid of the way the air goes, as a texture that the composite shader reads.
type FlowField struct {
	grid    *flowGrid
	texture *rendering.FloatTexture
}

// NewFlowField returns the field of a map of the given size in tiles. It needs a window.
func NewFlowField(width, height int) *FlowField {
	return &FlowField{grid: newFlowGrid(width, height), texture: rendering.NewFloatTexture(width, height)}
}

// Update sends the texture the way the air goes now, where that has changed.
func (f *FlowField) Update(force func(math.Vector) math.Vector, bursts []*air.Burst, elapsedMs int64) error {
	if !f.grid.fill(force, bursts, elapsedMs) {
		return nil
	}

	return f.texture.Update(f.grid.values)
}

// Quiet returns true if the field holds nothing but zero, so that the wind moves no part of the
// picture.
func (f *FlowField) Quiet() bool {
	return !f.grid.set
}

// Texture is what the shader reads, with a vertical coordinate that grows down the map.
func (f *FlowField) Texture() rendering.Texture {
	return f.texture.Texture()
}

// Size is the size of the map that the field covers, in units of the world.
func (f *FlowField) Size() math.Vector {
	return maps.TileOrigin(f.grid.height, f.grid.width)
}

// Delete frees the texture.
func (f *FlowField) Delete() {
	f.texture.Delete()
}
