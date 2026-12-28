package items

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// The scan's bounds (items.cpp:3242, :571).
const (
	// scanRadiusStart and scanRadiusEnd bound GetSuperItemSpace's growing-square
	// search: `for (int k = 2; k < 50; k++)`.
	scanRadiusStart = 2
	scanRadiusEnd   = 50
	// superSpaceTries is the domain of GetItemSpace's pick
	// (`GenerateRnd(15) + 1`): fifteen values, one roll, no matter how many of
	// the nine block cells are free.
	superSpaceTries = 15
	// superSpaceSide is the side of the 3x3 block GetItemSpace scans first
	// (items.cpp:554-561).
	superSpaceSide = 3
)

// Place finds a tile for a floor item and writes the occupancy, which is
// GetSuperItemSpace + GetItemSpace (items.cpp:550-598, :3240-3254):
//
//  1. the 3x3 block around the requested tile; when at least one of its nine
//     cells passes ItemSpaceOk, ONE GenerateRnd(15) picks among the free cells
//     only — the walk skips blocked cells without spending a value, which is
//     upstream's `if (itemhold[xx][yy]) rs--` (items.cpp:576-590);
//  2. otherwise the growing squares k = 2..49, scanning j = -k..k then
//     i = -k..k, and the FIRST free cell wins with no roll at all.
//
// The item index is the reserved floor slot; on success the tile's dItem cell
// holds index+1 (items.cpp:595) and the caller writes the item itself.
func Place(reg *Registry, rnd kernel.Rnd, index int, tile world.Tile) (world.Tile, bool) {
	if got, ok := placeInBlock(reg, rnd, index, tile); ok {
		return got, true
	}

	return placeInSquare(reg, index, tile)
}

// placeInBlock is GetItemSpace (items.cpp:550-598): the 3x3 random pick.
func placeInBlock(reg *Registry, rnd kernel.Rnd, index int, tile world.Tile) (world.Tile, bool) {
	free := freeBlockCells(reg.tiles, tile)
	roll := rnd(superSpaceTries)
	if len(free) == 0 {
		return world.Tile{}, false
	}

	// `rs = GenerateRnd(15) + 1` then the rs-th free cell in row-major order
	// (items.cpp:571-590): with ONE free cell every roll lands on it, and with
	// all nine free the walk wraps after nine, so the roll modulo the free count
	// is the same cell upstream reaches.
	pick := free[roll%len(free)]

	return pick, reg.tiles.OccupyItem(index, pick)
}

// freeBlockCells is the 3x3 block around the death tile, in upstream's
// row-major scan order, keeping only the cells that pass ItemSpaceOk
// (items.cpp:554-561, :563-569).
func freeBlockCells(tiles Tiles, tile world.Tile) []world.Tile {
	free := make([]world.Tile, 0, superSpaceSide*superSpaceSide)

	for y := tile.Y - 1; y <= tile.Y+1; y++ {
		for x := tile.X - 1; x <= tile.X+1; x++ {
			got := world.Tile{X: x, Y: y}
			if tiles.CanPlaceItem(got) {
				free = append(free, got)
			}
		}
	}

	return free
}

// placeInSquare is GetSuperItemSpace's fallback (items.cpp:3242-3252): the
// growing squares, first free cell wins, no roll.
func placeInSquare(reg *Registry, index int, tile world.Tile) (world.Tile, bool) {
	for k := scanRadiusStart; k < scanRadiusEnd; k++ {
		if got, ok := occupyFirstFree(reg.tiles, index, tile, k); ok {
			return got, true
		}
	}

	return world.Tile{}, false
}

// occupyFirstFree scans one square of radius k in upstream's order — j from -k
// to k, then i from -k to k — and takes the first free cell it can mark.
func occupyFirstFree(tiles Tiles, index int, tile world.Tile, k int) (world.Tile, bool) {
	for j := -k; j <= k; j++ {
		for i := -k; i <= k; i++ {
			got := world.Tile{X: tile.X + i, Y: tile.Y + j}
			if tiles.CanPlaceItem(got) && tiles.OccupyItem(index, got) {
				return got, true
			}
		}
	}

	return world.Tile{}, false
}
