package player

import (
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// ItemSpecialEffect bits (Source/tables/itemdat.h:386-417).
const (
	itemQuickAttack        uint32 = 1 << 17
	itemFastAttack         uint32 = 1 << 18
	itemFasterAttack       uint32 = 1 << 19
	itemFastestAttack      uint32 = 1 << 20
	itemFastHitRecovery    uint32 = 1 << 21
	itemFasterHitRecovery  uint32 = 1 << 22
	itemFastestHitRecovery uint32 = 1 << 23
	itemFastBlock          uint32 = 1 << 24
)

// startAttack is StartAttack(player, d, pmWillBeCalled) (player.cpp:174-205):
// the animation starts (a chained start keeps the RepeatedAction distribution),
// the mode becomes PM_ATTACK and the future tile collapses onto the tile.
//
// The _pIFlags speed branches (FastestAttack/FasterAttack/FastAttack/QuickAttack,
// player.cpp:184-198) are ported: they read the hero's own flags word, which a
// loaded save carries.
func (s *Session) startAttack(rec *tickRecorder, dir uint8, pmWillBeCalled bool) {
	s.startAttackSkipping(rec, dir, s.attackSkippedFrames(pmWillBeCalled))
}

// StartAttackNow is StartAttack with pmWillBeCalled=false: the caller's tick did
// not already consume a frame. It reports the stance it announced.
func (s *Session) StartAttackNow(dir uint8) []kernel.Event {
	rec := &tickRecorder{}
	s.startAttackSkipping(rec, dir, s.attackSkippedFrames(false))

	return rec.events
}

// startAttackSkipping is StartAttack's body with the resolved skipped-frame count.
func (s *Session) startAttackSkipping(rec *tickRecorder, dir uint8, skipped int8) {
	hero, ok := s.hero()
	if !ok {
		return
	}

	flags := animation.FlagProcessAnimationPending
	if hero.Mode == entities.ModeAttack {
		// A chained blow: the previous attack's truncated frames are added back
		// and distributed (animationinfo.cpp:94-101).
		flags |= animation.FlagRepeatedAction
	}

	s.newPlrAnim(graphicAttack, flags, int(skipped), int(hero.AFNum))
	hero.Mode = entities.ModeAttack
	s.fixPlayerLocation(dir)
	s.setPlayerOld()

	if rec != nil {
		rec.modeChanged(entities.ModeAttack)
	}
}

// attackSkippedFrames is StartAttack's skippedAnimationFrames
// (player.cpp:181-197): the item's attack-speed flag decides how many of the
// animation's first frames the engine skips, and a caller whose own tick already
// ran one frame skips one less.
func (s *Session) attackSkippedFrames(includesFirstFrame bool) int8 {
	flags := s.Hero.IFlags

	skipped := int8(0)

	switch {
	case flags&itemFastestAttack != 0:
		skipped = skippedFor(includesFirstFrame, 4, 2)
	case flags&itemFasterAttack != 0:
		skipped = skippedFor(includesFirstFrame, 3, 2)
	case flags&itemFastAttack != 0:
		skipped = skippedFor(includesFirstFrame, 2, 1)
	case flags&itemQuickAttack != 0:
		skipped = skippedFor(includesFirstFrame, 1, 0)
	default:
		// A hero with no attack-speed affix skips nothing: StartAttack's own
		// initial value (player.cpp:180).
	}

	return skipped
}

// skippedFor resolves one speed branch's two skip counts.
//
//nolint:revive // includesFirstFrame is StartAttack's parameter (player.cpp:175), not a flag.
func skippedFor(includesFirstFrame bool, included, excluded int8) int8 {
	if includesFirstFrame {
		return included
	}

	return excluded
}

// DoAttack is DoAttack (player.cpp:779-857): the blow lands on the action frame
// `currentFrame == _pAFNum-1`, and the hero stands on the animation's last frame.
//
// It reports whether the attack finished, which is what makes CheckNewPath run
// again in the same tick (ProcessPlayers' do-while).
func (s *Session) doAttack(rec *tickRecorder, streams *kernel.Streams) bool {
	hero, ok := s.hero()
	if !ok {
		return false
	}

	if hero.AnimInfo.CurrentFrame == hero.AFNum-1 {
		// PlrHitMonst on the tile the hero faces (player.cpp:792-828). The
		// elemental/cleave/talk arms of the same frame are recorded deviations:
		// the tape's hero carries neither an elemental weapon nor a talkMsg
		// monster.
		if s.resolveBlow(rec, streams) && s.DamageWeapon != nil && s.DamageWeapon(streams) {
			s.startStand(rec, hero.Direction)
			s.clearStateVariables()

			return true
		}
	}

	if hero.AnimInfo.IsLastFrame() {
		s.startStand(rec, hero.Direction)
		s.clearStateVariables()

		return true
	}

	return false
}

// resolveBlow resolves the hero's blow on the monster the facing tile holds and reports a hit.
func (s *Session) resolveBlow(rec *tickRecorder, streams *kernel.Streams) bool {
	hero, _ := s.hero()
	if (s.Blow == nil && s.BlowOutcome == nil) || s.Targets == nil {
		return false
	}

	deltaX, deltaY := directionDelta(hero.Direction)
	facing := world.Tile{X: hero.Position.Tile.X + deltaX, Y: hero.Position.Tile.Y + deltaY}

	// FindMonsterAtPosition(position) (player.cpp:793-795): only a monster on
	// the faced tile is hit, and its id is what the blow names.
	id, ok := s.monsterAt(facing)
	if !ok {
		return false
	}

	var events []kernel.Event
	hit := false

	if s.BlowOutcome != nil {
		events, hit = s.BlowOutcome(streams, id)
	} else {
		events = s.Blow(streams, id)
	}

	if rec != nil {
		rec.events = append(rec.events, events...)
	}

	return hit
}

// monsterAt reports the monster id standing on tile.
func (s *Session) monsterAt(tile world.Tile) (int, bool) {
	return s.State.MonsterOccupantAt(tile)
}

// CanChangeAction is Player::CanChangeAction (player.h:761-774): a standing hero
// always may act, an attack/rattack may chain from _pAFNum on, a spell from
// _pSFNum on, and a walking hero only on its animation's last frame.
func (s *Session) CanChangeAction() bool {
	hero, ok := s.hero()
	if !ok {
		return false
	}

	switch hero.Mode {
	case entities.ModeStand:
		return true
	case entities.ModeAttack:
		// PM_RATTACK shares the gate upstream (player.h:765-766); the entity
		// keeps no ranged mode yet, so the melee word is the only producer.
		return hero.AnimInfo.CurrentFrame >= hero.AFNum
	case entities.ModeSpell:
		return hero.AnimInfo.CurrentFrame >= hero.SFNum
	case entities.ModeWalk:
		return hero.AnimInfo.IsLastFrame()
	default:
		return false
	}
}
