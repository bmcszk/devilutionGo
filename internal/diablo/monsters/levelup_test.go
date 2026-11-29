package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
)

// classRow is one committed class's level-up inputs: lvlLife and lvlMana as the
// loader returns them (1/64 raw units: the TSV's whole value shifted by six) and
// the four maxima CalcStatDiff reads.
type classRow struct {
	name                   string
	baseStr, baseMag       int
	baseDex, baseVit       int
	maxStr, maxMag         int
	maxDex, maxVit         int
	lvlLifeRaw, lvlManaRaw int
	startHP, startMana     int
	wantHP, wantManaMax    int
}

// TestNextPlrLevelRaisesTheHero pins NextPlrLevel (player.cpp:2363-2404) for all
// three base classes with literals hand-derived from the committed attributes.tsv
// rows: level + 1, the stat-point rule, MaxHP/MaxHPBase += lvlLife with the hit
// points refilled, MaxMana/MaxManaBase += lvlMana with the mana refilled.
func TestNextPlrLevelRaisesTheHero(t *testing.T) {
	// given the three committed class rows (lvlLife/lvlMana whole ⇒ << 6 raw)
	rows := []classRow{
		{
			name: "warrior", baseStr: 30, baseMag: 10, baseDex: 20, baseVit: 25,
			maxStr: 250, maxMag: 50, maxDex: 60, maxVit: 100,
			lvlLifeRaw: 128, lvlManaRaw: 64,
			startHP: 4480, startMana: 64,
			wantHP: 4608, wantManaMax: 128,
		},
		{
			name: "rogue", baseStr: 20, baseMag: 15, baseDex: 30, baseVit: 20,
			maxStr: 55, maxMag: 70, maxDex: 250, maxVit: 80,
			lvlLifeRaw: 128, lvlManaRaw: 128,
			startHP: 3200, startMana: 192,
			wantHP: 3328, wantManaMax: 320,
		},
		{
			name: "sorcerer", baseStr: 15, baseMag: 35, baseDex: 15, baseVit: 20,
			maxStr: 45, maxMag: 250, maxDex: 85, maxVit: 80,
			lvlLifeRaw: 64, lvlManaRaw: 128,
			startHP: 2880, startMana: 448,
			wantHP: 2944, wantManaMax: 576,
		},
	}

	// when each class row's level comes
	for _, row := range rows {
		// then the row's hand-derived post-level values hold (assertNextPlrLevel)
		t.Run(row.name, func(t *testing.T) { assertNextPlrLevel(t, row) })
	}
}

// TestNextPlrLevelUsesTheStatDiffRuleWhenTheGapIsSmall pins the CalcStatDiff
// branch: with fewer than five unspent attribute points the level SETS the points
// to the difference instead of adding five (player.cpp:2372-2376).
func TestNextPlrLevelUsesTheStatDiffRuleWhenTheGapIsSmall(t *testing.T) {
	// given a hero one point short of every class maximum
	hero := &entities.Player{
		PlrLevel: 1, BaseStr: 249, BaseMag: 49, BaseDex: 59, BaseVit: 99,
	}
	vitals := monsters.ClassVitals{MaxStr: 250, MaxMag: 50, MaxDex: 60, MaxVit: 100, LvlLife: 128, LvlMana: 64}

	// when the level comes
	monsters.NextPlrLevel(hero, vitals)

	// then the points are the remaining gap, not five
	if hero.StatPts != 4 {
		t.Fatalf("StatPts = %d after a level with a 4-point gap, want 4 (the diff)", hero.StatPts)
	}
}

// assertNextPlrLevel runs one class row through NextPlrLevel and pins every field
// the level-up writes.
func assertNextPlrLevel(t *testing.T, row classRow) {
	t.Helper()

	// given a level-1 hero of this class with StatPts already spent
	hero := &entities.Player{
		PlrLevel: 1, BaseStr: row.baseStr, BaseMag: row.baseMag,
		BaseDex: row.baseDex, BaseVit: row.baseVit,
		MaxHP: row.startHP, HitPoints: row.startHP / 2,
		MaxHPBase: row.startHP, HPBase: row.startHP / 2,
		MaxMana: row.startMana, Mana: 0, MaxManaBase: row.startMana, ManaBase: 0,
		StatPts: 0,
	}
	vitals := monsters.ClassVitals{
		LvlLife: row.lvlLifeRaw, LvlMana: row.lvlManaRaw,
		MaxStr: row.maxStr, MaxMag: row.maxMag, MaxDex: row.maxDex, MaxVit: row.maxVit,
	}

	// when the level comes
	monsters.NextPlrLevel(hero, vitals)

	// then the level, the stat points and the vitals moved as upstream orders them
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"level", int(hero.PlrLevel), 2},
		{"stat points", hero.StatPts, 5},
		{"MaxHP", hero.MaxHP, row.wantHP},
		{"HitPoints", hero.HitPoints, row.wantHP},
		{"MaxHPBase", hero.MaxHPBase, row.wantHP},
		{"HPBase", hero.HPBase, row.wantHP},
		{"MaxMana", hero.MaxMana, row.wantManaMax},
		{"Mana", hero.Mana, row.wantManaMax},
		{"MaxManaBase", hero.MaxManaBase, row.wantManaMax},
		{"ManaBase", hero.ManaBase, row.wantManaMax},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d after the level, want %d", check.name, check.got, check.want)
		}
	}
}
