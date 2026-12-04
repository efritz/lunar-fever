package sprites

import (
	"os"
	"testing"

	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// generated is the manifest that scripts/generate.sh makes, as the sounds are: a test that
// needs the atlas fails without it, and says what makes it.
const generated = "../../../../assets/atlases/manifest.json"

func loadGenerated(t *testing.T) *Set {
	t.Helper()

	data, err := os.ReadFile(generated)
	require.NoError(t, err, "./scripts/generate.sh makes the atlas")

	atlas, err := rendering.ReadAtlasManifest(data)
	require.NoError(t, err)

	return Load(atlas)
}

// Every name the game asks of the atlas is in it, so that a file that is renamed or left
// out fails here and not on the first frame that wants it.
func TestEverySpriteTheGameDrawsIsInTheAtlas(t *testing.T) {
	s := loadGenerated(t)

	for name, frames := range map[string][]rendering.Texture{
		"head": s.Scientist.Head, "walk": s.Scientist.Walk, "run": s.Scientist.Run,
		"interact": s.Scientist.Interact, "idle": s.Scientist.Idle, "death": s.Scientist.Death,
	} {
		assert.NotEmpty(t, frames, name)
	}

	assert.Len(t, s.Scientist.Head, 4)
	assert.Len(t, s.Scientist.Walk, 8)
	assert.Len(t, s.Scientist.Run, 10)
	assert.Len(t, s.Scientist.Interact, 3)
	assert.Len(t, s.Scientist.Idle, 8)
	assert.Len(t, s.Scientist.Death, 6)
	assert.Len(t, s.Regolith, 3)
}

// A sprite is the size of the file that it was made from, which is what the systems that
// draw them take for granted.
func TestSpritesAreTheSizeOfTheirArt(t *testing.T) {
	s := loadGenerated(t)

	size := func(texture rendering.Texture) (w, h float32) {
		return (texture.U2 - texture.U1) * texture.Width, (texture.V2 - texture.V1) * texture.Height
	}

	for name, test := range map[string]struct {
		texture rendering.Texture
		w, h    float32
	}{
		"walk":      {s.Scientist.Walk[0], 64, 64},
		"death":     {s.Scientist.Death[0], 64, 128},
		"head":      {s.Scientist.Head[0], 64, 64},
		"rover":     {s.Rover.Base, 69, 123},
		"axle":      {s.Rover.Axle, 177, 45},
		"tire":      {s.Rover.Tire, 22, 45},
		"door":      {s.Door, 64, 2},
		"pause":     {s.Icons.Pause, 32, 32},
		"objective": {s.Icons.Objectives, 32, 32},
		"small":     {s.Regolith[0], 71, 71},
		"medium":    {s.Regolith[1], 141, 141},
		"large":     {s.Regolith[2], 373, 373},
		"tile":      {s.Tile(0, 1), 64, 64},
		"fixture":   {s.Fixture(0, 0, 2, 1), 128, 64},
	} {
		w, h := size(test.texture)
		assert.InDelta(t, test.w, w, 0.01, name)
		assert.InDelta(t, test.h, h, 0.01, name)
		assert.True(t, test.texture.Pixelated, name)
	}
}

// Every cell of the base that the map draws is in the atlas, and a cell that is not is not
// handed out as something else.
func TestTilesAreCellsOfTheSheetOfTheBase(t *testing.T) {
	s := loadGenerated(t)

	// The cells that the map draws with (maprender): by column and row
	for _, cell := range [][2]int{{0, 1}, {2, 1}, {1, 1}, {1, 0}, {2, 0}, {0, 0}, {3, 1}} {
		assert.NotPanics(t, func() { s.Tile(cell[0], cell[1]) }, "%v", cell)
	}

	assert.Panics(t, func() { s.Tile(4, 0) })
	assert.Panics(t, func() { s.Tile(0, -1) })
}

// A part of the sheet of fixtures is cut from the sheet as it was.
func TestAFixtureIsAPartOfItsSheet(t *testing.T) {
	s := loadGenerated(t)

	one, two := s.Fixture(0, 0, 1, 1), s.Fixture(1, 0, 1, 1)
	assert.InDelta(t, 64/one.Width, two.U1-one.U1, 1e-6, "a cell to the right is 64 pixels on")
	assert.Equal(t, one.ID, two.ID, "the same image")
}
