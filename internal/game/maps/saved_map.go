package maps

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// A saved map is its tiles (WriteTileMap) and then any number of sections, each a number
// that says what it holds and then what it holds. A file with no sections is a map with
// nothing but tiles, which is what every map was before there were sections. The one thing
// the sections hold today is the items, and a file has at most one section of them.

const (
	// sectionNumberedItems is the number of the section that held the items of a map by the
	// number of each kind: how many there are, and then the kind, row, and column of each, in
	// the order they were placed. It is read and not written. The vents in it are joined in
	// the order they come, the first with the second, the third with the fourth.
	sectionNumberedItems = 1

	// sectionItems is the number of the section that holds the items of a map: how many
	// there are, and then for each, in the order they were placed, the name of its kind (how
	// many bytes it is, and then the bytes), its row, its column, and the item it is joined
	// to: 0 for none, and otherwise the place of that item in the order, counting from 1.
	sectionItems = 2
)

// legacyKindNames are the kinds by the numbers that sectionNumberedItems held. It is a
// record of the files that were written, and so it is never changed: a kind that is added
// has no number there.
var legacyKindNames = []string{"charge", "player", "rover", "npc", "air_lock", "vent", "patient", "switch"}

// ErrMapSection is returned for a saved map with something after its tiles that is not a
// section this game reads, or a section that does not hold what it should.
var ErrMapSection = errors.New("the map has a section this game does not read")

// maxSectionBytes is the most bytes the sections of a map with so many tiles take: the
// number of the one section, its count, and for an item on every tile the longest name of a
// kind, its length, and three more values.
func maxSectionBytes(tiles int64) int64 {
	return (2+4*tiles)*binary.MaxVarintLen64 + tiles*maxKindNameLength
}

// ReadMap reads a map that WriteMap wrote: its tiles, and the items placed on them. A map
// written with no items, or by WriteTileMap, has none. What follows the tiles and is not a
// section is an error, as are an item of no kind, one off the map, two on one tile, two of a
// kind a map has one of, and a join that the two items it is of do not both hold.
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

	name := func(what string) (string, error) {
		length, err := next(what)
		if err != nil {
			return "", err
		}
		if length < 0 || length > maxKindNameLength {
			return "", fmt.Errorf("%w: %s is %d bytes long", ErrMapSection, what, length)
		}
		if length > int64(len(data)) {
			return "", fmt.Errorf("%w: %s: %w", ErrMapSection, what, io.ErrUnexpectedEOF)
		}

		text := string(data[:length])
		data = data[length:]
		return text, nil
	}

	var read []readItem
	for sections := 0; len(data) > 0; sections++ {
		section, err := next("the number of a section")
		if err != nil {
			return nil, nil, err
		}
		if section != sectionNumberedItems && section != sectionItems {
			return nil, nil, fmt.Errorf("%w: section %d", ErrMapSection, section)
		}
		if sections > 0 {
			return nil, nil, fmt.Errorf("%w: a second section of items", ErrMapSection)
		}

		count, err := next("the number of items")
		if err != nil {
			return nil, nil, err
		}
		if count < 0 || count > int64(m.width*m.height) {
			return nil, nil, fmt.Errorf("%w: %d items on %d tiles", ErrMapSection, count, m.width*m.height)
		}

		for i := range count {
			what := fmt.Sprintf("item %d of %d", i, count)

			var item readItem
			if section == sectionNumberedItems {
				number, err := next(what)
				if err != nil {
					return nil, nil, err
				}
				if number < 0 || number >= int64(len(legacyKindNames)) {
					return nil, nil, fmt.Errorf("%w: item %d is of kind %d", ErrMapSection, i, number)
				}

				item.kind = legacyKindNames[number]
			} else if item.kind, err = name(what); err != nil {
				return nil, nil, err
			}

			var values [2]int64
			for j := range values {
				if values[j], err = next(what); err != nil {
					return nil, nil, err
				}
			}
			item.row, item.col = values[0], values[1]

			if section == sectionItems {
				if item.link, err = next(what); err != nil {
					return nil, nil, err
				}
			}

			read = append(read, item)
		}

		if section == sectionNumberedItems {
			joinInOrder(read)
		}
	}

	items, err := buildItems(m, read)
	if err != nil {
		return nil, nil, err
	}

	return m, items, nil
}

// readItem is an item as a file holds it: the name of its kind, where it is, and the place
// in the file, from 1, of the item it is joined to, or 0.
type readItem struct {
	kind     string
	row, col int64
	link     int64
}

// joinInOrder joins the vents of the numbered section, which has no joins, in the order they
// are in: the first with the second, the third with the fourth. One left over is loose.
func joinInOrder(items []readItem) {
	var open = -1
	for i, item := range items {
		if item.kind != kindNames[ItemVent] {
			continue
		}

		if open < 0 {
			open = i
			continue
		}

		items[open].link, items[i].link = int64(i+1), int64(open+1)
		open = -1
	}
}

// buildItems makes the items of what a file held, and returns an error for the first that is
// of no kind, off the map, on a tile that is taken, the second of a kind a map has one of, or
// joined to an item that is not joined to it, is not of its kind, or is itself.
func buildItems(m *TileMap, read []readItem) (*Items, error) {
	items := NewItems()
	taken := map[Tile]bool{}
	var kinds [ItemKinds]int

	for i, item := range read {
		kind, ok := LookupItemKind(item.kind)
		if !ok {
			return nil, fmt.Errorf("%w: item %d is of kind %q", ErrMapSection, i, item.kind)
		}
		if item.row < 0 || item.row >= int64(m.height) || item.col < 0 || item.col >= int64(m.width) {
			return nil, fmt.Errorf("%w: item %d is off the map, at row %d and column %d", ErrMapSection, i, item.row, item.col)
		}

		tile := Tile{int(item.row), int(item.col)}
		if taken[tile] {
			return nil, fmt.Errorf("%w: item %d is the second at row %d and column %d", ErrMapSection, i, item.row, item.col)
		}

		if kinds[kind]++; kinds[kind] > 1 && kind.Single() {
			return nil, fmt.Errorf("%w: item %d is the second of kind %q, which a map has one of", ErrMapSection, i, item.kind)
		}

		taken[tile] = true
		items.items = append(items.items, Item{Kind: kind, Tile: tile})
	}

	for i, item := range read {
		if item.link == 0 {
			continue
		}

		other := item.link - 1
		switch {
		case item.link < 0 || other >= int64(len(read)) || other == int64(i):
			return nil, fmt.Errorf("%w: item %d is joined to %d, which is not another item", ErrMapSection, i, item.link)
		case read[other].link != int64(i+1):
			return nil, fmt.Errorf("%w: item %d is joined to item %d, which is not joined to it", ErrMapSection, i, other)
		case read[other].kind != item.kind || !items.items[i].Kind.Links():
			return nil, fmt.Errorf("%w: item %d of kind %q is joined to one of kind %q", ErrMapSection, i, item.kind, read[other].kind)
		}

		items.items[i].Link, items.items[i].Linked = items.items[other].Tile, true
	}

	return items, nil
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
		read := make([]readItem, len(placed))
		place := map[Tile]int{}
		for i, item := range placed {
			if item.Kind < 0 || item.Kind >= ItemKinds || !m.inBounds(item.Tile.Row, item.Tile.Col) {
				return fmt.Errorf("%w: item %d of kind %d at row %d and column %d", ErrMapSection, i, item.Kind, item.Tile.Row, item.Tile.Col)
			}

			place[item.Tile] = i
			read[i] = readItem{kind: item.Kind.Name(), row: int64(item.Tile.Row), col: int64(item.Tile.Col)}
		}

		for i, item := range placed {
			if !item.Linked {
				continue
			}

			other, ok := place[item.Link]
			if !ok {
				return fmt.Errorf("%w: item %d is joined to row %d and column %d, where there is none", ErrMapSection, i, item.Link.Row, item.Link.Col)
			}

			read[i].link = int64(other + 1)
		}

		// ReadMap holds a file to the same: what it would refuse is not written.
		if _, err := buildItems(m, read); err != nil {
			return err
		}

		buf = binary.AppendVarint(buf, sectionItems)
		buf = binary.AppendVarint(buf, int64(len(read)))
		for _, item := range read {
			buf = binary.AppendVarint(buf, int64(len(item.kind)))
			buf = append(buf, item.kind...)
			buf = binary.AppendVarint(buf, item.row)
			buf = binary.AppendVarint(buf, item.col)
			buf = binary.AppendVarint(buf, item.link)
		}
	}

	_, err = w.Write(buf)
	return err
}
