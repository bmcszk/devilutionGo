package world

// ItemTiles is the grid surface the item registry reads and writes: dItem and
// the tile rules ItemSpaceOk tests (items.cpp:3061-3086). internal/game/items
// consumes it, so the grid learns nothing about the registry and the registry
// owns no grid array (the same seam shape MonsterTiles uses).
//
// The blocking-object rule is AddItemBlockedByObject: dObject is this layer's,
// so the registry asks rather than reading the array itself.
type ItemTiles interface {
	ItemSlotAt(tile Tile) int
	OccupyItem(index int, tile Tile) bool
	ReleaseItem(index int, tile Tile) bool
	CanPlaceItem(tile Tile) bool
}

// ItemSlotAt reads one tile's dItem cell (items.cpp:3071): 0 for a free tile,
// else the item index + 1.
func (g *Grid) ItemSlotAt(tile Tile) int {
	if !InDungeonBounds(tile.X, tile.Y) {
		return 0
	}

	return g.Occupancy.Item[tile.Y][tile.X]
}

// OccupyItem writes one tile's dItem cell as index+1 — `dItem[x][y] = inum + 1`
// (items.cpp:3247, :3496). It reports false when the tile is outside the dungeon
// or already holds an item, so a placement can never overwrite another item.
func (g *Grid) OccupyItem(index int, tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) || g.Occupancy.Item[tile.Y][tile.X] != 0 {
		return false
	}

	g.Occupancy.Item[tile.Y][tile.X] = index + 1

	return true
}

// ReleaseItem clears the dItem cell that holds index+1 (the CleanupItems half,
// inv.cpp:1053-1057). It reports whether a cell was cleared.
func (g *Grid) ReleaseItem(index int, tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) || g.Occupancy.Item[tile.Y][tile.X] != index+1 {
		return false
	}

	g.Occupancy.Item[tile.Y][tile.X] = 0

	return true
}

// CanPlaceItem is ItemSpaceOk (items.cpp:3061-3086) over this grid: in dungeon
// bounds, not a solid tile, no item, no monster, no player, and no object that
// blocks a pickup.
func (g *Grid) CanPlaceItem(tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	if g.IsTileSolid(tile.X, tile.Y) {
		return false
	}

	if g.Occupancy.Item[tile.Y][tile.X] != 0 {
		return false
	}

	if g.Occupancy.Monster[tile.Y][tile.X] != 0 {
		return false
	}

	if g.Occupancy.Player[tile.Y][tile.X] != 0 {
		return false
	}

	return !g.addItemBlockedByObject(tile)
}

// addItemBlockedByObject is IsItemBlockingObjectAtPosition (objects.cpp:3676-3700):
// a solid object on the tile blocks it, an interactive (container or breakable)
// object one tile SOUTH potentially overlaps it, and two interactive objects
// flanking the south-east diagonal potentially overlap it too. The "potentially"
// clauses are upstream's own conservatism: a drop that lands under a chest could
// not be picked up.
func (g *Grid) addItemBlockedByObject(tile Tile) bool {
	if object := g.FindObjectAtPosition(tile.X, tile.Y); object != nil && object.SolidFlag {
		return true
	}

	south := Tile{X: tile.X + 1, Y: tile.Y + 1}
	if object := g.FindObjectAtPosition(south.X, south.Y); object != nil && object.Interactive {
		return true
	}

	return g.diagonalObjectOverlaps(tile)
}

// diagonalObjectOverlaps is IsItemBlockingObjectAtPosition's third clause
// (objects.cpp:3690-3696): two interactive objects flanking the tile's
// south-east diagonal may both cover it.
func (g *Grid) diagonalObjectOverlaps(tile Tile) bool {
	southEast := g.findObjectExact(tile.X+1, tile.Y)
	if southEast == nil || !southEast.Interactive {
		return false
	}

	southWest := g.findObjectExact(tile.X, tile.Y+1)

	return southWest != nil && southWest.Interactive
}

func (g *Grid) findObjectExact(x, y int) *WorldObject {
	if !InDungeonBounds(x, y) {
		return nil
	}
	idx := g.Occupancy.Object[y][x]
	if idx <= 0 || idx > len(g.Objects) {
		return nil
	}
	return &g.Objects[idx-1]
}

// ItemSlotAt reads one tile's dItem cell through the session grid.
func (s *State) ItemSlotAt(tile Tile) int { return s.grid.ItemSlotAt(tile) }

// OccupyItem writes one tile's dItem cell through the session grid.
func (s *State) OccupyItem(index int, tile Tile) bool { return s.grid.OccupyItem(index, tile) }

// ReleaseItem clears one tile's dItem cell through the session grid.
func (s *State) ReleaseItem(index int, tile Tile) bool { return s.grid.ReleaseItem(index, tile) }

// CanPlaceItem applies ItemSpaceOk through the session grid.
func (s *State) CanPlaceItem(tile Tile) bool { return s.grid.CanPlaceItem(tile) }
