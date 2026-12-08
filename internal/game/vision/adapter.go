package vision

import (
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

// AutomapWidth and AutomapHeight are DMAXX/DMAXY (levels/gendung_defs.hpp:6-9):
// the automap's own map grid, which a world tile maps into two-to-one
// (automap.cpp:1885).
const (
	AutomapWidth  = 40
	AutomapHeight = 40
)

// automapOrigin is the world-tile offset an automap coordinate subtracts
// (automap.cpp:1885: `(position.x - 16) / 2`).
const automapOrigin = 16

// GridVision is the session's implementation of the vision boundary:
// light.VisionGrid over a world.State, so upstream's reveal passes write dFlags,
// dTransVal's region list and the automap byte of a LIVE session instead of a
// test's maps.
//
// Two of the four arrays a reveal touches are the grid's own — the DungeonFlag
// cells (dFlags, levels/dun_tile_data.hpp:109) and the transparency regions
// (dTransVal, :103). The other two are not grids and live here: TransList is the
// 256-entry "region touched since the last reveal" set the pass resets
// (lighting.cpp:441) and AutomapView is the 40x40 automap-coordinate array
// (automap.cpp:1550).
type GridVision struct {
	state *world.State
	// transList is TransList[256]: which regions the last reveal marked
	// transparent (lighting.cpp:199-203).
	transList [256]bool
	// automapView is AutomapView[DMAXX][DMAXY], indexed [x][y] like upstream
	// (automap.cpp:1550).
	automapView [AutomapWidth][AutomapHeight]uint8
}

// NewGridVision binds the boundary to one session state.
func NewGridVision(state *world.State) *GridVision {
	return &GridVision{state: state}
}

// Boundary is the light.VisionGrid the reveal passes take: every field is wired,
// so a pass that reads or writes the dungeon state goes through the session.
func (g *GridVision) Boundary() light.VisionGrid {
	return light.VisionGrid{
		Flags:           g.flags,
		SetFlags:        g.setFlags,
		PassesLight:     g.passesLight,
		InBounds:        inDungeonBounds,
		Trans:           g.trans,
		MarkTransparent: g.markTransparent,
		ResetTransList:  func() { g.transList = [256]bool{} },
		SetAutomapView:  g.setAutomapView,
	}
}

// TransList returns the regions the last reveal marked transparent, by region id.
// It is the array PlrClrTrans and the renderer's transparency pass read
// (player.cpp:387-407); a caller that only needs one region asks Transparent.
func (g *GridVision) TransList() [256]bool { return g.transList }

// Transparent reports whether region was marked transparent by the last reveal.
func (g *GridVision) Transparent(region int8) bool { return g.transList[uint8(region)] }

// AutomapView returns the explored-tile byte at one automap coordinate
// (AutomapView, automap.cpp:1550). The presenter that reads it is the automap
// bean's; this adapter keeps the byte so the save exports it.
func (g *GridVision) AutomapView(x, y int) uint8 {
	if x < 0 || x >= AutomapWidth || y < 0 || y >= AutomapHeight {
		return 0
	}

	return g.automapView[x][y]
}

// flags is the dFlags read (levels/dun_tile_data.hpp:109).
func (g *GridVision) flags(position light.Point) light.DungeonFlag {
	grid := g.state.Grid()
	if !inDungeonBounds(position) {
		return light.FlagNone
	}

	return light.DungeonFlag(grid.Flags[position.Y][position.X])
}

// setFlags is the dFlags write.
func (g *GridVision) setFlags(position light.Point, flags light.DungeonFlag) {
	grid := g.state.Grid()
	if !inDungeonBounds(position) {
		return
	}

	grid.Flags[position.Y][position.X] = world.DungeonFlag(flags)
}

// passesLight is TileAllowsLight (lighting.cpp:81-88): in bounds and the SOL
// record carries no BlockLight bit.
func (g *GridVision) passesLight(position light.Point) bool {
	if !inDungeonBounds(position) {
		return false
	}

	return !g.state.Grid().TileHasAny(position.X, position.Y, world.TileBlockLight)
}

// trans is dTransVal at a tile (levels/dun_tile_data.hpp:103).
func (g *GridVision) trans(position light.Point) int8 {
	if !inDungeonBounds(position) {
		return 0
	}

	return g.state.RegionAt(world.Tile{X: position.X, Y: position.Y})
}

// markTransparent raises TransList[region] (lighting.cpp:199-203). Upstream
// indexes the 256-entry array with the int8_t region, so the byte is the index.
func (g *GridVision) markTransparent(region int8) {
	g.transList[uint8(region)] = true
}

// setAutomapView is SetAutomapView (automap.cpp:1883-1891) reduced to the write
// its explorer rule makes: a world tile maps into the automap's half-resolution
// grid, and the byte keeps the HIGHEST explorer that has reached it.
//
// The tile-shape half of SetAutomapView (:1893-1930 — the corner and wall runs
// that also stamp a neighbour) reads the automap tile TYPE from the level's
// dungeon CELs, which the session grid does not carry; it is the automap bean's,
// recorded as this wave's named deviation.
func (g *GridVision) setAutomapView(position light.Point, explorer light.Exploration) {
	mapX := (position.X - automapOrigin) / 2
	mapY := (position.Y - automapOrigin) / 2

	if mapX < 0 || mapX >= AutomapWidth || mapY < 0 || mapY >= AutomapHeight {
		return
	}

	if g.automapView[mapX][mapY] < uint8(explorer) {
		g.automapView[mapX][mapY] = uint8(explorer)
	}
}

// inDungeonBounds is InDungeonBounds (levels/dun_tile_data.hpp:143-146).
func inDungeonBounds(position light.Point) bool {
	return world.InDungeonBounds(position.X, position.Y)
}
