package world_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestGridPlayerOccupancyMarksTheHeroTile pins the dPlayer mirror (gendung.h):
// the grid stores the hero's tile as id + 1, so the placement rules read one
// occupancy map instead of keeping a second copy of the hero position.
func TestGridPlayerOccupancyMarksTheHeroTile(t *testing.T) {
	// given a fresh session
	state := world.NewState()

	// when a level loads and drops the hero on its entry tile
	if _, ok := state.LoadLevel(openLayout(), spawnTile, cathLevel, cathType); !ok {
		t.Fatalf("LoadLevel on the open layout failed, want the hero at %v", spawnTile)
	}

	// then the hero's tile carries the player id and nothing else does
	assertPlayerCells(t, state.Grid(), spawnTile)
}

// TestGridPlayerOccupancyFollowsAStep pins that the mirror moves with the hero:
// a stale dPlayer cell would block a tile nobody stands on any more.
func TestGridPlayerOccupancyFollowsAStep(t *testing.T) {
	// given a hero standing on a loaded level
	state := world.NewState()

	if _, ok := state.LoadLevel(openLayout(), spawnTile, cathLevel, cathType); !ok {
		t.Fatalf("LoadLevel on the open layout failed, want the hero at %v", spawnTile)
	}

	// when the hero steps one tile west
	if !state.StepTo(world.Tile{X: spawnTile.X - 1, Y: spawnTile.Y + 1}) {
		t.Fatal("StepTo west failed, want a walk on the open layout")
	}

	// then the mirror moved with the hero and the old tile is free again
	assertPlayerCells(t, state.Grid(), state.Hero())
}

// TestCanPlaceMonsterReadsThePlayerOccupancy pins that the placement rule's
// "no player" clause (monster.cpp:285, dPlayer == 0) reads the grid's own
// dPlayer cell rather than a second hero field.
func TestCanPlaceMonsterReadsThePlayerOccupancy(t *testing.T) {
	// given a hero standing on a loaded level
	state := world.NewState()

	if _, ok := state.LoadLevel(openLayout(), spawnTile, cathLevel, cathType); !ok {
		t.Fatalf("LoadLevel on the open layout failed, want the hero at %v", spawnTile)
	}

	// when placement is asked on the hero's own tile and on a free neighbour
	onHero := state.CanPlaceMonster(state.Hero())
	neighbour := world.Tile{X: state.Hero().X + 3, Y: state.Hero().Y}
	onFree := state.CanPlaceMonster(neighbour)

	// then only the hero's tile is refused
	if onHero {
		t.Fatalf("CanPlaceMonster(%v) = true on the hero's own tile, want false", state.Hero())
	}

	if !onFree {
		t.Fatalf("CanPlaceMonster(%v) = false on a free tile, want true", neighbour)
	}
}

// assertPlayerCells asserts tile is the only cell the grid's dPlayer map marks.
func assertPlayerCells(t *testing.T, grid *world.Grid, tile world.Tile) {
	t.Helper()

	for y := range world.SizeY {
		for x := range world.SizeX {
			if got, want := grid.Occupancy.Player[y][x], wantPlayerCell(x, y, tile); got != want {
				t.Fatalf("Occupancy.Player[%d][%d] = %d, want %d (hero at %v)", y, x, got, want, tile)
			}
		}
	}
}

// wantPlayerCell is the dPlayer cell value a tile should hold: the player id + 1
// on the hero's tile, 0 everywhere else.
func wantPlayerCell(x, y int, tile world.Tile) int32 {
	if x == tile.X && y == tile.Y {
		return 1
	}

	return 0
}
