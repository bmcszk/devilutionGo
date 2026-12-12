// Package progression is the generic ARPG experience and level-up FLOW: award
// experience for a kill, scale it by the level difference, cap it, and raise the
// character as many levels as the award buys (ADR-022).
//
// What is NOT here: any game's numbers. The level ladder, the scaling rule, the
// award cap and the stat-point rule are interfaces the game implements; Diablo's
// are in internal/diablo/gamedata/experience. The FLOW is what every ARPG shares.
package progression

import (
	"math/bits"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// Ladder is the level → experience ladder: how much experience a character needs to
// reach a level, and the highest level a character can reach.
type Ladder interface {
	// MaxLevel is the highest reachable character level.
	MaxLevel() int
	// ThresholdForLevel is the experience needed to reach level.
	ThresholdForLevel(level int) uint32
}

// ScalePolicy is how one kill's experience is scaled and capped. Every factor here
// is the game's: a party-share rule, a level-difference multiplier, a power-levelling
// cap, whatever that game does.
type ScalePolicy interface {
	// Scale applies the game's multiplier for a level difference.
	Scale(experience uint32, levelDelta int) uint32
	// Cap clamps an award for a character of the given level.
	Cap(award uint32, level int) uint32
}

// StatPointRule is how many stat points one level-up hands out, given the hero's
// remaining gap to its class maxima.
type StatPointRule interface {
	// Points is the number of stat points to add for this level-up.
	Points(gap int) int
}

// Vitals is one class's level-up inputs: the per-level pools a class adds and the
// four attribute ceilings the stat-point rule reads. It is a value, not a table
// lookup, so the flow needs no class data.
type Vitals struct {
	// LvlLife and LvlMana are the class's per-level gains, in the game's raw scale.
	LvlLife, LvlMana int
	// MaxStr, MaxMag, MaxDex and MaxVit are the class attribute ceilings.
	MaxStr, MaxMag, MaxDex, MaxVit int
}

// Policy bundles the game's progression rules: the ladder, the scaling, the stat
// points and the vitals. Every field is required; a game supplies all four.
type Policy struct {
	// Ladder is the experience ladder.
	Ladder Ladder
	// Scale is the award scaling and cap (nil means "no scaling and no cap").
	Scale ScalePolicy
	// StatPoints is the stat-point rule.
	StatPoints StatPointRule
	// Vitals is the class's level-up inputs.
	Vitals Vitals
	// KeepsMana reports that a level-up must NOT refill the mana pool (Diablo: an
	// ItemSpecialEffect::NoMana item). nil means "always refill", which is what a
	// barebones ARPG wants.
	KeepsMana func(hero *entities.Player) bool
}

// Award is one kill's award inputs.
type Award struct {
	// Experience is the monster's base award.
	Experience uint32
	// LevelDelta is the monster's level minus the killer's level.
	LevelDelta int
	// Alive reports that the killer still has life: a dead character earns nothing.
	Alive bool
}

// Progress is the character's experience state after an award.
type Progress struct {
	// Experience is the character's new experience total.
	Experience uint32
	// Level is its new character level.
	Level int
	// Share is the award before scaling: the monster's experience divided between
	// the killers.
	Share uint32
	// Levels holds each level the award bought, in the order they were gained.
	Levels []int
}

// Register wires the experience award as the SECOND handler on an attack command:
// the attack handler records the kills and this one awards them, in the SAME pass
// (ADR-018 law 3).
func Register(k *kernel.Kernel, reg *monsters.Registry, hero *entities.Player, policy Policy) {
	RegisterOn(k, kernel.KindMouseAttack, reg, hero, policy)
}

// RegisterOn is Register over the pass that actually KILLS: a driver whose blow
// runs inside the hero's own per-tick pass (DoAttack's action frame) awards there,
// because the award must land in the pass the kill happened in, not a later one.
func RegisterOn(
	k *kernel.Kernel, kind kernel.Kind, reg *monsters.Registry, hero *entities.Player, policy Policy,
) {
	k.Register(kind, handler(reg, hero, policy))
}

// AwardFor computes one kill's progress without touching the hero, so the flow is
// testable and a caller can apply it itself.
func AwardFor(hero *entities.Player, victim *entities.Monster, typeRow monsters.Type, policy Policy) (Progress, bool) {
	share, mine := SplitExperience(
		typeRow.Experience, bits.OnesCount8(uint8(victim.WhoHit)), victim.WhoHit&int8(1<<monsters.MyPlayerID) != 0,
	)
	if !mine {
		return Progress{}, false
	}

	progress := advance(Progress{Experience: hero.Experience, Level: int(hero.Level)}, Award{
		Experience: share, LevelDelta: typeRow.Level - int(hero.Level), Alive: hero.HitPoints > 0,
	}, policy)
	progress.Share = share

	return progress, true
}

// Apply runs one award through the flow: scaling, capping, then the level loop. It is
// the FLOW without an entity, so a caller that owns the write-back (and any callback
// a level-up needs) can run it.
func Apply(progress Progress, award Award, policy Policy) Progress {
	return advance(progress, award, policy)
}

// SplitExperience divides one monster's award between the players in its kill mask:
// the local player's share is awarded only when the local player is in the mask.
func SplitExperience(experience uint32, players int, mine bool) (share uint32, awarded bool) {
	if players == 0 {
		return 0, false
	}

	return experience / uint32(players), mine
}

// ApplyHero writes one award's progress onto the hero: the experience total, the
// character level and every level-up the award bought, in order.
func ApplyHero(hero *entities.Player, progress Progress, policy Policy) {
	for range progress.Levels {
		LevelUp(hero, policy)
	}

	hero.Experience = progress.Experience
	hero.Level = uint8(progress.Level)
}

// LevelUp raises one character level: the stat-point rule, the per-level life and
// mana gains, and the pools refilled. The details are the game's; the SEQUENCE is
// this flow's.
func LevelUp(hero *entities.Player, policy Policy) {
	hero.Level++
	hero.StatPts += policy.StatPoints.Points(StatGap(hero, policy.Vitals))

	hero.MaxHP += policy.Vitals.LvlLife
	hero.HitPoints = hero.MaxHP
	hero.MaxHPBase += policy.Vitals.LvlLife
	hero.HPBase = hero.MaxHPBase

	hero.MaxMana += policy.Vitals.LvlMana
	hero.MaxManaBase += policy.Vitals.LvlMana

	if policy.KeepsMana == nil || !policy.KeepsMana(hero) {
		hero.Mana = hero.MaxMana
		hero.ManaBase = hero.MaxManaBase
	}
}

// StatGap is the sum over the four attributes of the class ceiling minus the hero's
// base value: the number a stat-point rule reads.
func StatGap(hero *entities.Player, vitals Vitals) int {
	return (vitals.MaxStr - hero.BaseStr) + (vitals.MaxMag - hero.BaseMag) +
		(vitals.MaxDex - hero.BaseDex) + (vitals.MaxVit - hero.BaseVit)
}

// handler drains the kills the attack handler recorded in this command's chain and
// awards each one. One attack targets one id, so the drain holds at most one
// monster; the loop keeps the order explicit.
func handler(reg *monsters.Registry, hero *entities.Player, policy Policy) kernel.Handler {
	return func(kernel.Command, *kernel.Streams) []kernel.Event {
		events := make([]kernel.Event, 0, 1)

		for _, id := range reg.DrainDied() {
			events = append(events, awardKill(reg, hero, id, policy)...)
		}

		return events
	}
}

// awardKill awards one killed monster and announces it: the share, then the scaling
// and level loop, then the level-ups. A player's summon awards nothing.
func awardKill(reg *monsters.Registry, hero *entities.Player, id int, policy Policy) []kernel.Event {
	victim, typeRow, ok := reg.Target(id)
	if !ok || victim.Summoned {
		return nil
	}

	progress, awarded := AwardFor(hero, victim, typeRow, policy)
	if !awarded {
		return nil
	}

	ApplyHero(hero, progress, policy)

	events := make([]kernel.Event, 0, 1+len(progress.Levels))
	events = append(events, kernel.Event{
		Kind: kernel.KindExperienceGained, A: int32(progress.Share), B: int32(progress.Experience),
	})

	for _, level := range progress.Levels {
		events = append(events, kernel.Event{Kind: kernel.KindLevelUp, A: int32(level)})
	}

	return events
}

// apply runs one award through the flow: scaling, capping, then the level loop.
func advance(progress Progress, award Award, policy Policy) Progress {
	if !award.Alive || progress.Level >= policy.Ladder.MaxLevel() {
		return progress
	}

	scaled := award.Experience
	if policy.Scale != nil {
		scaled = policy.Scale.Cap(policy.Scale.Scale(award.Experience, award.LevelDelta), progress.Level)
	}

	// The remaining cap is a uint32 subtraction so it wraps like the original;
	// a validator clamps the stored value afterwards.
	remaining := policy.Ladder.ThresholdForLevel(policy.Ladder.MaxLevel()) - progress.Experience
	progress.Experience += min(scaled, remaining)

	for progress.Level < policy.Ladder.MaxLevel() &&
		progress.Experience >= policy.Ladder.ThresholdForLevel(progress.Level) {
		progress.Level++
		progress.Levels = append(progress.Levels, progress.Level)
	}

	return progress
}
