package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// TestHardHitThresholds pins IsHardHit's threshold and its Sneak-family override
// (monster.cpp:986-998): a blow is hard when `(damage >> 6) >= level + 3`, and the
// four FEAR_AURA rows take every blow as hard.
func TestHardHitThresholds(t *testing.T) {
	// given a level-1 monster and a level-5 one
	levelOne, levelFive := &entities.Monster{}, &entities.Monster{}

	tests := []struct {
		name    string
		monster *entities.Monster
		level   int
		damage  int
		want    bool
	}{
		{name: "level 1 takes 4 whole points", monster: levelOne, level: 1, damage: 4 << 6, want: true},
		{name: "level 1 survives 3 whole points", monster: levelOne, level: 1, damage: 3<<6 + 63, want: false},
		{name: "level 5 needs 8 whole points", monster: levelFive, level: 5, damage: 8 << 6, want: true},
		{name: "level 5 survives 7", monster: levelFive, level: 5, damage: 7 << 6, want: false},
		{
			name: "a Sneak takes a one-point blow as hard", monster: &entities.Monster{LevelType: 29},
			level: 9, damage: 1, want: true,
		},
	}

	// when each case resolves through the policy
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the policy runs
			got := monsters.HardHit(test.level, test.monster, test.damage)

			// then it matches the hand-derived answer
			if got != test.want {
				t.Fatalf("HardHit(level %d, damage %d) = %v, want %v", test.level, test.damage, got, test.want)
			}
		})
	}

	// then the two levels really are distinct rows of the table, so the threshold
	// move is exercised rather than repeated
	if tests[0].level == tests[2].level {
		t.Fatal("the table does not exercise two different monster levels")
	}
}
