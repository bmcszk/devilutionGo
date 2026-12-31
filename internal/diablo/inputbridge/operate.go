package inputbridge

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	monsterai "github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	objSarc    int8 = 48
	objL5Sarc  int8 = 108
	objChest1  int8 = 5
	objChest2  int8 = 6
	objChest3  int8 = 7
	objTChest1 int8 = 68
	objTChest2 int8 = 69
	objTChest3 int8 = 70
)

// ObjectOperateConfig binds the object operation to its content surfaces.
type ObjectOperateConfig struct {
	Objects  *objects.Registry
	State    *world.State
	Floor    *gameitems.Registry
	Streams  *kernel.Streams
	Monsters *gamemonsters.Registry
	AIWorld  coreai.World
	Corpus   diabloitems.Corpus
	Env      diabloitems.DropEnv
	Level    func() int
	Hero     itemgen.HeroStats
}

// ObjectOperator implements the operate destination's object content half.
type ObjectOperator struct {
	cfg ObjectOperateConfig
}

// NewObjectOperator builds the operate view over one session.
func NewObjectOperator(cfg ObjectOperateConfig) *ObjectOperator {
	return &ObjectOperator{cfg: cfg}
}

// FindObject resolves the object on a cursor tile.
func (o *ObjectOperator) FindObject(tile world.Tile) (int, bool) {
	return o.cfg.Objects.IDAt(tile)
}

// ObjectPosition returns the object's own tile.
func (o *ObjectOperator) ObjectPosition(id int) (world.Tile, bool) {
	obj, ok := o.cfg.Objects.At(id)
	if !ok {
		return world.Tile{}, false
	}
	return world.Tile{X: obj.Position.X, Y: obj.Position.Y}, true
}

// ObjectSolid reports the object's solid flag.
func (o *ObjectOperator) ObjectSolid(id int) bool {
	obj, ok := o.cfg.Objects.At(id)
	return ok && obj.SolidFlag
}

// ObjectDoor reports the object's door flag.
func (o *ObjectOperator) ObjectDoor(id int) bool {
	obj, ok := o.cfg.Objects.At(id)
	return ok && obj.DoorFlag
}

// ObjectBreakable reports an intact breakable object.
func (o *ObjectOperator) ObjectBreakable(id int) bool {
	obj, ok := o.cfg.Objects.At(id)
	return ok && obj.Break == 1
}

// AdjacentToObject reports adjacency for operating a large object from the north-east side.
func (o *ObjectOperator) AdjacentToObject(hero world.Tile, id int) bool {
	obj, ok := o.cfg.Objects.At(id)
	if !ok {
		return false
	}
	x := absInt(hero.X - obj.Position.X)
	y := absInt(hero.Y - obj.Position.Y)
	if y > 1 && obj.Position.Y >= 1 {
		ne := world.Tile{X: obj.Position.X, Y: obj.Position.Y - 1}
		if other, found := o.cfg.Objects.IDAt(ne); found && other == id {
			y = absInt(hero.Y - obj.Position.Y + 1)
		}
	}
	return x <= 1 && y <= 1
}

// OperateObject dispatches one object's operate row.
func (o *ObjectOperator) OperateObject(id int, streams *kernel.Streams) []kernel.Event {
	obj, ok := o.cfg.Objects.At(id)
	if !ok || obj.SelectionRegion == 0 {
		return nil
	}
	tile := world.Tile{X: obj.Position.X, Y: obj.Position.Y}
	switch obj.Otype {
	case objSarc, objL5Sarc:
		o.operateSarcophagus(obj, tile, streams)
	case objChest1, objChest2, objChest3, objTChest1, objTChest2, objTChest3:
		o.operateChest(obj, tile, streams)
	default:
		return nil
	}
	return nil
}

func (o *ObjectOperator) operateSarcophagus(obj *entities.Object, tile world.Tile, streams *kernel.Streams) {
	obj.SelectionRegion = 0
	obj.AnimFlag = 1
	obj.AnimDelay = 3
	o.cfg.Objects.MarkNonInteractive(o.idOf(obj))
	reseed(streams, obj.RndSeed)
	if obj.Var1 <= 2 {
		o.createRndItem(streams, tile)
	}
	if obj.Var1 >= 8 && obj.Var2 >= 0 {
		o.activateSkeleton(streams, obj.Var2, tile)
	}
}

func (o *ObjectOperator) operateChest(obj *entities.Object, tile world.Tile, streams *kernel.Streams) {
	obj.SelectionRegion = 0
	obj.AnimFrame += 2
	o.cfg.Objects.MarkNonInteractive(o.idOf(obj))
	reseed(streams, obj.RndSeed)
	for range obj.Var1 {
		if obj.Var2 != 0 {
			o.createRndItem(streams, tile)
		} else {
			o.createRndUseful(streams, tile)
		}
	}
}

func (o *ObjectOperator) idOf(obj *entities.Object) int {
	for i := range entities.MaxObjects {
		if candidate, ok := o.cfg.Objects.At(i); ok && candidate == obj {
			return i
		}
	}
	return -1
}

func (o *ObjectOperator) createRndItem(streams *kernel.Streams, tile world.Tile) {
	o.createRndItemSelected(streams, tile)
}

func (o *ObjectOperator) createRndItemSelected(streams *kernel.Streams, tile world.Tile) {
	rnd := kernel.StreamRnd(streams, kernel.VanillaStream)
	next := kernel.StreamNext(streams, kernel.VanillaStream)
	rnd32 := func(bound int32) int32 { return int32(rnd(int(bound))) }
	env := itemgen.DropEnv{
		Hellfire: o.cfg.Env.Hellfire, Spawn: o.cfg.Env.Spawn,
		Multiplayer: o.cfg.Env.Multiplayer, UseMPQuests: o.cfg.Env.UseMPQuests,
		TestBard: o.cfg.Env.TestBard,
	}
	level := o.level()
	pool := o.cfg.Corpus.Pool
	idx, err := itemgen.RndAllItems(pool.Items, level, env, rnd32)
	if err != nil || idx == itemgen.ItemNone || o.cfg.Floor.Full() {
		return
	}
	index, placed, ok := o.allocateAt(rnd, tile)
	if !ok {
		return
	}
	seed := uint32(next.AdvanceRndSeed())
	reseed(streams, seed)
	req := itemgen.SetupRequest{
		ItemIndex: idx, Seed: seed, Level: 2 * level, Uper: 1, OnlyGood: false,
		Spells: pool.Spells,
		Env:    itemgen.SpellEnv{Hellfire: o.cfg.Env.Hellfire, Spawn: o.cfg.Env.Spawn, Multiplayer: o.cfg.Env.Multiplayer},
		Hero:   o.cfg.Hero, CurrLevel: level, HellDungeon: o.cfg.Env.HellDungeon,
	}
	discard := func(count int) {
		for range count {
			next()
		}
	}
	setup, err := itemgen.SetupAllItems(pool.Items, pool.Uniques, pool.Prefixes, pool.Suffixes, req, rnd32, discard)
	if err != nil {
		o.cfg.Floor.Delete(index)
		return
	}
	item, err := diabloitems.Build(pool.Items, itemgen.MonsterItem{
		Dropped: true,
		Plan:    itemgen.DropPlan{ItemIndex: idx, OnlyGood: false, Uper: 1, Level: 2 * level},
		Setup:   setup,
	}, seed)
	if err != nil {
		o.cfg.Floor.Delete(index)
		return
	}
	o.cfg.Floor.Put(index, item, placed)
}

func (o *ObjectOperator) allocateAt(rnd kernel.Rnd, tile world.Tile) (int, world.Tile, bool) {
	index, ok := o.cfg.Floor.Allocate()
	if !ok {
		return 0, world.Tile{}, false
	}
	placed, ok := gameitems.Place(o.cfg.Floor, rnd, index, tile)
	if !ok {
		o.cfg.Floor.Delete(index)
		return 0, world.Tile{}, false
	}
	return index, placed, true
}

func (o *ObjectOperator) createRndUseful(streams *kernel.Streams, tile world.Tile) {
	rnd := kernel.StreamRnd(streams, kernel.VanillaStream)
	next := kernel.StreamNext(streams, kernel.VanillaStream)
	rnd32 := func(bound int32) int32 { return int32(rnd(int(bound))) }
	level := o.level()
	if o.cfg.Floor.Full() {
		return
	}
	index, placed, ok := o.allocateAt(rnd, tile)
	if !ok {
		return
	}
	seed := uint32(next.AdvanceRndSeed())
	reseed(streams, seed)
	plan, err := itemgen.SetupAllUseful(itemgen.UsefulRequest{Seed: seed, Level: level}, rnd32)
	if err != nil {
		o.cfg.Floor.Delete(index)
		return
	}
	item, ok := o.usefulImage(plan, seed, level, rnd32)
	if !ok {
		o.cfg.Floor.Delete(index)
		return
	}
	o.cfg.Floor.Put(index, item, placed)
}

func (o *ObjectOperator) usefulImage(
	plan itemgen.UsefulPlan, seed uint32, level int, rnd func(int32) int32,
) (entities.Item, bool) {
	pool := o.cfg.Corpus.Pool
	idx := itemIndexByID(pool.Items, plan.Item)
	if idx < 0 {
		return entities.Item{}, false
	}
	attrs, err := itemgen.GetItemAttrs(pool.Items[idx], itemgen.DifficultyNormal, level, false, rnd)
	if err != nil {
		return entities.Item{}, false
	}
	return entities.Item{
		Name: fixedName(attrs.Name), Seed: seed, CreateInfo: uint16(plan.CreateInfo), IDidx: int16(idx),
	}, true
}

func itemIndexByID(items []itemdat.ItemData, id string) int {
	for i := range items {
		if items[i].ID == id {
			return i
		}
	}
	return -1
}

func (o *ObjectOperator) activateSkeleton(streams *kernel.Streams, monsterID int, pos world.Tile) {
	monster, ok := o.cfg.Monsters.At(monsterID)
	if !ok {
		return
	}
	if o.tileAvailable(pos) {
		o.activateSpawn(monsterID, monster, pos, 1)
		return
	}
	dirs := [8]int8{4, 5, 6, 3, 7, 2, 1, 0}
	okDirs := make([]int8, 0, 8)
	for _, d := range dirs {
		dx, dy := coreai.DirectionDelta(d)
		t := world.Tile{X: pos.X + dx, Y: pos.Y + dy}
		if o.tileAvailable(t) {
			okDirs = append(okDirs, d)
		}
	}
	if len(okDirs) == 0 {
		return
	}
	rnd := kernel.StreamRnd(streams, kernel.VanillaStream)
	chosen := okDirs[rnd(15)%len(okDirs)]
	dx, dy := coreai.DirectionDelta(chosen)
	t := world.Tile{X: pos.X + dx, Y: pos.Y + dy}
	o.activateSpawn(monsterID, monster, t, (chosen+4)%8)
}

func (o *ObjectOperator) activateSpawn(id int, monster *entities.Monster, tile world.Tile, dir int8) {
	o.cfg.Monsters.OccupyAt(id, tile)
	monster.Position.Tile = engine.Point{X: tile.X, Y: tile.Y}
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
	ai := &coreai.State{World: o.cfg.AIWorld, Registry: o.cfg.Monsters, Profile: monsterai.Profile(o.cfg.Monsters)}
	coreai.StartSpecialStand(ai, monster, uint8(dir))
}

func (o *ObjectOperator) tileAvailable(t world.Tile) bool {
	if !world.InDungeonBounds(t.X, t.Y) {
		return false
	}
	grid := o.cfg.State.Grid()
	if grid.Occupancy.Player[t.Y][t.X] != 0 || grid.Occupancy.Monster[t.Y][t.X] != 0 {
		return false
	}
	return grid.IsTileWalkable(t.X, t.Y)
}

func (o *ObjectOperator) level() int {
	if o.cfg.Level == nil {
		return 0
	}
	return o.cfg.Level()
}

func reseed(streams *kernel.Streams, seed uint32) {
	if streams != nil {
		streams.Reseed(kernel.VanillaStream, seed)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func fixedName(name string) [64]byte {
	var out [64]byte
	copy(out[:], name)
	return out
}
