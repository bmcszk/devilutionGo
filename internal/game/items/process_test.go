package items_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestProcessItemsLandsADroppedItemOnItsLastFrame pins drop landing timing.
//
//nolint:revive // the frame-by-frame assertion is the acceptance check.
func TestProcessItemsLandsADroppedItemOnItsLastFrame(t *testing.T) {
	// given a floor item dropping with three animation frames
	state := world.NewState()
	floor := items.NewRegistry(state)
	index, ok := floor.Allocate()
	if !ok {
		t.Fatal("Allocate refused")
	}
	tile := world.Tile{X: 10, Y: 10}
	item := entities.Item{AnimFlag: true}
	item.AnimInfo.NumberOfFrames = 3
	item.AnimInfo.TicksPerFrame = 1
	if !state.OccupyItem(index, tile) || !floor.Put(index, item, tile) {
		t.Fatal("place dropping item")
	}

	// when the item pass advances one tick
	floor.ProcessItems()

	// then the first frame has not landed it yet
	got, _ := floor.At(index)
	if got.SelectionRegion != 0 || !got.AnimFlag {
		t.Fatalf("after tick 1 region/anim = %d/%v, want still dropping", got.SelectionRegion, got.AnimFlag)
	}

	// and the second tick lands it on the last frame at the Bottom cell
	floor.ProcessItems()
	got, _ = floor.At(index)
	if got.SelectionRegion != items.SelectionBottom || got.AnimFlag {
		t.Fatalf("after tick 2 region/anim = %d/%v, want Bottom/landed", got.SelectionRegion, got.AnimFlag)
	}
	if got.AnimInfo.CurrentFrame != got.AnimInfo.NumberOfFrames-1 {
		t.Fatalf("landed frame = %d, want the last frame %d", got.AnimInfo.CurrentFrame, got.AnimInfo.NumberOfFrames-1)
	}

	// and the registered kernel verb drives the same pass
	floor2 := items.NewRegistry(state)
	k := kernel.New(nil, nil)
	items.Register(k, floor2)
	k.Submit(kernel.Command{Kind: kernel.KindProcessItems})
	k.Pass(0)
}
