package items_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

type placementCount struct {
	tile   world.Tile
	placed bool
	rolls  int
	bound  int
}

// TestPlacePicksAmongTheFreeBlockCells pins GetItemSpace (items.cpp:550-598):
// when the 3x3 block around the death tile has free cells, ONE GenerateRnd(15)
// picks among them and the item lands there with the tile marked.
func TestPlacePicksAmongTheFreeBlockCells(t *testing.T) {
	// given a registry on a grid whose 3x3 block around (30,30) is free and a
	// roll source whose only draw answers 4
	tiles := newOpenTiles()
	reg := items.NewRegistry(tiles)
	index := allocateOne(t, reg)

	rolls := []int{}
	rnd := func(bound int) int {
		rolls = append(rolls, bound)

		return 4
	}

	// when the item is placed from the death tile
	tile, placed := items.Place(reg, rnd, index, world.Tile{X: 30, Y: 30})

	// then exactly one roll was spent on the pick, on the 15-value domain
	if len(rolls) != 1 || rolls[0] != 15 {
		t.Fatalf("rolls = %v, want one draw on the 15-value domain", rolls)
	}

	// and the item landed on one of the nine block cells, marked in dItem
	if !placed {
		t.Fatal("Place = false, want a tile from the free block")
	}

	assertBlockTile(t, tiles, index, tile)
}

// TestPlaceFallsBackToTheGrowingSquares pins GetSuperItemSpace (items.cpp:3240-3254):
// with the whole 3x3 block taken, GetItemSpace still spends its rnd(15) before
// returning false, then the scan walks k = 2..49 and the FIRST free cell wins.
func TestPlaceFallsBackToTheGrowingSquares(t *testing.T) {
	// given a grid whose 3x3 block around (30,30) is taken
	tiles := newOpenTiles()
	tiles.takeBlock(world.Tile{X: 30, Y: 30})

	reg := items.NewRegistry(tiles)
	index := allocateOne(t, reg)

	// when the item is placed
	got := placeCounting(reg, index, world.Tile{X: 30, Y: 30})

	// then the blocked block spent its one rnd(15) roll and the square scan did not draw
	if got.rolls != 1 || got.bound != 15 {
		t.Fatalf("rolls = %d bound %d, want 1 draw on 15 (items.cpp:571)", got.rolls, got.bound)
	}

	// and the first free cell is k=2's j=-2, i=-2 corner: (28,28)
	want := world.Tile{X: 28, Y: 28}
	if got.tile != want || !got.placed {
		t.Fatalf("Place = (%v,%t), want (%v,true)", got.tile, got.placed, want)
	}

	if got := tiles.ItemSlotAt(want); got != index+1 {
		t.Fatalf("dItem at %v = %d, want %d", want, got, index+1)
	}
}

// TestPlaceWrapsThePickAroundTheFreeCells pins the roll's modulo: with only
// three free cells the walk cycles, so every roll lands in the free middle
// column — upstream's `while (rs > 0)` loop with a nine-cell cycle
// (items.cpp:576-590).
func TestPlaceWrapsThePickAroundTheFreeCells(t *testing.T) {
	// given a block whose only free cells are its middle column, and every roll
	// that wraps past the three free cells
	rolls := []int{2, 5, 8, 11, 14}

	// when each roll places its item
	placed := make([]world.Tile, len(rolls))
	landed := make([]bool, len(rolls))

	for i, roll := range rolls {
		placed[i], landed[i] = placeInMiddleColumnOnly(t, roll)
	}

	// then every one landed in the free middle column
	for i, tile := range placed {
		if !landed[i] || tile.X != 30 {
			t.Fatalf("roll %d landed on (%v,%t), want the free middle column", rolls[i], tile, landed[i])
		}
	}
}

// TestPlaceRefusesAFullFloor pins the exhaustion path: every tile taken means no
// item lands and nothing is marked.
func TestPlaceRefusesAFullFloor(t *testing.T) {
	// given a tiles surface that refuses everything
	reg := items.NewRegistry(closedTiles{})
	index := allocateOne(t, reg)

	// when the item is placed
	tile, placed := items.Place(reg, func(int) int { return 0 }, index, world.Tile{X: 30, Y: 30})

	// then nothing landed
	if placed || tile != (world.Tile{}) {
		t.Fatalf("Place on a closed floor = (%v,%t), want the zero refusal", tile, placed)
	}
}

// TestLootSpendsTheDecisionThenPlacesOrStops pins the SpawnItem order
// (items.cpp:3422-3481): the decision's rolls happen FIRST, then the cap, then
// the allocation and the scan.
func TestLootSpendsTheDecisionThenPlacesOrStops(t *testing.T) {
	// given a looter over an open floor and a decision that reports a drop
	reg := items.NewRegistry(newOpenTiles())
	looter := items.Looter{Registry: reg, Rnd: func(int) int { return 0 }}

	decided := 0
	decide := func(*items.Registry, int, world.Tile, kernel.Rnd) items.Decision {
		decided++

		return items.Decision{Dropped: true, Item: entities.Item{Itype: 3, Seed: 11}}
	}

	// when one kill's loot runs
	index, tile, ok := looter.Loot(decide, 5, world.Tile{X: 40, Y: 40})

	// then the decision ran exactly once and the item landed
	if decided != 1 || !ok {
		t.Fatalf("decided=%d ok=%t, want one decision that placed", decided, ok)
	}

	assertLootPlaced(t, reg, index, tile)
}

// TestLootDropsNothingWhenTheDecisionSaysSo pins the no-drop half: no roll for a
// placement, no slot spent, no event.
func TestLootDropsNothingWhenTheDecisionSaysSo(t *testing.T) {
	// given a looter and a decision that reports no drop
	reg := items.NewRegistry(newOpenTiles())
	looter := items.Looter{Registry: reg, Rnd: func(int) int { return 0 }}
	decide := func(*items.Registry, int, world.Tile, kernel.Rnd) items.Decision {
		return items.Decision{Dropped: false}
	}

	// when the loot runs
	_, _, ok := looter.Loot(decide, 5, world.Tile{X: 40, Y: 40})

	// then nothing was placed and no slot was consumed
	if ok || reg.Count() != 0 {
		t.Fatalf("Loot = (%t, count %d), want no drop and an empty floor", ok, reg.Count())
	}
}

// TestLootRefusesAtTheCapBeforePlacing pins the MAXITEMS guard's position: a
// decision that says "drop" still cannot place a 128th item (items.cpp:3467).
func TestLootRefusesAtTheCapBeforePlacing(t *testing.T) {
	// given a floor already at the cap
	reg := items.NewRegistry(newOpenTiles())
	allocateN(t, reg, items.MaxItems)

	looter := items.Looter{Registry: reg, Rnd: func(int) int { return 0 }}
	decide := alwaysDrop

	// when the loot runs
	_, _, ok := looter.Loot(decide, 5, world.Tile{X: 40, Y: 40})

	// then nothing landed and the count is unchanged
	if ok || reg.Count() != items.MaxItems {
		t.Fatalf("Loot at the cap = (%t, count %d), want no drop at %d", ok, reg.Count(), items.MaxItems)
	}
}

// alwaysDrop is a decision that reports one item every time.
func alwaysDrop(*items.Registry, int, world.Tile, kernel.Rnd) items.Decision {
	return items.Decision{Dropped: true, Item: entities.Item{Itype: 3, Seed: 11}}
}

// allocateOne allocates one slot and fails the test when the cap refuses it.
func allocateOne(t *testing.T, reg *items.Registry) int {
	t.Helper()

	index, ok := reg.Allocate()
	if !ok {
		t.Fatalf("Allocate refused below the cap at count %d", reg.Count())
	}

	return index
}

// assertBlockTile pins the 3x3 placement of one item.
func assertBlockTile(t *testing.T, tiles *openTiles, index int, tile world.Tile) {
	t.Helper()

	if tile.X < 29 || tile.X > 31 || tile.Y < 29 || tile.Y > 31 {
		t.Fatalf("tile = %v, want one of the 3x3 cells around (30,30)", tile)
	}

	if got := tiles.ItemSlotAt(tile); got != index+1 {
		t.Fatalf("dItem at %v = %d, want %d (index+1)", tile, got, index+1)
	}
}

// placeCounting places one item through a roll source that counts its draws.
func placeCounting(reg *items.Registry, index int, tile world.Tile) placementCount {
	out := placementCount{}
	rnd := func(v int) int {
		out.rolls++
		out.bound = v

		return 0
	}

	out.tile, out.placed = items.Place(reg, rnd, index, tile)

	return out
}

// placeInMiddleColumnOnly places one item when only the block's middle column is
// free, answering the tile and whether it landed.
func placeInMiddleColumnOnly(t *testing.T, roll int) (world.Tile, bool) {
	t.Helper()

	tiles := newOpenTiles()
	tiles.takeBlock(world.Tile{X: 30, Y: 30})

	for y := 29; y <= 31; y++ {
		delete(tiles.occupied, world.Tile{X: 30, Y: y})
	}

	reg := items.NewRegistry(tiles)
	index := allocateOne(t, reg)

	return items.Place(reg, func(int) int { return roll }, index, world.Tile{X: 30, Y: 30})
}

// assertLootPlaced pins the item and tile one Loot call wrote.
func assertLootPlaced(t *testing.T, reg *items.Registry, index int, tile world.Tile) {
	t.Helper()

	if item, live := reg.At(index); !live || item.Seed != 11 {
		t.Fatalf("placed item = (%+v,%t), want seed 11", item, live)
	}

	if !reg.Live(index) || reg.Count() != 1 {
		t.Fatalf("index live=%t count=%d, want (true,1)", reg.Live(index), reg.Count())
	}

	if tile.X < 39 || tile.X > 41 || tile.Y < 39 || tile.Y > 41 {
		t.Fatalf("tile = %v, want one of the 3x3 cells around (40,40)", tile)
	}
}
