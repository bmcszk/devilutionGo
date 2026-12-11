package game_test

// THE CURSOR SEAM'S VIEWPORT — the click resolution a recorded pointer runs
// through, pinned against upstream's own composition.
//
// Upstream resolves a press in two steps (cursor.cpp:910-921):
//
//	currentTile = ConvertToTileGrid(screenPosition)     cursor.cpp:726-760
//	ShiftToDiamondGridAlignment(...)                    cursor.cpp:763-781
//
// ConvertToTileGrid centres the tile grid on ViewPosition and then counts
// TILE_WIDTH/TILE_HEIGHT cells from the top-left of the viewport:
//
//	TilesInView(&columns, &rows)                        scrollrt.cpp:1645-1674
//	const int lrow = rows - RowsCoveredByPanel();       cursor.cpp:736
//	Point currentTile = ViewPosition;                   cursor.cpp:739
//	ShiftGrid(&currentTile, -columns / 2, -lrow / 2);   cursor.cpp:740
//
// The viewport is NOT the screen: at 640x480 the main panel is 640x128
// (control_panel.cpp:244-247, `constexpr Size MainPanelSize { 640, 128 }`), so
// gnViewportHeight = 480 - 128 = 352 (control_panel.cpp:272-276, the branch that
// fires when gnScreenWidth <= MainPanel.size.width), which is 11 rows of 32
// pixels — not the 15 the full screen measures. RowsCoveredByPanel() then returns
// 0 for the same width reason (scrollrt.cpp:1607-1609), so lrow = 11.
//
// With 10 columns and lrow 11 the parity branch (cursor.cpp:742-750) fires for
// neither axis pair (10 even / 11 odd), so the pixel only loses its diamond
// wedge. The whole seam is then: ViewPosition + ShiftGrid(-5, -5) + (px/64,
// py/32) + the wedge.

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestScreenToTileMatchesUpstreamViewport pins the seam against the arithmetic
// of upstream's composition. The FIRST case is the live-boot tape's own first
// recorded press (demo_0.dmo: pixel 338,164 with the hero standing on 77,46), so
// the seam is judged by the click a real recording makes rather than by a
// synthetic centre pixel.
func TestScreenToTileMatchesUpstreamViewport(t *testing.T) {
	cases := []struct {
		name         string
		view         world.Tile
		x, y         uint16
		wantX, wantY int
	}{
		// 338/64 = 5, 164/32 = 5 -> ShiftGrid(67,46,5,5) = (77,46); the wedge
		// (px 18, py 4) flips y only -> (77,45). The 480-tall viewport resolves
		// (75,43) instead: two tiles north-west, every click, forever.
		{name: "the tape's first press", view: world.Tile{X: 77, Y: 46}, x: 338, y: 164, wantX: 77, wantY: 45},
		// 320/64 = 5, 176/32 = 5 (a whole row) -> the diamond centre, no wedge.
		{name: "the diamond centre under the view", view: world.Tile{X: 50, Y: 50}, x: 320, y: 176, wantX: 50, wantY: 50},
		// ShiftGrid(50,50,-5,-5) = (40,50) then tr 5, 0 -> (45,45), no wedge.
		{name: "the viewport's top-left row", view: world.Tile{X: 50, Y: 50}, x: 320, y: 0, wantX: 45, wantY: 45},
		// 351/32 = 10 (the viewport's last row, 352 pixels) -> (55,55).
		{name: "the viewport's bottom row", view: world.Tile{X: 50, Y: 50}, x: 320, y: 351, wantX: 55, wantY: 55},
		// tx 9 is the last column; px 63 with py 16 flips both sides of the
		// diamond -> (54,46) snapped to (55,45).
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
