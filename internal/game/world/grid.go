// Package world ports the DRLG world-grid state and tile properties:
// dun_tile_data.hpp:26-120 (arrays, DungeonFlag, MegaTile), gendung.h
// Miniset, tile_properties.cpp:11-41 + CanStep (:66-86).
package world

import "github.com/bmcszk/devilutionGo/internal/engine"

// Grid dimensions (gendung.h MAXDUNX/MAXDUNY): Diablo's world is 112x112 tiles,
// and the size is on the save-format critical path (persist indexes its
// fixed-size grid blocks by it). The generic layer carries it as its tile size;
// a second ARPG supplies its own.
const (
	SizeX = 112
	SizeY = 112
)

const (
	TileNone         TileProperties = 0
	TileSolid        TileProperties = 1 << 0
	TileBlockMissile TileProperties = 1 << 1
	TileOpaque       TileProperties = 1 << 2
	// TileBlockLight is TileProperties::BlockLight (levels/dun_tile.hpp:106-114):
	// the tile stops the vision ray (TileAllowsLight, lighting.cpp:81-88).
	TileBlockLight TileProperties = 1 << 3
	// TileTrap is TileProperties::Trap. It moves one bit up from 1 << 3 so the
	// BlockLight flag can live in this dense word; the SOL record keeps
	// upstream's bit (solTrap below).
	TileTrap TileProperties = 1 << 4
)

// SOL flag bits (levels/dun_tile.hpp:106-114). The grid packs the flags its
// predicates test densely (TileSolid, TileBlockMissile, TileBlockLight,
// TileTrap); the SOL record keeps the upstream layout, where BlockLight sits
// between Solid and BlockMissile and the three transparency bits between
// BlockMissile and Trap.
const (
	solSolid        byte = 1 << 0
	solBlockLight   byte = 1 << 1
	solBlockMissile byte = 1 << 2
	solTrap         byte = 1 << 7
)

const (
	FlagNone         DungeonFlag = 0
	FlagMissile      DungeonFlag = 1 << 0
	FlagVisible      DungeonFlag = 1 << 1
	FlagDeadPlayer   DungeonFlag = 1 << 2
	FlagPopulated    DungeonFlag = 1 << 3
	FlagMissileFire  DungeonFlag = 1 << 4
	FlagMissileLight DungeonFlag = 1 << 5
	FlagLit          DungeonFlag = 1 << 6
	FlagExplored     DungeonFlag = 1 << 7
)

// SavedFlags = ~(Missile | Visible | DeadPlayer) (dun_tile_data.hpp:50).
// LoadedFlags (dun_tile_data.hpp:51).
const (
	SavedFlags  = FlagPopulated | FlagLit | FlagExplored
	LoadedFlags = FlagMissile | FlagVisible | FlagDeadPlayer | FlagPopulated | FlagLit | FlagExplored
)

// TileProperties mirrors tile_properties.hpp flag bits (SOL entry).
type TileProperties uint16

// DungeonFlag mirrors dun_tile_data.hpp:32-49 (saved/loaded flag bits).
type DungeonFlag uint8

// WorldObject is the IsTileWalkable-visible object slice
// (objects.h _oSolidFlag / isDoor) plus the two flags CheckMissileCol /
// IsMissileBlockedByTile read (devilGo-mwlm slice 2):
// _oMissFlag (objects.h:54 — true if missiles pass through) and
// _oBreak (objects.h:51 — IsBreakable is _oBreak == 1, objects.h:154-157).
type WorldObject struct {
	SolidFlag bool
	IsDoor    bool
	// MissFlag ports _oMissFlag (objects.h:54): missiles pass through.
	MissFlag bool
	// Breakable ports IsBreakable() (objects.h:154-157, _oBreak == 1).
	Breakable bool
	// Shrine ports IsShrine() — ProcessNovaBall keeps the nova alive on a
	// shrine tile (missiles.cpp:3035-3038).
	Shrine bool
	// Interactive ports canInteractWith() (objects.h:173-176): selectionRegion
	// is not None, i.e. an unopened container or a breakable object. ItemSpaceOk
	// refuses a drop that such an object could overlap (objects.cpp:3684-3696).
	// Recorded deviation: no producer sets it yet — the object registry is not
	// wired (home: the object/level-init wave), so the rule is inert and the
	// tile scan sees only solid objects.
	Interactive bool
}

// Grid holds the world arrays the tile-property predicates read. Upstream
// these are globals (gendung.h); here they are one struct so tests can
// script them.
type Grid struct {
	// Flags is dFlags (gendung.h), the DungeonFlag lookup table, indexed
	// [y][x] like Piece; PutMissile registers missiles here.
	Flags [SizeY][SizeX]DungeonFlag
	// Piece holds the SOL/micro piece index per tile. Upstream dPiece is
	// [MAXDUNX][MAXDUNY] indexed [x][y] (dun_tile_data.hpp:99; the same
	// [x][y] layout as dMonster at :118). This Go array transposes it to
	// [y][x] on purpose — do not transpose again when porting.
	Piece [SizeY][SizeX]int
	// Occupancy is the per-tile occupant map (dMonster/dPlayer/dItem/dObject).
	Occupancy Occupancy
	// SOLData: per-piece tile properties (LoadLevelSOLData fills it).
	SOLData []TileProperties
	// Trans is dTransVal: the transparency region id of every tile
	// (gendung.h, filled by the level generator's InitTrans passes). Two tiles
	// share a room exactly when their ids agree, which is the rule the enemy
	// search and the pack scatter read (monster.cpp:700, :343). A grid with no
	// level loaded leaves every cell zero, so everything is one room — the
	// honest answer for a level that has no transparency data yet.
	Trans [SizeY][SizeX]int8
	// Objects: 0-based object storage; Occupancy.Object stores index+1.
	Objects []WorldObject
}

// Occupancy is the per-tile occupant map. Upstream keeps four globals — dMonster
// (dun_tile_data.hpp:118), dPlayer (gendung.h), dItem (items.cpp:100) and dObject
// (gendung.h) — all indexed [x][y]; this Go struct transposes them to [y][x] like
// Piece, so do not transpose again when porting.
type Occupancy struct {
	// Monster is dMonster: 0 = no monster, else monster id + 1
	// (monster.cpp:5045-5050). A negative cell marks a monster in flight; the
	// sign encoding is Diablo's and stays verbatim because the save format
	// carries these cells.
	Monster [SizeY][SizeX]int32
	// Player is dPlayer: 0 = no player, else player id + 1. The session keeps
	// its single hero here through setHero, so the grid and the hero tile never
	// disagree.
	Player [SizeY][SizeX]int32
	// Item is dItem: 0 = no item, else 1-based item index.
	Item [SizeY][SizeX]int
	// Object is dObject: 0 = no object, else 1-based Objects index.
	Object [SizeY][SizeX]int
}

// SOLTileProperties maps one SOL record byte onto the grid's property word.
// Only the flags a grid predicate reads are carried over: the three
// transparency bits steer rendering, and TileOpaque has no SOL source at all
// (upstream marks visibility through the transparency bits, not an opaque bit).
// BlockLight is carried because the vision ray tests it (TileAllowsLight,
// lighting.cpp:81-88).
func SOLTileProperties(sol byte) TileProperties {
	var props TileProperties

	if sol&solSolid != 0 {
		props |= TileSolid
	}

	if sol&solBlockLight != 0 {
		props |= TileBlockLight
	}

	if sol&solBlockMissile != 0 {
		props |= TileBlockMissile
	}

	if sol&solTrap != 0 {
		props |= TileTrap
	}

	return props
}

// NewGrid builds an empty grid with a SOL table covering the base piece ids.
func NewGrid() *Grid {
	return &Grid{SOLData: make([]TileProperties, 1379)} // MAXTILES
}

// InDungeonBounds mirrors InDungeonBounds (point.hpp).
func InDungeonBounds(x, y int) bool {
	return x >= 0 && x < SizeX && y >= 0 && y < SizeY
}

// GetPathDirection delegates to the engine port (path.cpp:178-182).
func GetPathDirection(sx, sy, dx, dy int) int8 {
	return engine.GetPathDirection(engine.Point{X: sx, Y: sy}, engine.Point{X: dx, Y: dy})
}

// directionDelta mirrors DisplacementOf::fromDirection
// (engine/displacement.hpp:247-275): {dx, dy} per Direction enum order.
func directionDelta(d int8) (deltaX, deltaY int) {
	switch d {
	case 0: // South
		return 1, 1
	case 1: // SouthWest
		return 0, 1
	case 2: // West
		return -1, 1
	case 3: // NorthWest
		return -1, 0
	case 4: // North
		return -1, -1
	case 5: // NorthEast
		return 0, -1
	case 6: // East
		return 1, -1
	case 7: // SouthEast
		return 1, 0
	default: // NoDirection
		return 0, 0
	}
}

// TileHasAny reports whether the tile's SOL entry has any of the flags.
func (g *Grid) TileHasAny(x, y int, flags TileProperties) bool {
	piece := g.Piece[y][x]
	if piece < 0 || piece >= len(g.SOLData) {
		return false
	}

	return g.SOLData[piece]&flags != 0
}

// IsTileNotSolid ports tile_properties.cpp:11-19.
func (g *Grid) IsTileNotSolid(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return !g.TileHasAny(x, y, TileSolid)
}

// IsTileSolid ports tile_properties.cpp:21-29.
func (g *Grid) IsTileSolid(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.TileHasAny(x, y, TileSolid)
}

// IsTileVisible is IsTileVisible (levels/dun_tile_data.hpp:204-207): the tile is
// in the dungeon and a reveal has raised DungeonFlag::Visible on it. Only the
// monster AI routines read it today, which is why an unrevealed session answers
// false for every tile.
func (g *Grid) IsTileVisible(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.Flags[y][x]&FlagVisible != 0
}

// IsTileLit is IsTileLit (levels/dun_tile_data.hpp:214-217): the tile is in the
// dungeon and a visible reveal has raised DungeonFlag::Lit on it. The cursor
// probe's selection gate reads it (cursor.cpp:88).
func (g *Grid) IsTileLit(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.Flags[y][x]&FlagLit != 0
}

// IsTileWalkable ports tile_properties.cpp:31-45 (object occupancy,
// doors not ignored).
func (g *Grid) IsTileWalkable(x, y int) bool {
	if obj := g.FindObjectAtPosition(x, y); obj != nil {
		if obj.SolidFlag {
			return false
		}
	}

	return g.IsTileNotSolid(x, y)
}

// IsTileWalkableIgnoreDoors is the ignoreDoors=true variant of
// IsTileWalkable (tile_properties.cpp:31-45): doors do not block.
func (g *Grid) IsTileWalkableIgnoreDoors(x, y int) bool {
	if obj := g.FindObjectAtPosition(x, y); obj != nil {
		if obj.IsDoor {
			return true
		}

		if obj.SolidFlag {
			return false
		}
	}

	return g.IsTileNotSolid(x, y)
}

// FindObjectAtPosition is FindObjectAtPosition (objects.cpp:3660-3675) with its
// default considerLargeObjects = true: a POSITIVE dObject cell is the object's
// own tile, a NEGATIVE one is a tile a large object covers, and both resolve to
// the object (ObjectAtPosition's abs, objects.h:320-323). A cell past the
// registry answers nil — upstream reads a slot no ActiveObjects entry filled, an
// object with _oSolidFlag clear, so the walkability answer is the same.
func (g *Grid) FindObjectAtPosition(x, y int) *WorldObject {
	if !InDungeonBounds(x, y) {
		return nil
	}

	idx := g.Occupancy.Object[y][x]
	if idx < 0 {
		idx = -idx
	}

	if idx == 0 || idx > len(g.Objects) {
		return nil
	}

	return &g.Objects[idx-1]
}

// CanStep ports tile_properties.cpp:66-86: diagonal steps check the two
// tiles flanking the corner; cardinal steps are always allowed.
func (g *Grid) CanStep(sx, sy, dx, dy int) bool {
	rv := true

	switch GetPathDirection(sx, sy, dx, dy) {
	case 5: // Stepping north
		a, b := directionDelta(1) // SouthWest
		c, d := directionDelta(7) // SouthEast
		rv = g.IsTileNotSolid(dx+a, dy+b) && g.IsTileNotSolid(dx+c, dy+d)
	case 6: // Stepping east
		a, b := directionDelta(1) // SouthWest
		c, d := directionDelta(3) // NorthWest
		rv = g.IsTileNotSolid(dx+a, dy+b) && g.IsTileNotSolid(dx+c, dy+d)
	case 7: // Stepping south
		a, b := directionDelta(5) // NorthEast
		c, d := directionDelta(3) // NorthWest
		rv = g.IsTileNotSolid(dx+a, dy+b) && g.IsTileNotSolid(dx+c, dy+d)
	case 8: // Stepping west
		a, b := directionDelta(7) // SouthEast
		c, d := directionDelta(5) // NorthEast
		rv = g.IsTileNotSolid(dx+a, dy+b) && g.IsTileNotSolid(dx+c, dy+d)
	default:
		// Non-adjacent / same-tile steps: upstream switch covers 5-8 only.
	}

	return rv
}

// loadImage copies one level image onto the grid. InitGlobals clears dFlags,
// dObject, dItem and dMonster on every load (gendung.cpp:290-300), so nothing of
// the town or of the previous level survives the swap. An image that does not
// cover the dungeon leaves the grid untouched and reports false.
func (g *Grid) loadImage(layout *LevelLayout) bool {
	if len(layout.Piece) != SizeY*SizeX {
		return false
	}

	g.Flags = [SizeY][SizeX]DungeonFlag{}
	g.Occupancy = Occupancy{}
	g.Objects = nil
	g.SOLData = layout.properties()

	// The image is flattened x-major (Piece[x*SizeY+y], the upstream
	// dPiece[x][y] order); Piece is [y][x], so the axes are swapped on write.
	for i, piece := range layout.Piece {
		g.Piece[i%SizeY][i/SizeY] = piece
	}

	g.placeFloorItems(layout.Items)
	g.loadTrans(layout.Trans)

	return true
}

// loadTrans copies the level's transparency regions onto the grid
// (dTransVal, filled by the generator's InitTrans passes). A source with no
// transparency data leaves the grid's single region.
func (g *Grid) loadTrans(trans []int8) {
	if len(trans) != SizeY*SizeX {
		return
	}

	for i, region := range trans {
		g.Trans[i%SizeY][i/SizeY] = region
	}
}

// placeFloorItems writes the items the load leaves on the floor (the dItem
// registry, items.cpp:100; InitItems is diablo.cpp:3155, which this slice does
// not run — the level load hands the items in already placed).
func (g *Grid) placeFloorItems(items []FloorItem) {
	for _, item := range items {
		if !InDungeonBounds(item.Tile.X, item.Tile.Y) {
			continue
		}

		g.Occupancy.Item[item.Tile.Y][item.Tile.X] = item.Index + 1
	}
}
