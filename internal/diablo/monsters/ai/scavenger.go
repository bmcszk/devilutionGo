package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// scavengerHealTicks is the `goalVar3 = 10` healing budget (monster.cpp:2221).
const scavengerHealTicks = 10

// scavengerCorpseRadius is ScavengerFindCorpse's scan half-width: `first = -4`,
// `last = 4` (monster.cpp:2187-2189), a 9x9 window.
const scavengerCorpseRadius = 4

// scanBounds is one direction's loop bounds: where the y/x walk starts, where it
// stops and which way it steps.
type scanBounds struct {
	first, last, increment int
}

// ScavengerAi is ScavengerAi (monster.cpp:2210-2298): the corpse eater.
//
// Two goals own it: Healing (entered when a blow takes it below half its hit
// points) and the eat loop that heals it one point per tick while it stands on a
// corpse. Everything else delegates to SkeletonAi.
//
// The roll count is ScavengerFindCorpse's ONE FlipCoin, spent the first tick the heal
// run needs a corpse, plus SkeletonAi's own draws. Eating draws nothing.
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

// ScavengerFindCorpse is ScavengerFindCorpse (monster.cpp:2185-2204): ONE FlipCoin
// picks the scan direction, then the 9x9 window around the monster is walked in
// ROW-MAJOR order (y outer, x inner) and the FIRST corpse on a clear line is the
// answer.
//
// The scan order is the parity surface, not a detail: upstream returns the first
// corpse of that order, so which corpse a Scavenger walks to is decided by one coin
// and by the row-major walk. A "nearest corpse" helper answers differently the moment
// two corpses are in reach, which is why this is a straight port and not a query over
// the corpse store.
//
// DOCUMENTED UPSTREAM DEFECT, ported verbatim: the reverse branch sets
// `first = 4, last = -4, increment = -1`, so `for (y = 4; y <= -4; y += -1)` is false
// on entry and the tail coin finds no corpse AT ALL (monster.cpp:2187-2191). The loop
// shape is kept exactly — reproducing "no corpse" is the parity target — and the coin
// is still drawn, so the roll order downstream is unaffected. Whoever fixes it
// upstream changes this function's answer, not just its loop bounds.
func ScavengerFindCorpse(s *ai.State, monster *entities.Monster) (ai.Point, bool) {
	scan := scavengerScanForward()
	if ai.FlipCoin(s) {
		scan = scavengerScanReverse()
	}
	origin := monster.Position.Tile

	for y := scan.first; y <= scan.last; y += scan.increment {
		for x := scan.first; x <= scan.last; x += scan.increment {
			position := ai.Point{X: origin.X + x, Y: origin.Y + y}
			if corpseOnClearLine(s, origin, position) {
				return position, true
			}
		}
	}

	return ai.Point{}, false
}

// OnDeathArea is Diablo's death-flow area hook: M_FallenFear (monster.cpp:4459-4476).
// The generic mechanism calls it through Content.OnDeathArea, AFTER the kill count, so
// a Fallen's death scatters its pack on the tick it happens. The composition root
// supplies it (DeathHook in this package closes over the world the area query needs).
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
func eat(s *ai.State, monster *entities.Monster) {
	ai.StartEating(s, monster)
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
		corpse, ok := ScavengerFindCorpse(s, monster)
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

// scavengerScanForward is ScavengerFindCorpse's non-reverse bounds
// (monster.cpp:2187-2189): -4..4, stepping up. Every corpse the function can find is
// found by this walk.
func scavengerScanForward() scanBounds {
	return scanBounds{first: -scavengerCorpseRadius, last: scavengerCorpseRadius, increment: 1}
}

// scavengerScanReverse is ScavengerFindCorpse's reverse bounds: 4..-4, stepping down.
// The pair is upstream's DEAD branch — `for (y = 4; y <= -4; y += -1)` is false on
// entry — so the reverse walk finds nothing. It is kept verbatim because reproducing
// "no corpse" is the parity target (see ScavengerFindCorpse).
func scavengerScanReverse() scanBounds {
	return scanBounds{first: scavengerCorpseRadius, last: -scavengerCorpseRadius, increment: -1}
}

// corpseOnClearLine is ScavengerFindCorpse's per-tile test (monster.cpp:2192-2199): in
// bounds, a corpse on the tile, and a clear line from the monster to it.
func corpseOnClearLine(s *ai.State, origin, position ai.Point) bool {
	if !world.InDungeonBounds(position.X, position.Y) {
		return false
	}

	if !s.CorpseAt(ai.Tile(position)) {
		return false
	}

	return s.World.LineNotSolid(origin, position)
}
