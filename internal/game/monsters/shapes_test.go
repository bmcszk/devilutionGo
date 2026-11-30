package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// TestPlaceTypeWordsCopiesTheTypeRow pins the stat words every placement copies off
// its type row (monster.cpp:195-278's non-content half): the aggression driver, both
// damage word pairs and the armour the damage formula reads.
//
// Distinct values per field, so a swapped or dropped assignment changes the answer.
func TestPlaceTypeWordsCopiesTheTypeRow(t *testing.T) {
	// given a monster with stale words and a type row with distinct values
	monster := &entities.Monster{
		Intelligence: 1, MinDamage: 1, MaxDamage: 1,
		MinDamageSpecial: 1, MaxDamageSpecial: 1, ArmorClass: 1,
	}
	spec := monsters.Type{
		Intelligence: 9, MinDamage: 3, MaxDamage: 7,
		MinDamageSpecial: 11, MaxDamageSpecial: 13, Armour: 17,
	}

	// when the type words are written onto the monster
	monsters.PlaceTypeWords(monster, spec)

	// then every word carries the row's value
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"intelligence", int(monster.Intelligence), 9},
		{"min damage", int(monster.MinDamage), 3},
		{"max damage", int(monster.MaxDamage), 7},
		{"min damage special", int(monster.MinDamageSpecial), 11},
		{"max damage special", int(monster.MaxDamageSpecial), 13},
		{"armour class", int(monster.ArmorClass), 17},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

// TestHitPointRuleRollShape pins the generic hit-point roll: ONE draw over the type's
// range, shifted into the game's scale, and halved with a floor of one WHOLE hit
// point only when the rule asks for it.
func TestHitPointRuleRollShape(t *testing.T) {
	// given a type whose range is 1..4 and the rules over it
	spec := monsters.Type{MinHP: 1, MaxHP: 4}

	tests := []struct {
		name string
		rule monsters.HitPointRule
		roll int
		want int
	}{
		{
			name: "single-player floors the halved minimum",
			rule: monsters.HitPointRule{Shift: 6, Halve: true}, roll: 0, want: 64,
		},
		{
			name: "single-player halves a two-point roll",
			rule: monsters.HitPointRule{Shift: 6, Halve: true}, roll: 1, want: 64,
		},
		{
			name: "single-player halves a four-point roll",
			rule: monsters.HitPointRule{Shift: 6, Halve: true}, roll: 3, want: 128,
		},
		{name: "multiplayer skips the halving", rule: monsters.HitPointRule{Shift: 6}, roll: 3, want: 256},
		{name: "another scale shifts differently", rule: monsters.HitPointRule{Shift: 2}, roll: 3, want: 16},
	}

	// when each rule rolls its row
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the rule draws, it asks for the type's range
			got := test.rule.Roll(spec, scriptedDraw(t, test.roll, spec.MaxHP-spec.MinHP+1))

			// then the scaled word holds
			if got != test.want {
				t.Fatalf("Roll = %d, want %d", got, test.want)
			}
		})
	}

	// then the table exercises both the halving and the plain roll
	if tests[2].rule.Halve == tests[3].rule.Halve {
		t.Fatal("the table does not exercise both variants")
	}
}

// TestHardHitRuleThreshold pins the generic stagger shape: a blow is hard when its
// whole-hit-point damage reaches the monster's level plus the margin.
func TestHardHitRuleThreshold(t *testing.T) {
	// given Diablo's scale and a two-level margin
	rule := monsters.HardHitRule{Shift: 6, Margin: 3}

	tests := []struct {
		name   string
		level  int
		damage int
		want   bool
	}{
		{name: "level 1 takes 4 whole points", level: 1, damage: 4 << 6, want: true},
		{name: "level 1 survives 3 whole points", level: 1, damage: 3<<6 + 63, want: false},
		{name: "level 5 needs 8 whole points", level: 5, damage: 8 << 6, want: true},
		{name: "a wider margin needs more", level: 1, damage: 4 << 6, want: true},
	}

	// when each damage word is judged
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the rule answers
			got := rule.Hits(test.level, test.damage)

			// then the threshold holds
			if got != test.want {
				t.Fatalf("Hits(level %d, damage %d) = %v, want %v", test.level, test.damage, got, test.want)
			}
		})
	}

	// then the margin really is the term that decides: one more refuses the same blow
	wider := monsters.HardHitRule{Shift: 6, Margin: rule.Margin + 1}

	if wider.Hits(1, 4<<6) {
		t.Fatal("a wider margin admitted a four-point blow at level 1")
	}
}

// scriptedDraw answers value and refuses any bound but wantBound, so a rule that
// draws out of range fails loudly instead of rolling forever.
func scriptedDraw(t *testing.T, value, wantBound int) func(int) int {
	t.Helper()

	return func(bound int) int {
		if bound != wantBound {
			t.Fatalf("draw bound = %d, want %d (MaxHP-MinHP+1)", bound, wantBound)
		}

		return value
	}
}
