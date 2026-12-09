//go:build windowed

package main

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/present/scene"
)

// classdatAnimSource builds every committed class's animation row from the
// committed per-class animations.tsv (playerdat.hpp:180-230), so SetPlrAnims
// copies the class's own frame counts instead of the untagged boot's frozen
// warrior row. It is the same indirection lanePackSource uses for the pack.
type classdatAnimSource struct{}

// AnimRow implements player.AnimSource for all six committed classes.
func (classdatAnimSource) AnimRow(class int) (player.AnimRow, bool) {
	if class < 0 || class >= len(classDirs) {
		return player.AnimRow{}, false
	}

	data, err := scene.ReadCommittedFixture(classDirs[class], "animations.tsv")
	if err != nil {
		return player.AnimRow{}, false
	}

	tbl, err := enginetxtdata.Parse(data)
	if err != nil {
		return player.AnimRow{}, false
	}

	animations, err := txtdata.LoadClassAnimations(tbl)
	if err != nil {
		return player.AnimRow{}, false
	}

	return animRowOf(animations), true
}

// animRowOf projects the diablo layer's row onto the mechanism's own value, so
// the player package owns no content table (ADR-022).
func animRowOf(anim txtdata.ClassAnimations) player.AnimRow {
	return player.AnimRow{
		IdleFrames: anim.IdleFrames, WalkingFrames: anim.WalkingFrames,
		TownIdleFrames: anim.TownIdleFrames, TownWalkingFrames: anim.TownWalkingFrames,
		RecoveryFrames: anim.RecoveryFrames, BlockingFrames: anim.BlockingFrames,
		DeathFrames:   anim.DeathFrames,
		CastingFrames: anim.CastingFrames, CastingActionFrame: anim.CastingActionFrame,
		UnarmedFrames: anim.UnarmedFrames, UnarmedActionFrame: anim.UnarmedActionFrame,
		UnarmedShieldFrames: anim.UnarmedShieldFrames, UnarmedShieldActionFrame: anim.UnarmedShieldActionFrame,
		SwordFrames: anim.SwordFrames, SwordActionFrame: anim.SwordActionFrame,
		SwordShieldFrames: anim.SwordShieldFrames, SwordShieldActionFrame: anim.SwordShieldActionFrame,
		BowFrames: anim.BowFrames, BowActionFrame: anim.BowActionFrame,
		AxeFrames: anim.AxeFrames, AxeActionFrame: anim.AxeActionFrame,
		MaceFrames: anim.MaceFrames, MaceActionFrame: anim.MaceActionFrame,
		MaceShieldFrames: anim.MaceShieldFrames, MaceShieldActionFrame: anim.MaceShieldActionFrame,
		StaffFrames: anim.StaffFrames, StaffActionFrame: anim.StaffActionFrame,
	}
}

// The windowed boot serves the data-built class animation rows.
func init() { laneAnimSource = classdatAnimSource{} }
