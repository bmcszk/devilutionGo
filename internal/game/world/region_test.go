package world_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestRegionAtReadsTheGridTransparency pins the replacement of the
// `TransAt -> 0` stub: a region written onto the grid is the region the
// predicates read back, so a caller that fills dTransVal (the level load) makes
// the "same room" rule mean something.
func TestRegionAtReadsTheGridTransparency(t *testing.T) {
	// given a grid whose two halves are two rooms
	grid := world.NewGrid()
	paintRooms(grid)

	// when the two halves are read back
	west, east := grid.RegionAt(world.Tile{X: 10, Y: 10}), grid.RegionAt(world.Tile{X: 30, Y: 10})

	// then the two halves answer different regions
	if west != 2 {
		t.Fatalf("region at (10,10) = %d, want 2", west)
	}

	if east != 1 {
		t.Fatalf("region at (30,10) = %d, want 1", east)
	}

	// and two tiles of one room agree, which is the rule the enemy search reads
	if grid.RegionAt(world.Tile{X: 5, Y: 5}) != grid.RegionAt(world.Tile{X: 15, Y: 15}) {
		t.Fatal("two tiles of one room report different regions")
	}
}

// TestRegionAtIsZeroOutsideTheDungeon pins the bounds guard: a tile outside the
// world is not a room, and it answers the same id an ungenerated level does.
func TestRegionAtIsZeroOutsideTheDungeon(t *testing.T) {
	// given an empty grid
	grid := world.NewGrid()

	// when the outside tile and the first dungeon tile are read
	outside, inside := grid.RegionAt(world.Tile{X: -1, Y: 0}), grid.RegionAt(world.Tile{X: 0, Y: 0})

	// then both answer the same single region
	if outside != 0 || inside != 0 {
		t.Fatalf("regions = (%d outside, %d inside), want 0 and 0", outside, inside)
	}
}

// TestLoadLevelCarriesTheTransparencyRegions pins the level load: the layout's
// dTransVal image lands on the grid, in the layout's own x-major order.
func TestLoadLevelCarriesTheTransparencyRegions(t *testing.T) {
	// given a level whose transparency window is two rooms split at x = 8
	layout := &world.LevelLayout{
		Piece: make([]int, world.SizeY*world.SizeX),
		SOL:   make([]byte, 1),
		Trans: twoRoomWindow(8),
	}

	state := world.NewState()

	// when the level loads
	if _, ok := state.LoadLevel(layout, world.Tile{X: 40, Y: 40}, 1, 1); !ok {
		t.Fatal("LoadLevel refused a well-formed layout")
	}

	// then the regions travelled with it
	if got := state.RegionAt(world.Tile{X: 3, Y: 3}); got != 2 {
		t.Fatalf("region at (3,3) = %d, want 2", got)
	}

	if got := state.RegionAt(world.Tile{X: 20, Y: 20}); got != 1 {
		t.Fatalf("region at (20,20) = %d, want 1", got)
	}
}

// paintRooms writes a two-room transparency map onto the grid: everything west of
// x = 20 is room 2, the rest room 1.
func paintRooms(grid *world.Grid) {
	for y := range world.SizeY {
		for x := range world.SizeX {
			grid.SetRegion(world.Tile{X: x, Y: y}, roomAt(x, 20))
		}
	}
}

// twoRoomWindow builds a dTransVal image split at splitX, in the layout's
// x-major order.
func twoRoomWindow(splitX int) []int8 {
	trans := make([]int8, world.SizeY*world.SizeX)

	for x := range world.SizeX {
		for y := range world.SizeY {
			trans[x*world.SizeY+y] = roomAt(x, splitX)
		}
	}

	return trans
}

// roomAt is the region a tile at x belongs to: 2 west of the split, else 1.
func roomAt(x, splitX int) int8 {
	if x < splitX {
		return 2
	}

	return 1
}
