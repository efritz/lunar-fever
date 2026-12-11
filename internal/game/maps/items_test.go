package maps

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func charge(row, col int) Item {
	return Item{Kind: ItemCharge, Tile: Tile{row, col}}
}

func TestItemsAreOneToATileInTheOrderTheyWerePlaced(t *testing.T) {
	items := NewItems()
	assert.True(t, items.Place(charge(2, 3)))
	assert.True(t, items.Place(charge(1, 1)))
	assert.False(t, items.Place(charge(2, 3)), "the tile is taken")
	assert.Equal(t, []Item{charge(2, 3), charge(1, 1)}, items.All())

	item, ok := items.At(1, 1)
	assert.True(t, ok)
	assert.Equal(t, charge(1, 1), item)
	_, ok = items.At(3, 2)
	assert.False(t, ok)

	removed, ok := items.Remove(2, 3)
	assert.True(t, ok)
	assert.Equal(t, charge(2, 3), removed)
	_, ok = items.Remove(2, 3)
	assert.False(t, ok)
	assert.Equal(t, []Item{charge(1, 1)}, items.All())

	items.Shift(2, -1)
	assert.Equal(t, []Item{charge(3, 0)}, items.All())
}

func TestAMapHasOnePlayer(t *testing.T) {
	at := func(kind ItemKind, row, col int) Item { return Item{Kind: kind, Tile: Tile{row, col}} }

	items := NewItems(at(ItemPlayer, 1, 1), at(ItemNpc, 1, 2), at(ItemNpc, 1, 3), at(ItemRover, 2, 1), at(ItemCharge, 2, 2), at(ItemCharge, 2, 3))
	assert.Len(t, items.All(), 6)

	assert.False(t, items.Place(at(ItemPlayer, 3, 3)), "a second player")
	assert.Len(t, items.All(), 6)

	assert.True(t, items.Place(at(ItemRover, 3, 3)), "a map has as many rovers as it has places to park them")
	assert.Len(t, items.All(), 7)
	_, removed := items.Remove(3, 3)
	assert.True(t, removed)

	player, ok := items.Of(ItemPlayer)
	assert.True(t, ok)
	assert.Equal(t, at(ItemPlayer, 1, 1), player)
	_, ok = NewItems().Of(ItemPlayer)
	assert.False(t, ok)

	var buf bytes.Buffer
	m := NewTileMap(5, 5)
	require.NoError(t, WriteMap(m, items, &buf))
	_, read, err := ReadMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, items.All(), read.All())

	for name, twice := range map[string][]Item{
		"two players": {at(ItemPlayer, 1, 1), at(ItemPlayer, 2, 2)},
	} {
		var buf bytes.Buffer
		assert.ErrorIs(t, WriteMap(m, &Items{items: twice}, &buf), ErrMapSection, name)
		assert.Zero(t, buf.Len(), name)

		data := binary.AppendVarint(nil, 5)
		data = binary.AppendVarint(data, 5)
		data = binary.AppendVarint(data, constants.TileSize)
		data = append(data, make([]byte, 25)...)
		for _, value := range []int64{sectionItems, 2, int64(twice[0].Kind), 1, 1, int64(twice[1].Kind), 2, 2} {
			data = binary.AppendVarint(data, value)
		}
		_, _, err := ReadMap(bytes.NewReader(data))
		assert.ErrorIs(t, err, ErrMapSection, name)
	}
}

func TestNoItemsAreHeldByNil(t *testing.T) {
	var items *Items

	assert.Empty(t, items.All())
	assert.Empty(t, items.On(NewTileMap(2, 2)))
	_, ok := items.At(0, 0)
	assert.False(t, ok)
	_, ok = items.Remove(0, 0)
	assert.False(t, ok)
	items.Shift(1, 1)
}

func TestItemsLieOnFloorThatNoFixtureCovers(t *testing.T) {
	m := NewTileMap(6, 6)
	for row := 1; row <= 4; row++ {
		for col := 1; col <= 4; col++ {
			m.AddFloor(row, col)
		}
	}
	m.PlaceFixture(2, 2, Fixtures[FixtureBench])

	items := NewItems(charge(1, 1), charge(0, 0), charge(2, 2), charge(3, 2), charge(4, 2), charge(9, 9))
	assert.Equal(t, []Item{charge(1, 1), charge(4, 2)}, items.On(m), "not off the floor, and not under the bench")

	m.RemoveFixture(2, 2)
	assert.Equal(t, []Item{charge(1, 1), charge(2, 2), charge(3, 2), charge(4, 2)}, items.On(m), "found again once the bench is gone")
}

func TestMapReadWriteRoundTripWithItems(t *testing.T) {
	m := NewTileMap(4, 3)
	m.SetBit(0, 0, FloorBit)
	m.SetBits(1, 1, -12345)
	items := NewItems(charge(2, 3), charge(0, 0))

	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, items, &buf))

	read, readItems, err := ReadMap(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	assert.Equal(t, m, read)
	assert.Equal(t, items.All(), readItems.All())

	tiles, err := ReadTileMap(bytes.NewReader(buf.Bytes()))
	require.NoError(t, err)
	assert.Equal(t, m, tiles, "the tiles are read alone, past the items")
}

// A kind added later is numbered after the kinds before it, so a file saved before it is read
// as it was, and an air lock is saved and read like the rest, beside others on other tiles.
func TestAnAirLockIsSavedAndReadBack(t *testing.T) {
	assert.Equal(t, ItemKind(4), ItemAirLock, "kinds are numbered in the file")

	m := NewTileMap(5, 5)
	items := NewItems(charge(0, 0), Item{Kind: ItemAirLock, Tile: Tile{2, 1}}, Item{Kind: ItemAirLock, Tile: Tile{3, 2}})
	assert.False(t, ItemAirLock.Single(), "a map has as many air locks as it has chambers")

	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, items, &buf))

	_, read, err := ReadMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, items.All(), read.All())

	var off bytes.Buffer
	assert.ErrorIs(t, WriteMap(m, &Items{items: []Item{{Kind: ItemAirLock, Tile: Tile{5, 0}}}}, &off), ErrMapSection)
}

// The items are a section of the file that is there only when a map has some, so a map
// with none is the file it always was, and such a file is a map with no items.
func TestMapWithNoItemsIsWrittenAsItsTiles(t *testing.T) {
	m := NewTileMap(3, 2)
	m.SetBit(1, 1, FloorBit)

	var tiles bytes.Buffer
	require.NoError(t, WriteTileMap(m, &tiles))

	for name, items := range map[string]*Items{"nil": nil, "empty": NewItems()} {
		var buf bytes.Buffer
		require.NoError(t, WriteMap(m, items, &buf), name)
		assert.Equal(t, tiles.Bytes(), buf.Bytes(), name)
	}

	read, items, err := ReadMap(&tiles)
	require.NoError(t, err)
	assert.Equal(t, m, read)
	require.NotNil(t, items)
	assert.Empty(t, items.All())
}

func TestMapWriteRefusesWhatCouldNotBeReadBack(t *testing.T) {
	m := NewTileMap(2, 2)

	for name, item := range map[string]Item{
		"off the map": charge(2, 0),
		"above it":    charge(-1, 0),
		"of no kind":  {Kind: ItemKinds, Tile: Tile{0, 0}},
	} {
		var buf bytes.Buffer
		err := WriteMap(m, &Items{items: []Item{item}}, &buf)
		assert.ErrorIs(t, err, ErrMapSection, name)
		assert.Zero(t, buf.Len(), name)
	}
}

// What follows the tiles of a map and is not its items is an error, and never a panic.
func TestMapReadCorruptSectionIsAnError(t *testing.T) {
	tiles := []int64{2, 2, constants.TileSize, 1, 1, 1, 1}
	encode := func(values ...int64) []byte {
		var buf []byte
		for _, value := range append(tiles, values...) {
			buf = binary.AppendVarint(buf, value)
		}

		return buf
	}

	for _, testCase := range []struct {
		name string
		data []byte
		is   error
	}{
		{name: "another section", data: encode(3, 0)},
		{name: "text", data: append(encode(), "not a section"...)},
		{name: "no count", data: encode(sectionNumberedItems), is: io.ErrUnexpectedEOF},
		{name: "negative count", data: encode(sectionNumberedItems, -1)},
		{name: "more items than tiles", data: encode(sectionNumberedItems, 5)},
		{name: "an item missing", data: encode(sectionNumberedItems, 2, 0, 0, 0), is: io.ErrUnexpectedEOF},
		{name: "an item cut short", data: encode(sectionNumberedItems, 1, 0, 1), is: io.ErrUnexpectedEOF},
		{name: "a kind there is none of", data: encode(sectionNumberedItems, 1, int64(ItemKinds), 0, 0)},
		{name: "a negative kind", data: encode(sectionNumberedItems, 1, -1, 0, 0)},
		{name: "a row off the map", data: encode(sectionNumberedItems, 1, 0, 2, 0)},
		{name: "a negative column", data: encode(sectionNumberedItems, 1, 0, 0, -1)},
		{name: "two on one tile", data: encode(sectionNumberedItems, 2, 0, 1, 1, 0, 1, 1)},
		{name: "a second section after the items", data: encode(sectionNumberedItems, 1, 0, 1, 1, 7)},
		{name: "a second section of items", data: encode(sectionNumberedItems, 1, 0, 1, 1, sectionItems, 0)},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				m     *TileMap
				items *Items
				err   error
			)
			require.NotPanics(t, func() { m, items, err = ReadMap(bytes.NewReader(testCase.data)) })
			require.ErrorIs(t, err, ErrMapSection)
			assert.Nil(t, m)
			assert.Nil(t, items)
			if testCase.is != nil {
				assert.ErrorIs(t, err, testCase.is)
			}

			_, err = ReadTileMap(bytes.NewReader(testCase.data))
			assert.NoError(t, err, "the tiles are still read alone")
		})
	}
}

// A map with an item on every tile is read back: the most a file is read for takes it in.
func TestMapReadWriteWithAnItemOnEveryTile(t *testing.T) {
	m := NewTileMap(9, 7)
	items := NewItems()
	for row := range 7 {
		for col := range 9 {
			m.SetBits(row, col, -1)
			items.Place(charge(row, col))
		}
	}

	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, items, &buf))

	read, readItems, err := ReadMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, m, read)
	assert.Equal(t, items.All(), readItems.All())
}

func TestTrimShiftSaysHowFarATileMoved(t *testing.T) {
	m := NewTileMap(10, 8)
	m.SetBit(3, 4, FloorBit)
	m.SetBit(5, 6, FloorBit)

	trimmed, dRow, dCol := m.TrimShift()
	assert.Equal(t, [2]int{-2, -3}, [2]int{dRow, dCol})
	assert.True(t, trimmed.GetBit(3+dRow, 4+dCol, FloorBit))
	assert.True(t, trimmed.GetBit(5+dRow, 6+dCol, FloorBit))

	_, dRow, dCol = NewTileMap(3, 3).TrimShift()
	assert.Equal(t, [2]int{0, 0}, [2]int{dRow, dCol}, "nothing moves on a map with nothing on it")
}

// A vent end is saved and read like the rest, and a map has as many as it has vents.
func TestAVentEndIsSavedAndReadBack(t *testing.T) {
	assert.Equal(t, ItemKind(5), ItemVent, "kinds are numbered in the file")
	assert.False(t, ItemVent.Single())

	m := NewTileMap(5, 5)
	items := NewItems(Item{Kind: ItemVent, Tile: Tile{1, 1}}, Item{Kind: ItemVent, Tile: Tile{3, 3}})

	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, items, &buf))

	_, read, err := ReadMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, items.All(), read.All())
}

func vent(row, col int) Item {
	return Item{Kind: ItemVent, Tile: Tile{row, col}}
}

// A name is what a file holds for a kind, so a name is never changed: this is the list of
// them, and a failure here is a saved map that means something else.
func TestKindNamesAreWhatFilesHold(t *testing.T) {
	assert.Equal(t, [ItemKinds]string{"charge", "player", "rover", "npc", "air_lock", "vent", "patient", "switch", "surface", "case", "badge", "keycard", "receiving_locker", "terminal", "rover_door", "crate", "suit", "canister", "suit_rack", "alarm", "robot"}, kindNames)

	seen := map[string]bool{}
	for kind := range ItemKinds {
		name := kind.Name()
		assert.NotEmpty(t, name)
		assert.LessOrEqual(t, len(name), maxKindNameLength, name)
		assert.False(t, seen[name], "%s is the name of two kinds", name)
		seen[name] = true

		found, ok := LookupItemKind(name)
		assert.True(t, ok, name)
		assert.Equal(t, kind, found, name)
	}

	assert.Equal(t, "", ItemKind(-1).Name())
	assert.Equal(t, "", ItemKinds.Name())
	_, ok := LookupItemKind("unicorn")
	assert.False(t, ok)

	// The numbers a file held before names are of the kinds they were of
	for number, name := range legacyKindNames {
		assert.Equal(t, ItemKind(number).Name(), name)
	}
}

// A file written before there were names is read with its numbers meaning what they meant, and
// its vents are joined in the order they were placed.
func TestMapReadsTheItemsOfAFileOfNumbers(t *testing.T) {
	tiles := []int64{4, 4, constants.TileSize, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	encode := func(values ...int64) []byte {
		var buf []byte
		for _, value := range append(tiles, values...) {
			buf = binary.AppendVarint(buf, value)
		}

		return buf
	}

	// A charge, then vents on three tiles of a row and a fourth tile of the next, a player
	// and a switch
	data := encode(sectionNumberedItems, 6, 0, 0, 0, 5, 1, 0, 5, 1, 1, 5, 1, 2, 1, 2, 2, 7, 3, 3)
	_, items, err := ReadMap(bytes.NewReader(data))
	require.NoError(t, err)

	first, second, third := Tile{1, 0}, Tile{1, 1}, Tile{1, 2}
	assert.Equal(t, []Item{
		{Kind: ItemCharge, Tile: Tile{0, 0}},
		{Kind: ItemVent, Tile: first, Link: second, Linked: true},
		{Kind: ItemVent, Tile: second, Link: first, Linked: true},
		{Kind: ItemVent, Tile: third},
		{Kind: ItemPlayer, Tile: Tile{2, 2}},
		{Kind: ItemSwitch, Tile: Tile{3, 3}},
	}, items.All())
}

func TestMapWritesTheKindsByName(t *testing.T) {
	m := NewTileMap(4, 4)
	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, NewItems(Item{Kind: ItemAirLock, Tile: Tile{1, 2}}), &buf))

	var tiles bytes.Buffer
	require.NoError(t, WriteTileMap(m, &tiles))

	want := tiles.Bytes()
	for _, value := range []int64{sectionItems, 1, int64(len("air_lock"))} {
		want = binary.AppendVarint(want, value)
	}
	want = append(want, "air_lock"...)
	for _, value := range []int64{1, 2, 0} {
		want = binary.AppendVarint(want, value)
	}

	assert.Equal(t, want, buf.Bytes())
}

func TestItemsHoldWhatTheyAreJoinedTo(t *testing.T) {
	items := NewItems(vent(1, 1), vent(1, 4), vent(2, 2), charge(0, 0))

	assert.False(t, items.Join(Tile{1, 1}, Tile{1, 1}), "not to itself")
	assert.False(t, items.Join(Tile{1, 1}, Tile{0, 0}), "not to another kind")
	assert.False(t, items.Join(Tile{0, 0}, Tile{0, 0}), "not a kind that does not link")
	assert.False(t, items.Join(Tile{1, 1}, Tile{3, 3}), "not to nothing")

	first, ok := items.FirstLoose(ItemVent)
	require.True(t, ok)
	assert.Equal(t, Tile{1, 1}, first.Tile)

	require.True(t, items.Join(Tile{1, 1}, Tile{2, 2}))
	assert.False(t, items.Join(Tile{1, 1}, Tile{1, 4}), "not an end that is joined already")

	first, _ = items.At(1, 1)
	partner, ok := items.Partner(first)
	require.True(t, ok)
	assert.Equal(t, Tile{2, 2}, partner.Tile)
	assert.Equal(t, Tile{1, 1}, partner.Link)

	loose, ok := items.FirstLoose(ItemVent)
	require.True(t, ok)
	assert.Equal(t, Tile{1, 4}, loose.Tile)
	_, ok = items.FirstLoose(ItemCharge)
	assert.False(t, ok, "a kind that does not link has none loose")

	// Taking an end away leaves the other loose, and putting it back joins them again
	removed, ok := items.Remove(1, 1)
	require.True(t, ok)
	other, _ := items.At(2, 2)
	assert.False(t, other.Linked)
	require.True(t, items.Place(removed))
	other, _ = items.At(2, 2)
	assert.True(t, other.Linked)
	assert.Equal(t, Tile{1, 1}, other.Link)
	back, _ := items.At(1, 1)
	assert.Equal(t, Tile{2, 2}, back.Link)

	// A join is moved with the items
	items.Shift(1, 2)
	moved, _ := items.At(2, 3)
	assert.Equal(t, Tile{3, 4}, moved.Link)

	// An item arrives loose if what it was joined to has been joined to another
	loner := NewItems(vent(0, 0), vent(0, 1))
	require.True(t, loner.Join(Tile{0, 0}, Tile{0, 1}))
	assert.True(t, loner.Place(Item{Kind: ItemVent, Tile: Tile{0, 2}, Link: Tile{0, 0}, Linked: true}))
	late, _ := loner.At(0, 2)
	assert.False(t, late.Linked)
}

// An end whose other end is not on floor is loose where it is played, and is joined again when
// the floor is put back.
func TestItemsOnLeaveAnEndLooseWhenItsOtherEndIsOffFloor(t *testing.T) {
	m := NewTileMap(4, 4)
	m.SetBit(1, 1, FloorBit)
	m.SetBit(1, 2, FloorBit)

	items := NewItems(vent(1, 1), vent(1, 2), vent(3, 3))
	require.True(t, items.Join(Tile{1, 1}, Tile{1, 2}))
	assert.Equal(t, []Item{
		{Kind: ItemVent, Tile: Tile{1, 1}, Link: Tile{1, 2}, Linked: true},
		{Kind: ItemVent, Tile: Tile{1, 2}, Link: Tile{1, 1}, Linked: true},
	}, items.On(m))

	m.ClearBit(1, 2, FloorBit)
	assert.Equal(t, []Item{vent(1, 1)}, items.On(m))

	partner, _ := items.At(1, 1)
	assert.True(t, partner.Linked, "the items held are not changed")
}

func TestMapReadWriteRoundTripWithLinks(t *testing.T) {
	m := NewTileMap(6, 6)
	items := NewItems(vent(0, 1), charge(5, 5), vent(4, 4), vent(2, 3), vent(1, 1))
	require.True(t, items.Join(Tile{0, 1}, Tile{2, 3}))
	require.True(t, items.Join(Tile{4, 4}, Tile{1, 1}))

	var buf bytes.Buffer
	require.NoError(t, WriteMap(m, items, &buf))

	_, read, err := ReadMap(&buf)
	require.NoError(t, err)
	assert.Equal(t, items.All(), read.All())
}

func TestMapWriteAndReadRefuseJoinsThatDoNotAgree(t *testing.T) {
	m := NewTileMap(4, 4)
	oneWay := []Item{
		{Kind: ItemVent, Tile: Tile{0, 0}, Link: Tile{0, 1}, Linked: true},
		vent(0, 1),
	}
	elsewhere := []Item{{Kind: ItemVent, Tile: Tile{0, 0}, Link: Tile{3, 3}, Linked: true}}
	ofItself := []Item{{Kind: ItemVent, Tile: Tile{0, 0}, Link: Tile{0, 0}, Linked: true}}
	ofAnotherKind := []Item{
		{Kind: ItemVent, Tile: Tile{0, 0}, Link: Tile{0, 1}, Linked: true},
		{Kind: ItemCharge, Tile: Tile{0, 1}, Link: Tile{0, 0}, Linked: true},
	}
	notLinking := []Item{
		{Kind: ItemCharge, Tile: Tile{0, 0}, Link: Tile{0, 1}, Linked: true},
		{Kind: ItemCharge, Tile: Tile{0, 1}, Link: Tile{0, 0}, Linked: true},
	}

	for name, placed := range map[string][]Item{"one way": oneWay, "to nothing": elsewhere, "to itself": ofItself, "to another kind": ofAnotherKind, "of a kind that does not link": notLinking} {
		var buf bytes.Buffer
		assert.ErrorIs(t, WriteMap(m, &Items{items: placed}, &buf), ErrMapSection, name)
		assert.Zero(t, buf.Len(), name)
	}
}

func TestMapReadOfNamedItemsIsAnErrorForWhatIsWrong(t *testing.T) {
	tiles := []int64{2, 2, constants.TileSize, 1, 1, 1, 1}
	encode := func(values ...any) []byte {
		buf := []byte{}
		for _, value := range tiles {
			buf = binary.AppendVarint(buf, value)
		}
		for _, value := range values {
			switch value := value.(type) {
			case int:
				buf = binary.AppendVarint(buf, int64(value))
			case string:
				buf = append(buf, value...)
			}
		}

		return buf
	}

	for name, data := range map[string][]byte{
		"a name there is none of": encode(sectionItems, 1, 5, "novel", 0, 0, 0),
		"a name that is too long": encode(sectionItems, 1, maxKindNameLength+1, "a", 0, 0, 0),
		"a negative name length":  encode(sectionItems, 1, -1, 0, 0, 0),
		"a name cut short":        encode(sectionItems, 1, 6, "vent"),
		"no join":                 encode(sectionItems, 1, 4, "vent", 0, 0),
		"a join to the item":      encode(sectionItems, 1, 4, "vent", 0, 0, 1),
		"a join off the list":     encode(sectionItems, 1, 4, "vent", 0, 0, 2),
		"a negative join":         encode(sectionItems, 1, 4, "vent", 0, 0, -1),
		"a join one way":          encode(sectionItems, 2, 4, "vent", 0, 0, 2, 4, "vent", 0, 1, 0),
		"a join of two kinds":     encode(sectionItems, 2, 4, "vent", 0, 0, 2, 6, "charge", 0, 1, 1),
		"two players":             encode(sectionItems, 2, 6, "player", 0, 0, 0, 6, "player", 0, 1, 0),
		"two on a tile":           encode(sectionItems, 2, 6, "charge", 0, 0, 0, 6, "charge", 0, 0, 0),
		"a row off the map":       encode(sectionItems, 1, 6, "charge", 2, 0, 0),
	} {
		t.Run(name, func(t *testing.T) {
			var err error
			require.NotPanics(t, func() { _, _, err = ReadMap(bytes.NewReader(data)) })
			assert.ErrorIs(t, err, ErrMapSection)
		})
	}
}
