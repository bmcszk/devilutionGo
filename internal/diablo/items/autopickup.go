package items

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// AutoGold is the autoGoldPickup neighbour collect policy over the live floor.
type AutoGold struct {
	Floor   *gameitems.Registry
	State   *world.State
	Hero    *entities.Player
	Enabled bool
	// NextSeed mints a new inventory stack seed; nil leaves it zero.
	NextSeed func() uint32
}

// Collect takes the gold pile on one neighbour tile when the option is on and there is room.
func (a AutoGold) Collect(tile world.Tile) (kernel.Event, bool) {
	if !a.ready() {
		return kernel.Event{}, false
	}
	index, item, ok := a.goldAt(tile)
	if !ok {
		return kernel.Event{}, false
	}
	inv := inventory.New(a.Hero, inventory.Data{
		MaxGold:  inventory.MaxGoldLimit,
		NextSeed: a.NextSeed,
	})
	if inv.RoomForGold() <= 0 {
		return kernel.Event{}, false
	}
	if !inv.GoldAutoPlace(&item) {
		a.Floor.Put(index, item, tile)

		return kernel.Event{}, false
	}
	a.Floor.Delete(index)
	a.State.ReleaseItem(index, tile)

	return gameitems.PickupEvent(index), true
}

func (a AutoGold) ready() bool {
	return a.Enabled && a.Floor != nil && a.State != nil && a.Hero != nil
}

func (a AutoGold) goldAt(tile world.Tile) (int, entities.Item, bool) {
	cell := a.State.Grid().ItemSlotAt(tile)
	if cell == 0 {
		return 0, entities.Item{}, false
	}
	index := cell - 1
	item, ok := a.Floor.At(index)
	if !ok || !a.Floor.Live(index) || inventory.ItemType(item.Itype) != inventory.ItemTypeGold {
		return 0, entities.Item{}, false
	}

	return index, item, true
}
