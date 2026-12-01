package monsters_test

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// warriorBaseMeleeToHit is the warrior's baseMeleeToHit from the committed class
// row (internal/testdata/assets/txtdata/upstream/classes/warrior/attributes.tsv,
// read by playerdat.cpp:203).
const warriorBaseMeleeToHit = 70

var (
	// singlePlayerInit is the single-player InitMonster variant.
	singlePlayerInit = initFuncFor(monsters.RollHitPoints)
	// multiPlayerInit is the multiplayer InitMonster variant: the same stat block
	// without the single-player halving (monster.cpp:210-211).
	multiPlayerInit = initFuncFor(monsters.RollHitPointsMultiplayer)
)

// initFunc is one of the two named InitMonster variants.
type initFunc func(*entities.Monster, gamemonsters.Type, uint8, world.Tile, kernel.Rnd)

// diabloOptions is the Diablo content pack's options every registry test builds
// through, so the wall of content constants lives in one place.
func diabloOptions() gamemonsters.Options {
	return monsters.Options(monsters.AttackConfig{BaseMeleeToHit: warriorBaseMeleeToHit})
}

// initFuncFor builds the named InitMonster variant with one content hook swapped:
// the RollHP rule is the only part of spawning that differs between the single-
// and multiplayer variants.
func initFuncFor(rollHP func(gamemonsters.Type, kernel.Rnd) int) initFunc {
	opts := monsters.Options(monsters.AttackConfig{})
	opts.RollHP = rollHP

	return func(m *entities.Monster, t gamemonsters.Type, dir uint8, at world.Tile, rnd kernel.Rnd) {
		gamemonsters.Spawn(m, t, dir, at, rnd, nil, opts)
	}
}

// newMonster is a zero monster value, the slot InitMonster fills.
func newMonster() entities.Monster { return entities.Monster{} }

// tile is one dungeon tile coordinate.
func tile(x, y int) world.Tile { return world.Tile{X: x, Y: y} }

// fallenOne is the MT_RFALLSP stat block as the committed monstdat row carries
// it (internal/testdata/gamedata/monstdat/monstdat.tsv, read by header name):
// level 1, exp 46, hp 1..4, damage 1..3, AC 0, class Animal, intelligence 0.
func fallenOne() gamemonsters.Type {
	return gamemonsters.Type{
		ID: "MT_RFALLSP", Level: 1, Experience: 46,
		MinHP: 1, MaxHP: 4,
		MinDamage: 1, MaxDamage: 3,
		Armour:       0,
		Intelligence: 0,
		Frames:       11,
		Animation: gamemonsters.Animation{
			Frames: [6]int8{11, 11, 13, 11, 18, 13}, Rate: [6]int8{3, 1, 1, 1, 1, 1}, AttackFrame: 7,
		},
		SelectionRegion: 0b011,
		LevelBand:       gamemonsters.LevelBand{Min: 1, Max: 2},
		Payload:         monsters.Payload{AI: monsters.AIFallen, Class: combat.Animal},
	}
}

// warriorHero is a level-1 warrior raised from the committed class row: base dex
// 30 (attributes.tsv baseDex) and the scripted starting pack's vitals.
func warriorHero() *entities.Player {
	return &entities.Player{
		Class: 0, Level: 1,
		BaseStr: 30, BaseMag: 10, BaseDex: 30, BaseVit: 25,
		Strength: 30, Magic: 10, Dexterity: 30, Vitality: 25,
		IMinDam: 1, IMaxDam: 3,
		HPBase: 96, MaxHPBase: 128, HitPoints: 96, MaxHP: 128,
		ManaBase: 8, MaxManaBase: 8, Mana: 8, MaxMana: 8,
	}
}
