package maprender

import (
	"fmt"
	"testing"

	"github.com/efritz/lunar-fever/internal/game/maps"
)

// BenchmarkDecoratedTileMap measures what the renderer pays on a frame in which nothing was
// edited, for the size of the default map, of the editor's blank map, and of the largest map.
func BenchmarkDecoratedTileMap(b *testing.B) {
	for _, side := range []int{25, 50, 256, 1024} {
		b.Run(fmt.Sprintf("%dx%d", side, side), func(b *testing.B) {
			tileMap := maps.NewTileMap(side, side)
			tileMap.SetBit(2, 2, maps.FloorBit)
			r := &BaseRenderer{tileMap: tileMap}
			r.decoratedTileMap()

			b.ReportAllocs()
			for b.Loop() {
				r.decoratedTileMap()
			}
		})
	}
}
