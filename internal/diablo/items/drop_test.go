package items_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// rolls is a scripted generator tape: it answers the scripted values in order
// and records every bound it was asked for.
type rolls struct {
	t      *testing.T
	values []int32
	bounds []int32
}

// rnd is the generator function the decision receives.
func (r *rolls) rnd(bound int32) int32 {
	r.bounds = append(r.bounds, bound)

	if len(r.bounds) > len(r.values) {
		r.t.Fatalf("draw #%d (bound %d) past the scripted tape %v", len(r.bounds), bound, r.values)
	}

	value := r.values[len(r.bounds)-1]
	if value >= bound {
		return max(bound-1, 0)
	}

	return value
}

// TestDecideNoDropSpendsOneRoll pins items.cpp:3258: a monster-level pick whose
// first GenerateRnd(100) is above 40 spends EXACTLY that one roll.
func TestDecideNoDropSpendsOneRoll(t *testing.T) {
	// given a tape whose first roll is 41
	tape := &rolls{t: t, values: []int32{41}}

	// when the decision runs for a level-1 monster
	plan, err := dropper(t).Decide(tape.rnd, items.Monster{Treasure: 5, Level: 1, DataLevel: 1})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}

	// then nothing dropped and exactly one roll was spent, on the 100 domain
	if plan.Dropped {
		t.Fatalf("plan = %+v, want no drop at roll 41", plan)
	}

	if len(tape.bounds) != 1 || tape.bounds[0] != 100 {
		t.Fatalf("rolls = %v, want exactly one on bound 100", tape.bounds)
	}
}

// TestDecideGoldSpendsTwoDecisionRolls pins items.cpp:3261: a roll of 40
// descends, and a second roll above 25 picks gold — two rolls in the DECISION,
// after which SetupAllItems spends the item's own rolls (the gold amount).
func TestDecideGoldSpendsTwoDecisionRolls(t *testing.T) {
	// given a tape of 40, 26 and zeroes for the item's own setup
	tape := &rolls{t: t, values: []int32{40, 26, 0, 0, 0, 0, 0, 0}}

	// when the decision runs
	plan, err := dropper(t).Decide(tape.rnd, items.Monster{Treasure: 5, Level: 1, DataLevel: 1})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}

	// then the gold row was picked
	if !plan.Dropped || plan.Plan.ItemIndex != 0 {
		t.Fatalf("plan = %+v, want the gold row (index 0) dropped", plan)
	}

	// and the decision's own two rolls opened the tape
	assertOpeningRolls(t, tape, []int32{100, 100})
}

// TestDecideDroppablePickSpendsThePoolRoll pins items.cpp:3264 and the pool's
// own cumulative draw: 40 then 25 descends into the pool, whose weighted rows
// cost a third roll on the cumulative total.
func TestDecideDroppablePickSpendsThePoolRoll(t *testing.T) {
	// given a tape of 40, 25, a pool pick past gold and the item setup
	tape := &rolls{t: t, values: []int32{40, 25, 1, 0, 0, 0, 0, 0, 0}}

	// when the decision runs
	plan, err := dropper(t).Decide(tape.rnd, items.Monster{Treasure: 5, Level: 1, DataLevel: 1})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}

	// then the droppable sword row was picked
	if !plan.Dropped || plan.Plan.ItemIndex != 1 {
		t.Fatalf("plan = %+v, want the sword row (index 1) dropped", plan)
	}

	// and the decision's three rolls opened the tape, the last over both weighted
	// droppable rows (weight 1 each)
	assertOpeningRolls(t, tape, []int32{100, 100, 2})
}

// TestDecideNodeDropBitSkipsTheRoll pins items.cpp:3454-3457: an 0x4000
// treasure flag means no drop and NO roll for the item (the monster-level draw
// only happens on the other branch).
func TestDecideNodeDropBitSkipsTheRoll(t *testing.T) {
	// given a monster whose treasure carries T_NODROP and an empty tape
	tape := &rolls{t: t, values: nil}

	// when the decision runs
	plan, err := dropper(t).Decide(tape.rnd, items.Monster{Treasure: 0x4000, Level: 1, DataLevel: 1})
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}

	// then nothing dropped and no roll was spent
	if plan.Dropped || len(tape.bounds) != 0 {
		t.Fatalf("plan = %+v rolls = %v, want no drop and no roll", plan, tape.bounds)
	}
}

// assertOpeningRolls pins the first bounds a decision asked for.
func assertOpeningRolls(t *testing.T, tape *rolls, want []int32) {
	t.Helper()

	if len(tape.bounds) < len(want) {
		t.Fatalf("rolls = %v, want at least %v", tape.bounds, want)
	}

	for i := range want {
		if tape.bounds[i] != want[i] {
			t.Fatalf("roll %d bound = %d, want %d (all: %v)", i, tape.bounds[i], want[i], tape.bounds)
		}
	}
}

// dropper builds a Dropper over a small scripted corpus: row 0 is gold, row 1 a
// droppable sword.
func dropper(t *testing.T) items.Dropper {
	t.Helper()

	pool := []itemdat.ItemData{
		{ID: "IDI_GOLD", ItemType: "Gold", CursorGraphic: "GOLD_SMALL", DropRate: 1, Value: 0},
		{ID: "IDI_SSWORD", ItemType: "Sword", MiscID: "NONE", DropRate: 1, MinMonsterLevel: 1, Value: 20},
	}

	return items.Dropper{
		Pool:  items.Pool{Items: pool},
		Env:   items.DropEnv{},
		Level: 1,
		Build: func(itemgen.MonsterItem, items.Monster, uint32) (entities.Item, error) {
			return entities.Item{Itype: 1, Seed: 7}, nil
		},
		NextSeed: func() uint32 { return 4242 },
		Discard:  func(int) {},
	}
}
