package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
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
// CalcPlrInv (the derived-stat recalculation, run twice upstream) and the two
// SfxIDs are recorded deferrals: for a hero with no equipment and no spent points
// CalcPlrInv rewrites nothing NextPlrLevel touched, and the sounds are
// presentation. Home: the inventory recalculation bean and the audio bus.
func NextPlrLevel(player *entities.Player, vitals ClassVitals) {
	player.PlrLevel++

	if diff := statDiff(player, vitals); diff < 5 {
		player.StatPts = diff
	} else {
		player.StatPts += 5
	}

	player.MaxHP += vitals.LvlLife
	player.HitPoints = player.MaxHP
	player.MaxHPBase += vitals.LvlLife
	player.HPBase = player.MaxHPBase

	player.MaxMana += vitals.LvlMana
	player.MaxManaBase += vitals.LvlMana

	if player.IFlags&noManaEffect == 0 {
		player.Mana = player.MaxMana
		player.ManaBase = player.MaxManaBase
	}
}

// statDiff is CalcStatDiff (player.cpp:2352-2361): the sum over the four
// attributes of the class maximum minus the hero's base value.
func statDiff(player *entities.Player, vitals ClassVitals) int {
	return (vitals.MaxStr - player.BaseStr) + (vitals.MaxMag - player.BaseMag) +
		(vitals.MaxDex - player.BaseDex) + (vitals.MaxVit - player.BaseVit)
}
