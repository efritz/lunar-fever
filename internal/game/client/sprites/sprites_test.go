package sprites

import (
	"os"
	"testing"

	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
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
		"lock door": {s.AirLockDoor, 64, 8},
		"wreck":     {s.RobotWreck, 40, 40},
		"pause":     {s.Icons.Pause, 32, 32},
		"objective": {s.Icons.Objectives, 32, 32},
		"small":     {s.Regolith[0], 71, 71},
		"medium":    {s.Regolith[1], 141, 141},
		"large":     {s.Regolith[2], 373, 373},
		"tile":      {s.Tiles.Floor, 64, 64},
		"door tile": {s.Tiles.Door, 64, 64},
		"bench":     {s.Fixture("world/fixture/bench"), 64, 128},
		"chair":     {s.Fixture("world/fixture/chair"), 64, 64},
		"giant":     {s.Fixture("world/fixture/giant_thing"), 128, 128},
		"crate":     {s.Fixture("world/fixture/crate"), 64, 64},
		"locker":    {s.Fixture("world/fixture/locker"), 64, 64},
		"console":   {s.Fixture("world/fixture/console"), 64, 64},
		"table":     {s.Fixture("world/fixture/table"), 64, 128},
	} {
		w, h := size(test.texture)
		assert.InDelta(t, test.w, w, 0.01, name)
		assert.InDelta(t, test.h, h, 0.01, name)
		assert.True(t, test.texture.Pixelated, name)
	}
}

// Every fixture of the map has a sprite of the size of its tiles, and a name that is not one
// is not handed out as something else.
func TestEveryFixtureOfTheMapHasASprite(t *testing.T) {
	s := loadGenerated(t)

	for _, fixture := range maps.Fixtures[1:] {
		texture := s.Fixture(fixture.Sprite)
		assert.InDelta(t, fixture.TileWidth*constants.TileSize, (texture.U2-texture.U1)*texture.Width, 0.01, fixture.Sprite)
		assert.InDelta(t, fixture.TileHeight*constants.TileSize, (texture.V2-texture.V1)*texture.Height, 0.01, fixture.Sprite)
	}

	assert.Panics(t, func() { s.Fixture("world/fixture/none") })
}

// Every kind of item has a sprite, so that a kind added to maps.ItemKinds without one is
// reported here and is not drawn as a square without anyone having meant it.
func TestEveryKindOfItemHasASprite(t *testing.T) {
	s := loadGenerated(t)

	for kind := maps.ItemKind(0); kind < maps.ItemKinds; kind++ {
		texture, ok := s.Item(kind)
		if !assert.True(t, ok, "kind %q has no sprite world/item/%s", kind.Name(), kind.Name()) {
			continue
		}

		assert.InDelta(t, 32, (texture.U2-texture.U1)*texture.Width, 0.01, kind.Name())
		assert.InDelta(t, 32, (texture.V2-texture.V1)*texture.Height, 0.01, kind.Name())
	}

	_, ok := s.Item(maps.ItemKinds)
	assert.False(t, ok)

	var none *Set
	_, ok = none.Item(maps.ItemCharge)
	assert.False(t, ok, "a context without an atlas draws the squares")
}
