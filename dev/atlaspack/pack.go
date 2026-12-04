package main

import (
	"fmt"
	"image"
	"image/draw"
	"sort"
	"strings"
)

// source returns the image of a file named in a pack.json, relative to its directory.
type source func(file string) (image.Image, error)

// item is a sprite on its way into an atlas: its pixels (none, for space that is reserved)
// and how large they are.
type item struct {
	name   string
	pixels *image.NRGBA
	w, h   int
	margin int
}

// outer is the size of the item with its margin.
func (it item) outer() (w, h int) {
	return it.w + 2*it.margin, it.h + 2*it.margin
}

// placed is an item and where its margin begins in the atlas.
type placed struct {
	item
	x, y int
}

// page is one image of a pack, packed.
type page struct {
	name          string
	width, height int
	placements    []placed
}

// packed is what a pack comes to: its images, and where its sprites and groups are.
type packed struct {
	pages   []page
	sprites map[string]string // the name of a sprite to the name of the page that holds it
	groups  map[string][]string
	items   map[string]placed
}

// pack packs what a pack.json lists, reading files from load. The same spec and files give the
// same pack.
func pack(name string, spec Spec, load source) (packed, error) {
	maxSize := spec.MaxSize
	if maxSize == 0 {
		maxSize = defaultMaxSize
	}

	margin := spec.Margin
	switch {
	case margin == 0:
		margin = defaultMargin
	case margin < 0:
		margin = 0
	}

	items, groups, err := collect(spec, margin, load)
	if err != nil {
		return packed{}, err
	}

	// Tallest first, which is what makes a shelf of them tight, and then by name, so that
	// the order is settled however the spec was written.
	sort.Slice(items, func(i, j int) bool {
		wi, hi := items[i].outer()
		wj, hj := items[j].outer()
		if hi != hj {
			return hi > hj
		}
		if wi != wj {
			return wi > wj
		}

		return items[i].name < items[j].name
	})

	for _, it := range items {
		if w, h := it.outer(); w > maxSize || h > maxSize {
			return packed{}, fmt.Errorf("%s is %dx%d with its margin, which does not fit in %dx%d", it.name, w, h, maxSize, maxSize)
		}
	}

	pages := layout(name, items, maxSize)

	result := packed{pages: pages, sprites: map[string]string{}, groups: groups, items: map[string]placed{}}
	for _, p := range pages {
		for _, pl := range p.placements {
			result.sprites[pl.name] = p.name
			result.items[pl.name] = pl
		}
	}

	return result, nil
}

// layout packs the items, which are in the order to be packed, into images no larger than
// maxSize on a side: all of them into the smallest square of a power of two that holds
// them, or, if even the largest does not, as many as fit in each of as many of the largest as
// it takes.
func layout(name string, items []item, maxSize int) []page {
	for size := 64; size <= maxSize; size *= 2 {
		if placements, rest := shelves(items, size, size); len(rest) == 0 {
			return []page{newPage(name, size, placements)}
		}
	}

	var pages []page
	for rest := items; len(rest) > 0; {
		var placements []placed
		placements, rest = shelves(rest, maxSize, maxSize)

		pageName := name
		if len(pages) > 0 {
			pageName = fmt.Sprintf("%s-%d", name, len(pages)+1)
		}
		pages = append(pages, newPage(pageName, maxSize, placements))
	}

	return pages
}

// newPage returns a page of the given width, as tall as what is on it, up to a multiple of
// four so that its rows are aligned.
func newPage(name string, width int, placements []placed) page {
	bottom := 0
	for _, pl := range placements {
		_, h := pl.outer()
		bottom = max(bottom, pl.y+h)
	}

	return page{name: name, width: width, height: (bottom + 3) / 4 * 4, placements: placements}
}

// shelves places items in rows from the top left of a width by height rectangle, left to
// right, each row as tall as its first and tallest, and returns where they went and the items
// that were left because the next row did not fit. The items are tallest first.
func shelves(items []item, width, height int) (placements []placed, rest []item) {
	x, y, rowHeight := 0, 0, 0

	for i, it := range items {
		w, h := it.outer()

		// Wider than the rectangle is, so that it will never fit however it is placed
		if w > width {
			return placements, items[i:]
		}

		if x+w > width {
			x, y, rowHeight = 0, y+rowHeight, 0
		}

		if rowHeight == 0 {
			rowHeight = h
		}

		if y+rowHeight > height {
			return placements, items[i:]
		}

		placements = append(placements, placed{item: it, x: x, y: y})
		x += w
	}

	return placements, nil
}

// render draws a page: each sprite with its margin, which is the pixels of the edge of the
// sprite repeated, and nothing where there is no sprite. The pixels are copied as they are,
// and not blended or scaled, so that what the game draws from an atlas is what it drew from
// the file.
func (p page) render() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, p.width, p.height))

	for _, pl := range p.placements {
		if pl.pixels == nil {
			continue
		}

		w, h := pl.outer()
		for oy := 0; oy < h; oy++ {
			sy := min(max(oy-pl.margin, 0), pl.h-1)

			for ox := 0; ox < w; ox++ {
				sx := min(max(ox-pl.margin, 0), pl.w-1)

				copy(img.Pix[img.PixOffset(pl.x+ox, pl.y+oy):][:4], pl.pixels.Pix[pl.pixels.PixOffset(sx, sy):][:4])
			}
		}
	}

	return img
}

// collect lists every sprite that a spec asks for, and the groups.
func collect(spec Spec, margin int, load source) (items []item, groups map[string][]string, err error) {
	groups = map[string][]string{}
	names := map[string]bool{}

	add := func(it item) error {
		if it.name == "" {
			return fmt.Errorf("a sprite has no name")
		}
		if names[it.name] {
			return fmt.Errorf("%s is named twice", it.name)
		}
		if it.w <= 0 || it.h <= 0 {
			return fmt.Errorf("%s is %dx%d", it.name, it.w, it.h)
		}

		names[it.name] = true
		items = append(items, it)
		return nil
	}

	for _, s := range spec.Sprites {
		it, err := cut(s.Name, s.File, s.Rect, margin, load)
		if err != nil {
			return nil, nil, err
		}
		if err := add(it); err != nil {
			return nil, nil, err
		}
	}

	for _, g := range spec.Grids {
		sheet, err := open(g.File, load)
		if err != nil {
			return nil, nil, err
		}

		if g.Cell[0] <= 0 || g.Cell[1] <= 0 {
			return nil, nil, fmt.Errorf("the grid of %s has cells of %dx%d", g.File, g.Cell[0], g.Cell[1])
		}

		if strings.Count(g.Name, "%d") != 2 || strings.Count(g.Name, "%") != 2 {
			return nil, nil, fmt.Errorf("the name %q of a grid names a cell by its column and then its row: it wants two %%d", g.Name)
		}

		bounds := sheet.Bounds()
		for row := 0; (row+1)*g.Cell[1] <= bounds.Dy(); row++ {
			for col := 0; (col+1)*g.Cell[0] <= bounds.Dx(); col++ {
				rect := Rect{col * g.Cell[0], row * g.Cell[1], g.Cell[0], g.Cell[1]}

				it, err := cutFrom(fmt.Sprintf(g.Name, col, row), g.File, sheet, rect, margin)
				if err != nil {
					return nil, nil, err
				}
				if !g.KeepEmpty && empty(it.pixels) {
					continue
				}
				if err := add(it); err != nil {
					return nil, nil, err
				}
			}
		}
	}

	for _, f := range spec.Frames {
		if f.Count <= 0 {
			return nil, nil, fmt.Errorf("the frames of %s have a count of %d", f.Group, f.Count)
		}
		if strings.Count(f.File, "%d") != 1 || strings.Count(f.File, "%") != 1 {
			return nil, nil, fmt.Errorf("the file %q of the frames of %s names a frame by its number: it wants one %%d", f.File, f.Group)
		}
		if _, ok := groups[f.Group]; ok {
			return nil, nil, fmt.Errorf("the group %s is made twice", f.Group)
		}

		for n := 1; n <= f.Count; n++ {
			it, err := cut(fmt.Sprintf("%s/%d", f.Group, n), fmt.Sprintf(f.File, n), f.Rect, margin, load)
			if err != nil {
				return nil, nil, err
			}
			if err := add(it); err != nil {
				return nil, nil, err
			}

			groups[f.Group] = append(groups[f.Group], it.name)
		}
	}

	for _, r := range spec.Reserve {
		if err := add(item{name: r.Name, w: r.W, h: r.H}); err != nil {
			return nil, nil, err
		}
	}

	return items, groups, nil
}

// open reads a file, and says which file if it cannot.
func open(file string, load source) (image.Image, error) {
	img, err := load(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	return img, nil
}

// cut returns the sprite of the rectangle of a file, or the whole of it if there is none.
func cut(name, file string, rect *Rect, margin int, load source) (item, error) {
	img, err := open(file, load)
	if err != nil {
		return item{}, err
	}

	bounds := img.Bounds()
	whole := Rect{0, 0, bounds.Dx(), bounds.Dy()}
	if rect == nil {
		rect = &whole
	}

	return cutFrom(name, file, img, *rect, margin)
}

// cutFrom returns the sprite of a rectangle of an image that is already read.
func cutFrom(name, file string, img image.Image, rect Rect, margin int) (item, error) {
	bounds := img.Bounds()
	if rect[0] < 0 || rect[1] < 0 || rect[2] <= 0 || rect[3] <= 0 || rect[0]+rect[2] > bounds.Dx() || rect[1]+rect[3] > bounds.Dy() {
		return item{}, fmt.Errorf("%s: %v is not inside the %dx%d of %s", name, rect, bounds.Dx(), bounds.Dy(), file)
	}

	// The pixels as the file has them. A draw of an NRGBA onto an NRGBA with Src copies, so
	// a pixel that is half transparent is not multiplied by its alpha and divided again.
	pixels := image.NewNRGBA(image.Rect(0, 0, rect[2], rect[3]))
	draw.Draw(pixels, pixels.Bounds(), img, image.Pt(bounds.Min.X+rect[0], bounds.Min.Y+rect[1]), draw.Src)

	return item{name: name, pixels: pixels, w: rect[2], h: rect[3], margin: margin}, nil
}

// empty returns true if no pixel of an image has any alpha.
func empty(img *image.NRGBA) bool {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			return false
		}
	}

	return true
}
