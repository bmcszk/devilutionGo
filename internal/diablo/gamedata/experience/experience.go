// Package experience holds Diablo's experience CONTENT for the generic
// progression flow in internal/game/progression (ADR-022): the level ladder, the
// _addExperience scaling factors and the CalcStatDiff stat-point rule.
//
// The FLOW (award → scale → cap → level loop) is generic and lives in
// game/progression. This package supplies the numbers and implements the flow's
// policy interfaces.
package experience

import (
	"math"

	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/game/progression"
)

// levelFactorDivisor is the 1 + levelDelta/10.0 multiplier (player.cpp:2415).
const levelFactorDivisor = 10.0

// multiplayerLevelFactor is the 200 * level power-levelling cap
// (player.cpp:2423).
const multiplayerLevelFactor = 200

// lowLevelCapDivisor is the threshold/20 cap for characters below level 6
// (player.cpp:2423).
const lowLevelCapDivisor = 20

// statPointsPerLevel is the CalcStatDiff 5-point rule (player.cpp:2372-2376).
const statPointsPerLevel = 5

// Thresholds is the level → experience ladder loaded from Experience.tsv
// (playerdat.cpp:35-70 ExperienceData; txtdata.ExperienceThresholds).
type Thresholds interface {
	// MaxLevel is getMaxCharacterLevel.
	MaxLevel() int
	// ThresholdForLevel is GetNextExperienceThresholdForLevel: the experience
	// needed to reach level, 0 for level 0.
	ThresholdForLevel(level int) uint32
}

// StatPoints is CalcStatDiff's stat-point rule (player.cpp:2352-2376): five points
// while the class maxima leave room for them, the remaining gap otherwise.
type StatPoints struct{}

// Scaling is Diablo's award scaling and cap as the generic flow's policy
// (_addExperience, player.cpp:2407-2445): the 1 + Δlevel/10 multiplier, then the
// two multiplayer power-levelling caps the SimFlags gates.
type Scaling struct {
	// Flags are the game-mode flags: SimFlags.Multiplayer enables the caps
	// (player.cpp:2420-2426).
	Flags enums.SimFlags
	// Ladder is the ladder the low-level cap divides.
	Ladder Thresholds
}

// Scale applies the level-difference multiplier (player.cpp:2415) with the clamp to
// the uint32 range.
func (Scaling) Scale(award uint32, levelDelta int) uint32 {
	scaled := float64(award) * (1 + float64(levelDelta)/levelFactorDivisor)
	if scaled <= 0 {
		return 0
	}

	if scaled >= math.MaxUint32 {
		return math.MaxUint32
	}

	return uint32(int64(scaled))
}

// Cap applies the multiplayer power-levelling caps (player.cpp:2420-2426): the
// threshold/20 low-level cap and the 200×level cap, both only in multiplayer.
func (s Scaling) Cap(award uint32, level int) uint32 {
	if !s.Flags.Multiplayer || s.Ladder == nil {
		return award
	}

	award = min(award, s.Ladder.ThresholdForLevel(level)/lowLevelCapDivisor)

	return min(award, uint32(multiplayerLevelFactor*level))
}

// AddExperience runs the generic flow with Diablo's policies over one award and
// invokes levelUp once per level gained; it is the compatibility shim the callers
// that predate the split use (internal/gameplay re-exports it).
func AddExperience(
	p progression.Progress, a progression.Award, t Thresholds, flags enums.SimFlags, levelUp func(level int),
) progression.Progress {
	after := progression.Apply(p, a, progression.Policy{
		Ladder: t, Scale: Scaling{Flags: flags, Ladder: t}, StatPoints: StatPoints{},
	})

	if levelUp != nil {
		for _, level := range after.Levels {
			levelUp(level)
		}
	}

	return after
}

// Points reports the stat points one level-up adds for a gap of gap.
func (StatPoints) Points(gap int) int {
	if gap < statPointsPerLevel {
		return gap
	}

	return statPointsPerLevel
}

// SplitMonsterExperience is AddPlrMonstExper's share rule (player.cpp:2446-2460):
// the monster's experience is shared evenly between the players in the kill mask,
// and a partial share is awarded only when the local player is in it.
func SplitMonsterExperience(experience uint32, players int, mine bool) (share uint32, awarded bool) {
	return progression.SplitExperience(experience, players, mine)
}
