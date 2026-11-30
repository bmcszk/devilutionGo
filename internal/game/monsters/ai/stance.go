package ai

import (
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// stanceArms is UpdateModeStance's switch as a table, indexed by Mode ordinal
// (monster.cpp:3169-3215). Building it once keeps the dispatch O(1) and keeps the
// arm count checkable; the function below is the upstream switch's exact shape.
var stanceArms = [modeCount]stanceArm{
	ModeStand:               standArm,
	ModeMoveNorthwards:      walkArm,
	ModeMoveSouthwards:      walkArm,
	ModeMoveSideways:        walkArm,
	ModeMeleeAttack:         MonsterAttack,
	ModeHitRecovery:         MonsterGotHit,
	ModeDeath:               deathArm,
	ModeSpecialMeleeAttack:  MonsterSpecialAttack,
	ModeFadeIn:              MonsterFadeIn,
	ModeFadeOut:             MonsterFadeOut,
	ModeRangedAttack:        MonsterRangedAttack,
	ModeSpecialStand:        MonsterSpecialStand,
	ModeSpecialRangedAttack: MonsterRangedSpecialAttack,
	ModeDelay:               MonsterDelay,
	ModeCharge:              noModeArm,
	ModePetrified:           noModeArm,
	ModeHeal:                noModeArm,
	ModeTalk:                noModeArm,
}

// stanceArm is one row of the mode machine: what a stance does for one tick and
// whether a mode still holds afterwards.
type stanceArm func(s *State, monster *entities.Monster, tick uint32) (bool, []kernel.Event)

// UpdateModeStance is UpdateModeStance (monster.cpp:3169-3215): advance the
// monster's current stance one tick and report whether a mode still holds.
//
// true means the driver re-enters its decide/advance loop for this monster; false
// means the monster's turn is over. The return value IS the `while (true)` law of
// ProcessMonsters (:4329-4336).
//
// All eighteen Mode ordinals have an arm. The L1 behaviours this wave ports reach
// ten of them (Stand, Move x3, MeleeAttack, HitRecovery, Death, SpecialStand,
// Delay, plus Petrified through a content hook); the ranged, charge, fade, Heal and
// Talk arms are cited and unreachable for a Zombie, Skeleton, Fallen or Scavenger —
// see TestRangedStanceArmsAreUnreachableForTheLevelOneBehaviours.
func UpdateModeStance(s *State, monster *entities.Monster, tick uint32) (bool, []kernel.Event) {
	if int(monster.Mode) >= len(stanceArms) {
		return false, nil
	}

	return stanceArms[monster.Mode](s, monster, tick)
}

// MonsterAttack is MonsterAttack (monster.cpp:1291-1319): on the Attack sequence's
// action frame the blow is resolved against the enemy; on the sequence's last frame
// the monster returns to standing.
//
// The magma and storm extra-frame branches (:1300-1310) key off type ids this
// generic package cannot name; the content pack's strategy supplies them through
// its own Attack hook, so the port keeps the generic shape and the pack's rows
// carry the specials.
func MonsterAttack(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if ok && monster.AnimInfo.CurrentFrame == spec.Animation.AttackFrame-1 {
		events := AttackEnemy(s, monster)
		if monster.AnimInfo.IsLastFrame() {
			MStartStand(s, monster, int8(monster.Direction))
		}

		return true, events
	}

	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// MonsterGotHit is MonsterGotHit (monster.cpp:1549-1559): the HitRecovery stance
// ends on the last frame.
func MonsterGotHit(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if !monster.AnimInfo.IsLastFrame() {
		return false, nil
	}

	MStartStand(s, monster, int8(monster.Direction))

	return true, nil
}

// MonsterSpecialStand is MonsterSpecialStand (monster.cpp:1521-1536): the Special
// sequence's stance ends on the last frame.
func MonsterSpecialStand(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if !monster.AnimInfo.IsLastFrame() {
		return false, nil
	}

	MStartStand(s, monster, int8(monster.Direction))

	return true, nil
}

// MonsterDelay is MonsterDelay (monster.cpp:1545-1561): decrement var2 and, when it
// reaches zero, stand up — restoring the frame the Stand animation had reached, so
// the wait does not visibly restart the sequence.
func MonsterDelay(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if ok {
		monster.AnimInfo.ChangeAnimationData(int(spec.Animation.Frames[GraphicStand]),
			int(spec.Animation.Rate[GraphicStand]))
	}

	// `if (monster.var2-- == 0)` — the post-decrement always happens and the
	// comparison is against the OLD value, so var2 = 0 both stands up and goes to
	// -1 (monster.cpp:1554-1559).
	waiting := monster.Var2
	monster.Var2--

	if waiting != 0 {
		return false, nil
	}

	// M_StartStand re-binds the animation, which resets currentFrame to 0, so
	// upstream saves the frame across it and writes it back: `oFrame =
	// animInfo.currentFrame; M_StartStand; animInfo.currentFrame = oFrame`
	// (monster.cpp:1555-1557). Without the restore the stand sequence restarts.
	frame := monster.AnimInfo.CurrentFrame
	MStartStand(s, monster, int8(monster.Direction))
	monster.AnimInfo.CurrentFrame = frame

	return true, nil
}

// MonsterDeath is MonsterDeath (monster.cpp:4008-4037) reduced to the generic state
// half: the death counter advances and, on the animation's last frame, the monster
// leaves the world (its occupancy clears and the corpse bookkeeping is content's).
func MonsterDeath(s *State, monster *entities.Monster) {
	monster.Var1++

	if !monster.AnimInfo.IsLastFrame() {
		return
	}

	ClearTile(s, monster, monster.Position.Tile)
	monster.IsInvalid = true
}

// MonsterSpecialAttack is MonsterSpecialAttack (monster.cpp:1360-1382): the special
// melee stance attacks on the action frame and ends on the last frame. It is
// UNREACHABLE for the L1 four (see TestRangedStanceArmsAreUnreachableForTheLevelOneBehaviours).
func MonsterSpecialAttack(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if ok && monster.AnimInfo.CurrentFrame == spec.Animation.AttackFrame-1 {
		events := AttackEnemy(s, monster)
		MStartStand(s, monster, int8(monster.Direction))

		return true, events
	}

	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// MonsterRangedAttack is MonsterRangedAttack (monster.cpp:1321-1339): the missile
// is the content's to launch; the stance ends on the last frame. UNREACHABLE for
// the L1 four.
func MonsterRangedAttack(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// MonsterRangedSpecialAttack is MonsterRangedSpecialAttack (monster.cpp:1341-1358):
// the same shape for the second attack sequence. UNREACHABLE for the L1 four.
func MonsterRangedSpecialAttack(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// MonsterFadeIn is MonsterFadein (monster.cpp:1384-1400): an unseen monster fades
// in and then stands. UNREACHABLE for the L1 four.
func MonsterFadeIn(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// MonsterFadeOut is MonsterFadeout (monster.cpp:1402-1418): the reverse fade.
// UNREACHABLE for the L1 four.
func MonsterFadeOut(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	if monster.AnimInfo.IsLastFrame() {
		MStartStand(s, monster, int8(monster.Direction))

		return true, nil
	}

	return false, nil
}

// StartMonsterGotHit is StartMonsterGotHit (monster.cpp:661-672): enter the hit
// recovery stance, snap the position back to where the monster really stands (a
// monster interrupted mid-step loses the step) and re-occupy that tile positively.
func StartMonsterGotHit(s *State, monster *entities.Monster) {
	NewMonsterAnim(s, monster, GraphicGotHit, monster.Direction, animation.FlagNone, 0, 0)
	monster.Mode = ModeHitRecovery
	monster.Position.Tile = monster.Position.Old
	monster.Position.Future = monster.Position.Old
	ClearTile(s, monster, monster.Position.Old)
	OccupyTile(s, monster, monster.Position.Tile)
}

// StartMonsterGotHitIfHard is M_StartHit's non-lethal half (monster.cpp:3968-3986):
// a hard blow interrupts any non-petrified monster, and the profile decides what
// "hard" means (Diablo: `(damage >> 6) >= level + 3`, monster.cpp:986-998).
func StartMonsterGotHitIfHard(s *State, monster *entities.Monster, damage int) bool {
	if s.Profile.HardHit != nil && !s.Profile.HardHit(monster, damage) {
		return false
	}

	if monster.Mode == ModePetrified {
		return false
	}

	StartMonsterGotHit(s, monster)

	return true
}

// standArm is the Stand arm: MonsterIdle, and the turn ends.
func standArm(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	MonsterIdle(s, monster)

	return false, nil
}

// walkArm is the MoveNorthwards/MoveSouthwards/MoveSideways arm: MonsterWalk.
func walkArm(s *State, monster *entities.Monster, tick uint32) (bool, []kernel.Event) {
	return MonsterWalk(s, monster, tick)
}

// deathArm is the Death arm (monster.cpp:1573-1587): MonsterDeath, and the turn
// ends.
func deathArm(s *State, monster *entities.Monster, _ uint32) (bool, []kernel.Event) {
	MonsterDeath(s, monster)

	return false, nil
}

// noModeArm is the arm of a stance that does no per-tick work: Charge (upstream
// falls through to `default`), Petrified (the petrify hook owns it), Heal and Talk.
// Each ends the turn.
func noModeArm(*State, *entities.Monster, uint32) (bool, []kernel.Event) { return false, nil }
