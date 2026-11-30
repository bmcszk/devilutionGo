// Package spawn is the generic pack-placement ALGORITHM: scatter a pack of
// monsters around an anchor tile with a retry budget, a leash and a leader-minion
// transform, over an injected world and an injected random source (ADR-022).
//
// Everything the algorithm needs from a particular game is a Profile value: the
// anchor band, the retry and scatter budgets, the leash radius, the minion
// hit-point factor, and the one upstream quirk a game may keep. Diablo's profile
// is content (internal/diablo/gamedata/monsterspawn) and reproduces the vanilla
// `deltaX on both axes` bug verbatim, monster.cpp:341.
//
// The port owns the algorithm's OWN random draws only. A content pack's per-monster
// rolls (hit points, animation frames) belong to the placement command and are drawn
// when it settles.
//
// Two upstream behaviours are reproduced VERBATIM rather than fixed:
//
//   - The scatter step adds the rolled direction's X delta to BOTH axes
//     (monster.cpp:341, `/// BUGFIX: yp += Point.y`). A "fixed" port would scatter
//     diagonally instead of on the vanilla cross pattern, which is a parity defect,
//     not an improvement. Profile.VanillaCrossStep selects it; a game that never had
//     the bug sets it false and gets the diagonal step.
//   - Occupancy is tracked internally instead of in the caller's grid, because the
//     caller applies the returned placement in one step. The set of occupied tiles,
//     and therefore every CanPlaceMonster answer, is identical.
//
// Upstream's `num` is a size_t: `totalmonsters - ActiveMonsterCount` wraps when the
// level already holds more monsters than the budget. Real callers clamp before
// calling, so the wrap is documented here and not reproduced: this port returns zero
// placements for the non-wrapping boundary total == active.
package spawn

// DirectionCount is the size of the direction enum (engine/direction.hpp:11-21):
// every direction roll draws below it.
const DirectionCount = 8

// Profile is one game's placement tuning. No number here is a constant of this
// package: a game supplies its own.
type Profile struct {
	// BandOrigin and BandSpan give the anchor band [origin, origin+span):
	// GenerateRnd(span) + origin on both axes (monster.cpp:329-330).
	BandOrigin, BandSpan int
	// Retries is the rewind budget of one pack: a failed attempt unplaces its
	// monsters and re-anchors (monster.cpp:312).
	Retries int
	// ScatterIterations is the budget of one attempt's scatter walk
	// (monster.cpp:341).
	ScatterIterations int
	// LeashRadius is the leash limit: a leashed minion stays strictly inside
	// this many tiles of the attempt's anchor, per axis (monster.cpp:344).
	LeashRadius int
	// MinionHitPointFactor multiplies a leader's minion's hit points
	// (monster.cpp:352).
	MinionHitPointFactor int
	// VanillaCrossStep keeps the upstream bug where the scatter step adds the
	// rolled direction's X delta to BOTH axes (monster.cpp:341). Diablo sets it;
	// a game without the bug leaves it false and steps diagonally.
	VanillaCrossStep bool
}

// Rnd is the injected random source: a draw answers a value in [0,v). The
// algorithm's roll order and count are part of the parity contract, so a scripted
// source is the test oracle.
type Rnd struct {
	// GenerateRnd returns a value in [0,v).
	GenerateRnd func(v int32) int32
}

// PlacementWorld is the dungeon state the algorithm reads instead of a game's
// globals: CanPlaceMonster covers occupancy, visibility, set pieces and tile
// solidity, and TransAt is the transparency region the scatter stays inside.
//
// Tiles placed earlier in the SAME call are not visible through the world: the
// algorithm tracks that occupancy itself and the caller applies the returned
// placement in one step.
type PlacementWorld interface {
	// CanPlaceMonster reports whether a monster may stand on the tile.
	CanPlaceMonster(x, y int) bool
	// TransAt is the tile's transparency region id (Diablo: dTransVal,
	// monster.cpp:343).
	TransAt(x, y int) int8
}

// Stats is the monster stat block the placement reads.
type Stats struct {
	// MaxHitPoints is the monster's max hit points as its spawn rule left them.
	MaxHitPoints int
	// HitPoints is its current hit points.
	HitPoints int
	// Intelligence is its intelligence.
	Intelligence int
	// Frames is the stand animation's frame count: the animation reset rolls
	// GenerateRnd(Frames-1) (monster.cpp:359).
	Frames int
	// KeepsAnimation reports that the type keeps its animation instead of resetting
	// to stand (Diablo: the Gargoyle exception, monster.cpp:357-362).
	KeepsAnimation bool
}

// Leader is the pack leader an attempt anchors a group around.
type Leader struct {
	// X, Y are the leader's tile.
	X, Y int
	// Intelligence is copied into every minion (monster.cpp:354).
	Intelligence int
}

// GroupRequest is one call's inputs: the caller's counters, the monster's base
// stats and the optional pack leader.
type GroupRequest struct {
	// Num is the requested pack size.
	Num int
	// Active is how many monsters the level already holds.
	Active int
	// Total is the level's monster budget.
	Total int
	// Base is the placed monster type's stat block.
	Base Stats
	// Leader is the pack leader, or nil for an unled group.
	Leader *Leader
	// Leashed reports that minions are bound to the leader and must stay within
	// the profile's leash radius of the attempt's anchor.
	Leashed bool
}

// Placed is one monster the call placed: the anchor tile plus the state the
// algorithm itself wrote.
type Placed struct {
	// X, Y is the monster's tile.
	X, Y int
	// Direction is the placement's direction roll.
	Direction int
	// MaxHitPoints, HitPoints and Intelligence are the placed monster's stats: a
	// leader's minion gets its hit points multiplied and the leader's intelligence.
	MaxHitPoints, HitPoints, Intelligence int
	// StartFrame is the rolled stand animation frame, or -1 when the type keeps its
	// animation.
	StartFrame int
	// Leashed reports whether the minion was leashed to the leader.
	Leashed bool
}

// Placement is the outcome of one call.
type Placement struct {
	// Tiles holds the placed monsters in placement order: the set the caller
	// applies once.
	Tiles []Placed
	// Rolls is the number of draws the call consumed.
	Rolls int
	// Rewinds is the number of monsters a retry unplaced.
	Rewinds int
	// PackSize is the leader's pack size, recorded only for a leashed pack.
	PackSize int
}

// Placer carries one call's inputs and its standing result.
type Placer struct {
	world   PlacementWorld
	rnd     Rnd
	profile Profile
	req     GroupRequest
	placed  []Placed
	rolls   int
	rewinds int
}

// tile is one dungeon cell.
type tile struct{ x, y int }
