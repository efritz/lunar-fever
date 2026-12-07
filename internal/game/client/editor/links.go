package editor

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/client/maprender"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

const (
	// linkThickness is how wide the line between two joined items is drawn.
	linkThickness = float32(3)

	// looseMarkGap is how far outside an item the frame around a loose one is, and
	// looseMarkThickness how thick its sides are.
	looseMarkGap       = float32(4)
	looseMarkThickness = float32(3)
)

// joinedPairs returns the line each join of the given items is drawn as, once for each pair,
// from the one that was placed first to the other, in that order.
func joinedPairs(items []maps.Item) [][2]maps.Item {
	byTile := make(map[maps.Tile]maps.Item, len(items))
	for _, item := range items {
		byTile[item.Tile] = item
	}

	var pairs [][2]maps.Item
	drawn := map[maps.Tile]bool{}
	for _, item := range items {
		other, ok := byTile[item.Link]
		if !item.Linked || !ok || drawn[item.Tile] {
			continue
		}

		drawn[other.Tile] = true
		pairs = append(pairs, [2]maps.Item{item, other})
	}

	return pairs
}

// looseItems returns the items of a kind that links that are joined to none, in the order
// they were placed.
func looseItems(items []maps.Item) []maps.Item {
	var loose []maps.Item
	for _, item := range items {
		if item.Kind.Links() && !item.Linked {
			loose = append(loose, item)
		}
	}

	return loose
}

// looseNotice says how many items are joined to none, for the status bar, and is empty when
// every one is.
func looseNotice(items []maps.Item) string {
	loose := looseItems(items)
	if len(loose) == 0 {
		return ""
	}

	name := strings.ReplaceAll(loose[0].Kind.Name(), "_", " ")
	if len(loose) == 1 {
		return fmt.Sprintf("1 %s end has no other end: place another", name)
	}

	return fmt.Sprintf("%d %s ends have no other end: place another", len(loose), name)
}

// drawJoins draws a line between the two items of each join, to go under the items.
func (e *Editor) drawJoins(items []maps.Item) {
	for _, pair := range joinedPairs(items) {
		color := maprender.ItemColor(pair[0].Kind)
		color.A = 0.8
		e.SpriteBatch.DrawLine(maps.TileCenter(pair[0].Tile.Row, pair[0].Tile.Col), maps.TileCenter(pair[1].Tile.Row, pair[1].Tile.Col), linkThickness, color)
	}
}

// drawLooseMarks draws a frame around each item that is joined to none, to go over the items.
func (e *Editor) drawLooseMarks(items []maps.Item) {
	for _, item := range looseItems(items) {
		center := maps.TileCenter(item.Tile.Row, item.Tile.Col)
		drawFrame(e.SpriteBatch, center, itemSize(item.Kind)/2+looseMarkGap, looseMarkThickness, iconDoorColor)
	}
}

// drawFrame draws the outline of a square with the given center and half of its side.
func drawFrame(batch *rendering.SpriteBatch, center math.Vector, half, thickness float32, color rendering.Color) {
	side := 2 * half
	batch.FillRect(center.X-half, center.Y-half, side, thickness, color)
	batch.FillRect(center.X-half, center.Y+half-thickness, side, thickness, color)
	batch.FillRect(center.X-half, center.Y-half, thickness, side, color)
	batch.FillRect(center.X+half-thickness, center.Y-half, thickness, side, color)
}
