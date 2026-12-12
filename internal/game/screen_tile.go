package game

import (
	"github.com/bmcszk/devilutionGo/internal/engine/tilemap"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// The world logical surface: the pixel space recorded pointer positions were
// captured in, integer-scaled to whatever window the player has.
const (
	WorldSurfaceWidth  = 640
	WorldSurfaceHeight = 480
	// The main panel, which spans the full width at 640.
	MainPanelWidth  = 640
	MainPanelHeight = 128
	// The rows the click seam counts over: the screen minus the panel, not the
	// surface itself (two of the surface's fifteen rows sit under the panel).
	WorldViewportHeight = WorldSurfaceHeight - MainPanelHeight
)

// ScreenToTile maps one pointer pixel onto the dungeon tile under it.
//
// view is the save's ViewPosition, which the walk re-anchors at each completed
// step: a caller that passes anything else resolves presses against the wrong view.
//
// Deviation (home: the presenter slice): upstream also slides the pixel by
// CalcTileOffset, which is zero on this surface, and by the hero's mid-step
// displacement, which this seam does not carry — a press that lands mid-step
// resolves up to one tile away from the pixel the player saw.
func ScreenToTile(view world.Tile, x, y uint16) world.Tile {
	columns, rows := tilemap.TilesInView(WorldSurfaceWidth, WorldViewportHeight)

	// RowsCoveredByPanel is 0 at this width; the subtraction stays as upstream
	// composes the row count rather than being folded away.
	shownRows := rows - tilemap.RowsCoveredByPanel(WorldSurfaceWidth, MainPanelWidth, MainPanelHeight)

	frame := tilemap.View{Columns: columns, LowRows: shownRows, ViewX: view.X, ViewY: view.Y}
	tileX, tileY := tilemap.ScreenToTile(frame, int(x), int(y), world.SizeX, world.SizeY)

	return world.Tile{X: tileX, Y: tileY}
}
