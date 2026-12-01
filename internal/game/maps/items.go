package maps

import "slices"

// ItemKind is what sort of thing an item is.
type ItemKind int

const (
	// ItemCharge is an explosive charge.
	ItemCharge ItemKind = iota

	// itemKinds is how many kinds of item there are.
	itemKinds
)

// Item is something that lies on a tile of a map when a game on it starts, in the middle
// of the tile. It is not part of the tile map: the tiles say nothing of it.
type Item struct {
	Kind ItemKind
	Tile Tile
}

// Items are the items placed on a map, at most one to a tile, in the order they were
// placed. A nil Items holds none.
type Items struct {
	items []Item
}

// NewItems returns a set of the given items. Of two on one tile it holds the first.
func NewItems(items ...Item) *Items {
	s := &Items{}
	for _, item := range items {
		s.Place(item)
	}

	return s
}

// All returns every item, in the order they were placed. Some may lie where the map has
// since changed under them (On).
func (s *Items) All() []Item {
	if s == nil {
		return nil
	}

	return s.items
}

// At returns the item on the tile at (row, col), and false if there is none.
func (s *Items) At(row, col int) (Item, bool) {
	for _, item := range s.All() {
		if item.Tile == (Tile{row, col}) {
			return item, true
		}
	}

	return Item{}, false
}

// Place adds an item, after those already placed. It returns false, and adds nothing, if
// there is an item on its tile already.
func (s *Items) Place(item Item) bool {
	if _, ok := s.At(item.Tile.Row, item.Tile.Col); ok {
		return false
	}

	s.items = append(s.items, item)
	return true
}

// Remove takes away the item on the tile at (row, col) and returns it, and false if there
// was none.
func (s *Items) Remove(row, col int) (Item, bool) {
	for i, item := range s.All() {
		if item.Tile == (Tile{row, col}) {
			s.items = slices.Delete(s.items, i, i+1)
			return item, true
		}
	}

	return Item{}, false
}

// Shift moves every item down by dRow tiles and right by dCol, as when the map they are on
// is given more rows above or columns to the left, or is trimmed of them.
func (s *Items) Shift(dRow, dCol int) {
	for i := range s.All() {
		s.items[i].Tile.Row += dRow
		s.items[i].Tile.Col += dCol
	}
}

// On returns the items that lie where an item can on a map, in the order they were placed:
// on floor that no fixture covers (CanHoldItem). An item is not part of the tile map, so
// an edit to the tiles can leave one over nothing or under a bench. Such an item is not
// drawn, saved, or put in a game, and is found again if the tiles are put back.
func (s *Items) On(m *TileMap) []Item {
	var on []Item
	for _, item := range s.All() {
		if m.CanHoldItem(item.Tile.Row, item.Tile.Col) {
			on = append(on, item)
		}
	}

	return on
}

// CanHoldItem returns true if an item can lie on the tile at (row, col): it is floor, and
// no fixture covers it.
func (m *TileMap) CanHoldItem(row, col int) bool {
	if !m.GetBit(row, col, FloorBit) {
		return false
	}

	_, covered := m.FixtureCovering(row, col)
	return !covered
}
