// Package items is the generic ARPG floor-item mechanism (ADR-022): the item
// registry on the session, the tile scan a drop is placed with, and the two
// kernel events the death flow raises.
//
// The generic MEAT:
//
//   - registry.go: the fixed item array, upstream's ActiveItems/AvailableItems
//     ping-pong lists, the MAXITEMS cap and the tile occupancy the save format
//     reads (dItem);
//   - place.go: GetSuperItemSpace/GetItemSpace — the free-tile scan a drop is
//     placed with, including the 3x3 random pick;
//   - drop.go: the Loot seam's generic half, which asks the content pack for a
//     decision and hands the placement back here.
//
// What is NOT here: any game's item DATA or generation. A content pack supplies
// the decision (which item, with what stats) through Options.Decide; how an item
// is rolled from a treasure class is the content's business.
//
// Layer law (binding): internal/game never imports internal/diablo. The drop
// decision reaches the simulation through the injected Decide seam only.
package items

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// itemTypeNone is ItemType::None (tables/itemdat.h:305): the empty-slot marker a
// Go zero value cannot express (items.h:194 default-constructs Item with it).
const itemTypeNone int8 = -1

// MaxItems is MAXITEMS (Source/items.h:26): the floor's fixed item array size.
// It is the save format's own bound, so it is a constant here rather than an
// injected budget: the dropped-items block writes exactly this many index slots
// (loadsave.cpp:1838-1852).
const MaxItems = 127

// LoadedFloor is one save's floor half: the items as the dropped-items block
// carries them, in that block's record order, and the tile each one lies on.
// The tile comes from the save's dItem grid, so the two cannot disagree.
type LoadedFloor struct {
	// Items are the decoded item entities, in SaveDroppedItems order
	// (loadsave.cpp:1846-1851).
	Items []entities.Item
	// Tiles[i] is where Items[i] lies.
	Tiles []world.Tile
}

// Tiles is the grid surface the registry reads and writes item occupancy
// through. internal/game/world.State implements it, so the registry owns no
// grid array of its own (the same shape the monster registry uses).
type Tiles interface {
	// ItemSlotAt reports the tile's dItem cell: 0 for a free tile, else the
	// item index + 1.
	ItemSlotAt(tile world.Tile) int
	// OccupyItem writes the tile's dItem cell as index+1 and reports false
	// when the tile cannot host an item.
	OccupyItem(index int, tile world.Tile) bool
	// ReleaseItem clears the tile's dItem cell when it still holds index+1.
	ReleaseItem(index int, tile world.Tile) bool
	// CanPlaceItem reports every tile rule ItemSpaceOk tests
	// (items.cpp:3061-3086): in bounds, not solid, no item, no monster, no
	// player and no blocking object.
	CanPlaceItem(tile world.Tile) bool
}

// Registry is the live floor-item set: the game's item array plus upstream's two
// index lists. Slots are handed out from the active list in order, so an index
// is stable for the life of the session and the dropped-items block is
// reproducible from a replay.
//
// Deviation, recorded: upstream's AllocateItem takes the next id from
// ActiveItems[ActiveItemCount] and DeleteItem swaps the tail into the hole
// (items.cpp:3090-3100, :3765-3779). The list is reproduced here because the
// save writes its records in that order (loadsave.cpp:1846-1851), but the swap
// happens on the LIST, never on the item array: a live item's index is stable,
// so nothing that points at an item has to be renumbered (the same deviation the
// monster registry records for its ping-pong slot list). AvailableItems is NOT
// reproduced: upstream 1.3+ never maintains it at runtime — the save writer
// synthesises both tables from the count (loadsave.cpp:1837-1841).
type Registry struct {
	tiles Tiles
	items [MaxItems]entities.Item
	// active is ActiveItems: the save's record order (SaveDroppedItems walks it,
	// loadsave.cpp:1846-1851).
	active [MaxItems]int
	// activeCount is ActiveItemCount.
	activeCount int
}

// NewRegistry builds an empty registry over the grid the occupancy is written
// through: every slot starts empty and the two index lists start in identity
// order, exactly as InitItems leaves them (items.cpp:2448-2450).
func NewRegistry(tiles Tiles) *Registry {
	r := &Registry{tiles: tiles}
	for i := range MaxItems {
		r.active[i] = i
	}

	r.clearAll()

	return r
}

// Count is ActiveItemCount: how many items lie on the floor.
func (r *Registry) Count() int { return r.activeCount }

// ActiveIndexes returns the ActiveItems list as upstream holds it, which is the
// order SaveDroppedItems writes the item records in (loadsave.cpp:1846-1851).
func (r *Registry) ActiveIndexes() []int { return append([]int(nil), r.active[:]...) }

// At returns the item at an array index, ok=false outside the array. An index
// past the active count is not "on the floor" even though its slot is
// addressable; use Live for that question.
func (r *Registry) At(index int) (entities.Item, bool) {
	if index < 0 || index >= MaxItems {
		return entities.Item{}, false
	}

	return r.items[index], true
}

// Live reports whether an array index is one of the active (on-floor) items.
func (r *Registry) Live(index int) bool {
	for i := range r.activeCount {
		if r.active[i] == index {
			return true
		}
	}

	return false
}

// Full reports MaxItems reached: SpawnItem refuses the next drop
// (items.cpp:3467 `if (ActiveItemCount >= MAXITEMS) return;`).
func (r *Registry) Full() bool { return r.activeCount >= MaxItems }

// Allocate reserves the next floor slot (AllocateItem, items.cpp:3090-3100):
// the index comes off the head of the active list, the count advances and the
// slot is cleared. ok=false at the MAXITEMS cap, with no state changed.
func (r *Registry) Allocate() (int, bool) {
	if r.Full() {
		return 0, false
	}

	index := r.active[r.activeCount]
	r.activeCount++
	r.items[index] = entities.Item{Itype: itemTypeNone}

	return index, true
}

// Put writes an item into a RESERVED slot: the placement half of SpawnItem,
// where AllocateItem runs first and GetSuperItemSpace then picks the tile
// (items.cpp:3467-3471). ok=false for an index that is not reserved.
func (r *Registry) Put(index int, item entities.Item, tile world.Tile) bool {
	if !r.Live(index) {
		return false
	}

	item.Position.X, item.Position.Y = tile.X, tile.Y
	r.items[index] = item

	return true
}

// Delete removes an item from the floor (DeleteItem, items.cpp:3765-3779): the
// count drops, the tail of the active list swaps into the hole so the next
// allocation stays a head read, and the index returns to the available list.
// It reports false for an index that is not on the floor.
func (r *Registry) Delete(index int) bool {
	position := r.activePosition(index)
	if position < 0 {
		return false
	}

	r.activeCount--
	if position < r.activeCount {
		r.active[position], r.active[r.activeCount] = r.active[r.activeCount], r.active[position]
	}

	r.items[index] = entities.Item{Itype: itemTypeNone}

	return true
}

// Restore replaces the floor with the items a decoded save carries and reports
// how many it wrote. It is the loaded sibling of Allocate+Put and it consumes no
// RNG draw.
//
// The slot index is the item's position in the block, which is upstream's own
// reading: LoadDroppedItems walks the record list and hands each record the next
// AllocateItem id (loadsave.cpp:1838-1852), so record order IS index order — the
// same invariant SaveDroppedItems writes. dItem's cell is re-derived from the
// record's own position rather than trusted from the grid, because the grid
// enters the save at the same value (loadsave.cpp:1858-1866).
func (r *Registry) Restore(floor LoadedFloor) int {
	r.clearAll()

	for i := range MaxItems {
		r.active[i] = i
	}

	written := 0

	for index, item := range floor.Items {
		if index >= MaxItems {
			break
		}

		r.items[index] = item

		if index < len(floor.Tiles) {
			r.tiles.OccupyItem(index, floor.Tiles[index])
		}

		written++
	}

	r.activeCount = written

	return written
}

// clearAll empties every slot and every tile's occupancy — the InitItems half
// that the level load owns (items.cpp:2436-2452).
func (r *Registry) clearAll() {
	for i := range MaxItems {
		r.items[i] = entities.Item{Itype: itemTypeNone}
	}

	r.activeCount = 0
}

// activePosition is the active-list offset of an item index, -1 when the index
// is not on the floor.
func (r *Registry) activePosition(index int) int {
	for i := range r.activeCount {
		if r.active[i] == index {
			return i
		}
	}

	return -1
}
