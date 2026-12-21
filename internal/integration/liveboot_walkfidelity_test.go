package integration_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	liveBootPopulatedFlag = 0x08
	liveBootExploredFlag  = 0x80
	liveBootStairSquare   = 5
	liveBootStairCells    = liveBootStairSquare * liveBootStairSquare
	liveBootStairTriggers = 2
)

var cardinalDeltas = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

var neighborDeltas = [][2]int{
	{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1},
}

// TestLiveBootLayoutExploredFloorIsOneComponent pins explored floor tiles inside the hero's component.
func TestLiveBootLayoutExploredFloorIsOneComponent(t *testing.T) {
	// given
	state := liveBootWorld(t)
	grid := state.Grid()
	ref := referenceSource(t).Span()
	// when
	component := walkableComponent(grid, state.Hero())
	explored := exploredFloorTiles(grid, ref.Flags)
	// then
	if len(explored) == 0 {
		t.Fatal("the reference save explored no floor tile: the cross-check is vacuous")
	}
	for _, tile := range explored {
		if !component[tile] {
			t.Fatalf("the reference save explored floor tile %v outside the hero's walkable component", tile)
		}
	}
}

// TestLiveBootPopulatedCellsMatchGeneratedLayout pins populated cells against generated regions and stairs.
func TestLiveBootPopulatedCellsMatchGeneratedLayout(t *testing.T) {
	// given
	state := liveBootWorld(t)
	grid := state.Grid()
	populated := populatedCells(liveBootSource(t).Span().Flags)
	// when
	remaining := populatedOutsideRegions(grid, populated, themeRegions(grid, populated))
	squares := filledSquares(remaining)
	// then
	if len(squares) != liveBootStairTriggers {
		t.Fatalf("populated cells leave %d filled squares, want %d stair trigger zones",
			len(squares), liveBootStairTriggers)
	}
	for _, square := range squares {
		if len(square) != liveBootStairCells {
			t.Fatalf("stair trigger square has %d cells, want %d", len(square), liveBootStairCells)
		}
	}
}

func exploredFloorTiles(grid *world.Grid, flags []uint8) []world.Tile {
	tiles := make([]world.Tile, 0)
	for i, flag := range flags {
		tile := world.Tile{X: i % world.SizeX, Y: i / world.SizeX}
		if flag&liveBootExploredFlag != 0 && !grid.IsTileSolid(tile.X, tile.Y) {
			tiles = append(tiles, tile)
		}
	}
	return tiles
}

func walkableComponent(grid *world.Grid, start world.Tile) map[world.Tile]bool {
	return floodCells(start, cardinalDeltas, grid, nil)
}

func populatedCells(flags []uint8) map[world.Tile]bool {
	populated := map[world.Tile]bool{}
	for i, flag := range flags {
		if flag&liveBootPopulatedFlag != 0 {
			populated[world.Tile{X: i % world.SizeX, Y: i / world.SizeX}] = true
		}
	}
	return populated
}

func themeRegions(grid *world.Grid, populated map[world.Tile]bool) map[int8]map[world.Tile]bool {
	counts := transRegionCounts(grid)
	themes := map[int8]map[world.Tile]bool{}
	for tile := range populated {
		id := grid.Trans[tile.Y][tile.X]
		if !themeRegion(counts, id) {
			continue
		}
		if themes[id] == nil {
			themes[id] = map[world.Tile]bool{}
		}
		themes[id][tile] = true
	}
	return themes
}

func transRegionCounts(grid *world.Grid) map[int8]int {
	counts := map[int8]int{}
	for y := range world.SizeY {
		for x := range world.SizeX {
			counts[grid.Trans[y][x]]++
		}
	}
	return counts
}

func themeRegion(counts map[int8]int, id int8) bool {
	count := counts[id]
	return count >= 9 && count <= 100
}

func populatedOutsideRegions(
	grid *world.Grid, populated map[world.Tile]bool, themes map[int8]map[world.Tile]bool,
) []world.Tile {
	remaining := make([]world.Tile, 0, len(populated))
	for tile := range populated {
		id := grid.Trans[tile.Y][tile.X]
		if themes[id] == nil {
			remaining = append(remaining, tile)
		}
	}
	return remaining
}

func filledSquares(cells []world.Tile) [][]world.Tile {
	remaining := make(map[world.Tile]bool, len(cells))
	for _, tile := range cells {
		remaining[tile] = true
	}
	var squares [][]world.Tile
	for len(remaining) > 0 {
		start := firstTile(remaining)
		component := floodCells(start, neighborDeltas, nil, remaining)
		squares = append(squares, tileList(component))
		for tile := range component {
			delete(remaining, tile)
		}
	}
	return squares
}

func tileList(cells map[world.Tile]bool) []world.Tile {
	out := make([]world.Tile, 0, len(cells))
	for tile := range cells {
		out = append(out, tile)
	}
	return out
}

func firstTile(cells map[world.Tile]bool) world.Tile {
	for tile := range cells {
		return tile
	}
	return world.Tile{}
}

func floodCells(
	start world.Tile, deltas [][2]int, grid *world.Grid, allowed map[world.Tile]bool,
) map[world.Tile]bool {
	seen := map[world.Tile]bool{start: true}
	queue := []world.Tile{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range adjacentTiles(cur, deltas, grid) {
			if !claimCell(seen, allowed, next) {
				continue
			}
			queue = append(queue, next)
		}
	}
	return seen
}

func claimCell(seen, allowed map[world.Tile]bool, tile world.Tile) bool {
	if seen[tile] || (allowed != nil && !allowed[tile]) {
		return false
	}
	seen[tile] = true
	return true
}

func adjacentTiles(cur world.Tile, deltas [][2]int, grid *world.Grid) []world.Tile {
	out := make([]world.Tile, 0, len(deltas))
	for _, delta := range deltas {
		next := world.Tile{X: cur.X + delta[0], Y: cur.Y + delta[1]}
		if !world.InDungeonBounds(next.X, next.Y) {
			continue
		}
		if grid != nil && grid.IsTileSolid(next.X, next.Y) {
			continue
		}
		out = append(out, next)
	}
	return out
}
