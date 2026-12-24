// The Scavenger family's own tests: the corpse scan's coin and order, and the heal
// run's draw (monster.cpp:2185-2298). They live in their own file so the shared row
// helpers stay with the harness rather than at the bottom of another file's test set.
package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestScavengerStartsEatingOnACorpse pins StartEating (monster.cpp:822-831):
// eating enters the SpecialMeleeAttack stance, so the same tick's trailing
// SkeletonAi does not run on a Scavenger that is already eating.
func TestScavengerStartsEatingOnACorpse(t *testing.T) {
	// given a wounded Scavenger with a heal run and a corpse under it
	h := newHarness(t, []int{2, 2, 2}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.HitPoints = 10 << 6
	monster.MaxHitPoints = 40 << 6
	monster.Goal = coreai.GoalHealing
	monster.GoalVar3 = 2
	h.world.corpses[world.Tile{X: 40, Y: 40}] = true

	// when the Scavenger behaviour runs
	ai.ScavengerAi(h.state, monster)

	// then it entered the eating animation instead of standing up to chase
	if monster.Mode != coreai.ModeSpecialMeleeAttack {
		t.Fatalf("mode = %d, want SpecialMeleeAttack from StartEating", monster.Mode)
	}
}

// scavengerRow is the Scavenger's type row shape: the L1 row is level 2.
func TestScavengerSkipsACorpseBehindAWall(t *testing.T) {
	// given a corpse whose line the world reports as blocked
	h := newHarness(t, []int{0}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.world.corpses[world.Tile{X: 39, Y: 39}] = true
	h.world.wallLine = [][4]int{{40, 40, 39, 39}}

	// when
	_, ok := ai.ScavengerFindCorpse(h.state, monster)

	// then the blocked corpse was not selected
	if ok {
		t.Fatal("a corpse behind a wall was selected")
	}
}

func scavengerRow() gamemonstersRow { return rowWithLevel(ai.BehaviourScavenger, 2) }

// assertCorpseFound drives one coin's scan that must find the given corpse.
func assertCorpseFound(t *testing.T, coin int, want coreai.Point) {
	t.Helper()

	h, monster := twoCorpseScene(t, coin)

	// when the search runs
	got, ok := ai.ScavengerFindCorpse(h.state, monster)

	// then it answered the first corpse of the coin's scan order
	if !ok || got != want {
		t.Fatalf("corpse = (%d,%d), ok = %v, want (%d,%d)", got.X, got.Y, ok, want.X, want.Y)
	}

	assertOneCoinSpent(t, h)
}

// assertNoCorpseFound drives one coin's scan that upstream finds nothing under.
func assertNoCorpseFound(t *testing.T, coin int) {
	t.Helper()

	h, monster := twoCorpseScene(t, coin)

	// when the search runs
	got, ok := ai.ScavengerFindCorpse(h.state, monster)

	// then it found no corpse at all
	if ok {
		t.Fatalf("corpse = (%d,%d), ok = true, want none", got.X, got.Y)
	}

	assertOneCoinSpent(t, h)
}

// twoCorpseScene is the discriminating scene: a Scavenger with one corpse at
// (-1,-1) and one at (+2,+2), both on clear lines.
func twoCorpseScene(t *testing.T, coin int) (*harness, *entities.Monster) {
	t.Helper()

	h := newHarness(t, []int{coin}, scavengerRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.world.corpses[world.Tile{X: 39, Y: 39}] = true
	h.world.corpses[world.Tile{X: 42, Y: 42}] = true

	return h, monster
}

// assertOneCoinSpent pins the draw count: the direction coin is ScavengerFindCorpse's
// only roll.
func assertOneCoinSpent(t *testing.T, h *harness) {
	t.Helper()

	if h.tape.draws() != 1 {
		t.Fatalf("draws = %d, want the one FlipCoin", h.tape.draws())
	}
}

// TestScavengerSkipsACorpseBehindAWall pins the IsLineNotSolid gate
// (monster.cpp:2198): a corpse the line to which crosses a solid tile is not found.
