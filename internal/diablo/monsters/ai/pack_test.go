package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestFallenFearSetsRetreatOnNearbyFallen pins RED C3: M_FallenFear
// (monster.cpp:4459-4476) gives every LIVE Fallen inside the 9x9 square around a
// death tile the Retreat goal, `goalVar1 = max(8 - level, 2)` ticks and the
// direction AWAY from the death tile. Everything else is untouched.
func TestFallenFearSetsRetreatOnNearbyFallen(t *testing.T) {
	// given a Fallen (level 1) two tiles from the death tile, a non-Fallen beside
	// it, and a dead Fallen at the edge of the square
	h := newHarness(t, nil,
		rowWithLevel(ai.BehaviourFallen, 1), rowBase(ai.BehaviourZombie, 0))

	fallen := h.spawn(world.Tile{X: 42, Y: 40})
	zombie := h.spawnAt(1, world.Tile{X: 41, Y: 40})
	dead := h.spawnAt(0, world.Tile{X: 44, Y: 40})
	dead.HitPoints = 0

	// when the death-flow hook runs for a death at (40,40)
	ai.OnDeathArea(h.world, h.reg, world.Tile{X: 40, Y: 40})

	// then the Fallen retreats for max(8-1, 2) = 7 ticks, away from the death tile
	if fallen.Goal != coreai.GoalRetreat {
		t.Fatalf("fallen goal = %d, want Retreat", fallen.Goal)
	}

	if fallen.GoalVar1 != 7 {
		t.Fatalf("fallen goalVar1 = %d, want max(8-1, 2) = 7", fallen.GoalVar1)
	}

	if fallen.GoalVar2 != int8(coreai.GetDirection(coreai.Point{X: 40, Y: 40}, fallen.Position.Tile)) {
		t.Fatalf("fallen goalVar2 = %d, want the direction away from the death tile", fallen.GoalVar2)
	}

	// and the Zombie is untouched, and the dead Fallen is untouched
	if zombie.Goal == coreai.GoalRetreat {
		t.Fatal("a non-Fallen monster took the Retreat goal")
	}

	if dead.Goal == coreai.GoalRetreat {
		t.Fatal("a dead Fallen took the Retreat goal")
	}
}

// TestFallenFearIsBoundedByTheNineByNineSquare pins the RADIUS: a Fallen at exactly
// four tiles IS affected (the rectangle is `{position, 4}`, 9x9), one at five is
// not.
func TestFallenFearIsBoundedByTheNineByNineSquare(t *testing.T) {
	// given two Fallen, one four tiles away and one five
	h := newHarness(t, nil, rowWithLevel(ai.BehaviourFallen, 1))
	inside := h.spawnAt(0, world.Tile{X: 44, Y: 40})
	outside := h.spawnAt(0, world.Tile{X: 45, Y: 40})

	// when
	ai.OnDeathArea(h.world, h.reg, world.Tile{X: 40, Y: 40})

	// then the one at four is affected and the one at five is not
	if inside.Goal != coreai.GoalRetreat {
		t.Fatal("a Fallen at exactly four tiles was not affected")
	}

	if outside.Goal == coreai.GoalRetreat {
		t.Fatal("a Fallen at five tiles was affected")
	}
}

// TestFallenRallyRaisesThePack pins RED C4: on the Stand animation's last frame, a
// HEAD FlipCoin(4) makes the Fallen special-stand, heal `2*int+2` and set every
// Fallen inside `2*int+4` to the Attack goal for `30*int+105` ticks
// (monster.cpp:2337-2366). A TAIL coin does nothing and spends exactly one draw.
func TestFallenRallyRaisesThePack(t *testing.T) {
	// given a Fallen at intelligence 1 with a pack mate two tiles away
	h := newHarness(t, []int{0}, rowWithIntelligence(ai.BehaviourFallen, 1))
	caller := h.spawn(world.Tile{X: 40, Y: 40})
	packMate := h.spawnAt(0, world.Tile{X: 42, Y: 40})
	lastFrame(&caller.AnimInfo)

	// when the behaviour runs with a HEAD coin
	ai.FallenAi(h.state, caller)

	// then it special-stood, healed, and called the pack
	if caller.Mode != coreai.ModeSpecialStand {
		t.Fatalf("mode = %d, want SpecialStand", caller.Mode)
	}

	if packMate.Goal != coreai.GoalAttack {
		t.Fatalf("pack mate goal = %d, want Attack", packMate.Goal)
	}

	if packMate.GoalVar1 != int16(30*1+105) {
		t.Fatalf("pack mate goalVar1 = %d, want 30*1+105 = 135", packMate.GoalVar1)
	}
}

// TestFallenRallySpendsOneCoinAndDoesNothingOnATail pins the refusal half: a TAIL
// coin leaves the monster alone after exactly ONE draw.
func TestFallenRallySpendsOneCoinAndDoesNothingOnATail(t *testing.T) {
	// given
	h := newHarness(t, []int{1}, rowWithIntelligence(ai.BehaviourFallen, 1))
	caller := h.spawn(world.Tile{X: 40, Y: 40})
	packMate := h.spawnAt(0, world.Tile{X: 42, Y: 40})
	lastFrame(&caller.AnimInfo)

	// when
	ai.FallenAi(h.state, caller)

	// then nothing happened, and exactly one coin was spent
	if caller.Mode == coreai.ModeSpecialStand {
		t.Fatal("a TAIL coin still special-stood")
	}

	if packMate.Goal == coreai.GoalAttack {
		t.Fatal("a TAIL coin still called the pack")
	}

	if h.tape.draws() != 1 {
		t.Fatalf("draws = %d, want the one FlipCoin(4)", h.tape.draws())
	}
}

// TestScavengerHealsBelowHalfAndEatsACorpse pins RED C5: below half its hit points a
// Scavenger takes the Healing goal with 10 ticks of budget, and on a corpse tile it
// eats one whole point per tick, clearing the goal at three quarters
// (monster.cpp:2210-2298).
func TestScavengerHealsBelowHalfAndEatsACorpse(t *testing.T) {
	// given a Scavenger at a third of its hit points, standing on a corpse
	h := newHarness(t, []int{99, 1, 1}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.MaxHitPoints = 24 << 6
	monster.HitPoints = 8 << 6
	h.world.corpses[world.Tile{X: 40, Y: 40}] = true

	// when it acts
	ai.ScavengerAi(h.state, monster)

	// then it entered Healing and ate one point
	if monster.Goal != coreai.GoalHealing {
		t.Fatalf("goal = %d, want Healing", monster.Goal)
	}

	if monster.HitPoints != (8<<6)+(1<<6) {
		t.Fatalf("hit points = %d, want one whole point more than %d", monster.HitPoints, 8<<6)
	}
}

// scavengerRow is the Scavenger's type row shape: the L1 row is level 2.
func scavengerRow() gamemonstersRow { return rowWithLevel(ai.BehaviourScavenger, 2) }
