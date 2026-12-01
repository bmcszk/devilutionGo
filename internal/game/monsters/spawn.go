package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// noLeader is the sentinel a monster with no pack leader carries (Diablo:
// Monster::NoLeader, monster.h:294, uint8 -1).
const noLeader uint8 = 255

// leaderRelationNone is no leader relation (Diablo: LeaderRelation::None,
// monster.h:145-146).
const leaderRelationNone uint8 = 0

// Spawn initialises a placed monster: the position, the standing mode, the
// content's hit-point roll and the content's own stat words.
//
// The draw order is InitMonster's (monster.cpp:198-232) and is part of the
// parity surface — a placement spends exactly these draws, in this order, and
// nothing else:
//
//  1. tickCounterOfCurrentFrame = GenerateRnd(ticksPerFrame - 1) (:203)
//  2. currentFrame = GenerateRnd(numberOfFrames - 1) (:204)
//  3. the content's hit-point roll, ONE GenerateRnd(hpMax-hpMin+1) (:207)
//  4. rndItemSeed = AdvanceRndSeed() (:227)
//  5. aiSeed = AdvanceRndSeed() (:228)
//
// Spawn is the generic half of a placement: what every ARPG does when it puts a
// monster on a tile. The hit-point RULE is content's (Options.RollHP) and so is
// every stat word only one game's monsters carry (Content.Place); the corpus's
// type index is written by the caller that knows it.
//
// rnd is the bounded source (kernel.Rnd) and next the raw-word source
// (kernel.Next). The two are separate because upstream's seeds are generator
// WORDS, not bounded draws (engine/random.cpp:83-94): folding a word through a
// bound would destroy the seed. A nil next draws no seed and leaves zero.
func Spawn(
	m *entities.Monster, t Type, dir uint8, tile world.Tile, rnd kernel.Rnd, next kernel.Next, opts Options,
) {
	m.Direction = dir
	m.Position.Tile = engine.Point{X: tile.X, Y: tile.Y}
	m.Position.Future = m.Position.Tile
	m.Position.Old = m.Position.Tile
	m.Mode = 0 // the standing mode
	bindStandAnimation(m, t)
	bindFrameDraw(m, rnd)
	m.MaxHitPoints = opts.RollHP(t, rnd)
	m.HitPoints = m.MaxHitPoints
	m.IsInvalid = false
	m.ActiveForTicks = 0
	m.WhoHit = 0
	m.PathCount = 0
	m.Enemy = 0
	m.Leader = noLeader
	m.LeaderRelation = leaderRelationNone
	m.RndItemSeed = uint32(next.AdvanceRndSeed())
	m.AiSeed = uint32(next.AdvanceRndSeed())

	if opts.Content.Place != nil {
		opts.Content.Place(m, t)
	}
}

// bindStandAnimation is the animation half of InitMonster
// (monster.cpp:201-202): `monster.animInfo = {}; changeAnimationData(MonsterGraphic::Stand)`,
// i.e. the type's standing sequence becomes the animation the mode machine
// advances and whose last frame gates every mode transition
// (isLastFrame, animationinfo.h:69-72).
func bindStandAnimation(m *entities.Monster, t Type) {
	m.AnimInfo = animation.Info{}
	m.AnimInfo.ChangeAnimationData(int(t.Animation.Frames[AnimationStand]), int(t.Animation.Rate[AnimationStand]))
}

// bindFrameDraw is InitMonster's two animation draws (monster.cpp:203-204): the
// counter inside the current frame and the frame the monster starts on. Both are
// drawn AFTER changeAnimationData set the bounds, so the bounds are the standing
// sequence's own `ticksPerFrame - 1` and `numberOfFrames - 1`; a one-frame or
// one-tick sequence passes GenerateRnd(0), which upstream answers 0 for WITHOUT
// advancing the generator (engine/random.cpp:96-99), so rndBelow skips it here
// too and the draw count stays upstream-true.
func bindFrameDraw(m *entities.Monster, rnd kernel.Rnd) {
	m.AnimInfo.TickCounterOfCurrentFrame = int8(rndBelow(rnd, int(m.AnimInfo.TicksPerFrame)-1))
	m.AnimInfo.CurrentFrame = int8(rndBelow(rnd, int(m.AnimInfo.NumberOfFrames)-1))
}

// rndBelow is GenerateRnd's non-positive guard (engine/random.cpp:97-98): a bound
// at or below zero answers 0 without consuming a draw.
func rndBelow(rnd kernel.Rnd, bound int) int {
	if bound <= 0 {
		return 0
	}

	return rnd(bound)
}

// spawn is the registry's placement path: the type index the monster was placed
// from lands in LevelType, and Spawn writes the rest.
func (r *Registry) spawn(monster *entities.Monster, spec Type, typeIndex int, dir uint8,
	tile world.Tile, rnd kernel.Rnd, next kernel.Next,
) {
	Spawn(monster, spec, dir, tile, rnd, next, r.opts)
	// Monster.LevelType holds the TYPE INDEX, not a dungeon type.
	monster.LevelType = uint8(typeIndex)
}
