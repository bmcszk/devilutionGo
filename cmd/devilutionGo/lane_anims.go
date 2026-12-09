package main

import "github.com/bmcszk/devilutionGo/internal/game/player"

// laneAnimSource is the AnimSource SetPlrAnims copies. The untagged default is
// the warrior-only boot source below; the windowed boot installs the data-built
// class source (classdat_anim_source.go), the same indirection lanePackSource
// uses for the starting pack.
var laneAnimSource player.AnimSource = bootAnimSource{}

// bootAnimSource is the boot's class animation row: the warrior class and no
// other, which is the only class the first demo raises.
type bootAnimSource struct{}

// AnimRow implements player.AnimSource: the warrior's committed
// animations.tsv row (internal/testdata/gamedata/classes/warrior/animations.tsv,
// read by internal/diablo/txtdata's loader test at
// internal/diablo/txtdata/classes_test.go:225-241). The numbers are the
// fixture's; the untagged build links no scene data pipeline, which is why they
// are typed here rather than read.
func (bootAnimSource) AnimRow(class int) (player.AnimRow, bool) {
	if class != 0 {
		return player.AnimRow{}, false
	}

	return player.AnimRow{
		UnarmedFrames: 16, UnarmedActionFrame: 9,
		UnarmedShieldFrames: 16, UnarmedShieldActionFrame: 9,
		SwordFrames: 16, SwordActionFrame: 9,
		SwordShieldFrames: 16, SwordShieldActionFrame: 9,
		BowFrames: 16, BowActionFrame: 11,
		AxeFrames: 20, AxeActionFrame: 10,
		MaceFrames: 16, MaceActionFrame: 9,
		MaceShieldFrames: 16, MaceShieldActionFrame: 9,
		StaffFrames: 16, StaffActionFrame: 11,
		IdleFrames: 10, WalkingFrames: 8, BlockingFrames: 2, DeathFrames: 20,
		CastingFrames: 20, RecoveryFrames: 6, TownIdleFrames: 20, TownWalkingFrames: 8,
		CastingActionFrame: 14,
	}, true
}
