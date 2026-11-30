package monsters

// HardHitRule is the SHAPE of a melee-stagger threshold: a blow staggered a monster
// when its damage, taken in whole hit points, reaches the monster's level plus a
// margin.
//
// The scale and the margin are the game's (Diablo: shift 6 and margin 3,
// monster.cpp:986-998). A content pack may add its own always-hard cases on top
// (Diablo: the four FEAR_AURA rows).
type HardHitRule struct {
	// Shift is the scale one whole hit point is expressed in.
	Shift uint
	// Margin is how many levels of headroom a blow needs to count as hard.
	Margin int
}

// Hits reports whether a damage word staggers a monster of the given level:
// `damage >> Shift >= level + Margin`.
func (r HardHitRule) Hits(level, damage int) bool {
	return damage>>r.Shift >= level+r.Margin
}
