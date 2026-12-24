package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// Step is one tick's AI pass: the ordered per-monster driver below. It replaces
// upstream's ProcessMonsters call from the game-logic phase.
type Step func(*State, uint32) []kernel.Event

// Register wires the AI on a kernel: a KindProcessMonsters command runs one Step at
// the pass tick, INSIDE the kernel's ordered pass, so the monsters' decisions and
// rolls are part of the trace like any other handler (ADR-018 laws 1 and 3).
//
// The handler BINDS the state's roll source from the kernel's own VANILLA stream
// before the pass runs. Every strategy's roll is upstream's GenerateRnd on the ONE
// global LCG (random.cpp:17), so the AI draws from the same generator the kill's
// SetRndSeed re-anchors (monster.cpp:4013): the post-kill AI trajectory is a
// function of the dying monster's seed. A state handed over with no Rnd is what
// production builds — the composition root owns the streams, not the AI.
//
// The strategies are the content pack's table: one Strategy per behaviour tag the
// registry's type rows carry. A type whose tag has no strategy does nothing, which
// is honest — upstream's AiProc table has a row for every AI ordinal, and a missing
// row upstream is a crash, so the difference is recorded rather than papered over
// with a default behaviour.
func Register(k *kernel.Kernel, s *State, strategies map[string]Strategy) {
	step := DefaultStep(strategies)
	k.Register(kernel.KindProcessMonsters, func(_ kernel.Command, streams *kernel.Streams) []kernel.Event {
		s.Rnd = kernel.StreamRnd(streams, kernel.VanillaStream)
		s.Streams = streams

		return step(s, 0)
	})
}

// DefaultStep builds the per-tick driver over a state and a strategy table.
func DefaultStep(strategies map[string]Strategy) Step {
	return func(state *State, tick uint32) []kernel.Event {
		return ProcessMonsters(state, strategies, tick)
	}
}

// ProcessMonsters is ProcessMonsters (monster.cpp:4266-4349): the ordered per-monster
// pass. For each live monster, in id order:
//
//  1. FollowTheLeader — a leashed minion inherits its leader's alertness.
//  2. The multiplayer lockstep re-anchor, when gbIsMultiplayer (:4273-4278).
//  3. The hit-point regeneration hook (monster.cpp:4278-4286).
//  4. The visibility read, the greetings hook and the idle enemy search
//     (:4288-4303).
//  5. The enemy-position mirror (:4305-4316) and the activeForTicks count
//     (:4318-4326).
//  6. The `while (true)` loop: [decide -> advance stance -> group cohesion] until
//     the stance reports no mode holds any more (:4329-4336).
//  7. One animation tick, unless the monster is petrified or its animation is
//     locked (:4337-4339).
//
// The order is the parity surface: a monster's decision sees every EARLIER
// monster's new state and no later monster's.
func ProcessMonsters(s *State, strategies map[string]Strategy, tick uint32) []kernel.Event {
	var events []kernel.Event

	s.Registry.PruneInvalid()

	for _, id := range s.Active() {
		monster, ok := s.MonsterAt(id)
		if !ok || monster.IsInvalid {
			continue
		}

		reanchorForLockstep(s, monster)
		events = append(events, processMonster(s, strategies, id, monster, tick)...)
	}

	s.Registry.PruneInvalid()

	return events
}

// processMonster runs one monster's whole turn: the pre-loop bookkeeping, the mode
// loop and the single animation tick.
func processMonster(s *State, strategies map[string]Strategy, id int, monster *entities.Monster,
	tick uint32,
) []kernel.Event {
	var events []kernel.Event

	FollowTheLeader(s, monster)
	regenerate(s, monster)

	visible := s.Visible(monster.Position.Tile)
	if visible && monster.ActiveForTicks == 0 {
		UpdateEnemy(s, monster)
	}

	if visible {
		mirrorEnemyInSight(s, monster)
	} else {
		mirrorEnemyOutOfSight(s, monster)
	}

	for {
		before := monster.Mode

		decide(s, strategies, monster)

		inMode, stanceEvents := UpdateModeStance(s, monster, tick)
		events = append(events, stanceEvents...)
		events = append(events, modeChange(id, monster, before)...)

		if !inMode {
			break
		}

		GroupUnity(s, monster)
	}

	tickAnimation(monster)

	return events
}

// regenerate runs the content's per-tick hit-point rule (monster.cpp:4278-4286).
func regenerate(s *State, monster *entities.Monster) {
	if s.Profile.Regen != nil {
		s.Profile.Regen(monster)
	}
}

// mirrorEnemyInSight is the enemy-position bookkeeping for a monster that can see
// (monster.cpp:4305-4326): the enemy position tracks the target's own future
// position, and the last-seen position follows it.
func mirrorEnemyInSight(s *State, monster *entities.Monster) {
	mirrorEnemyPosition(s, monster)
	monster.Position.Last = monster.EnemyPosition
	monster.ActiveForTicks = 255
}

// mirrorEnemyOutOfSight is the same bookkeeping for a monster that cannot see
// (monster.cpp:4305-4326): the enemy position still tracks the target, but the
// last-seen position does not move and the alertness counts down.
func mirrorEnemyOutOfSight(s *State, monster *entities.Monster) {
	mirrorEnemyPosition(s, monster)

	if monster.Flags&FlagTargetsMonster != 0 {
		return
	}

	if monster.ActiveForTicks != 0 {
		monster.ActiveForTicks--
	}
}

// mirrorEnemyPosition copies the enemy's future position onto the monster's enemy
// position, unless the monster has no enemy.
func mirrorEnemyPosition(s *State, monster *entities.Monster) {
	if monster.Flags&FlagNoEnemy != 0 {
		return
	}

	enemy, ok := s.enemyTarget(monster)
	if !ok {
		return
	}

	monster.EnemyPosition = enemy.Future
}

// decide runs the monster type's strategy (upstream's AiProc[monster.ai] row,
// monster.cpp:4330-4332). The MFLAG_SEARCH pathing half is not ported, so the
// strategy always runs.
func decide(s *State, strategies map[string]Strategy, monster *entities.Monster) {
	strategy, ok := behaviorStrategy(s, strategies, monster)
	if !ok {
		return
	}

	strategy(s, monster)
}

// behaviorStrategy resolves the monster's strategy off its type's behaviour tag.
func behaviorStrategy(s *State, strategies map[string]Strategy, monster *entities.Monster) (Strategy, bool) {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if !ok {
		return nil, false
	}

	strategy, ok := strategies[spec.Behaviour]

	return strategy, ok
}

// modeChange announces a stance transition: a monster whose mode word moved emits
// KindMonsterModeChanged, which is what makes the mode machine visible in the
// trace hash.
func modeChange(id int, monster *entities.Monster, before uint8) []kernel.Event {
	if monster.Mode == before {
		return nil
	}

	return []kernel.Event{{
		Kind: kernel.KindMonsterModeChanged,
		A:    int32(id),
		B:    int32(monster.Mode),
	}}
}

// tickAnimation is the single `animInfo.processAnimation` call after the mode loop
// (monster.cpp:4337-4339): petrified monsters and locked animations do not advance.
func tickAnimation(monster *entities.Monster) {
	if monster.Mode == ModePetrified || monster.Flags&FlagAllowSpecial != 0 {
		return
	}

	if monster.Flags&FlagLockAnimation != 0 {
		monster.AnimInfo.ProcessAnimationReverse()

		return
	}

	monster.AnimInfo.ProcessAnimation()
}

// enemyTarget resolves the monster's current enemy as a Target, so the mirror can
// copy its future position. Upstream indexes Players or Monsters by the enemy word;
// the World's target list is the generic equivalent.
func (s *State) enemyTarget(monster *entities.Monster) (Target, bool) {
	for _, target := range s.World.Targets() {
		if target.ID == int(monster.Enemy) && target.Monster == (monster.Flags&FlagTargetsMonster != 0) {
			return target, true
		}
	}

	return Target{}, false
}

// reanchorForLockstep is ProcessMonsters' per-monster re-anchor
// (monster.cpp:4273-4278):
//
//	if (gbIsMultiplayer) {
//	    SetRndSeed(monster.aiSeed);
//	    monster.aiSeed = AdvanceRndSeed();
//	}
//
// It is a LOCKSTEP aid, not a gameplay rule: the state it sets is exactly the word
// the next draw would have produced anyway (monster.aiSeed = AdvanceRndSeed() IS the
// following draw), so single player never runs it — gating it is what makes the
// single-player tape draw the one global sequence. A state with no book cannot
// re-anchor and consumes nothing.
func reanchorForLockstep(s *State, monster *entities.Monster) {
	if !s.Flags.Multiplayer || s.Streams == nil {
		return
	}

	if !s.Streams.Reseed(kernel.VanillaStream, monster.AiSeed) {
		return
	}

	monster.AiSeed = uint32(kernel.StreamNext(s.Streams, kernel.VanillaStream).AdvanceRndSeed())
}
