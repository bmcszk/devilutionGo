package inputbridge_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

type operateTestRig struct {
	op      *inputbridge.ObjectOperator
	objects *objects.Registry
	floor   *gameitems.Registry
	streams *kernel.Streams
	state   *world.State
	corpus  diabloitems.Corpus
}

func TestObjectOperatorSarcophagusResetsSeedAndMarksOpened(t *testing.T) {
	// given a sarcophagus with no loot or skeleton
	obj := entities.Object{
		Otype: 48, Position: enginePoint(10, 10), SelectionRegion: 3,
		SolidFlag: true, RndSeed: 1234, Var1: 3,
	}
	rig := newOperateRig(t, obj)

	// when it operates
	rig.op.OperateObject(0, rig.streams)

	// then its state is the operated one and the stream is anchored at its RndSeed
	got, _ := rig.objects.At(0)
	if got.SelectionRegion != 0 || got.AnimFlag != 1 || got.AnimDelay != 3 {
		t.Fatalf("operated sarcophagus = %+v, want selection 0 animflag 1 delay 3", *got)
	}
	if rig.state.Grid().Objects[0].Interactive {
		t.Fatal("operated object still reads interactive on the grid")
	}
	if state, _ := rig.streams.State(kernel.VanillaStream); state != 1234 {
		t.Fatalf("vanilla state = %d, want object RndSeed 1234", state)
	}
}

func TestObjectOperatorChestDropsUsefulItem(t *testing.T) {
	// given a chest with one useful-item slot
	obj := entities.Object{
		Otype:           5,
		Position:        enginePoint(10, 10),
		SelectionRegion: 1,
		SolidFlag:       true,
		RndSeed:         4321,
		Var1:            1,
		Var2:            0,
	}
	rig := newOperateRig(t, obj)

	// when it operates
	rig.op.OperateObject(0, rig.streams)

	// then an item landed in the block
	if rig.floor.Count() != 1 {
		t.Fatalf("floor count = %d, want 1 dropped useful item", rig.floor.Count())
	}
	index := rig.floor.ActiveIndexes()[0]
	item, _ := rig.floor.At(index)
	if absIntProbe(item.Position.X-10) > 1 || absIntProbe(item.Position.Y-10) > 1 {
		t.Fatalf("useful item position = (%d,%d), want in the chest block", item.Position.X, item.Position.Y)
	}
}

func TestObjectOperatorSarcophagusActivatesSkeletonOnNeighbour(t *testing.T) {
	// given a sarcophagus that raises monster 0 and a solid sarcophagus tile
	obj := entities.Object{
		Otype:           48,
		Position:        enginePoint(10, 10),
		SelectionRegion: 3,
		SolidFlag:       true,
		RndSeed:         777,
		Var1:            9,
		Var2:            0,
	}
	rig := newOperateRig(t, obj)
	types := gamemonsters.NewTypeTable([]gamemonsters.Type{{
		ID: "MT_SKEL", Name: "skel", Level: 1, MinHP: 1, MaxHP: 1,
		Animation: gamemonsters.Animation{Frames: [6]int8{1, 1, 1, 1, 1, 1}, Rate: [6]int8{1, 1, 1, 1, 1, 1}},
	}})
	monsters := gamemonsters.NewRegistry(
		types,
		rig.state,
		gamemonsters.Options{
			Capacity:       2,
			HitPointsShift: 6,
			RollHP:         func(gamemonsters.Type, kernel.Rnd) int { return 1 << 6 },
		},
	)
	origin := enginePoint(0, 0)
	monsters.Restore([]entities.Monster{{
		LevelType: 0, HitPoints: 1 << 6,
		Position: entities.ActorPosition{Tile: origin, Future: origin, Old: origin},
	}}, nil)
	op := inputbridge.NewObjectOperator(inputbridge.ObjectOperateConfig{
		Objects: rig.objects, State: rig.state, Floor: rig.floor, Streams: rig.streams,
		Monsters: monsters, AIWorld: coreai.StateWorld{State: rig.state}, Level: func() int { return 1 },
	})

	// when it operates
	op.OperateObject(0, rig.streams)

	// then monster 0 stands on a free neighbour in the special stand stance
	monster, _ := monsters.At(0)
	tile := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}
	if tile == (world.Tile{X: 10, Y: 10}) || absIntProbe(tile.X-10) > 1 || absIntProbe(tile.Y-10) > 1 {
		t.Fatalf("skeleton spawn tile = %v, want a neighbour of (10,10)", tile)
	}
	if monster.Mode != coreai.ModeSpecialStand {
		t.Fatalf("skeleton mode = %d, want SpecialStand", monster.Mode)
	}
}

func enginePoint(x, y int) engine.Point { return engine.Point{X: x, Y: y} }

func absIntProbe(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func newOperateRig(t *testing.T, obj entities.Object) operateTestRig {
	t.Helper()
	state := world.NewState()
	reg := objects.NewRegistry(state)
	loaded := objects.Loaded{Objects: make([]entities.Object, entities.MaxObjects), ActiveIDs: []int8{0}}
	loaded.Objects[0] = obj
	reg.Restore(loaded)
	state.Grid().Occupancy.Object[obj.Position.Y][obj.Position.X] = 1
	floor := gameitems.NewRegistry(state)
	streams := kernel.NewStreams(99)
	corpus := diabloitems.Corpus{Pool: diabloitems.Pool{Items: []itemdat.ItemData{
		{ID: "IDI_GOLD", Name: "Gold", ItemType: "Gold", MiscID: "NONE", MinArmor: 0, MaxArmor: 0, Durability: 0},
		{ID: "IDI_MANA", Name: "Mana", ItemType: "Misc", MiscID: "NONE", MinArmor: 0, MaxArmor: 0, Durability: 0},
		{ID: "IDI_HEAL", Name: "Heal", ItemType: "Misc", MiscID: "NONE", MinArmor: 0, MaxArmor: 0, Durability: 0},
	}}}
	cfg := inputbridge.ObjectOperateConfig{
		Objects: reg, State: state, Floor: floor, Streams: streams, Corpus: corpus,
		Env: diabloitems.DropEnv{Spawn: true}, Level: func() int { return 1 },
	}
	return operateTestRig{
		op: inputbridge.NewObjectOperator(cfg), objects: reg, floor: floor,
		streams: streams, state: state, corpus: corpus,
	}
}
