// The walk's monster layer: the type row the placement verb places, the live hero
// the production attack handler reads, and the table index the placement commands
// carry. The walk owns no attack implementation of its own (goal3 slice B wires
// the production one).
package integration_test

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
)

const (
	// warriorBaseMeleeToHit is the warrior's baseMeleeToHit from the committed
	// class row
	// (internal/testdata/assets/txtdata/upstream/classes/warrior/attributes.tsv,
	// read by playerdat.cpp:203).
	warriorBaseMeleeToHit = 70
	// scriptedMonsterTypeIndex is the walk's single monster type's table index,
	// the A word of every placement command.
	scriptedMonsterTypeIndex = 0
)

// scriptedMonsterType is the walk's monster row: a Fallen One's shape (level
// 1, exp 46, hp 1..4, damage 1..3, class Animal) as the committed monstdat
// row carries it. The walk supplies it directly so this harness reads no
// extra fixture.
var scriptedMonsterType = gamemonsters.Type{
	ID: "MT_RFALLSP", Name: "Fallen One", Level: 1, Experience: 46,
	MinHP: 1, MaxHP: 4, MinDamage: 1, MaxDamage: 3,
	Intelligence: 0, Frames: 11,
	Payload: monsters.Payload{AI: monsters.AIFallen, Class: combat.Animal},
}

// scriptedWarrior is the live hero the production attack handler reads: a level-1
// warrior raised from the committed class row, with the walk's scripted vitals and
// a sword arm wide enough to kill a placed monster in one blow (8..16 whole
// damage ⇒ 512..1024 raw against a 64..256 raw hit-point pool).
func scriptedWarrior() *entities.Player {
	return &entities.Player{
		Class: warriorClass, Level: 1,
		BaseStr: 30, BaseMag: 10, BaseDex: 20, BaseVit: 25,
		Strength: 30, Magic: 10, Dexterity: 20, Vitality: 25,
		IMinDam: 8, IMaxDam: 16,
		HPBase: 96, MaxHPBase: 128, HitPoints: 96, MaxHP: 128,
		ManaBase: 8, MaxManaBase: 8, Mana: 8, MaxMana: 8,
	}
}
