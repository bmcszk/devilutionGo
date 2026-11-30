package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// The mode and goal ordinals this pack writes, hand-derived from monster.h (the
// MonsterMode enum at :77-99 and MonsterGoal at :121). They are the one place the
// numbers are written down outside adapter.go, so a config var that drifts from the
// enum fails here.
const (
	wantModeDeath     = 6
	wantModePetrified = 15
	wantGoalNone      = 0
)

// TestTheDeathStateWritesTheModeOrdinals pins the state shape this pack configures:
// a kill enters MonsterMode::Death with MonsterGoal::None and clears var1, while a
// PETRIFIED monster keeps its mode (monster.cpp:4008-4037) and still carries no goal.
//
// The ordinals are content (adapter.go's modeState), so this test is what stops a
// constant that is fed into the generic shape from silently becoming another mode.
func TestTheDeathStateWritesTheModeOrdinals(t *testing.T) {
	tests := []struct {
		name     string
		mode     uint8
		wantMode uint8
	}{
		{name: "a standing monster dies", mode: 0, wantMode: wantModeDeath},
		{name: "a petrified monster keeps its mode", mode: wantModePetrified, wantMode: wantModePetrified},
	}

	// when each mode runs through the death hook the kill path calls
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// given a monster in the case's mode, with state a kill must clear
			monster := &entities.Monster{Mode: test.mode, Var1: 7, Goal: 5}

			// when the lethal blow settles through the production handler
			newCombatSim(t, 0, 2, 50).settleKill(t, monster)

			// then the content's death state holds
			assertDeathState(t, monster, test.wantMode)
		})
	}

	// then the petrified ordinal is not the death ordinal, so the table above
	// exercises the branch rather than repeating one answer
	if wantModePetrified == wantModeDeath {
		t.Fatal("the table does not exercise two different modes")
	}
}

// assertDeathState reports every word a kill writes: the mode, MonsterGoal::None and
// a cleared var1.
func assertDeathState(t *testing.T, monster *entities.Monster, wantMode uint8) {
	t.Helper()

	if monster.Mode != wantMode {
		t.Fatalf("Mode = %d after the kill, want %d", monster.Mode, wantMode)
	}

	if monster.Goal != wantGoalNone {
		t.Fatalf("Goal = %d after the kill, want %d (MonsterGoal::None)", monster.Goal, wantGoalNone)
	}

	if monster.Var1 != 0 {
		t.Fatalf("Var1 = %d after the kill, want 0", monster.Var1)
	}
}

// settleKill runs one lethal attack command through a sim's kernel, with the case's
// monster placed where the registry's slot 0 stands.
func (s *combatSim) settleKill(t *testing.T, monster *entities.Monster) {
	t.Helper()

	id := placeFallenOne(t, s)
	placed, ok := s.reg.At(id)
	if !ok {
		t.Fatalf("At(%d): the placed monster is gone", id)
	}

	placed.Mode, placed.Var1, placed.Goal = monster.Mode, monster.Var1, monster.Goal

	attackOnce(s, id)

	// the case's monster now carries what the kill wrote, so the caller asserts on it
	*monster = *placed
}
