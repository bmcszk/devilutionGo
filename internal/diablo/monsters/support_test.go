package monsters_test

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// warriorBaseMeleeToHit is the warrior's baseMeleeToHit from the committed class
// row (internal/testdata/assets/txtdata/upstream/classes/warrior/attributes.tsv,
// read by playerdat.cpp:203).
const warriorBaseMeleeToHit = 70

var (
	// singlePlayerInit is the single-player InitMonster variant.
	singlePlayerInit initFunc = monsters.InitMonster
	// multiPlayerInit is the multiplayer InitMonster variant.
	multiPlayerInit initFunc = monsters.InitMonsterMultiplayer
)

// initFunc is one of the two named InitMonster variants.
type initFunc func(*entities.Monster, monsters.TypeStats, uint8, world.Tile, monsters.Rnd)

// newMonster is a zero monster value, the slot InitMonster fills.
func newMonster() entities.Monster { return entities.Monster{} }

// tile is one dungeon tile coordinate.
func tile(x, y int) world.Tile { return world.Tile{X: x, Y: y} }

// fallenOne is the MT_RFALLSP stat block as the committed monstdat row carries
// it (internal/testdata/gamedata/monstdat/monstdat.tsv, read by header name):
// level 1, exp 46, hp 1..4, damage 1..3, AC 0, class Animal, intelligence 0.
func fallenOne() monsters.TypeStats {
	return monsters.TypeStats{
		ID: "MT_RFALLSP", Level: 1, Exp: 46,
		HPMin: 1, HPMax: 4,
		MinDamage: 1, MaxDamage: 3,
		MonsterClass: 2, // combat.Animal
		Intelligence: 0,
		Frames:       11,
		AI:           monsters.AIFallen,
	}
}

// warriorHero is a level-1 warrior raised from the committed class row: base dex
// 30 (attributes.tsv baseDex) and the scripted starting pack's vitals.
func warriorHero() *entities.Player {
	return &entities.Player{
		Class: 0, PlrLevel: 1,
		BaseStr: 30, BaseMag: 10, BaseDex: 30, BaseVit: 25,
		Strength: 30, Magic: 10, Dexterity: 30, Vitality: 25,
		IMinDam: 1, IMaxDam: 3,
		HPBase: 96, MaxHPBase: 128, HitPoints: 96, MaxHP: 128,
		ManaBase: 8, MaxManaBase: 8, Mana: 8, MaxMana: 8,
	}
}
