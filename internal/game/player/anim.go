package player

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// The entity's frame-table slots, in the SAVE's record order (loadsave.cpp:
// 1430-1466): _pNFrames, _pWFrames, _pAFrames, _pSFrames, _pHFrames, _pDFrames,
// _pBFrames. They are NOT the player_graphic ordinals — upstream keeps the seven
// words as separate fields and the record writes them in THIS order, so the
// entity's one array is the record's.
const (
	frameN uint8 = 0 // _pNFrames: the stand (idle) count
	frameW uint8 = 1 // _pWFrames: the walk count
	frameA uint8 = 2 // _pAFrames: the attack count
	frameS uint8 = 3 // _pSFrames: the spell (casting) count
	frameH uint8 = 4 // _pHFrames: the hit-recovery count
	frameD uint8 = 5 // _pDFrames: the death count
	frameB uint8 = 6 // _pBFrames: the block count
)

// Stand ticks per frame is 4 (player.cpp:1801-1804): a stand animation is shown
// four game ticks per frame, every other graphic one.
const standTicksPerFrame = 4

// deathTicksPerFrame is 2 (player.cpp:1820-1822).
const deathTicksPerFrame = 2

// blockTicksPerFrame is 3 (player.cpp:1823-1825).
const blockTicksPerFrame = 3

// SetPlrAnims is SetPlrAnims (player.cpp:2213-2268): it copies the class's
// PlayerAnimData row into the entity's frame counts and attack action frame.
// The counts are what NewPlrAnim turns into an animation, so no action frame can
// be computed before this runs.
//
// The armour-graphic death override (player.cpp:2269-2275, Warrior/Barbarian
// with a non-zero armour index has 15 death frames) is NOT ported: _pgfxnum's
// armour half has no producer in this session (the equipment path does not write
// it), so the branch is unreachable here and is recorded as a deviation.
func (s *Session) SetPlrAnims() bool {
	hero, ok := s.hero()
	if !ok || s.Anims == nil {
		return false
	}

	row, ok := s.Anims.AnimRow(int(hero.Class))
	if !ok {
		return false
	}

	// The weapon graphic is the low nibble of _pgfxnum (player.cpp:2217).
	weapon := hero.GFXNum & 0x0F

	s.applyStanceFrames(row)
	s.applyAttackFrames(row, weapon)
	s.applyWeaponIndependentFrames(row)

	return true
}

// applyStanceFrames writes the idle and walking counts: the town row while
// leveltype is DTYPE_TOWN, the dungeon row otherwise (player.cpp:2220-2227).
func (s *Session) applyStanceFrames(row AnimRow) {
	hero, _ := s.hero()

	if s.Town {
		hero.AnimationFrameCounts[frameN] = int8(row.TownIdleFrames)
		hero.AnimationFrameCounts[frameW] = int8(row.TownWalkingFrames)

		return
	}

	hero.AnimationFrameCounts[frameN] = int8(row.IdleFrames)
	hero.AnimationFrameCounts[frameW] = int8(row.WalkingFrames)
	hero.AnimationFrameCounts[frameH] = int8(row.RecoveryFrames)
	hero.AnimationFrameCounts[frameB] = int8(row.BlockingFrames)
}

// applyAttackFrames writes the attack row of the equipped weapon graphic
// (player.cpp:2228-2267). An unknown graphic keeps the Unarmed row, which is
// what upstream's switch leaves in place.
func (s *Session) applyAttackFrames(row AnimRow, weapon uint8) {
	frames, actionFrame := row.UnarmedFrames, row.UnarmedActionFrame

	switch weapon {
	case WeaponUnarmedShield:
		frames, actionFrame = row.UnarmedShieldFrames, row.UnarmedShieldActionFrame
	case WeaponSword:
		frames, actionFrame = row.SwordFrames, row.SwordActionFrame
	case WeaponSwordShield:
		frames, actionFrame = row.SwordShieldFrames, row.SwordShieldActionFrame
	case WeaponBow:
		frames, actionFrame = row.BowFrames, row.BowActionFrame
	case WeaponAxe:
		frames, actionFrame = row.AxeFrames, row.AxeActionFrame
	case WeaponMace:
		frames, actionFrame = row.MaceFrames, row.MaceActionFrame
	case WeaponMaceShield:
		frames, actionFrame = row.MaceShieldFrames, row.MaceShieldActionFrame
	case WeaponStaff:
		frames, actionFrame = row.StaffFrames, row.StaffActionFrame
	default:
		// A graphic past Staff names no row: the Unarmed pair above stands, which
		// is what upstream's switch leaves in place.
	}

	hero, _ := s.hero()
	hero.AnimationFrameCounts[frameA] = int8(frames)
	hero.AFNum = int8(actionFrame)
}

// applyWeaponIndependentFrames writes the death and casting rows, which do not
// depend on the weapon (player.cpp:2267-2269).
//
// Two of upstream's three sibling writes in that block are NOT ported, and they
// are NOT the same branch (review N2):
//   - the Warrior/Barbarian BOW idle override `_pNFrames = 8`
//     (player.cpp:2270-2271) IS reachable — it is guarded on the class, the bow
//     graphic and leveltype != DTYPE_TOWN, independent of the armour index — so
//     a warrior holding a bow keeps the row's 10 idle frames here where upstream
//     writes 8 (recorded deviation, home: the class-row/equipment bean);
//   - the armour death override `_pDFrames = 15` (player.cpp:2272-2273) is
//     unreachable this session: _pgfxnum's armour half has no producer.
func (s *Session) applyWeaponIndependentFrames(row AnimRow) {
	hero, _ := s.hero()

	hero.AnimationFrameCounts[frameD] = int8(row.DeathFrames)
	hero.AnimationFrameCounts[frameS] = int8(row.CastingFrames)
	hero.SFNum = int8(row.CastingActionFrame)
}

// animFrames is getAnimationFramesAndTicksPerFrame (player.cpp:1791-1824): the
// frame count and ticks-per-frame of one player graphic.
func (s *Session) animFrames(graphic uint8) (frames, ticksPerFrame int) {
	counts := s.Hero.AnimationFrameCounts

	switch graphic {
	case graphicStand:
		return int(counts[frameN]), standTicksPerFrame
	case graphicWalk:
		return int(counts[frameW]), 1
	case graphicAttack:
		return int(counts[frameA]), 1
	case graphicHit:
		return int(counts[frameH]), 1
	case graphicLightning, graphicFire, graphicMagic:
		return int(counts[frameS]), 1
	case graphicDeath:
		return int(counts[frameD]), deathTicksPerFrame
	case graphicBlock:
		return int(counts[frameB]), blockTicksPerFrame
	default:
		// app_fatal("Unknown player graphics") is upstream's default arm
		// (player.cpp:1826); a data row that names no graphic is a content
		// defect, so the stand row is the honest answer here.
		return int(counts[frameN]), 1
	}
}

// newPlrAnim is NewPlrAnim (player.cpp:1766-1790) without the sprite binding: it
// reads the graphic's counts off the entity and hands them to the animation with
// the caller's distribution flags, skipped frames and distribution limit.
func (s *Session) newPlrAnim(graphic uint8, flags animation.DistFlags, skipped, distribute int) {
	frames, ticks := s.animFrames(graphic)

	s.Hero.AnimInfo.SetNewAnimation(frames, ticks, animation.NewAnimationOptions{
		Flags:                       flags,
		NumSkippedFrames:            skipped,
		DistributeFramesBeforeFrame: distribute,
	})
}

// StartStand is StartStand (player.cpp:363-378): the hero stops, faces dir and
// stands. FixPlayerLocation points the future tile back at the tile it stands on
// (player.cpp:1952-1962), so a stand never leaves a pending move behind.
func (s *Session) startStand(rec *tickRecorder, dir uint8) {
	s.newPlrAnim(graphicStand, animation.FlagNone, 0, 0)
	s.Hero.Mode = entities.ModeStand
	s.fixPlayerLocation(dir)
	s.setPlayerOld()

	if rec != nil {
		rec.modeChanged(entities.ModeStand)
	}
}

// fixPlayerLocation is FixPlayerLocation (player.cpp:1952-1962): the future tile
// collapses onto the tile, the facing is written, and the light/vision slots
// follow the hero (the light slot's move is the lighting slice's; the vision
// move is wired through MoveVision).
func (s *Session) fixPlayerLocation(dir uint8) {
	s.Hero.Position.Future = s.Hero.Position.Tile
	s.State.SetHeroFuture(world.Tile{X: s.Hero.Position.Future.X, Y: s.Hero.Position.Future.Y})
	s.Hero.Direction = dir
	s.moveVision()
}

// setPlayerOld is SetPlayerOld (player.cpp:1944-1947).
func (s *Session) setPlayerOld() { s.Hero.Position.Old = s.Hero.Position.Tile }

// clearStateVariables is ClearStateVariables (player.cpp:166-172).
func (s *Session) clearStateVariables() {
	s.Hero.Position.Temp = engine.Point{}
	s.Hero.TempDirection = DirSouth
	s.Hero.ExecutedSpell.SpellLevel = 0
}

// moveVision is the ChangeVisionXY half of the tile writes the walk and the
// location fix perform (player.cpp:427-428, :1959). A session with no vision
// subsystem wires no mover, so this is a no-op there.
func (s *Session) moveVision() {
	if s.MoveVision == nil {
		return
	}

	s.MoveVision(world.Tile{X: s.Hero.Position.Tile.X, Y: s.Hero.Position.Tile.Y})
}
