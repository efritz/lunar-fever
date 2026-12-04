package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "write testdata/manifest.golden.json from what run makes")

// writeFixture writes the pack that testdata/manifest.golden.json is of, and returns the
// directory that holds it.
func writeFixture(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	pack := filepath.Join(dir, "source", "game")
	for _, sub := range []string{"", "frames"} {
		if err := os.MkdirAll(filepath.Join(pack, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	save := func(name string, img image.Image) {
		var b bytes.Buffer
		if err := png.Encode(&b, img); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(pack, name), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	save("sheet.png", gradient(16, 8))
	save("one.png", solid(10, 12, color.NRGBA{R: 255, A: 255}))
	save("frames/1.png", gradient(8, 8))
	save("frames/2.png", gradient(8, 8))

	spec := `{
  "sprites": [{"name": "one", "file": "one.png"}],
  "grids": [{"name": "tile/%d_%d", "file": "sheet.png", "cell": [8, 8]}],
  "frames": [{"group": "walk", "file": "frames/%d.png", "count": 2}],
  "reserve": [{"name": "glyphs", "w": 20, "h": 10}]
}`
	if err := os.WriteFile(filepath.Join(pack, "pack.json"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestRunWritesTheAtlasesAndTheManifest(t *testing.T) {
	dir := writeFixture(t)
	atlases := filepath.Join(dir, "atlases")

	var out bytes.Buffer
	if err := run(filepath.Join(dir, "source"), atlases, &out); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(atlases, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}

	golden := filepath.Join("testdata", "manifest.golden.json")
	if *update {
		if err := os.WriteFile(golden, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, want) {
		t.Errorf("the manifest is not testdata/manifest.golden.json (-update writes it):\n%s", data)
	}

	// Each atlas is a file of the size the manifest says, and every sprite is inside one
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}

	sizes := map[string]image.Rectangle{}
	for _, info := range manifest.Atlases {
		f, err := os.Open(filepath.Join(atlases, info.File))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}

		if img.Bounds().Dx() != info.Width || img.Bounds().Dy() != info.Height {
			t.Errorf("%s is %v, not %dx%d", info.File, img.Bounds(), info.Width, info.Height)
		}
		sizes[info.Name] = img.Bounds()
	}

	for name, s := range manifest.Sprites {
		if bounds, ok := sizes[s.Atlas]; !ok || s.X < 0 || s.Y < 0 || s.X+s.W > bounds.Dx() || s.Y+s.H > bounds.Dy() {
			t.Errorf("%s is %+v, outside what it is in", name, s)
		}
	}

	if manifest.Version != manifestVersion {
		t.Errorf("the version is %d", manifest.Version)
	}
}

func TestRunTwiceWritesTheSameFiles(t *testing.T) {
	dir := writeFixture(t)
	atlases := filepath.Join(dir, "atlases")

	read := func() map[string][]byte {
		if err := run(filepath.Join(dir, "source"), atlases, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}

		files := map[string][]byte{}
		entries, err := os.ReadDir(atlases)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			data, err := os.ReadFile(filepath.Join(atlases, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			files[e.Name()] = data
		}

		return files
	}

	first, second := read(), read()
	if len(first) != len(second) || len(first) < 2 {
		t.Fatalf("%d files, then %d", len(first), len(second))
	}
	for name := range first {
		if !bytes.Equal(first[name], second[name]) {
			t.Errorf("%s is not the same", name)
		}
	}
}

func TestRunLeavesWhatItDidNotWriteAndRemovesWhatItDid(t *testing.T) {
	dir := writeFixture(t)
	atlases := filepath.Join(dir, "atlases")
	if err := os.MkdirAll(atlases, 0o755); err != nil {
		t.Fatal(err)
	}

	for name, content := range map[string]string{"stale.png": "old", "notes.txt": "mine"} {
		if err := os.WriteFile(filepath.Join(atlases, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := run(filepath.Join(dir, "source"), atlases, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(atlases, "stale.png")); err == nil {
		t.Error("an old image was left")
	}
	if _, err := os.Stat(filepath.Join(atlases, "notes.txt")); err != nil {
		t.Error("a file that is not an atlas was removed")
	}
}

func TestRunNeedsAPack(t *testing.T) {
	if err := run(t.TempDir(), t.TempDir(), &bytes.Buffer{}); err == nil {
		t.Error("no error for no pack")
	}
}
