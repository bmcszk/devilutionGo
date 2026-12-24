package ai

import (
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// enemyCandidate is the running best of UpdateEnemy's ladder.
type enemyCandidate struct {
	none          bool
	id            int
	future        Point
	bestDist      int
	bestSameRoom  bool
	targetMonster bool
}

// orderedPair is two candidate directions to try in order.
type orderedPair struct{ first, second int8 }

// Walk is Walk (monster.cpp:4153-4165): step one tile in the given direction when
// DirOK allows it. It reports whether the step started, and it consumes no roll
// itself — DirOK is a pure predicate and WalkInDirection rolls nothing.
func Walk(s *State, monster *entities.Monster, direction int8) bool {
	if !DirOK(s, monster, direction) {
		return false
	}

	WalkInDirection(s, monster, direction)

	return true
}

// WalkInDirection is WalkInDirection (monster.cpp:785-822): the walking stance for
// the direction's class, the recorded step in var1/var2/var3, the future cell
// occupied NEGATIVELY (a monster in flight, monster.cpp:5045-5050), and the Walk
// animation (one frame per `rate[1]` ticks).
func WalkInDirection(s *State, monster *entities.Monster, direction int8) {
	deltaX, deltaY := DirectionDelta(direction)

	monster.Mode = walkMode(direction)
	monster.Position.Old = monster.Position.Tile
	monster.Position.Future = Point{X: monster.Position.Tile.X + deltaX, Y: monster.Position.Tile.Y + deltaY}
	OccupyTileMoving(s, monster, monster.Position.Future)
	monster.Var1 = int16(deltaX)
	monster.Var2 = int16(deltaY)
	monster.Var3 = direction
	NewMonsterAnim(s, monster, GraphicWalk, uint8(direction), animation.FlagProcessAnimationPending, -1, 0)
}

// OccupyTile writes a STANDING monster's occupancy on a tile (Monster::occupyTile
// with isMoving = false, monster.cpp:5045-5050).
func OccupyTile(s *State, monster *entities.Monster, tile Point) {
	id := monsterID(s, monster)
	if id < 0 {
		return
	}

	s.Registry.OccupyAt(id, Tile(tile))
}

// OccupyTileMoving writes an IN-FLIGHT monster's occupancy on a tile
// (Monster::occupyTile with isMoving = true): the negative cell
// (monster.cpp:5045-5050).
func OccupyTileMoving(s *State, monster *entities.Monster, tile Point) {
	id := monsterID(s, monster)
	if id < 0 {
		return
	}

	s.Registry.OccupyAtMoving(id, Tile(tile))
}

// ClearTile clears a monster's occupancy on a tile (M_ClearSquares,
// monster.cpp:3948-3955).
func ClearTile(s *State, monster *entities.Monster, tile Point) {
	id := monsterID(s, monster)
	if id < 0 {
		return
	}

	s.Registry.ReleaseMonster(id, Tile(tile))
}

// MonsterWalk is MonsterWalk (monster.cpp:1087-1110): the walking stance advances
// one animation frame per tick, and on the LAST frame the monster arrives — the
// old cell clears, the tile moves by (var1,var2), the new cell is occupied
// positively, and the monster returns to standing.
//
// The return value is the `while (true)` law: upstream returns `isAnimationEnd`
// (monster.cpp:1108), so a mid-stride monster reports FALSE — its turn ends after
// one advance — and only the arrival frame reports TRUE, which makes the driver go
// round again with the monster now standing.
func MonsterWalk(s *State, monster *entities.Monster, tick uint32) (bool, []kernel.Event) {
	if !monster.AnimInfo.IsLastFrame() {
		return false, nil
	}

	from := monster.Position.Tile
	ClearTile(s, monster, from)

	monster.Position.Tile = Point{
		X: monster.Position.Tile.X + int(monster.Var1),
		Y: monster.Position.Tile.Y + int(monster.Var2),
	}
	OccupyTile(s, monster, monster.Position.Tile)
	MStartStand(s, monster, int8(monster.Direction))

	return true, []kernel.Event{{
		Kind: kernel.KindMonsterMoved,
		A:    int32(monsterID(s, monster)),
		B:    packed(monster.Position.Tile),
		Tick: tick,
	}}
}

// NewMonsterAnim is NewMonsterAnim (monster.cpp:653-659): bind the type's animation
// sequence for the direction, then clear the two animation flags the monster's own
// flag word carries (LOCK_ANIMATION and ALLOW_SPECIAL).
//
// The two rolls InitMonster makes at spawn are NOT drawn here: they are a
// rendering-only value whose draws would move every landed trace hash. Recorded
// deviation, home: the demo-parity wave.
func NewMonsterAnim(s *State, monster *entities.Monster, graphic, direction uint8,
	flags animation.DistFlags, skipped, distributeBefore int,
) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if !ok {
		return
	}

	index := min(int(graphic), len(spec.Animation.Frames)-1)
	monster.AnimInfo.SetNewAnimation(int(spec.Animation.Frames[index]), int(spec.Animation.Rate[index]),
		animation.NewAnimationOptions{
			Flags: flags, NumSkippedFrames: skipped, DistributeFramesBeforeFrame: distributeBefore,
		})
	monster.Flags &^= FlagLockAnimation | FlagAllowSpecial
	monster.Direction = direction
}

// ChangeMonsterAnim is Monster::changeAnimationData (monster.h:301-316): rebind the
// graphic's frame count and rate in place, preserving the current frame.
func ChangeMonsterAnim(s *State, monster *entities.Monster, graphic uint8) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if !ok {
		return
	}

	index := min(int(graphic), len(spec.Animation.Frames)-1)
	monster.AnimInfo.ChangeAnimationData(int(spec.Animation.Frames[index]), int(spec.Animation.Rate[index]))
}

// MStartStand is M_StartStand (monster.cpp:3937-3950): back to standing, with the
// mode it came from recorded in var1 (which SkeletonAi reads), var2 zeroed, the
// position snapped to the current tile, and the enemy search re-run so a monster
// that just arrived re-acquires what it can see.
func MStartStand(s *State, monster *entities.Monster, direction int8) {
	ClearMVars(monster)
	if monster.Flags&FlagGolem != 0 {
		NewMonsterAnim(s, monster, GraphicWalk, uint8(direction), animation.FlagNone, 0, 0)
	} else {
		NewMonsterAnim(s, monster, GraphicStand, uint8(direction), animation.FlagNone, 0, 0)
	}
	monster.Var1 = int16(monster.Mode)
	monster.Var2 = 0
	monster.Mode = ModeStand
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
	UpdateEnemy(s, monster)
}

// ClearMVars is ClearMVars (monster.cpp:475-481).
func ClearMVars(monster *entities.Monster) {
	monster.Var1 = 0
	monster.Var2 = 0
	monster.Var3 = 0
	monster.Position.Temp = Point{}
}

// UpdateEnemy is UpdateEnemy (monster.cpp:679-760): pick the monster's target.
//
// The preference is NOT "nearest": a target in the monster's OWN transparency
// region beats a nearer one outside it, and only among equals does distance decide
// (the `(sameroom && !bestsameroom) || ((sameroom || !bestsameroom) && dist <
// bestDist) || (menemy == -1)` ladder at :699-710 and :745-757).
func UpdateEnemy(s *State, monster *entities.Monster) {
	targets := s.World.Targets()
	best := enemyCandidate{none: true}
	from := monster.Position.Tile
	ownRegion := s.Region(from)

	for _, target := range targets {
		if !targetAllowed(monster, target) {
			continue
		}

		best = best.accept(target, from, ownRegion, s.Region(target.Tile))
	}

	if best.none {
		monster.Flags |= FlagNoEnemy

		return
	}

	monster.Flags &^= FlagNoEnemy
	monster.Enemy = uint8(best.id)
	monster.EnemyPosition = best.future

	if best.targetMonster {
		monster.Flags |= FlagTargetsMonster
	} else {
		monster.Flags &^= FlagTargetsMonster
	}
}

// IsPlayerMinion is Monster::isPlayerMinion (monster.cpp:4967-4970) for the
// generic mechanism: a summoned monster fights for the player. The Diablo pack
// fills the flag from its own golem recognition.
func IsPlayerMinion(monster *entities.Monster) bool { return monster.Summoned }

// MonsterIdle is MonsterIdle (monster.cpp:1070-1081): the standing stance re-binds
// the Stand animation for the monster's facing, re-runs the enemy search on the
// animation's last frame, and bumps var2 (the "how long have I been standing"
// counter the Overlord family reads).
func MonsterIdle(s *State, monster *entities.Monster) {
	if monster.Flags&FlagGolem != 0 {
		ChangeMonsterAnim(s, monster, GraphicWalk)
	} else {
		ChangeMonsterAnim(s, monster, GraphicStand)
	}

	if monster.AnimInfo.IsLastFrame() {
		UpdateEnemy(s, monster)
	}

	if monster.Var2 < maxInt16 {
		monster.Var2++
	}
}

// AiDelay is AiDelay (monster.cpp:790-806): wait len ticks before thinking again.
// A non-positive len does nothing at all, and the Delay stance stores the count in
// var2 (MonsterDelay decrements it).
func AiDelay(monster *entities.Monster, length int) {
	if length <= 0 {
		return
	}

	monster.Var2 = int16(length)
	monster.Mode = ModeDelay
}

// StartAttack is StartAttack (monster.cpp:823-830): face the enemy and enter the
// melee stance; the blow lands at the attack sequence's action frame.
func StartAttack(s *State, monster *entities.Monster) {
	direction := GetMonsterDirection(monster)
	NewMonsterAnim(s, monster, GraphicAttack, uint8(direction), animation.FlagProcessAnimationPending, 0, 0)
	monster.Mode = ModeMeleeAttack
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
}

// StartEating is StartEating (monster.cpp:822-831): the Special sequence's stance
// a scavenger adopts while it eats.
func StartEating(s *State, monster *entities.Monster) {
	NewMonsterAnim(s, monster, GraphicSpecial, monster.Direction, animation.FlagNone, 0, 0)
	monster.Mode = ModeSpecialMeleeAttack
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
}

// StartSpecialStand is StartSpecialStand (monster.cpp:827-834 in the special rows
// of the behaviour table): the Special sequence's stance, which the Fallen's rally
// enters.
func StartSpecialStand(s *State, monster *entities.Monster, direction uint8) {
	NewMonsterAnim(s, monster, GraphicSpecial, direction, animation.FlagNone, 0, 0)
	monster.Mode = ModeSpecialStand
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
}

// GetMonsterDirection is GetMonsterDirection (monster.cpp:789-792): the facing
// toward the enemy's future position.
func GetMonsterDirection(monster *entities.Monster) int8 {
	return GetDirection(monster.Position.Tile, monster.EnemyPosition)
}

// CheckStandAnimationIsLoaded is Monster::checkStandAnimationIsLoaded
// (monster.cpp:4918-4924): a monster that is still standing re-binds the Stand
// animation for the direction it now faces, which is how a behaviour's re-facing
// reaches the sprite.
func CheckStandAnimationIsLoaded(s *State, monster *entities.Monster, direction int8) {
	if monster.Mode != ModeStand && monster.Mode != ModeTalk {
		return
	}

	monster.Direction = uint8(direction)
	ChangeMonsterAnim(s, monster, GraphicStand)
}

// RandomWalk is RandomWalk (monster.cpp:1735-1753): try the wanted direction, then
// its two neighbours one way, then its two neighbours the other way, preferring
// `Left` first or `Right` first by the FIRST coin, and then the two 90-degree turns
// in an order the SECOND coin picks.
//
// Both coins are drawn UNCONDITIONALLY — the `if (FlipCoin())` wraps the whole
// candidate chain, so a legal straight-ahead step does not save the draws. That is
// the draw-order law the scripted-tape test pins.
func RandomWalk(s *State, monster *entities.Monster, direction int8) bool {
	wanted := direction
	accepted := DirOK(s, monster, wanted)

	// Both coins are drawn here, unconditionally and in this order — they are the
	// only rolls RandomWalk spends (monster.cpp:1741, :1749).
	firstCoin, secondCoin := FlipCoin(s), FlipCoin(s)

	if firstCoin {
		accepted = accepted || tryOrderedPair(s, monster, &wanted, headTurnOrder(direction))
	} else {
		accepted = accepted || tryOrderedPair(s, monster, &wanted, tailTurnOrder(direction))
	}

	if secondCoin {
		accepted = accepted || tryOrderedPair(s, monster, &wanted, headOppositeOrder(direction))
	} else {
		accepted = accepted || tryOrderedPair(s, monster, &wanted, tailOppositeOrder(direction))
	}

	if accepted {
		Walk(s, monster, wanted)
	}

	return accepted
}

// RandomWalk2 is RandomWalk2 (monster.cpp:1756-1775): the same law with ONE coin —
// the straight-ahead step, then the two turns in the coin's order.
func RandomWalk2(s *State, monster *entities.Monster, direction int8) bool {
	wanted := direction

	accepted := DirOK(s, monster, wanted)

	if FlipCoin(s) {
		accepted = accepted || tryWalk(s, monster, &wanted, Right(direction)) ||
			tryWalk(s, monster, &wanted, Left(direction))
	} else {
		accepted = accepted || tryWalk(s, monster, &wanted, Left(direction)) ||
			tryWalk(s, monster, &wanted, Right(direction))
	}

	if accepted {
		Walk(s, monster, wanted)
	}

	return accepted
}

// RoundWalk is RoundWalk (monster.cpp:1839-1862): try a 90-degree turn in the
// preferred direction, then a 45-degree turn, then straight on, and finally flip the
// preference and random-walk the opposite 90-degree turn.
func RoundWalk(s *State, monster *entities.Monster, direction int8, turnDir *int8) bool {
	turn45 := turn(turnDir, direction)
	turn90 := turn(turnDir, turn45)

	if Walk(s, monster, turn90) {
		return true
	}

	if Walk(s, monster, turn45) {
		return true
	}

	if Walk(s, monster, direction) {
		return true
	}

	if *turnDir == 0 {
		*turnDir = 1
	} else {
		*turnDir = 0
	}

	return RandomWalk(s, monster, Opposite(turn90))
}

// FlipCoin is FlipCoin (engine/random.cpp:105-109): one draw of `frequency`, true
// when it comes up zero. It is the ONLY coin the AI spends, so its draw count is
// part of the parity surface.
func FlipCoin(s *State) bool { return s.Rnd(2) == 0 }

// headTurnOrder is the one-notch pair a HEAD first coin selects: right first
// (monster.cpp:1741-1745).
func headTurnOrder(direction int8) orderedPair {
	return orderedPair{first: Right(direction), second: Left(direction)}
}

// tailTurnOrder is the one-notch pair a TAIL first coin selects: left first
// (monster.cpp:1746-1748).
func tailTurnOrder(direction int8) orderedPair {
	return orderedPair{first: Left(direction), second: Right(direction)}
}

// headOppositeOrder is the two-notch pair a HEAD second coin selects: left-left
// first (monster.cpp:1749-1753).
func headOppositeOrder(direction int8) orderedPair {
	return orderedPair{first: Left(Left(direction)), second: Right(Right(direction))}
}

// tailOppositeOrder is the two-notch pair a TAIL second coin selects: right-right
// first (monster.cpp:1754-1758).
func tailOppositeOrder(direction int8) orderedPair {
	return orderedPair{first: Right(Right(direction)), second: Left(Left(direction))}
}

// tryOrderedPair tries two candidates in order, recording the first that is legal.
func tryOrderedPair(s *State, monster *entities.Monster, wanted *int8, pair orderedPair) bool {
	return tryWalk(s, monster, wanted, pair.first) || tryWalk(s, monster, wanted, pair.second)
}

// walkMode is the stance a direction's step enters (monster.cpp:791-808).
func walkMode(direction int8) uint8 {
	switch direction {
	case DirNorthWest, DirNorth, DirNorthEast:
		return ModeMoveNorthwards
	case DirWest, DirEast:
		return ModeMoveSideways
	case DirSouthWest, DirSouth, DirSouthEast:
		return ModeMoveSouthwards
	default:
		// NoDirection is DVL_UNREACHABLE upstream; a refusal is the honest
		// answer here (Walk has already refused the step).
		return ModeStand
	}
}

// packed is the kernel's tile packing: Y*SizeX+X, the packing MonsterDied and
// Descended already use.
func packed(tile Point) int32 { return int32(tile.Y*world.SizeX + tile.X) }

// accept folds one candidate into the ladder (monster.cpp:699-710).
func (c enemyCandidate) accept(target Target, from Point, ownRegion, targetRegion int8) enemyCandidate {
	sameRoom := targetRegion == ownRegion
	dist := Distance(from, target.Tile)

	better := (sameRoom && !c.bestSameRoom) ||
		((sameRoom || !c.bestSameRoom) && dist < c.bestDist) ||
		c.none

	if !better {
		return c
	}

	return enemyCandidate{
		id: target.ID, future: target.Future, bestDist: dist,
		bestSameRoom: sameRoom, targetMonster: target.Monster,
	}
}

// targetAllowed is UpdateEnemy's candidate filter (monster.cpp:687-744).
func targetAllowed(monster *entities.Monster, target Target) bool {
	if !target.Monster {
		return true
	}

	if IsPlayerMinion(monster) {
		return false
	}

	if monster.Flags&FlagGolem != 0 || monster.Flags&FlagBerserk != 0 {
		return true
	}

	return Distance(monster.Position.Tile, target.Tile) < 2
}

// turn is Turn (monster.cpp:1834-1837): left for a non-zero preference, else right.
func turn(turnDir *int8, direction int8) int8 {
	if *turnDir != 0 {
		return Left(direction)
	}

	return Right(direction)
}

// tryWalk is one `ok || (md = X, DirOK(monster, md))` clause: it records the
// direction when the step is legal and reports whether it was.
func tryWalk(s *State, monster *entities.Monster, direction *int8, candidate int8) bool {
	if !DirOK(s, monster, candidate) {
		return false
	}

	*direction = candidate

	return true
}
