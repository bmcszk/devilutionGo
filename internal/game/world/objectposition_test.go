package world_test

// The dObject resolution gate: a NEGATIVE dObject cell is a tile a large object
// covers, and it resolves to that object exactly like the positive cell does
// (objects.cpp:3660-3675 FindObjectAtPosition with its default
// considerLargeObjects = true; ObjectAtPosition's abs, objects.h:320-323). A
// save's dObject grid carries both signs, so a walkability predicate that only
// understood the positive one panicked the moment a real level installed.

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// coveredTileX and coveredTileY are the tile every case scripts.
const (
	coveredTileX = 5
	coveredTileY = 7
)

// coveredTile is one dObject cell and the object it must resolve to.
type coveredTile struct {
	name          string
	cell          int
	wantObject    string
	wantBreakable bool
}

// coveredTileCases are the four cell kinds dObject carries: empty, an object's
// own tile, the tiles a large object covers (negative), and an id past the
// registry (a save slot no ActiveObjects entry filled).
var coveredTileCases = []coveredTile{ //nolint:decorder // the table is data for the test below
	{name: "no object", cell: 0},
	{name: "own tile", cell: 1, wantObject: "solid"},
	{name: "covered tile", cell: -1, wantObject: "solid"},
	{name: "covered tile of the second object", cell: -2, wantObject: "solid", wantBreakable: true},
	{name: "past the registry", cell: 3},
}

// TestFindObjectAtPositionResolvesCoveredTiles drives the case table.
func TestFindObjectAtPositionResolvesCoveredTiles(t *testing.T) {
	// given the four cell kinds dObject carries
	cases := coveredTileCases

	// when each case's cell is scripted and resolved
	for _, test := range cases {
		// then the case's object (or none) comes back and a solid one blocks
		t.Run(test.name, func(t *testing.T) { assertResolvedCell(t, test) })
	}
}

// TestFindObjectAtPositionRefusesOffTheGrid keeps the upstream InDungeonBounds
// guard: an off-grid query answers nil instead of indexing the arrays.
func TestFindObjectAtPositionRefusesOffTheGrid(t *testing.T) {
	grid := world.NewGrid()
	grid.Objects = []world.WorldObject{{SolidFlag: true}}

	// when every off-grid corner is queried
	for _, tile := range []world.Tile{{X: -1, Y: 0}, {X: 0, Y: -1}, {X: world.SizeX, Y: 0}, {X: 0, Y: world.SizeY}} {
		// then the answer is nil, never an out-of-bounds read
		if object := grid.FindObjectAtPosition(tile.X, tile.Y); object != nil {
			t.Fatalf("FindObjectAtPosition(%v) = %v, want nil", tile, object)
		}
	}
}

// coveredTileGrid is one grid of two objects with the case's cell scripted; the
// occupancy is [y][x] like every grid array, so the tile is (x=5, y=7).
func coveredTileGrid(cell int) *world.Grid {
	grid := world.NewGrid()
	grid.Objects = []world.WorldObject{{SolidFlag: true}, {SolidFlag: true, Breakable: true}}
	grid.Occupancy.Object[coveredTileY][coveredTileX] = cell

	return grid
}

// assertResolvedCell scripts one case's cell, resolves it and checks both the
// object and the walkability predicate that reads it.
func assertResolvedCell(t *testing.T, test coveredTile) {
	t.Helper()

	grid := coveredTileGrid(test.cell)
	object := grid.FindObjectAtPosition(coveredTileX, coveredTileY)

	if test.wantObject == "" {
		if object != nil {
			t.Fatalf("FindObjectAtPosition(%d) = %v, want nil", test.cell, object)
		}

		return
	}

	if object == nil {
		t.Fatalf("FindObjectAtPosition(%d) = nil, want an object", test.cell)
	}

	if object.Breakable != test.wantBreakable {
		t.Fatalf("FindObjectAtPosition(%d) resolved the wrong object", test.cell)
	}

	// and the walkability predicate that reads it refuses the solid object's
	// tile (tile_properties.cpp:31-45)
	if grid.IsTileWalkable(coveredTileX, coveredTileY) {
		t.Fatalf("cell %d holds a solid object but the tile reads walkable", test.cell)
	}
}
