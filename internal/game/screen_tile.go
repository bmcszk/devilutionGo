package game

import (
	"github.com/bmcszk/devilutionGo/internal/engine/tilemap"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// WorldSurfaceWidth and WorldSurfaceHeight are the ENGINE's world logical
// surface (AGENTS.md §6: 640x480, integer-scaled to the window): the pixel space
// the recorded pointer positions were captured in (the demo settings record the
// 640x480-era surface, demomode.cpp:162-165).
const (
	WorldSurfaceWidth  = 640
	WorldSurfaceHeight = 480
	// MainPanelWidth and MainPanelHeight are MainPanelSize (control_panel.cpp:244,
	// `constexpr Size MainPanelSize { 640, 128 }`).
	MainPanelWidth  = 640
	MainPanelHeight = 128
	// WorldViewportHeight is gnViewportHeight (control_panel.cpp:272-276): the
	// screen minus the main panel, because at 640 wide the panel spans the whole
	// screen (`gnScreenWidth <= MainPanel.size.width`). The cursor seam counts
	// tiles over THIS height, never the 480-pixel surface — two of its four rows
	// are under the panel.
	WorldViewportHeight = WorldSurfaceHeight - MainPanelHeight
)

// ScreenToTile maps one pointer pixel onto the dungeon tile under it: the
// engine's own ConvertToTileGrid + diamond snap (tilemap.ScreenToTile,
// cursor.cpp:902-931) over the view the caller measured.
//
// The view is ViewPosition, the camera word the save carries and the walk's own
// FixPlayerLocation re-anchors (player.cpp:2558-2563, `ViewPosition =
// player.position.tile` for MyPlayer, called from StartStand and from
// CheckNewPath's arrival, player.cpp:1303): a hero-centred view is upstream's
// own, because position.tile only advances when a walk step completes
// (DoWalk, player.cpp:421-423).
//
// Recorded deviation (home: the presenter slice): upstream also slides the pixel
// by CalcTileOffset and by the hero's mid-step walking displacement before the
// count (AlterMousePositionViaPlayer, cursor.cpp:699-723). CalcTileOffset is
// (0,0) on this surface (640 % 64 == 0, 352 % 32 == 0, scrollrt.cpp:1620-1643)
// and the walking displacement is presentation state this seam does not carry,
// so a press that lands mid-step resolves up to one tile away from the pixel the
// player saw.
func ScreenToTile(view world.Tile, x, y uint16) world.Tile {
	columns, rows := tilemap.TilesInView(WorldSurfaceWidth, WorldViewportHeight)

	// cursor.cpp:736: lrow = rows - RowsCoveredByPanel(). The panel rows are
	// already gone from the viewport height above, and RowsCoveredByPanel returns
	// 0 for the same width reason (scrollrt.cpp:1605-1618), so this subtraction
	// is upstream's own and stays visible rather than folded away.
	shownRows := rows - tilemap.RowsCoveredByPanel(WorldSurfaceWidth, MainPanelWidth, MainPanelHeight)

	frame := tilemap.View{Columns: columns, LowRows: shownRows, ViewX: view.X, ViewY: view.Y}
	tileX, tileY := tilemap.ScreenToTile(frame, int(x), int(y), world.SizeX, world.SizeY)

	return world.Tile{X: tileX, Y: tileY}
}
