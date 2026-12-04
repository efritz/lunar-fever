package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

// solid is an image of one color, and gradient one whose every pixel is its own, so that a
// sprite that was copied from the wrong place shows.
func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}

	return img
}

func gradient(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			// Half transparent in places, which a draw that multiplies by alpha would change
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x*7 + 1), G: uint8(y*5 + 1), B: uint8(x + y), A: uint8(255 - (x+y)%3*60)})
		}
	}

	return img
}

// files is a source of images by name.
type files map[string]image.Image

func (f files) load(file string) (image.Image, error) {
	if img, ok := f[file]; ok {
		return img, nil
	}

	return nil, fmt.Errorf("no file %s", file)
}

func mustPack(t *testing.T, spec Spec, f files) packed {
	t.Helper()

	result, err := pack("game", spec, f.load)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func TestEverySpriteIsWhereItWasPlacedAndNothingOverlaps(t *testing.T) {
	f := files{
		"a.png": gradient(64, 64), "b.png": gradient(20, 33), "c.png": gradient(1, 1),
		"d.png": gradient(120, 9), "e.png": gradient(64, 64), "sheet.png": gradient(50, 50),
	}
	spec := Spec{Sprites: []SpriteSpec{
		{Name: "a", File: "a.png"}, {Name: "b", File: "b.png"}, {Name: "c", File: "c.png"},
		{Name: "d", File: "d.png"}, {Name: "e", File: "e.png"},
		{Name: "part", File: "sheet.png", Rect: &Rect{10, 20, 7, 11}},
	}}

	result := mustPack(t, spec, f)
	if len(result.pages) != 1 {
		t.Fatalf("%d pages", len(result.pages))
	}

	p := result.pages[0]
	img := p.render()
	if img.Bounds().Dx() != p.width || img.Bounds().Dy() != p.height {
		t.Fatalf("the image is %v, the page %dx%d", img.Bounds(), p.width, p.height)
	}

	for i, pl := range p.placements {
		w, h := pl.outer()
		if pl.x < 0 || pl.y < 0 || pl.x+w > p.width || pl.y+h > p.height {
			t.Errorf("%s leaves the atlas", pl.name)
		}

		for _, other := range p.placements[i+1:] {
			ow, oh := other.outer()
			if pl.x < other.x+ow && other.x < pl.x+w && pl.y < other.y+oh && other.y < pl.y+h {
				t.Errorf("%s and %s overlap", pl.name, other.name)
			}
		}

		// Inside is the file's pixels as they were, and the margin is the edge repeated
		for oy := 0; oy < h; oy++ {
			for ox := 0; ox < w; ox++ {
				sx, sy := min(max(ox-pl.margin, 0), pl.w-1), min(max(oy-pl.margin, 0), pl.h-1)
				if got, want := img.NRGBAAt(pl.x+ox, pl.y+oy), pl.pixels.NRGBAAt(sx, sy); got != want {
					t.Fatalf("%s at %d,%d is %v, not %v", pl.name, ox, oy, got, want)
				}
			}
		}
	}

	// A part of a file is that part and nothing else
	part := result.items["part"]
	for y := 0; y < 11; y++ {
		for x := 0; x < 7; x++ {
			if got, want := part.pixels.NRGBAAt(x, y), f["sheet.png"].(*image.NRGBA).NRGBAAt(10+x, 20+y); got != want {
				t.Fatalf("part at %d,%d is %v, not %v", x, y, got, want)
			}
		}
	}
}

func TestPackingIsTheSameInAnyOrderAndTwice(t *testing.T) {
	f := files{"a.png": gradient(30, 30), "b.png": gradient(30, 30), "c.png": gradient(10, 40)}
	one := Spec{Sprites: []SpriteSpec{{Name: "a", File: "a.png"}, {Name: "b", File: "b.png"}, {Name: "c", File: "c.png"}}}
	other := Spec{Sprites: []SpriteSpec{{Name: "c", File: "c.png"}, {Name: "b", File: "b.png"}, {Name: "a", File: "a.png"}}}

	encode := func(spec Spec) []byte {
		var b bytes.Buffer
		if err := png.Encode(&b, mustPack(t, spec, f).pages[0].render()); err != nil {
			t.Fatal(err)
		}

		return b.Bytes()
	}

	if !bytes.Equal(encode(one), encode(one)) || !bytes.Equal(encode(one), encode(other)) {
		t.Error("the same sprites are not the same bytes")
	}
}

func TestHalfTransparentPixelsAreCopiedAsTheyAre(t *testing.T) {
	src := solid(4, 4, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	result := mustPack(t, Spec{Sprites: []SpriteSpec{{Name: "s", File: "s.png"}}}, files{"s.png": src})

	pl := result.items["s"]
	if got := result.pages[0].render().NRGBAAt(pl.x+pl.margin, pl.y+pl.margin); got != (color.NRGBA{R: 200, G: 100, B: 50, A: 128}) {
		t.Errorf("the pixel is %v", got)
	}
}

func TestGridsAndFramesAreNamedFromTheirPatterns(t *testing.T) {
	sheet := image.NewNRGBA(image.Rect(0, 0, 8, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 8; x++ {
			if x < 4 || y < 2 { // the bottom right cell is empty
				sheet.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			}
		}
	}

	f := files{"sheet.png": sheet, "walk1.png": gradient(8, 8), "walk2.png": gradient(8, 8), "walk3.png": gradient(8, 8)}
	spec := Spec{
		Grids:  []GridSpec{{Name: "tiles/%d_%d", File: "sheet.png", Cell: [2]int{4, 2}}},
		Frames: []FrameSpec{{Group: "walk", File: "walk%d.png", Count: 3, Rect: &Rect{0, 0, 6, 8}}},
	}

	result := mustPack(t, spec, f)

	for _, name := range []string{"tiles/0_0", "tiles/1_0", "tiles/0_1", "walk/1", "walk/2", "walk/3"} {
		if _, ok := result.items[name]; !ok {
			t.Errorf("no %s", name)
		}
	}
	if _, ok := result.items["tiles/1_1"]; ok {
		t.Error("an empty cell was kept")
	}
	if got := result.items["walk/2"]; got.w != 6 || got.h != 8 {
		t.Errorf("walk/2 is %dx%d, not cut to 6x8", got.w, got.h)
	}
	if got, want := result.groups["walk"], []string{"walk/1", "walk/2", "walk/3"}; !reflect.DeepEqual(got, want) {
		t.Errorf("the group is %v", got)
	}

	spec.Grids[0].KeepEmpty = true
	if _, ok := mustPack(t, spec, f).items["tiles/1_1"]; !ok {
		t.Error("an empty cell was left out with keepEmpty")
	}
}

func TestReservedSpaceIsEmptyAndHasAPlace(t *testing.T) {
	spec := Spec{
		Sprites: []SpriteSpec{{Name: "a", File: "a.png"}},
		Reserve: []ReserveSpec{{Name: "glyphs", W: 100, H: 40}},
	}
	result := mustPack(t, spec, files{"a.png": solid(10, 10, color.NRGBA{255, 255, 255, 255})})

	pl := result.items["glyphs"]
	if pl.w != 100 || pl.h != 40 {
		t.Fatalf("it is %dx%d", pl.w, pl.h)
	}

	img := result.pages[0].render()
	for y := pl.y; y < pl.y+pl.h+2*pl.margin; y++ {
		for x := pl.x; x < pl.x+pl.w+2*pl.margin; x++ {
			if img.NRGBAAt(x, y).A != 0 {
				t.Fatalf("reserved space has a pixel at %d,%d", x, y)
			}
		}
	}
}

func TestAPackThatIsTooBigGoesOnToAnotherImage(t *testing.T) {
	f := files{}
	var spec Spec
	for i := 0; i < 12; i++ {
		file := fmt.Sprintf("%d.png", i)
		f[file] = solid(28, 28, color.NRGBA{R: uint8(i), A: 255})
		spec.Sprites = append(spec.Sprites, SpriteSpec{Name: fmt.Sprintf("s%d", i), File: file})
	}
	spec.MaxSize = 64 // each is 32 with its margin: four to an image

	result := mustPack(t, spec, f)
	if len(result.pages) != 3 {
		t.Fatalf("%d pages", len(result.pages))
	}
	if got := []string{result.pages[0].name, result.pages[1].name, result.pages[2].name}; !reflect.DeepEqual(got, []string{"game", "game-2", "game-3"}) {
		t.Errorf("the pages are %v", got)
	}

	seen := map[string]bool{}
	for _, p := range result.pages {
		for _, pl := range p.placements {
			if seen[pl.name] {
				t.Errorf("%s is placed twice", pl.name)
			}
			seen[pl.name] = true

			if result.sprites[pl.name] != p.name {
				t.Errorf("%s is said to be on %s, and is on %s", pl.name, result.sprites[pl.name], p.name)
			}
		}
	}
	if len(seen) != 12 {
		t.Errorf("%d sprites were placed", len(seen))
	}
}

func TestAPackThatIsWrongSaysWhy(t *testing.T) {
	f := files{"a.png": solid(10, 10, color.NRGBA{A: 255}), "a1.png": solid(10, 10, color.NRGBA{A: 255}), "big.png": solid(70, 5, color.NRGBA{A: 255})}

	for name, test := range map[string]struct {
		spec Spec
		want string
	}{
		"a name used twice":     {Spec{Sprites: []SpriteSpec{{Name: "x", File: "a.png"}, {Name: "x", File: "a.png"}}}, "x is named twice"},
		"a file that is not":    {Spec{Sprites: []SpriteSpec{{Name: "x", File: "nope.png"}}}, "nope.png"},
		"a rectangle outside":   {Spec{Sprites: []SpriteSpec{{Name: "x", File: "a.png", Rect: &Rect{5, 5, 10, 10}}}}, "not inside"},
		"a sprite too large":    {Spec{MaxSize: 64, Sprites: []SpriteSpec{{Name: "x", File: "big.png"}}}, "does not fit"},
		"a group made twice":    {Spec{Frames: []FrameSpec{{Group: "g", File: "a%d.png", Count: 1}, {Group: "g", File: "a%d.png", Count: 1}}}, "made twice"},
		"frames with no number": {Spec{Frames: []FrameSpec{{Group: "g", File: "a.png", Count: 1}}}, "wants one %d"},
		"a grid of one number":  {Spec{Grids: []GridSpec{{Name: "t/%d", File: "a.png", Cell: [2]int{5, 5}}}}, "wants two %d"},
		"no frames":             {Spec{Frames: []FrameSpec{{Group: "g", File: "a%d.png"}}}, "count of 0"},
		"a sprite with no name": {Spec{Sprites: []SpriteSpec{{File: "a.png"}}}, "no name"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := pack("game", test.spec, f.load)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("the error is %v, which does not say %q", err, test.want)
			}
		})
	}
}
