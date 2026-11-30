package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// scavengerHealTicks is the `goalVar3 = 10` healing budget (monster.cpp:2221).
const scavengerHealTicks = 10

// ScavengerAi is ScavengerAi (monster.cpp:2210-2298): the corpse eater.
//
// Two goals own it: Healing (entered when a blow takes it below half its hit
// points) and the eat loop that heals it one point per tick while it stands on a
// corpse. Everything else delegates to SkeletonAi.
//
// The roll count is SkeletonAi's: the heal path draws nothing at all except the
// RandomWalk pair when it has to walk to a corpse.
func ScavengerAi(s *ai.State, monster *entities.Monster) {
	if monster.Mode != ai.ModeStand {
		return
	}

	enterHealing(s, monster)

	if monster.Goal == ai.GoalHealing && monster.GoalVar3 != 0 {
		scavenge(s, monster)
	}

	if monster.Mode == ai.ModeStand {
		SkeletonAi(s, monster)
	}
}

// OnDeathArea is Diablo's death-flow area hook: M_FallenFear (monster.cpp:4459-4476).
// It is wired into the mechanism's Profile.OnDeathArea, so the kernel calls it after
// the kill count and a Fallen's death scatters its pack on the tick it happens.
func OnDeathArea(w ai.World, registry *ai.Monsters, tile world.Tile) {
	FallenFear(w, registry, tile)
}

// enterHealing is ScavengerAi's opening rule (monster.cpp:2212-2222): a Scavenger
// below half its hit points takes the Healing goal, leaves its pack and gets ten
// ticks of healing budget.
func enterHealing(s *ai.State, monster *entities.Monster) {
	if monster.HitPoints >= monster.MaxHitPoints/2 || monster.Goal == ai.GoalHealing {
		return
	}

	leavePack(s, monster)
	monster.Goal = ai.GoalHealing
	monster.GoalVar3 = scavengerHealTicks
}

// leavePack is ShrinkLeaderPacksize + the relation clear (monster.cpp:2213-2216): a
// Scavenger that must heal stops being a minion.
func leavePack(s *ai.State, monster *entities.Monster) {
	if monster.LeaderRelation == ai.LeaderNone {
		return
	}

	if leader, ok := s.MonsterAt(int(monster.Leader)); ok && monster.LeaderRelation == ai.LeaderLeashed {
		if leader.PackSize > 0 {
			leader.PackSize--
		}
	}

	monster.LeaderRelation = ai.LeaderNone
	monster.Leader = ai.NoLeader
}

// scavenge is the Healing goal's per-tick body (monster.cpp:2223-2264): eat if it
// stands on a corpse, else walk toward the nearest one.
func scavenge(s *ai.State, monster *entities.Monster) {
	monster.GoalVar3--

	tile := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}
	if s.CorpseAt(tile) {
		eat(s, monster)

		return
	}

	walkToCorpse(s, monster)
}

// eat is StartEating's effect (monster.cpp:2226-2250): the non-Hellfire heal of one
// whole point, then the goal clears once the monster is back above three quarters.
func eat(_ *ai.State, monster *entities.Monster) {
	monster.HitPoints += 1 << fixedShift

	target := monster.MaxHitPoints/2 + monster.MaxHitPoints/4
	if monster.HitPoints < target {
		return
	}

	monster.Goal = ai.GoalNormal
	monster.GoalVar1 = 0
	monster.GoalVar2 = 0
}

// walkToCorpse is ScavengerFindCorpse plus the step toward it
// (monster.cpp:2251-2263): the corpse's tile is remembered in goalVar1/goalVar2
// one-based, and the monster random-walks toward it.
func walkToCorpse(s *ai.State, monster *entities.Monster) {
	if monster.GoalVar1 == 0 {
		corpse, ok := s.NearestCorpse(monster.Position.Tile)
		if !ok {
			return
		}

		monster.GoalVar1 = int16(corpse.X + 1)
		monster.GoalVar2 = int8(corpse.Y + 1)
	}

	target := ai.Point{X: int(monster.GoalVar1) - 1, Y: int(monster.GoalVar2) - 1}
	monster.Direction = uint8(ai.GetDirection(monster.Position.Tile, target))
	ai.RandomWalk(s, monster, int8(monster.Direction))
}
