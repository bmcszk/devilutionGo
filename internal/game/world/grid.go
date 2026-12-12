// Package world ports the DRLG world-grid state and tile properties.
package world

import "github.com/bmcszk/devilutionGo/internal/engine"

// Diablo's world is 112x112 tiles, and the size is on the save-format critical path:
// persist indexes its fixed-size grid blocks by it. A second ARPG supplies its own.
const (
	SizeX = 112
	SizeY = 112
)

const (
	TileNone         TileProperties = 0
	TileSolid        TileProperties = 1 << 0
	TileBlockMissile TileProperties = 1 << 1
	TileOpaque       TileProperties = 1 << 2
	// TileBlockLight stops the vision ray.
	TileBlockLight TileProperties = 1 << 3
	// TileTrap sits one bit above its upstream position so BlockLight fits this dense
	// word; the SOL record keeps upstream's bit (solTrap).
	TileTrap TileProperties = 1 << 4
)

// The SOL record's own bit layout, where BlockLight sits between Solid and
// BlockMissile. The grid packs only the flags its predicates test.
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

// SavedFlags and LoadedFlags are the flag masks a save round trip applies.
const (
	SavedFlags  = FlagPopulated | FlagLit | FlagExplored
	LoadedFlags = FlagMissile | FlagVisible | FlagDeadPlayer | FlagPopulated | FlagLit | FlagExplored
)

// TileProperties is one SOL entry's flags.
type TileProperties uint16

// DungeonFlag is the per-tile dungeon flag word.
type DungeonFlag uint8

// WorldObject is the IsTileWalkable-visible object slice plus the two flags the
// missile rules read.
type WorldObject struct {
	SolidFlag bool
	IsDoor    bool
	// MissFlag: missiles pass through.
	MissFlag bool
	// Breakable is IsBreakable (_oBreak == 1).
	Breakable bool
	// Shrine keeps the nova alive on a shrine tile.
	Shrine bool
	// Interactive is an unopened container or a breakable object, which ItemSpaceOk
	// refuses to drop onto. No producer sets it yet — the object registry is not
	// wired — so the rule is inert.
	Interactive bool
}

// Grid holds the world arrays the tile-property predicates read. Upstream these are
// globals; here they are one struct so tests can script them.
type Grid struct {
	// Flags is the DungeonFlag table, indexed [y][x] like Piece.
	Flags [SizeY][SizeX]DungeonFlag
	// Piece holds the SOL/micro piece index per tile. Upstream dPiece is [x][y]; this
	// array transposes it to [y][x] on purpose — do not transpose again.
	Piece [SizeY][SizeX]int
	// Occupancy is the per-tile occupant map.
	Occupancy Occupancy
	// SOLData is the per-piece tile properties LoadLevelSOLData fills.
	SOLData []TileProperties
	// Trans is the transparency region id of every tile: two tiles share a room exactly
	// when their ids agree. A grid with no level loaded leaves every cell zero, so
	// everything is one room.
	Trans [SizeY][SizeX]int8
	// Objects: 0-based storage; Occupancy.Object stores index+1.
	Objects []WorldObject
}

// Occupancy is the per-tile occupant map. Upstream keeps four globals, all indexed
// [x][y]; this struct transposes them to [y][x] like Piece, so do not transpose again.
type Occupancy struct {
	// Monster: 0 = no monster, else monster id + 1. A negative cell marks a monster in
	// flight; the sign encoding is Diablo's and stays verbatim, because the save format
	// carries these cells.
	Monster [SizeY][SizeX]int32
	// Player: 0 = no player, else player id + 1. The session keeps its single hero here,
	// so the grid and the hero tile never disagree.
	Player [SizeY][SizeX]int32
	// Item: 0 = no item, else 1-based item index.
	Item [SizeY][SizeX]int
	// Object: 0 = no object, else 1-based Objects index.
	Object [SizeY][SizeX]int
}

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

func NewGrid() *Grid {
	return &Grid{SOLData: make([]TileProperties, 1379)} // MAXTILES
}

func InDungeonBounds(x, y int) bool {
	return x >= 0 && x < SizeX && y >= 0 && y < SizeY
}

func GetPathDirection(sx, sy, dx, dy int) int8 {
	return engine.GetPathDirection(engine.Point{X: sx, Y: sy}, engine.Point{X: dx, Y: dy})
}

// directionDelta gives the {dx, dy} offset of each direction, in Direction enum order.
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

func (g *Grid) TileHasAny(x, y int, flags TileProperties) bool {
	piece := g.Piece[y][x]
	if piece < 0 || piece >= len(g.SOLData) {
		return false
	}

	return g.SOLData[piece]&flags != 0
}

func (g *Grid) IsTileNotSolid(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return !g.TileHasAny(x, y, TileSolid)
}

func (g *Grid) IsTileSolid(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.TileHasAny(x, y, TileSolid)
}

// IsTileVisible reports an in-dungeon tile a reveal has raised DungeonFlag::Visible on:
// an unrevealed session answers false for every tile.
func (g *Grid) IsTileVisible(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.Flags[y][x]&FlagVisible != 0
}

// IsTileLit reports an in-dungeon tile a visible reveal has raised DungeonFlag::Lit on.
func (g *Grid) IsTileLit(x, y int) bool {
	if !InDungeonBounds(x, y) {
		return false
	}

	return g.Flags[y][x]&FlagLit != 0
}

// IsTileWalkable is the object-occupancy walkability test, doors included.
func (g *Grid) IsTileWalkable(x, y int) bool {
	if obj := g.FindObjectAtPosition(x, y); obj != nil {
		if obj.SolidFlag {
			return false
		}
	}

	return g.IsTileNotSolid(x, y)
}

// IsTileWalkableIgnoreDoors is the same test with doors not blocking.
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

// FindObjectAtPosition resolves dObject's 1-based index, negative cells included: a
// sign only says the tile is covered by a large object. A cell past the registry
// answers nil, which leaves the walkability answer unchanged.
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

// CanStep reports whether a hero may step between two adjacent tiles: a diagonal step
// needs both flanking tiles free, a cardinal one always passes.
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
		// non-adjacent and same-tile steps pass through no branch
	}

	return rv
}

// loadImage copies one level image onto the grid, wiping the previous level's flags
// and occupants. An image that does not cover the dungeon leaves the grid untouched and
// reports false.
func (g *Grid) loadImage(layout *LevelLayout) bool {
	if len(layout.Piece) != SizeY*SizeX {
		return false
	}

	g.Flags = [SizeY][SizeX]DungeonFlag{}
	g.Occupancy = Occupancy{}
	g.Objects = nil
	g.SOLData = layout.properties()

	// the image is flattened x-major (Piece[x*SizeY+y]) and Piece is [y][x], so the
	// axes are swapped on write
	for i, piece := range layout.Piece {
		g.Piece[i%SizeY][i/SizeY] = piece
	}

	g.placeFloorItems(layout.Items)
	g.loadTrans(layout.Trans)

	return true
}

// loadTrans copies the level's transparency regions onto the grid; a source with none
// leaves the grid's single region.
func (g *Grid) loadTrans(trans []int8) {
	if len(trans) != SizeY*SizeX {
		return
	}

	for i, region := range trans {
		g.Trans[i%SizeY][i/SizeY] = region
	}
}

// placeFloorItems writes the items a load hands in already placed.
func (g *Grid) placeFloorItems(items []FloorItem) {
	for _, item := range items {
		if !InDungeonBounds(item.Tile.X, item.Tile.Y) {
			continue
		}

		g.Occupancy.Item[item.Tile.Y][item.Tile.X] = item.Index + 1
	}
}
