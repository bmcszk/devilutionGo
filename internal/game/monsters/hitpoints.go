package monsters

import "github.com/bmcszk/devilutionGo/internal/game/kernel"

// HitPointRule is the SHAPE of a content pack's starting hit-point roll: draw one
// value from the type's range, shift it into the game's hit-point scale and, in a
// single-player game, halve it with a floor of one whole hit point.
//
// Nothing in it is a constant of this package: the scale and whether the halving
// applies are the game's (Diablo: shift 6, the 1/64 Fixed26_6 scale, and the
// single-player halving at monster.cpp:207-211). The multiplayer wave supplies the
// unhalved variant.
type HitPointRule struct {
	// Shift is the scale of one whole hit point in the monster's hit point word.
	Shift uint
	// Halve applies the single-player halving, with a floor of one whole hit point.
	Halve bool
}

// Roll is the round-to-spawn hit-point rule: ONE draw from the type's range
// (rnd(MaxHP-MinHP+1)), shifted into the game's scale and, when Halve is set,
// halved with a floor of one whole hit point.
func (r HitPointRule) Roll(t Type, rnd kernel.Rnd) int {
	rolled := (t.MinHP + rnd(t.MaxHP-t.MinHP+1)) << r.Shift
	if !r.Halve {
		return rolled
	}

	return max(rolled/2, 1<<r.Shift)
}
