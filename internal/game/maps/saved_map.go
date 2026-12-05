package maps

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// A saved map is its tiles (WriteTileMap) and then any number of sections, each a number
// that says what it holds and then what it holds. A file with no sections is a map with
// nothing but tiles, which is what every map was before there were sections. The one
// section today is the items.

// sectionItems is the number of the section that holds the items of a map: how many there
// are, and then the kind, row, and column of each, in the order they were placed.
const sectionItems = 1

// ErrMapSection is returned for a saved map with something after its tiles that is not a
// section this game reads, or a section that does not hold what it should.
var ErrMapSection = errors.New("the map has a section this game does not read")

// maxSectionBytes is the most bytes the sections of a map with so many tiles take: the
// number of the one section, its count, and three values for an item on every tile.
func maxSectionBytes(tiles int64) int64 {
	return (2 + 3*tiles) * binary.MaxVarintLen64
}

// ReadMap reads a map that WriteMap wrote: its tiles, and the items placed on them. A map
// written with no items, or by WriteTileMap, has none. What follows the tiles and is not a
// section is an error, as are an item of no kind, one off the map, two on one tile, and
// two of a kind a map has one of.
// An item is not asked to lie on floor (Items.On).
func ReadMap(r io.Reader) (*TileMap, *Items, error) {
	m, data, err := readTiles(r)
	if err != nil {
		return nil, nil, err
	}

	next := func(what string) (int64, error) {
		val, n := binary.Varint(data)
		if n <= 0 {
			return 0, fmt.Errorf("%w: %s: %w", ErrMapSection, what, io.ErrUnexpectedEOF)
		}

		data = data[n:]
		return val, nil
	}

	items := NewItems()
	taken := map[Tile]bool{}
	var kinds [ItemKinds]int
	for len(data) > 0 {
		section, err := next("the number of a section")
		if err != nil {
			return nil, nil, err
		}
		if section != sectionItems {
			return nil, nil, fmt.Errorf("%w: section %d", ErrMapSection, section)
		}

		count, err := next("the number of items")
		if err != nil {
			return nil, nil, err
		}
		if count < 0 || count > int64(m.width*m.height) {
			return nil, nil, fmt.Errorf("%w: %d items on %d tiles", ErrMapSection, count, m.width*m.height)
		}

		for i := range count {
			var values [3]int64
			for j := range values {
				if values[j], err = next(fmt.Sprintf("item %d of %d", i, count)); err != nil {
					return nil, nil, err
				}
			}

			kind, row, col := values[0], values[1], values[2]
			if kind < 0 || kind >= int64(ItemKinds) {
				return nil, nil, fmt.Errorf("%w: item %d is of kind %d", ErrMapSection, i, kind)
			}
			if row < 0 || row >= int64(m.height) || col < 0 || col >= int64(m.width) {
				return nil, nil, fmt.Errorf("%w: item %d is off the map, at row %d and column %d", ErrMapSection, i, row, col)
			}

			tile := Tile{int(row), int(col)}
			if taken[tile] {
				return nil, nil, fmt.Errorf("%w: item %d is the second at row %d and column %d", ErrMapSection, i, row, col)
			}

			if kinds[kind]++; kinds[kind] > 1 && ItemKind(kind).Single() {
				return nil, nil, fmt.Errorf("%w: item %d is the second of kind %d, which a map has one of", ErrMapSection, i, kind)
			}

			taken[tile] = true
			items.items = append(items.items, Item{Kind: ItemKind(kind), Tile: tile})
		}
	}

	return m, items, nil
}

// WriteMap writes a map and the items placed on it for ReadMap. With no items it writes
// what WriteTileMap does: the section is there only when something is in it. It refuses
// what ReadMap would, so that nothing is saved that cannot be read back.
func WriteMap(m *TileMap, items *Items, w io.Writer) error {
	buf, err := appendTiles(nil, m)
	if err != nil {
		return err
	}

	if placed := items.All(); len(placed) > 0 {
		buf = binary.AppendVarint(buf, sectionItems)
		buf = binary.AppendVarint(buf, int64(len(placed)))

		var kinds [ItemKinds]int
		for i, item := range placed {
			if item.Kind >= 0 && item.Kind < ItemKinds {
				if kinds[item.Kind]++; kinds[item.Kind] > 1 && item.Kind.Single() {
					return fmt.Errorf("%w: item %d is the second of kind %d, which a map has one of", ErrMapSection, i, item.Kind)
				}
			}

			if item.Kind < 0 || item.Kind >= ItemKinds || !m.inBounds(item.Tile.Row, item.Tile.Col) {
				return fmt.Errorf("%w: item %d of kind %d at row %d and column %d", ErrMapSection, i, item.Kind, item.Tile.Row, item.Tile.Col)
			}

			buf = binary.AppendVarint(buf, int64(item.Kind))
			buf = binary.AppendVarint(buf, int64(item.Tile.Row))
			buf = binary.AppendVarint(buf, int64(item.Tile.Col))
		}
	}

	_, err = w.Write(buf)
	return err
}
