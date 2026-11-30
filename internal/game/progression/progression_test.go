package progression_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/progression"
)

// ladder is a linear experience ladder: level n costs n*step, up to max.
type ladder struct {
	max  int
	step uint32
}

// fixedPoints is a stat-point rule that always answers points.
type fixedPoints int

// doubleAndCapAt12 is a scale policy that doubles an award and caps it at 12.
type doubleAndCapAt12 struct{}

// TestAwardRaisesTheCharacterThroughTheInjectedLadder pins the FLOW without any
// game's content: the progress is awarded, scaled by nothing, capped by nothing, and
// the ladder's thresholds decide when the level rises.
func TestAwardRaisesTheCharacterThroughTheInjectedLadder(t *testing.T) {
	// given a hero 5 experience from its first level and a ladder that asks for 10
	policy := testPolicy(10)
	hero := heroWith(5)

	// when a 10-point award lands
	progress, ok := progression.AwardFor(hero, victim(), row(10), policy)

	// then the total is the award plus the old experience and the level rose
	if !ok {
		t.Fatal("AwardFor reported no award, want the local player's share")
	}

	if progress.Experience != 15 || progress.Level != 2 {
		t.Fatalf("progress = (%d xp, level %d), want (15,2)", progress.Experience, progress.Level)
	}

	if len(progress.Levels) != 1 || progress.Levels[0] != 2 {
		t.Fatalf("levels = %v, want [2]", progress.Levels)
	}
}

// TestApplyHeroWritesTheProgressOntoTheHero pins the write-back: the experience, the
// level and every level-up the award bought, in order.
func TestApplyHeroWritesTheProgressOntoTheHero(t *testing.T) {
	// given a ladder where reaching level n costs 10n, so one 20-point award from
	// level 1 buys level 2 AND level 3 (the loop spends the threshold at each level
	// it passes, which is upstream's `while` in _addExperience)
	policy := testPolicy(10)
	hero := heroWith(0)
	policy.Vitals = progression.Vitals{LvlLife: 64, LvlMana: 32, MaxStr: 250, MaxMag: 50, MaxDex: 60, MaxVit: 100}

	// when a 20-point award runs through the flow and is applied
	progress, ok := progression.AwardFor(hero, victim(), row(20), policy)
	if !ok {
		t.Fatal("AwardFor reported no award")
	}

	progression.ApplyHero(hero, progress, policy)

	// then both level-ups landed in order and the pools grew by the injected vitals
	// twice (heroWith starts at MaxHP 64 / MaxMana 8)
	if len(progress.Levels) != 2 || progress.Levels[0] != 2 || progress.Levels[1] != 3 {
		t.Fatalf("levels = %v, want [2 3]", progress.Levels)
	}

	if hero.Level != 3 || hero.MaxHP != 64+2*64 || hero.MaxMana != 8+2*32 {
		t.Fatalf("level/pools = (%d,%d,%d), want (3,192,72)", hero.Level, hero.MaxHP, hero.MaxMana)
	}
}

// TestScaleAndCapComeFromThePolicy pins both content policies: the scale multiplies
// and the cap clamps, and the flow applies them in that order.
func TestScaleAndCapComeFromThePolicy(t *testing.T) {
	// given a policy that doubles an award and caps it at 12
	policy := testPolicy(1000)
	policy.Scale = doubleAndCapAt12{}

	// when a 10-point award lands
	progress, ok := progression.AwardFor(heroWith(0), victim(), row(10), policy)

	// then the scaled 20 was capped back to 12
	if !ok || progress.Experience != 12 {
		t.Fatalf("progress = %+v (awarded %t), want 12 experience: 10 doubled then capped", progress, ok)
	}

	if progress.Share != 10 {
		t.Fatalf("Share = %d, want the unscaled 10 the event announces", progress.Share)
	}
}

// TestDeadHeroEarnsNothing pins the liveness gate: a dead character's award is a
// no-op, which is the one rule every ARPG shares here.
func TestDeadHeroEarnsNothing(t *testing.T) {
	// given a hero with no life left
	hero := heroWith(0)
	hero.HitPoints = 0

	// when an award lands
	progress, ok := progression.AwardFor(hero, victim(), row(10), testPolicy(10))

	// then nothing was awarded
	if !ok || progress.Experience != 0 || len(progress.Levels) != 0 {
		t.Fatalf("progress = %+v (awarded %t), want no experience", progress, ok)
	}
}

// TestStatPointsComeFromTheRule pins the stat-point rule as injected content: the
// flow adds exactly what the rule answers.
func TestStatPointsComeFromTheRule(t *testing.T) {
	// given a rule that always hands out 3 points and a fresh hero
	policy := testPolicy(100)
	policy.StatPoints = fixedPoints(3)
	hero := heroWith(0)

	// when one level-up runs
	progression.LevelUp(hero, policy)

	// then the rule's 3 points landed
	if hero.StatPts != 3 {
		t.Fatalf("StatPts = %d, want the rule's 3", hero.StatPts)
	}
}

// TestKeepsManaIsThePolicysChoice pins the mana-refill hook: a hero the hook protects
// keeps its mana pool on level-up.
func TestKeepsManaIsThePolicysChoice(t *testing.T) {
	// given a policy that keeps the pool and a hero with a partly spent pool
	policy := testPolicy(100)
	policy.Vitals = progression.Vitals{LvlMana: 32}
	policy.KeepsMana = func(*entities.Player) bool { return true }
	hero := heroWith(0)
	hero.Mana = 1
	hero.MaxMana = 8

	// when one level-up runs
	progression.LevelUp(hero, policy)

	// then the maximum grew but the pool kept its spent value
	if hero.MaxMana != 40 || hero.Mana != 1 {
		t.Fatalf("mana = (%d of %d), want (1 of 40): the hook kept the pool", hero.Mana, hero.MaxMana)
	}
}

// testPolicy is the smallest progression policy: a ladder whose every level costs
// step experience, no scaling and five stat points.
func testPolicy(step uint32) progression.Policy {
	return progression.Policy{
		Ladder:     ladder{max: 10, step: step},
		StatPoints: fixedPoints(5),
	}
}

// victim is a monster killed by the local hero: the kill mask carries the local
// player's bit, which is what makes the share awardable.
func victim() *entities.Monster {
	return &entities.Monster{WhoHit: int8(1 << monsters.MyPlayerID)}
}

// row is one monster type worth experience at a level.
func row(experience uint32) monsters.Type {
	return monsters.Type{Experience: experience, Level: 1}
}

// heroWith is a live hero at level with experience and no stat points.
func heroWith(experience uint32) *entities.Player {
	return &entities.Player{
		Level: 1, Experience: experience,
		HitPoints: 64, MaxHP: 64, Mana: 8, MaxMana: 8,
	}
}

// MaxLevel implements progression.Ladder.
func (l ladder) MaxLevel() int { return l.max }

// ThresholdForLevel implements progression.Ladder.
func (l ladder) ThresholdForLevel(level int) uint32 { return uint32(level) * l.step }

// Points implements progression.StatPointRule.
func (f fixedPoints) Points(int) int { return int(f) }

// Scale implements progression.ScalePolicy.
func (doubleAndCapAt12) Scale(award uint32, _ int) uint32 { return award * 2 }

// Cap implements progression.ScalePolicy.
func (doubleAndCapAt12) Cap(award uint32, _ int) uint32 { return min(award, 12) }
