package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// fallenFearRadius is the Rectangle{position, 4} half-width of M_FallenFear's
// 9x9 square (monster.cpp:4460).
const fallenFearRadius = 4

// fallenFearMinRun is the `std::max(8 - level, 2)` floor of the run distance
// (monster.cpp:4469).
const fallenFearMinRun = 2

// FallenAi is FallenAi (monster.cpp:2318-2376): the cowardly pack animal.
//
// Three behaviours live in it:
//
//   - the Attack goal decays one tick at a time (goalVar1--, then the goal clears);
//   - the Retreat goal runs: `goalVar1-- == 0` clears it and turns the monster
//     around (M_StartStand with the OPPOSITE facing);
//   - on the Stand animation's LAST frame, ONE FlipCoin(4) decides whether the rally
//     happens: a special stand, a heal of `2*int+2`, and a pack call that sets
//     every Fallen inside the `2*int+4` square to the Attack goal.
//
// Below all that it delegates to SkeletonAi when it has no goal, which is where its
// walking and attacking come from.
//
// Roll count: the coin only on the last frame (one Draw), then SkeletonAi's own
// count. The Rally radius and the attack-goal length are the Diablo constants this
// strategy owns (the kernel's Profile does not).
func FallenAi(s *ai.State, monster *entities.Monster) {
	decayAttackGoal(monster)

	if monster.Mode != ai.ModeStand || monster.ActiveForTicks == 0 {
		return
	}

	if monster.Goal == ai.GoalRetreat {
		runRetreat(s, monster)
	}

	if monster.AnimInfo.IsLastFrame() {
		if !rallyCoin(s) {
			return
		}

		rally(s, monster)

		return
	}

	fallenChase(s, monster)
}

// FallenFear is M_FallenFear (monster.cpp:4459-4476): the death-flow hook. Every
// LIVE monster of the Fallen behaviour inside the 9x9 square around a death takes
// the Retreat goal, runs `max(8 - level, 2)` ticks and turns away from the death
// tile.
//
// It is the generic Content.OnDeathArea hook's Diablo wiring: the mechanism calls it
// after the kill count, so a Fallen's death scatters its pack the tick it happens.
func FallenFear(w ai.World, registry *ai.Monsters, tile world.Tile) {
	origin := ai.PointOf(tile)

	for x := origin.X - fallenFearRadius; x <= origin.X+fallenFearRadius; x++ {
		for y := origin.Y - fallenFearRadius; y <= origin.Y+fallenFearRadius; y++ {
			monster, ok := liveFallenAt(w, registry, x, y)
			if !ok {
				continue
			}

			monster.Goal = ai.GoalRetreat
			monster.GoalVar1 = int16(max(8-levelOf(registry, monster), fallenFearMinRun))
			monster.GoalVar2 = int8(ai.GetDirection(origin, monster.Position.Tile))
		}
	}
}

// decayAttackGoal is FallenAi's opening block (monster.cpp:2320-2326): the Attack
// goal burns one tick of its budget per tick, then clears.
func decayAttackGoal(monster *entities.Monster) {
	if monster.Goal != ai.GoalAttack {
		return
	}

	if monster.GoalVar1 != 0 {
		monster.GoalVar1--

		return
	}

	monster.Goal = ai.GoalNormal
}

// runRetreat is the Retreat goal's countdown (monster.cpp:2332-2337): when the
// budget runs out the monster turns round and stands.
//
// The `goalVar1--` is a POST-decrement on an int16 field, so the comparison reads
// the old value and the field ends one below zero — kept verbatim.
func runRetreat(s *ai.State, monster *entities.Monster) {
	remaining := monster.GoalVar1
	monster.GoalVar1--

	if remaining != 0 {
		return
	}

	monster.Goal = ai.GoalNormal
	ai.MStartStand(s, monster, ai.Opposite(int8(monster.GoalVar2)))
}

// fallenChase is FallenAi's non-rally branch (monster.cpp:2362-2376).
func fallenChase(s *ai.State, monster *entities.Monster) {
	switch monster.Goal {
	case ai.GoalRetreat:
		monster.Direction = uint8(monster.GoalVar2)
		ai.RandomWalk(s, monster, int8(monster.GoalVar2))
	case ai.GoalAttack:
		if ai.DistanceToEnemy(monster) < 2 {
			ai.StartAttack(s, monster)
		} else {
			ai.RandomWalk(s, monster, ai.GetMonsterDirection(monster))
		}
	default:
		SkeletonAi(s, monster)
	}
}

// rally is FallenAi's last-frame rally (monster.cpp:2340-2366): the special stand,
// the heal and the pack call.
func rally(s *ai.State, monster *entities.Monster) {
	ai.StartSpecialStand(s, monster, monster.Direction)

	heal := (2*int(monster.Intelligence) + 2) << fixedShift
	if monster.MaxHitPoints-heal >= monster.HitPoints {
		monster.HitPoints += heal
	} else {
		monster.HitPoints = monster.MaxHitPoints
	}

	callThePack(s, monster)
}

// callThePack is the rally's area effect (monster.cpp:2347-2366): every monster
// inside the `2*intelligence+4` square whose behaviour is Fallen takes the Attack
// goal for `30*intelligence+105` ticks.
func callThePack(s *ai.State, monster *entities.Monster) {
	radius := 2*int(monster.Intelligence) + 4
	goalBudget := int16(30*int(monster.Intelligence) + 105)
	origin := monster.Position.Tile

	for x := origin.X - radius; x <= origin.X+radius; x++ {
		for y := origin.Y - radius; y <= origin.Y+radius; y++ {
			other, ok := fallenAt(s, x, y)
			if !ok {
				continue
			}

			other.Goal = ai.GoalAttack
			other.GoalVar1 = goalBudget
		}
	}
}
