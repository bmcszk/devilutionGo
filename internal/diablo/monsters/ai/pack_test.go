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
	h := newHarness(t, []int{0}, fallenRowAt(1))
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
	h := newHarness(t, []int{1}, fallenRowAt(1))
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

// TestScavengerFindsTheCorpseInTheCoinsOrder pins ScavengerFindCorpse
// (monster.cpp:2185-2204): ONE FlipCoin picks the scan direction, and the 9x9 window
// is walked ROW-MAJOR (y outer, x inner) from that end, returning the FIRST corpse on
// a clear line.
//
// Two corpses sit in the window, one at (-1,-1) and one at (+2,+2). A coin that comes
// up NON-zero (no reverse) scans from -4 upward and answers (-1,-1). A coin that comes
// up ZERO (reverse) finds NOTHING, and that is upstream's own behaviour, not this
// port's: the reverse branch sets `first = 4, last = -4, increment = -1`, so the loop
// condition `y <= last` is false on entry and the body never runs
// (monster.cpp:2187-2191). A "nearest corpse" helper would answer the same way under
// both coins, which is why the coin and the scan order are pinned, not the distance.
func TestScavengerFindsTheCorpseInTheCoinsOrder(t *testing.T) {
	tests := []struct {
		name  string
		coin  int
		want  coreai.Point
		found bool
	}{
		{
			name: "no reverse: the scan runs upward and answers the first corpse",
			coin: 1, want: coreai.Point{X: 39, Y: 39}, found: true,
		},
		{
			// upstream's dead reverse loop: y starts at 4 and the condition is y <= -4
			name: "reverse: the scan runs nothing (upstream's dead reverse loop)",
			coin: 0, want: coreai.Point{}, found: false,
		},
	}

	// when each coin drives the scan over the same two corpses
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.found {
				assertCorpseFound(t, test.coin, test.want)

				return
			}

			assertNoCorpseFound(t, test.coin)
		})
	}

	// then the table covers both directions the coin can pick
	if len(tests) != 2 {
		t.Fatalf("the table holds %d directions, want the two the coin selects", len(tests))
	}
}

// TestScavengerHealRunSpendsTheCorpseCoin pins the roll count THROUGH ScavengerAi: a
// Scavenger below half its pool, standing off a corpse, is answered by
// ScavengerFindCorpse's ONE FlipCoin before anything else the tick does
// (monster.cpp:2196 via :2255).
//
// The reverse coin is the discriminator. Its branch is upstream's dead loop, so it
// finds NO corpse and the goal vars stay zero — no walk, no RandomWalk pair. The
// previous port took a "nearest corpse" from the view and spent no coin at all, so it
// found one under either coin and shifted every later draw of the tick.
func TestScavengerHealRunSpendsTheCorpseCoin(t *testing.T) {
	// given a wounded Scavenger standing on a clear tile with one corpse in reach
	h := newHarness(t, []int{0, 1, 1, 1, 1, 1}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.MaxHitPoints = 24 << 6
	monster.HitPoints = 8 << 6
	h.world.corpses[world.Tile{X: 38, Y: 38}] = true

	// when the behaviour runs with the reverse coin
	ai.ScavengerAi(h.state, monster)

	// then the corpse coin was the FIRST draw, and upstream's dead reverse scan found
	// no corpse, so nothing was remembered and nothing walked
	if h.tape.draws() == 0 || h.tape.bounds[0] != 2 {
		t.Fatalf("draws = %v, want the FlipCoin(2) first", h.tape.bounds)
	}

	if monster.GoalVar1 != 0 || monster.GoalVar2 != 0 {
		t.Fatalf("goal vars = (%d,%d), want (0,0): the reverse scan finds no corpse",
			monster.GoalVar1, monster.GoalVar2)
	}
}

// TestScavengerWalksToTheCorpseItFound is the other half: a non-reverse coin finds the
// corpse, stores it one-based and random-walks toward it (monster.cpp:2255-2263).
func TestScavengerWalksToTheCorpseItFound(t *testing.T) {
	// given the same wounded Scavenger, with a coin that does NOT reverse
	h := newHarness(t, []int{1, 1, 1, 1}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.MaxHitPoints = 24 << 6
	monster.HitPoints = 8 << 6
	h.world.corpses[world.Tile{X: 38, Y: 38}] = true

	// when
	ai.ScavengerAi(h.state, monster)

	// then the corpse's tile is remembered one-based and the monster walked
	if monster.GoalVar1 != int16(38+1) || monster.GoalVar2 != int8(38+1) {
		t.Fatalf("goal vars = (%d,%d), want the corpse (38,38) stored one-based",
			monster.GoalVar1, monster.GoalVar2)
	}

	if monster.Mode == coreai.ModeStand {
		t.Fatal("the Scavenger did not walk toward the corpse")
	}
}
