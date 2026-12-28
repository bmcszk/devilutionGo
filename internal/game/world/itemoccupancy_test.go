package world_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

func TestItemBlockingObjectUsesSouthOffset(t *testing.T) {
	// given an interactive object on the south displacement (+1,+1)
	grid := itemBlockGrid(world.Tile{X: 11, Y: 11})
	tile := world.Tile{X: 10, Y: 10}

	// when placing is tested
	ok := grid.CanPlaceItem(tile)

	// then the tile is not placeable
	if ok {
		t.Fatal("south interactive object did not block the tile")
	}
}

func TestItemBlockingObjectUsesDiagonalPair(t *testing.T) {
	// given interactive objects on the exact south-east and south-west cells
	grid := world.NewGrid()
	grid.Objects = []world.WorldObject{{Interactive: true}, {Interactive: true}}
	grid.Occupancy.Object[10][11] = 1
	grid.Occupancy.Object[11][10] = 2
	tile := world.Tile{X: 10, Y: 10}

	// when placing is tested
	ok := grid.CanPlaceItem(tile)

	// then the flanked tile is not placeable
	if ok {
		t.Fatal("two interactive diagonal objects did not block the tile")
	}
}

func itemBlockGrid(cell world.Tile) *world.Grid {
	grid := world.NewGrid()
	grid.Objects = []world.WorldObject{{Interactive: true}, {Interactive: true}}
	if cell != (world.Tile{}) {
		grid.Occupancy.Object[cell.Y][cell.X] = 1
	}
	return grid
}
