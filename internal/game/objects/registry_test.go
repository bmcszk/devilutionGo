package objects_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

func TestRegistryRestorePopulatesGridFlagsAndSlots(t *testing.T) {
	// given a state and a loaded object in slot 126
	state := world.NewState()
	reg := objects.NewRegistry(state)
	obj := entities.Object{Otype: 48, Position: enginePoint(42, 72), SelectionRegion: 3, SolidFlag: true}
	loaded := objects.Loaded{Objects: make([]entities.Object, entities.MaxObjects), ActiveIDs: []int8{126}}
	loaded.Objects[126] = obj

	// when the block is restored
	count := reg.Restore(loaded)

	// then the grid resolves the object on its covered cell and carries its flags
	if count != 1 {
		t.Fatalf("restored count = %d, want 1", count)
	}
	state.Grid().Occupancy.Object[71][42] = -127
	id, ok := reg.IDAt(world.Tile{X: 42, Y: 71})
	if !ok || id != 126 {
		t.Fatalf("IDAt covered tile = (%d,%v), want (126,true)", id, ok)
	}
	gridObj := state.Grid().Objects[126]
	if !gridObj.SolidFlag || !gridObj.Interactive {
		t.Fatalf("grid object flags = %+v, want solid and interactive", gridObj)
	}
	if _, ok := reg.IDAt(world.Tile{X: 1, Y: 1}); ok {
		t.Fatal("empty tile resolved an object")
	}
}

func enginePoint(x, y int) engine.Point {
	return engine.Point{X: x, Y: y}
}
