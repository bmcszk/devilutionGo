package ai

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// diabloLeashRadius is DirOK's `WalkingDistance(...) < 4` bound
	// (monster.cpp:4372-4376): a leashed minion may not step further than three
	// tiles from its leader.
	diabloLeashRadius = 4
)

// unusedEntity keeps the entities import visible: the profile's policy signature is
// the generic seam's, and Monster pointers travel through it.
var _ = entities.Monster{}

// MStartHit is M_StartHit's non-lethal half (monster.cpp:3970-3986): a blow that
// leaves the monster alive still interrupts it, and the interruption is what the
// AI's stance machine sees.
//
// Three effects, in upstream's order:
//
//  1. IsHardHit (monster.cpp:986-998) — the profile's policy, which the composition
//     root closes over the monster's type row.
//  2. A hard hit on the Scavenger family clears the heal run: `goal = Normal`,
//     `goalVar1 = 0`, `goalVar2 = 0` (monster.cpp:3977-3982).
//  3. A non-petrified monster enters the HitRecovery stance (StartMonsterGotHit,
//     monster.cpp:3984-3986).
//
// It reports whether the monster was interrupted, so a caller can tell a soft blow
// from a hard one.
func MStartHit(s *ai.State, id, damage int) bool {
	monster, ok := s.MonsterAt(id)
	if !ok {
		return false
	}

	if s.Profile.HardHit != nil && !s.Profile.HardHit(monster, damage) {
		return false
	}

	if isScavengerFamily(s, id) {
		monster.Goal = ai.GoalNormal
		monster.GoalVar1 = 0
		monster.GoalVar2 = 0
	}

	return ai.StartMonsterGotHitIfHard(s, monster, damage)
}

// HitHook adapts MStartHit to the generic mechanism's Content.OnHit seam: the damage
// flow calls it after the word landed on a monster that still has life.
//
// The state is built per call from the seam's own registry, so the hook can be built
// before the registry exists — the composition root passes it INTO the registry's
// options, which is the only order available.
//
// Deviations, each with its home:
//
//   - Single-hero retarget: upstream reaches the interrupt through
//     M_StartHit(monster, player, dam) (monster.cpp:3989-4004), which also retargets
//     the monster at its attacker (enemy, enemyPosition, MFLAG_TARGETS_MONSTER
//     cleared, direction re-aimed). This port leaves the retarget to UpdateEnemy,
//     which re-acquires the hero every visible tick (monster.cpp:4288-4303) —
//     identical while the game has one player. Home: the multiplayer wave, which is
//     what makes two attackers observable.
//   - MT_BLINK's hard-hit Teleport (monster.cpp:3972-3974) is not ported: it needs
//     GetTeleportTile's search over the level's walkable cells, and MT_BLINK's band is
//     3..5, so the L1 roster cannot meet it. Home: the abilities slice.
func HitHook(w ai.World) func(reg *ai.Monsters, id, damage int) {
	return func(reg *ai.Monsters, id, damage int) {
		MStartHit(&ai.State{World: w, Registry: reg, Profile: Profile(reg)}, id, damage)
	}
}

// Profile is Diablo's AI tuning over a monster set — every constant the generic
// kernel parameterises that is Diablo's own:
//
//   - LeashRadius is DirOK's `< 4` (monster.cpp:4372-4376): a leashed minion may not
//     step further than three tiles from its leader.
//   - HardHit is IsHardHit (monster.cpp:986-998): the Sneak family always takes a
//     hard hit, every other monster does when `(damage >> 6) >= level + 3`. The level
//     comes from the monster's OWN type row, which is why the policy closes over the
//     registry instead of being a constant.
//   - Regen is ProcessMonsters' per-tick regeneration (monster.cpp:4278-4286): a
//     wounded monster heals `level` raw units, or `level/2` above level 1, clamped at
//     its maximum.
func Profile(registry *ai.Monsters) ai.Profile {
	return ai.Profile{
		LeashRadius: diabloLeashRadius,
		HardHit:     hardHit(registry),
		Regen:       regenerate(registry),
	}
}

// DeathHook adapts the death-flow area hook (M_FallenFear) to the generic
// mechanism's Content.OnDeathArea seam, which hands over the registry and the death
// tile but not the world surface the area query needs.
//
// It is the composition root's one-liner: cmd builds the world, this closes over it,
// and diablo/monsters passes the result into the registry's options.
func DeathHook(w ai.World) func(reg *ai.Monsters, tile world.Tile) {
	return func(reg *ai.Monsters, tile world.Tile) { OnDeathArea(w, reg, tile) }
}

// hardHit adapts IsHardHit to the kernel's profile signature, resolving the
// monster's level from its type row.
func hardHit(registry *ai.Monsters) func(*entities.Monster, int) bool {
	return func(m *entities.Monster, damage int) bool {
		return monsters.HardHit(levelOf(registry, m), m, damage)
	}
}

// regenerate is ProcessMonsters' hit-point regeneration (monster.cpp:4278-4286).
func regenerate(registry *ai.Monsters) func(*entities.Monster) {
	return func(m *entities.Monster) {
		if m.HitPoints >= m.MaxHitPoints {
			return
		}

		level := levelOf(registry, m)
		if level > 1 {
			m.HitPoints += level / 2
		} else {
			m.HitPoints += level
		}

		m.HitPoints = min(m.HitPoints, m.MaxHitPoints)
	}
}

// isScavengerFamily reports whether a monster's type carries the Scavenger
// behaviour: the four committed rows (MT_NSCAV, MT_BSCAV, MT_WSCAV, MT_YSCAV) and
// Hellfire's MT_GRAVEDIG all carry `ai = Scavenger`, so the behaviour tag names the
// same set upstream's type list does (monster.cpp:3977).
func isScavengerFamily(s *ai.State, id int) bool {
	spec, ok := s.Registry.Type(id)

	return ok && spec.Behaviour == BehaviourScavenger
}
