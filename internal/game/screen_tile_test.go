package game_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestScreenToTileMatchesUpstreamViewport pins the click seam over the 352-pixel
// viewport, where the main panel leaves 11 tile rows rather than the surface's 15.
func TestScreenToTileMatchesUpstreamViewport(t *testing.T) {
	cases := []struct {
		name         string
		view         world.Tile
		x, y         uint16
		wantX, wantY int
	}{
		// demo_0's first recorded press: two tiles north-west under a 480-tall viewport.
		{name: "the tape's first press", view: world.Tile{X: 77, Y: 46}, x: 338, y: 164, wantX: 77, wantY: 45},
		{name: "the diamond centre under the view", view: world.Tile{X: 50, Y: 50}, x: 320, y: 176, wantX: 50, wantY: 50},
		{name: "the viewport's top-left row", view: world.Tile{X: 50, Y: 50}, x: 320, y: 0, wantX: 45, wantY: 45},
		{name: "the viewport's bottom row", view: world.Tile{X: 50, Y: 50}, x: 320, y: 351, wantX: 55, wantY: 55},
		{name: "the viewport's right edge", view: world.Tile{X: 50, Y: 50}, x: 639, y: 176, wantX: 55, wantY: 45},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when one pointer pixel is resolved over the view
			got := game.ScreenToTile(tc.view, tc.x, tc.y)

			// then it lands on the tile upstream's composition names
			if got.X != tc.wantX || got.Y != tc.wantY {
				t.Fatalf("ScreenToTile(view %v, %d,%d) = (%d,%d), want (%d,%d)",
					tc.view, tc.x, tc.y, got.X, got.Y, tc.wantX, tc.wantY)
			}
		})
	}
}
