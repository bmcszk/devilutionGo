// Package items is Diablo's content half of the floor-item mechanism: WHAT one
// monster's death drops, decided by the ported item generator and projected onto
// the engine's Item entity.
//
// The generic mechanism (the floor registry, the tile scan, the two kernel
// events) lives in internal/game/items; this package supplies only what is true
// of Diablo — the treasure decode, the itemdat tables and the field-by-field
// projection of a generator plan onto entities.Item.
package items

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// Pool is the committed item data one drop decision rolls against: the itemdat
// rows the pools scan, the unique rows, the affix tables and the spells a staff
// pick needs. It is a value so the decision stays pure and testable.
type Pool struct {
	Items    []itemdat.ItemData
	Uniques  []itemdat.UniqueItemData
	Prefixes []itemgen.Affix
	Suffixes []itemgen.Affix
	Spells   []txtdata.SpellData
	Env      itemgen.SpellEnv
}

// Monster is the monstdat slice SpawnItem reads (items.cpp:3425-3464): the
// treasure class and the level the pool picks index on.
type Monster struct {
	// Treasure is the raw monstdat treasure word: T_MASK, T_NODROP and T_UNIQ
	// live in it (tables/monstdat.h:86-88).
	Treasure int
	// Level is monster.level(nDifficulty), the difficulty-adjusted level
	// (items.cpp:3435, :3462).
	Level int
	// DataLevel is the raw monstdat level SpawnItem hands SetupAllItems as
	// mLevel (items.cpp:3467).
	DataLevel int
}

// DropEnv is the game-mode state the pools and the treasure decode read.
type DropEnv struct {
	Hellfire    bool
	Spawn       bool
	Multiplayer bool
	UseMPQuests bool
	TestBard    bool
	HellDungeon bool
}

// BuildFunc projects one generator plan onto the engine's Item entity. It is
// injected so the drop's ROLLS and its FIELD IMAGE land separately: this slice
// owns the rolls, the exporter slice owns the image.
type BuildFunc func(plan itemgen.MonsterItem, monster Monster, seed uint32) (entities.Item, error)

// Dropper is one monster type's drop decision: the committed pool, the mode and
// the projection. Decide is the function the monster mechanism's Loot hook calls.
type Dropper struct {
	// Pool is the committed item corpus.
	Pool Pool
	// Env is the game mode.
	Env DropEnv
	// Level is ItemsGetCurrlevel(): the game's current dungeon level, which the
	// gold roll and the staff spell walk read (items.cpp:2371-2387).
	Level int
	// Hero is the stat slice the mana/life powers scale.
	Hero itemgen.HeroStats
	// Build projects the plan onto entities.Item; nil leaves the decision
	// without an item image, which a caller may use to count drops only.
	Build BuildFunc
	// NextSeed and Discard model upstream's generator: AdvanceRndSeed for the
	// item's own seed and DiscardRandomValues for the affix walks.
	NextSeed func() uint32
	Discard  func(int)
	// Dropped is the unique-item flag set, so a unique is not rolled twice
	// (items.cpp:3328-3336).
	Dropped map[int]bool
	// UidOffset is the CF_UIDOFFSET stamp a forced unique needs.
	UidOffset int
}

// Decide is SpawnItem's decision for one dying monster (items.cpp:3422-3481):
// the treasure decode, the pool pick and the generator run, in that order.
//
// The rnd the caller hands in is the RE-ANCHORED stream: MonsterDeath re-seeds
// it to the dying monster's rndItemSeed before SpawnLoot (monster.cpp:4013-4015),
// so the drawn rolls are a function of that seed. A monster level above 40
// spends ONE GenerateRnd(100) and drops nothing; a gold pick spends two; a pool
// pick spends two plus the pool's cumulative draw (items.cpp:3258-3266).
func (d Dropper) Decide(rnd func(int32) int32, monster Monster) (itemgen.MonsterItem, error) {
	seed := d.nextSeed()

	plan, err := itemgen.SpawnItem(d.deps(rnd, seed), monsterDrop(monster), itemgen.BrainQuest{}, d.dropEnv(), seed)
	if err != nil {
		return itemgen.MonsterItem{}, fmt.Errorf("decide drop for treasure %#x at level %d: %w",
			monster.Treasure, monster.Level, err)
	}

	return plan, nil
}

// Project is the decision's item image: the plan through the injected Build.
// ok=false when the plan dropped nothing or no projection is wired.
func (d Dropper) Project(plan itemgen.MonsterItem, monster Monster, seed uint32) (entities.Item, error) {
	if !plan.Dropped || d.Build == nil {
		return entities.Item{}, nil
	}

	item, err := d.Build(plan, monster, seed)
	if err != nil {
		return entities.Item{}, fmt.Errorf("project dropped item seed %d: %w", seed, err)
	}

	return item, nil
}

// dropEnv is the generator's mode word.
func (d Dropper) dropEnv() itemgen.DropEnv {
	return itemgen.DropEnv{
		Hellfire: d.Env.Hellfire, Spawn: d.Env.Spawn, Multiplayer: d.Env.Multiplayer,
		UseMPQuests: d.Env.UseMPQuests, TestBard: d.Env.TestBard, HellDungeon: d.Env.HellDungeon,
	}
}

// deps assembles the generator's injected inputs. seed is the one the decision
// already drew, so the setup sees the same value the caller's item image will.
func (d Dropper) deps(rnd func(int32) int32, seed uint32) itemgen.SpawnDeps {
	return itemgen.SpawnDeps{
		Items: d.Pool.Items, Uniques: d.Pool.Uniques, Prefixes: d.Pool.Prefixes,
		Suffixes: d.Pool.Suffixes, Spells: d.Pool.Spells, Env: d.Pool.Env,
		Dropped: d.Dropped, Multiplayer: d.Env.Multiplayer, Currlevel: d.Level,
		HellDungeon: d.Env.HellDungeon,
		Hero:        d.Hero, Rnd: rnd, Discard: d.discard, NextSeed: func() uint32 { return seed },
	}
}

// nextSeed is Dropper.NextSeed with a zero fallback: a generator the caller did
// not wire draws no seed rather than inventing one.
func (d Dropper) nextSeed() uint32 {
	if d.NextSeed == nil {
		return 0
	}

	return d.NextSeed()
}

// discard is Dropper.Discard with a no-op fallback.
func (d Dropper) discard(count int) {
	if d.Discard != nil {
		d.Discard(count)
	}
}

// monsterDrop is the monstdat slice SpawnItem reads: the treasure word, the
// difficulty-adjusted level and the raw data level. The seven L1 types the
// reference tape kills carry no T_UNIQ bit, so no drop is a treasure-killer
// short circuit.
func monsterDrop(monster Monster) itemgen.MonsterDrop {
	return itemgen.MonsterDrop{
		Treasure: monster.Treasure, Unique: false,
		Level: monster.Level, DataLevel: monster.DataLevel,
	}
}
