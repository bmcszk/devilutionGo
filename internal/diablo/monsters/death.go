package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// MonsterMode ordinals this slice reads (monster.h:77-99).
	monsterModeDeath     = 6
	monsterModePetrified = 15
	// monsterGoalNone is MonsterGoal::None (monster.h:121).
	monsterGoalNone = 0
)

// possibleToHit is Monster::isPossibleToHit (monster.cpp:4972-4979) for the
// conditions this slice carries: a monster with life and outside the death and
// charge animations is addressable. The talk-message, IllWeav-retreat and
// councillor-goal clauses need quest/town state that is not wired yet, so they are
// recorded deviations; none of them can be true for a freshly placed dungeon
// monster.
func possibleToHit(monster *entities.Monster) bool {
	if hasNoLife(monster) {
		return false
	}

	return monster.Mode != monsterModeDeath
}

// killMonster is the order-relevant half of M_StartKill -> StartMonsterDeath ->
// MonsterDeath (monster.cpp:4042-4076, :4003-4040): the state a kill leaves, the
// kill count, and the announcement carrying the monster's id and tile.
//
// The experience award is the NEXT handler in the same command's chain
// (progression.go), which is why this function only records the death; the kill
// count sits before it in that chain, while upstream counts it after the award —
// neither number feeds the other.
func killMonster(
	reg *Registry, id int, monster *entities.Monster, stream string, damage int64,
) []kernel.Event {
	monsterDeathState(monster)
	reg.countKill(id, int(monster.LevelType))

	tile := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}

	return []kernel.Event{{
		Kind: kernel.KindMonsterDied,
		A:    int32(id), B: int32(tile.X), C: int32(tile.Y),
		Stream: stream, Roll: uint32(damage),
	}}
}

// monsterDeathState is the state half of MonsterDeath (monster.cpp:4008-4037):
// the hit points drop to zero, a non-petrified monster enters the death animation
// with no goal, and the tile it stands on keeps its occupancy so the corpse stays
// findable (M_ClearSquares + occupyTile re-write the same tile, :4035-4036).
//
// SpawnLoot, the death sound, NewMonsterAnim, CheckQuestKill, M_FallenFear and the
// acid puddle are the recorded deferrals (doc.go); none of them changes the hit
// points, the death or the experience award.
func monsterDeathState(monster *entities.Monster) {
	monster.HitPoints = 0

	if monster.Mode != monsterModePetrified {
		monster.Mode = monsterModeDeath
	}

	monster.Goal = monsterGoalNone
	monster.Var1 = 0
	monster.Position.Tile = monster.Position.Old
	monster.Position.Future = monster.Position.Old
}
