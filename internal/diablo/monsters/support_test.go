package monsters_test

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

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
