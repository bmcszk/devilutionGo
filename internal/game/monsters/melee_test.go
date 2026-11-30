package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// TestMeleeToHitSumsEveryTerm pins GetMeleePiercingToHit (player.h:583-590) term by
// term: level + dexterity/2 + the item bonus + the class's base + the armour-pierce
// bonus.
//
// Every term is non-zero and distinct in the fixture, so dropping or reordering one
// changes the answer — the Diablo pack's own fixtures carry zero gear bonuses, which
// would let a lost term pass.
func TestMeleeToHitSumsEveryTerm(t *testing.T) {
	// given a hero whose five terms are all non-zero
	hero := &entities.Player{Level: 7, Dexterity: 30, IBonusToHit: 11, IEnAc: 5}

	tests := []struct {
		name string
		base int
		want int
	}{
		{name: "no class base", base: 0, want: 7 + 15 + 11 + 0 + 5},
		{name: "a class base adds its own term", base: 70, want: 7 + 15 + 11 + 70 + 5},
	}

	// when each base runs through the shape
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the shape answers for this base
			got := monsters.MeleeToHit(hero, test.base)

			// then the term-by-term sum holds
			if got != test.want {
				t.Fatalf("MeleeToHit = %d, want %d", got, test.want)
			}
		})
	}

	// then the table really varies the class-base term, so the sum is exercised twice
	if tests[0].base == tests[1].base {
		t.Fatal("the table does not exercise a non-zero class base")
	}
}

// TestArmorPierceFloorsAtZero pins CalculateArmorPierce (player.h:655-676): the
// target's armour, never negative.
func TestArmorPierceFloorsAtZero(t *testing.T) {
	tests := []struct {
		name   string
		armour int
		want   int
	}{
		{name: "an unarmoured target pierces nothing", armour: 0, want: 0},
		{name: "a negative armour class is floored", armour: -40, want: 0},
		{name: "a positive armour class passes through", armour: 25, want: 25},
	}

	// when each armour class runs through the pierce rule
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the rule answers for this armour class
			got := monsters.ArmorPierce(test.armour)

			// then the floor holds
			if got != test.want {
				t.Fatalf("ArmorPierce(%d) = %d, want %d", test.armour, got, test.want)
			}
		})
	}

	// then the table covers a negative class, so the floor branch is reached
	if tests[1].armour >= 0 {
		t.Fatal("the table never exercises a negative armour class")
	}
}

// TestMeleeShapeDerivesTheHeroWords pins the FIELD MAPPING the shape performs: which
// entity word becomes which attack input, and that only the shape's own petrified
// ordinal sets Petrified.
func TestMeleeShapeDerivesTheHeroWords(t *testing.T) {
	// given a hero with distinct gear words and a target in the stand mode
	hero := &entities.Player{
		Class: 1, Level: 3, Dexterity: 20, IBonusToHit: 2, IEnAc: 1,
		IMinDam: 4, IMaxDam: 9, IBonusDam: 13, IBonusDamMod: 17, DamageMod: 19,
	}
	target := &entities.Monster{Mode: 0, ArmorClass: 12}

	// when the shape derives the attack's hero-side inputs
	words := monsters.MeleeShape{BaseToHit: 70, Petrified: 15}.Words(hero, target)

	// then every word maps where it belongs
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"class", words.Class, 1},
		{"level", words.Level, 3},
		{"to-hit", words.ToHitBonus, 3 + 10 + 2 + 70 + 1},
		{"armour pierce", words.ArmorPierce, 12},
		{"min damage", words.MinDam, 4},
		{"max damage", words.MaxDam, 9},
		{"bonus damage percent", words.BonusDamPct, 13},
		{"bonus damage mod", words.BonusDamMod, 17},
		{"damage mod", words.DamageMod, 19},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}

	// and a monster in the stand mode is not petrified
	if words.Petrified {
		t.Fatal("a monster in the stand mode was reported petrified")
	}

	// while the shape's petrified ordinal is what flips that flag
	target.Mode = 15
	petrifying := monsters.MeleeShape{Petrified: 15}

	if !petrifying.Words(hero, target).Petrified {
		t.Fatal("a monster in the petrified mode was not reported petrified")
	}
}
