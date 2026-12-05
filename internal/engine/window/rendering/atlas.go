package rendering

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/go-gl/gl/all-core/gl"
)

// manifestVersion is the version of the manifest format that this reads: the one that
// dev/atlaspack writes, and docs/explanation/engine.md describes.
const manifestVersion = 1

// Atlas is the sprites of a game, which dev/atlaspack packed into a few images. A sprite is a
// Texture that is a part of one of them, and a group is the sprites that make up an
// animation, in order. All of it is made once, at game init, by LoadAtlas.
//
// A sprite is Pixelated: it is drawn from the texel it is over, as it was when it was an
// image of its own, though the image of an atlas is smooth so that text can share it.
type Atlas struct {
	pages   map[string]Texture
	sprites map[string]Texture
	groups  map[string][]Texture
	names   []string
}

// manifest is manifest.json, as dev/atlaspack writes it.
type manifest struct {
	Version int `json:"version"`

	Atlases []struct {
		Name   string `json:"name"`
		File   string `json:"file"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"atlases"`

	Sprites map[string]struct {
		Atlas string `json:"atlas"`
		X     int    `json:"x"`
		Y     int    `json:"y"`
		W     int    `json:"w"`
		H     int    `json:"h"`
	} `json:"sprites"`

	Groups map[string][]string `json:"groups"`
}

// LoadAtlas reads the manifest and the images of the atlas from the assets, and hands the
// images to the graphics card. It needs a window, and is done once.
func LoadAtlas(assets Assets) (*Atlas, error) {
	data, err := assets.LoadManifest()
	if err != nil {
		return nil, fmt.Errorf("atlas manifest: %w (generate.sh makes the atlas)", err)
	}

	m, err := parseManifest(data)
	if err != nil {
		return nil, err
	}

	pages := map[string]Texture{}
	for _, info := range m.Atlases {
		rgba, err := assets.LoadAtlasImage(info.File)
		if err != nil {
			return nil, fmt.Errorf("atlas %s: %w", info.Name, err)
		}

		if rgba.Bounds().Dx() != info.Width || rgba.Bounds().Dy() != info.Height {
			return nil, fmt.Errorf("atlas %s is %v and the manifest says %dx%d", info.File, rgba.Bounds().Size(), info.Width, info.Height)
		}

		page := uploadTexture(rgba)

		// Smooth, which text drawn from the atlas is. A sprite is Pixelated, which the
		// default shader draws as nearest.
		page.SetFilter(FilterLinear)
		page.SetWrap(WrapClamp)
		pages[info.Name] = page
	}

	return newAtlas(m, pages)
}

// ReadAtlasManifest returns the atlas that a manifest describes, with no image behind it: its
// sprites have places and sizes and nothing is drawn from them. It needs no window, and is
// for a test or a tool that asks what is in an atlas.
func ReadAtlasManifest(data []byte) (*Atlas, error) {
	m, err := parseManifest(data)
	if err != nil {
		return nil, err
	}

	pages := map[string]Texture{}
	for _, info := range m.Atlases {
		pages[info.Name] = NewTexture(0, float32(info.Width), float32(info.Height))
	}

	return newAtlas(m, pages)
}

// parseManifest reads a manifest, and refuses one of a version it does not know.
func parseManifest(data []byte) (manifest, error) {
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return manifest{}, fmt.Errorf("atlas manifest: %w", err)
	}

	if m.Version != manifestVersion {
		return manifest{}, fmt.Errorf("atlas manifest is version %d, and this reads version %d", m.Version, manifestVersion)
	}

	return m, nil
}

// newAtlas makes the sprites and groups of a manifest out of the textures of its images, by
// name. It needs no window.
func newAtlas(m manifest, pages map[string]Texture) (*Atlas, error) {
	a := &Atlas{pages: pages, sprites: map[string]Texture{}, groups: map[string][]Texture{}}

	for _, info := range m.Atlases {
		if _, ok := pages[info.Name]; !ok {
			return nil, fmt.Errorf("atlas %s has no image", info.Name)
		}
	}

	for name, s := range m.Sprites {
		page, ok := pages[s.Atlas]
		if !ok {
			return nil, fmt.Errorf("sprite %s is in the atlas %s, which there is not", name, s.Atlas)
		}

		if s.X < 0 || s.Y < 0 || s.W <= 0 || s.H <= 0 || float32(s.X+s.W) > page.Width || float32(s.Y+s.H) > page.Height {
			return nil, fmt.Errorf("sprite %s at %d,%d and %dx%d is not inside its atlas of %vx%v", name, s.X, s.Y, s.W, s.H, page.Width, page.Height)
		}

		sprite := page.Region(float32(s.X), float32(s.Y), float32(s.W), float32(s.H))
		sprite.Pixelated = true
		a.sprites[name] = sprite
		a.names = append(a.names, name)
	}

	sort.Strings(a.names)

	for name, members := range m.Groups {
		frames := make([]Texture, 0, len(members))
		for _, member := range members {
			sprite, ok := a.sprites[member]
			if !ok {
				return nil, fmt.Errorf("group %s has %s, which is not a sprite", name, member)
			}

			frames = append(frames, sprite)
		}

		a.groups[name] = frames
	}

	return a, nil
}

// Sprite returns the sprite of the name. It panics on a name that is not there: a name is
// checked by a test, and one that is wrong is no use to a frame.
func (a *Atlas) Sprite(name string) Texture {
	sprite, ok := a.sprites[name]
	if !ok {
		panic(fmt.Sprintf("no sprite called %q in the atlas", name))
	}

	return sprite
}

// Group returns the sprites of the group of the name, in order. The slice is shared and is
// not to be changed. It panics on a name that is not there.
func (a *Atlas) Group(name string) []Texture {
	frames, ok := a.groups[name]
	if !ok {
		panic(fmt.Sprintf("no group called %q in the atlas", name))
	}

	return frames
}

// Has returns true if there is a sprite of the name.
func (a *Atlas) Has(name string) bool {
	_, ok := a.sprites[name]
	return ok
}

// Names returns the name of every sprite, in order. It is for tests.
func (a *Atlas) Names() []string {
	return slices.Clone(a.names)
}

// place writes pixels into the space that the packer kept for them, the sprite of the given
// name, and returns that part of the image as a texture that is not Pixelated, so that what
// is drawn from it is smooth. The picture is RGBA, w by h, and no larger than the space.
func (a *Atlas) place(name string, pix []uint8, w, h int) (Texture, error) {
	space, ok := a.sprites[name]
	if !ok {
		return Texture{}, fmt.Errorf("the atlas kept no space called %q", name)
	}

	spaceW, spaceH := int((space.U2-space.U1)*space.Width+0.5), int((space.V2-space.V1)*space.Height+0.5)
	if w > spaceW || h > spaceH {
		return Texture{}, fmt.Errorf("%dx%d does not fit the %dx%d that the atlas kept for %q", w, h, spaceW, spaceH, name)
	}

	x, y := int(space.U1*space.Width+0.5), int(space.V1*space.Height+0.5)

	gl.BindTexture(gl.TEXTURE_2D, space.ID)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 4)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, int32(x), int32(y), int32(w), int32(h), gl.RGBA, gl.UNSIGNED_BYTE, gl.Ptr(&pix[0]))

	smooth := space
	smooth.Pixelated = false

	return smooth.Region(0, 0, float32(spaceW), float32(spaceH)), nil
}
