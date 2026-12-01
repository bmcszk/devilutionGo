package items_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// openTiles is a grid surface with every tile free, so the registry's own laws
// are the only thing under test.
type openTiles struct {
	occupied map[world.Tile]int
}

// closedTiles refuses every placement.
type closedTiles struct{}

// ItemSlotAt implements items.Tiles.
func (t *openTiles) ItemSlotAt(tile world.Tile) int { return t.occupied[tile] }

// OccupyItem implements items.Tiles.
func (t *openTiles) OccupyItem(index int, tile world.Tile) bool {
	if _, taken := t.occupied[tile]; taken {
		return false
	}

	t.occupied[tile] = index + 1

	return true
}

// ReleaseItem implements items.Tiles.
func (t *openTiles) ReleaseItem(index int, tile world.Tile) bool {
	if t.occupied[tile] != index+1 {
		return false
	}

	delete(t.occupied, tile)

	return true
}

// CanPlaceItem implements items.Tiles.
func (t *openTiles) CanPlaceItem(tile world.Tile) bool {
	_, taken := t.occupied[tile]

	return !taken
}

// TestRegistryHandsOutSlotsInActiveOrder pins AllocateItem (items.cpp:3090-3100):
// the index comes off the head of the active list, the count advances and the
// slot is cleared.
func TestRegistryHandsOutSlotsInActiveOrder(t *testing.T) {
	// given an empty registry
	reg := items.NewRegistry(newOpenTiles())

	// when three slots are allocated
	indexes := allocateN(t, reg, 3)

	// then the indexes are the identity list's head, in order
	assertIndexes(t, indexes, []int{0, 1, 2})

	// and the count is the allocations
	if reg.Count() != 3 {
		t.Fatalf("Count = %d, want 3", reg.Count())
	}
}

// TestRegistryCapRefusesTheOneHundredTwentyEighthDrop pins the MAXITEMS law
// (items.cpp:3467): the 128th allocation is refused and changes nothing.
func TestRegistryCapRefusesTheOneHundredTwentyEighthDrop(t *testing.T) {
	// given a registry at the cap
	reg := items.NewRegistry(newOpenTiles())
	allocateN(t, reg, items.MaxItems)

	// when one more allocation arrives
	index, ok := reg.Allocate()

	// then it is refused with no state changed
	if ok || index != 0 {
		t.Fatalf("Allocate past the cap = (%d,%t), want (0,false)", index, ok)
	}

	if reg.Count() != items.MaxItems {
		t.Fatalf("Count = %d after the refused allocation, want %d", reg.Count(), items.MaxItems)
	}
}

// TestRegistryDeleteSwapsTheTailIntoTheHole pins DeleteItem (items.cpp:3765-3779):
// the count drops and the tail of the active list swaps into the hole, so the
// freed index is handed out again at the next allocation.
func TestRegistryDeleteSwapsTheTailIntoTheHole(t *testing.T) {
	// given four allocated items
	reg := items.NewRegistry(newOpenTiles())
	allocateN(t, reg, 4)

	// when the second is deleted
	if !reg.Delete(1) {
		t.Fatal("Delete(1) = false, want the live item removed")
	}

	// then the tail index took its place in the active list and the count dropped
	assertSwappedTail(t, reg)

	// and the freed index comes back at the next allocation
	if index, _ := reg.Allocate(); index != 1 {
		t.Fatalf("Allocate after the delete = %d, want the freed index 1", index)
	}

	// and a delete of an index that is not on the floor changes nothing
	if reg.Delete(99) {
		t.Fatal("Delete(99) = true, want false for an index off the floor")
	}
}

// TestRegistryLiveAndAtReportTheFloorState pins the two reads the save producer
// needs: an index is live only while it is on the floor, and At returns the
// slot's item either way.
func TestRegistryLiveAndAtReportTheFloorState(t *testing.T) {
	// given a registry holding one item
	reg := items.NewRegistry(newOpenTiles())
	index, ok := reg.Allocate()
	if !ok {
		t.Fatal("Allocate refused below the cap")
	}

	item := entities.Item{Itype: 1, Seed: 7}

	// when the item is written into the reserved slot
	if !reg.Put(index, item, world.Tile{X: 30, Y: 30}) {
		t.Fatal("Put refused a reserved slot")
	}

	// then the placed index is live and carries the item
	assertPlaced(t, reg, index, item)

	// and an index past the count is addressable but not live
	if reg.Live(1) {
		t.Fatal("Live(1) = true, want false: the second slot carries no item")
	}

	// and Put refuses a slot that was never allocated
	if reg.Put(1, item, world.Tile{X: 31, Y: 30}) {
		t.Fatal("Put(1) = true, want false for a slot that is not live")
	}
}

// assertIndexes pins an allocation sequence.
func assertIndexes(t *testing.T, got, want []int) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("indexes = %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Allocate #%d = %d, want %d (all: %v)", i, got[i], want[i], got)
		}
	}
}

// allocateN allocates count slots and returns their indexes.
func allocateN(t *testing.T, reg *items.Registry, count int) []int {
	t.Helper()

	indexes := make([]int, 0, count)

	for range count {
		index, ok := reg.Allocate()
		if !ok {
			t.Fatalf("Allocate refused below the cap at count %d", reg.Count())
		}

		indexes = append(indexes, index)
	}

	return indexes
}

// assertSwappedTail pins the active list and count after a delete of index 1
// from a four-item registry: the tail index 3 sits in slot 1.
func assertSwappedTail(t *testing.T, reg *items.Registry) {
	t.Helper()

	if active := reg.ActiveIndexes(); active[1] != 3 {
		t.Fatalf("active list = %v, want the tail index 3 swapped into slot 1", active[:4])
	}

	if reg.Count() != 3 {
		t.Fatalf("Count = %d, want 3", reg.Count())
	}
}

// assertPlaced pins one live index and the item it carries.
func assertPlaced(t *testing.T, reg *items.Registry, index int, item entities.Item) {
	t.Helper()

	if !reg.Live(index) {
		t.Fatalf("Live(%d) = false for a placed item", index)
	}

	if got, ok := reg.At(index); !ok || got.Seed != item.Seed {
		t.Fatalf("At(%d) = (%+v,%t), want the placed item", index, got, ok)
	}
}

func (closedTiles) ItemSlotAt(world.Tile) int        { return 0 }
func (closedTiles) OccupyItem(int, world.Tile) bool  { return false }
func (closedTiles) ReleaseItem(int, world.Tile) bool { return false }
func (closedTiles) CanPlaceItem(world.Tile) bool     { return false }

// newOpenTiles is an empty free grid.
func newOpenTiles() *openTiles { return &openTiles{occupied: map[world.Tile]int{}} }

// take marks one tile as occupied by an item that is not this registry's.
func (t *openTiles) take(tile world.Tile) { t.occupied[tile] = 99 }

// takeBlock marks the 3x3 block around a tile as taken.
func (t *openTiles) takeBlock(tile world.Tile) {
	for y := tile.Y - 1; y <= tile.Y+1; y++ {
		for x := tile.X - 1; x <= tile.X+1; x++ {
			t.take(world.Tile{X: x, Y: y})
		}
	}
}
