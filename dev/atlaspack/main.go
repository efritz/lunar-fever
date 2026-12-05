// Command atlaspack packs the art of the game into atlases: a few large images that hold
// every sprite, and a manifest that says where each is. A game that draws from one image
// does not change texture between sprites, which is what the sprite batch pays for.
//
// The art is committed as one file for each sprite or sheet, in a directory for each pack
// (assets/source/<pack>), with a pack.json that says what is in it and what each part is
// called. The atlases are not committed: scripts/generate.sh runs this, as do check.sh and
// CI, and docs/reference/conventions.md says why. By hand, from the root of the repository:
//
//	go -C dev/atlaspack run . ../../assets/source ../../assets/atlases
//
// It uses only the standard library. The same files give the same bytes, so a run that
// changes nothing writes the same atlases again.
package main

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: atlaspack <source directory> <atlas directory>")
		os.Exit(2)
	}

	if err := run(os.Args[1], os.Args[2], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "atlaspack:", err)
		os.Exit(1)
	}
}

// run packs every pack under sourceDir, a directory with a pack.json in it, and writes the
// atlases and manifest.json to atlasDir. It says what it made on out.
func run(sourceDir, atlasDir string, out io.Writer) error {
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return err
	}

	manifest := Manifest{Version: manifestVersion, Sprites: map[string]SpriteInfo{}, Groups: map[string][]string{}}
	images := map[string]*image.NRGBA{}

	for _, entry := range entries {
		packDir := filepath.Join(sourceDir, entry.Name())
		if !entry.IsDir() || !exists(filepath.Join(packDir, "pack.json")) {
			continue
		}

		spec, err := readSpec(filepath.Join(packDir, "pack.json"))
		if err != nil {
			return err
		}

		result, err := pack(entry.Name(), spec, readImage(packDir))
		if err != nil {
			return fmt.Errorf("%s: %w", entry.Name(), err)
		}

		for _, p := range result.pages {
			file := p.name + ".png"
			images[file] = p.render()
			manifest.Atlases = append(manifest.Atlases, AtlasInfo{Name: p.name, File: file, Width: p.width, Height: p.height})
		}

		for name, pl := range result.items {
			if _, ok := manifest.Sprites[name]; ok {
				return fmt.Errorf("%s is in more than one pack", name)
			}

			manifest.Sprites[name] = SpriteInfo{Atlas: result.sprites[name], X: pl.x + pl.margin, Y: pl.y + pl.margin, W: pl.w, H: pl.h}
		}

		for name, members := range result.groups {
			if _, ok := manifest.Groups[name]; ok {
				return fmt.Errorf("the group %s is in more than one pack", name)
			}

			manifest.Groups[name] = members
		}

		fmt.Fprintf(out, "%s: %d sprites in %s\n", entry.Name(), len(result.items), describe(result.pages))
	}

	if len(manifest.Atlases) == 0 {
		return fmt.Errorf("no pack.json under %s", sourceDir)
	}

	return write(atlasDir, manifest, images)
}

// describe says how large the images of a pack are, and how much of them is sprite.
func describe(pages []page) string {
	text, sprites, area := "", 0, 0

	for i, p := range pages {
		if i > 0 {
			text += ", "
		}
		text += fmt.Sprintf("%dx%d", p.width, p.height)

		area += p.width * p.height
		for _, pl := range p.placements {
			sprites += pl.w * pl.h
		}
	}

	if area == 0 {
		return text
	}

	return fmt.Sprintf("%s (%d%% sprite)", text, 100*sprites/area)
}

// write replaces the atlases and manifest in a directory with these. It leaves anything
// else in the directory alone.
func write(dir string, manifest Manifest, images map[string]*image.NRGBA) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	stale, err := filepath.Glob(filepath.Join(dir, "*.png"))
	if err != nil {
		return err
	}
	for _, file := range append(stale, filepath.Join(dir, "manifest.json")) {
		if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	files := make([]string, 0, len(images))
	for file := range images {
		files = append(files, file)
	}
	sort.Strings(files)

	for _, file := range files {
		if err := writePNG(filepath.Join(dir, file), images[file]); err != nil {
			return err
		}
	}

	data, err := manifest.encode()
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644)
}

// writePNG writes an image the same way every time.
func writePNG(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(file, img); err != nil {
		_ = file.Close()
		return fmt.Errorf("%s: %w", path, err)
	}

	return file.Close()
}

// readImage returns what reads a PNG in a directory.
func readImage(dir string) source {
	return func(file string) (image.Image, error) {
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			return nil, err
		}
		defer f.Close()

		return png.Decode(f)
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
