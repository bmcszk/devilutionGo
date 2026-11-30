package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
)

// SkeletonAi is SkeletonAi (monster.cpp:2128-2150): the soldier that closes in.
//
// It draws AI delay only inside the two delay branches, so its roll count is 0 or 1
// plus the RandomWalk pair when it walks. The `var1 == Delay` shortcut is upstream's
// own: both decision tests OR it in (`|| static_cast<MonsterMode>(monster.var1) ==
// MonsterMode::Delay`, monster.cpp:2135 and :2140), so a monster that just left the
// Delay stance acts immediately, once, without spending the delay roll.
//
// The gate order is exact: mode, then alertness, then the direction from the
// monster to its enemy's LAST SEEN position (not the enemy's own tile).
func SkeletonAi(s *ai.State, monster *entities.Monster) {
	if monster.Mode != ai.ModeStand || monster.ActiveForTicks == 0 {
		return
	}

	direction := ai.GetDirection(monster.Position.Tile, monster.Position.Last)
	monster.Direction = uint8(direction)

	if ai.DistanceToEnemy(monster) >= 2 {
		skeletonFar(s, monster, direction)
	} else {
		skeletonNear(s, monster, direction)
	}

	ai.CheckStandAnimationIsLoaded(s, monster, direction)
}

// skeletonFar is SkeletonAi's long-range branch (monster.cpp:2134-2138): walk, or
// wait `15 - 2*intelligence + rnd(10)` ticks.
func skeletonFar(s *ai.State, monster *entities.Monster, direction int8) {
	if justDelayed(monster) || s.Rnd(100) >= 35-4*int(monster.Intelligence) {
		ai.RandomWalk(s, monster, direction)

		return
	}

	ai.AiDelay(monster, 15-2*int(monster.Intelligence)+s.Rnd(10))
}

// skeletonNear is SkeletonAi's contact branch (monster.cpp:2139-2146): attack, or
// wait `2*(5-intelligence) + rnd(10)` ticks.
func skeletonNear(s *ai.State, monster *entities.Monster, _ int8) {
	if justDelayed(monster) || s.Rnd(100) < 2*int(monster.Intelligence)+20 {
		ai.StartAttack(s, monster)

		return
	}

	ai.AiDelay(monster, 2*(5-int(monster.Intelligence))+s.Rnd(10))
}

// justDelayed reports `static_cast<MonsterMode>(monster.var1) == MonsterMode::Delay`:
// the monster's previous stance was the AI delay, so it acts at once
// (monster.cpp:2135, :2140).
func justDelayed(monster *entities.Monster) bool {
	return uint8(monster.Var1) == ai.ModeDelay
}
