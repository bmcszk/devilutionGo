package items

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// StreamLoot is the RNG stream the loot path draws from: the same ONE vanilla stream
// every other consumer reads. A kill re-anchors it to the dying monster's
// rndItemSeed BEFORE the drop roll (monster.cpp:4013-4015), so this is the stream
// name the monster mechanism's reseed hook targets — and the re-anchor is visible to
// every later consumer, because there is only one generator.
const StreamLoot = kernel.VanillaStream

// Decision is one drop decision's answer: what to place where. It is produced by
// the content pack (Diablo: SpawnItem's treasure decode and SetupAllItems) and
// consumed here, so the generic layer never learns an item is a sword.
type Decision struct {
	// Dropped reports that the monster's drop roll produced an item.
	Dropped bool
	// Item is the constructed entity, position left to the placement scan.
	Item entities.Item
}

// Decide is the content half of a kill's loot: it decides WHETHER this monster
// drops and WHAT. It receives the registry (the content may need this floor's
// state), the monster id and the tile it died on, and it draws from the
// re-anchored stream.
type Decide func(reg *Registry, monsterID int, tile world.Tile, rnd kernel.Rnd) Decision

// Looter is the floor the loot path writes onto: the registry plus a roll source.
// It is the death hook's whole input.
type Looter struct {
	// Registry is the session's floor-item set.
	Registry *Registry
	// Rnd draws the placement's pick from the named loot stream.
	Rnd kernel.Rnd
}

// Loot runs one kill's drop: ask the content for a decision, refuse at the
// MAXITEMS cap, reserve a slot, scan for a tile and write the item. It reports
// the index and tile it wrote, ok=false when nothing was placed — so the caller
// emits an event only for a real change (ADR-018 law 2).
//
// The order is SpawnItem's own (items.cpp:3422-3481): the decision rolls first
// (its draws are spent either way), then the cap, then AllocateItem, then
// GetSuperItemSpace, then the item's fields.
func (l Looter) Loot(decide Decide, monsterID int, tile world.Tile) (int, world.Tile, bool) {
	if decide == nil || l.Registry == nil {
		return 0, world.Tile{}, false
	}

	decision := decide(l.Registry, monsterID, tile, l.Rnd)
	if !decision.Dropped || l.Registry.Full() {
		return 0, world.Tile{}, false
	}

	index, ok := l.Registry.Allocate()
	if !ok {
		return 0, world.Tile{}, false
	}

	placed, ok := Place(l.Registry, l.Rnd, index, tile)
	if !ok {
		// A drop with nowhere to land releases the slot again, so the count
		// never names an item the floor cannot show.
		l.Registry.Delete(index)

		return 0, world.Tile{}, false
	}

	l.Registry.Put(index, decision.Item, placed)

	return index, placed, true
}

// RegisterLoot wires the floor-item registry's kernel events: a KindItemDropped
// event is a REPORT, so nothing is registered to produce or consume it — the
// death hook emits it. The verb a caller drives is KindLoot, which the world
// slice already owns (world.RegisterSessionVerbs).

// DropEvent is the event a placed drop raises: A is the item index, B and C the
// tile it landed on packed as Y*SizeX+X, Roll the seed the stream was re-anchored
// to (the monster's rndItemSeed), so a replay can pin the loot stream.
func DropEvent(index int, tile world.Tile, seed uint32) kernel.Event {
	return kernel.Event{
		Kind: kernel.KindItemDropped,
		A:    int32(index), B: int32(tile.Y*world.SizeX + tile.X),
		Stream: StreamLoot, Roll: seed,
	}
}

// PickupEvent is the event a taken item raises: A is the item index.
func PickupEvent(index int) kernel.Event {
	return kernel.Event{Kind: kernel.KindItemPickedUp, A: int32(index)}
}
