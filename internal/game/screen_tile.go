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
)

// ScreenToTile maps one pointer pixel onto the dungeon tile under it: the
// engine's own ConvertToTileGrid + diamond snap (tilemap.ScreenToTile,
// cursor.cpp:902-931) over a view CENTRED ON THE HERO.
//
// Recorded deviation (home: the presenter slice): the SCROLLING camera is
// presentation state the session does not carry, so the view position is the
// hero's tile (ViewPosition, the word a level load writes) and does not follow
// the hero's walk mid-replay. One seam serves every lane — the window's clicks,
// the headless tape and the parity replay — so they cannot disagree about what a
// recorded press means.
func ScreenToTile(hero world.Tile, x, y uint16) world.Tile {
	columns, rows := tilemap.TilesInView(WorldSurfaceWidth, WorldSurfaceHeight)

	view := tilemap.View{Columns: columns, LowRows: rows, ViewX: hero.X, ViewY: hero.Y}
	tileX, tileY := tilemap.ScreenToTile(view, int(x), int(y), world.SizeX, world.SizeY)

	return world.Tile{X: tileX, Y: tileY}
}
