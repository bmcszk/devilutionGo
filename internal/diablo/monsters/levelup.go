package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/experience"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/progression"
)

// noManaEffect is ItemSpecialEffect::NoMana (tables/itemdat.h:411): a hero wearing
// a no-mana item keeps its mana pool on level-up instead of refilling it.
const noManaEffect uint32 = 1 << 27

// ClassVitals is one class row's level-up inputs: the per-level life and mana the
// class adds (lvlLife/lvlMana, already in the 1/64 raw scale the committed loader
// returns) and the four attribute maxima CalcStatDiff reads. They are injected so
// the rule is testable without the class table.
type ClassVitals struct {
	// LvlLife and LvlMana are the class's per-level gains in 1/64 raw units
	// (playerdat.hpp:78-82 Fixed10_6).
	LvlLife, LvlMana int
	// MaxStr, MaxMag, MaxDex and MaxVit are the class attribute ceilings
	// (GetMaximumAttributeValue, player.cpp:1626-1640).
	MaxStr, MaxMag, MaxDex, MaxVit int
}

// NextPlrLevel ports NextPlrLevel (player.cpp:2363-2404): the character level, the
// stat-point rule, the per-level life and mana gains with the pools refilled.
//
// The SEQUENCE is the generic flow (game/progression.LevelUp); this function is
// Diablo's entry point to it, supplying CalcStatDiff's 5-point rule, the class
// vitals and the no-mana item rule.
//
// CalcPlrInv (the derived-stat recalculation, run twice upstream) and the two
// SfxIDs are recorded deferrals: for a hero with no equipment and no spent points
// CalcPlrInv rewrites nothing NextPlrLevel touched, and the sounds are
// presentation. Home: the inventory recalculation bean and the audio bus.
func NextPlrLevel(player *entities.Player, vitals ClassVitals) {
	progression.LevelUp(player, Policy(vitals))
}

// Policy builds the generic flow's progression policy from one class's vitals:
// CalcStatDiff's stat-point rule and the no-mana item rule, both Diablo content.
func Policy(vitals ClassVitals) progression.Policy {
	return progression.Policy{
		StatPoints: experience.StatPoints{},
		Vitals: progression.Vitals{
			LvlLife: vitals.LvlLife, LvlMana: vitals.LvlMana,
			MaxStr: vitals.MaxStr, MaxMag: vitals.MaxMag, MaxDex: vitals.MaxDex, MaxVit: vitals.MaxVit,
		},
		KeepsMana: func(hero *entities.Player) bool { return hero.IFlags&noManaEffect != 0 },
	}
}
