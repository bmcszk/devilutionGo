package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

const (
	// StreamCombat is the RNG stream the combat roll pipeline draws from: the hit
	// roll, the damage roll and the critical roll (player.cpp:542-578).
	StreamCombat = "combat"
	// myPlayerID is MyPlayer's id: the single entry in Players for a single-player
	// game, which is also the bit Monster::tag sets (monster.cpp:4981-4983).
	myPlayerID = 0
	// verbIDAttack is the plain monster-id row of KindMouseAttack's B word
	// (diablo.cpp:277-316: 0 = id, 1 = tile, 2 = talk).
	verbIDAttack = 0
)

// RndSource builds the handler's Rnd from the kernel streams. Production passes
// nil, which draws from the named stream; a test passes a scripted source so the
// roll order is pinnable.
type RndSource func(streams *kernel.Streams) Rnd

// AttackConfig carries the hero-side and stream inputs the attack handler cannot
// read off the entities: everything a fresh hero has zeroed, plus where the rolls
// come from.
type AttackConfig struct {
	// Stream is the RNG stream name the rolls are drawn from (StreamCombat).
	Stream string
	// BaseMeleeToHit is the class's baseMeleeToHit (playerdat.cpp:203; the
	// committed warrior row carries 70), the constant term of GetMeleeToHit.
	BaseMeleeToHit int
	// Weapon is the equipped weapon type PlrHitMonst's class modifiers branch on;
	// an unequipped hero has WeaponNone.
	Weapon combat.WeaponType
	// Rnd overrides the roll source; nil means "draw from Stream".
	Rnd RndSource
}

// RegisterAttack wires the production kill path on k: a KindMouseAttack command
// resolves the monster id, runs the landed 1:1 PlrHitMonstCore pipeline with a Ref
// derived from the hero and the monster's own row, applies the damage and
// announces a death (ADR-018 laws 2 and 3).
//
// Recorded deviations from PlrHitMonst (each with its home):
//
//   - The item-effect block (SpectralArrow, Devastation, Doppelganger, Jesters,
//     Peril, life/mana steal, knockback) is not ported: every branch reads
//     _pIFlags / pDamAcFlags, which are zero for an unequipped hero, so the word
//     is identical. Home: the item-effect bean.
//   - A non-lethal hit emits no event. Upstream announces the death
//     (CMD_MONSTDEATH, monster.cpp:3884) and the damage only to the net
//     (CMD_MONDMG, :3889, a no-op in single player), so the event vocabulary
//     carries the death alone; the hit points still change.
//   - M_StartHit's animation tagging and the knockback are animation/AI state.
//   - isPlayerMinion reads the AI id instead of the MFLAG_GOLEM bit, because the
//     monstdat ability-flag packing is deferred (see isPlayerMinion).
func RegisterAttack(k *kernel.Kernel, reg *Registry, hero *entities.Player, cfg AttackConfig) {
	k.Register(kernel.KindMouseAttack, attackHandler(reg, hero, cfg))
}

// attackHandler applies one KindMouseAttack command: A is the ranged flag (unused
// here), B the verb word and C the monster id.
func attackHandler(reg *Registry, hero *entities.Player, cfg AttackConfig) kernel.Handler {
	draw := attackRnd(cfg)

	return func(c kernel.Command, streams *kernel.Streams) []kernel.Event {
		monster, stats, ok := attackTarget(reg, c)
		if !ok {
			return nil
		}

		return settleAttack(reg, c, hero, cfg, stats, monster, draw(streams))
	}
}

// attackRnd resolves the handler's roll source: the configured override, or the
// named kernel stream.
func attackRnd(cfg AttackConfig) RndSource {
	if cfg.Rnd != nil {
		return cfg.Rnd
	}

	stream := cfg.Stream

	return func(streams *kernel.Streams) Rnd { return StreamRnd(streams, stream) }
}

// attackTarget resolves one command's target: only the plain id verb addresses a
// monster, and only a monster that is possible to hit can be attacked — upstream
// returns before ANY roll when isPossibleToHit is false (player.cpp:534-535).
func attackTarget(reg *Registry, c kernel.Command) (*entities.Monster, TypeStats, bool) {
	if c.B != verbIDAttack {
		return nil, TypeStats{}, false
	}

	monster, stats, ok := reg.target(int(c.C))
	if !ok || !possibleToHit(monster) {
		return nil, TypeStats{}, false
	}

	return monster, stats, true
}

// settleAttack rolls the landed pipeline, applies its word and announces the death
// a lethal blow leaves (player.cpp:542-694).
func settleAttack(
	reg *Registry, c kernel.Command, hero *entities.Player, cfg AttackConfig,
	stats TypeStats, monster *entities.Monster, rnd Rnd,
) []kernel.Event {
	hit, damage := combat.PlrHitMonstCore(combatRef(hero, monster, stats, cfg), rnd)
	if !hit {
		return nil
	}

	applyMonsterDamage(monster, damage)
	tagMonster(monster)

	if !hasNoLife(monster) {
		return nil
	}

	return killMonster(reg, int(c.C), monster, cfg.Stream, damage)
}

// combatRef derives PlrHitMonst's inputs from the hero and the placed monster
// (player.cpp:529-600): the hero's melee to-hit (GetMeleePiercingToHit,
// player.h:571-590), the monster's armor through CalculateArmorPierce
// (player.h:655-676), the hero's damage words and the monster's class.
func combatRef(
	hero *entities.Player, monster *entities.Monster, stats TypeStats, cfg AttackConfig,
) combat.Ref {
	return combat.Ref{
		Class:       combat.Class(hero.Class),
		Level:       int(hero.PlrLevel),
		Adjacent:    false,
		Petrified:   monster.Mode == monsterModePetrified,
		ToHitBonus:  meleePiercingToHit(hero, cfg.BaseMeleeToHit),
		ArmorPierce: calculateArmorPierce(int(monster.ArmorClass)),
		MinDam:      hero.IMinDam,
		MaxDam:      hero.IMaxDam,
		BonusDamPct: hero.IBonusDam,
		BonusDamMod: hero.IBonusDamMod,
		DamageMod:   hero.DamageMod,
		Weapon:      cfg.Weapon,
		MClass:      stats.MonsterClass,
		TripleDemon: false,
	}
}

// meleePiercingToHit is GetMeleePiercingToHit (player.h:583-590): the melee to-hit
// (level + dexterity/2 + item bonus + the class's baseMeleeToHit) plus the armor
// pierce bonus, which applies outside Hellfire only.
func meleePiercingToHit(hero *entities.Player, baseMeleeToHit int) int {
	return int(hero.PlrLevel) + hero.Dexterity/2 + hero.IBonusToHit + baseMeleeToHit + hero.IEnAc
}

// calculateArmorPierce is CalculateArmorPierce for melee (player.h:655-676): the
// monster's armor, floored at zero. The two reductions upstream applies need the
// Hellfire flag and the Barbarian class, neither of which this build carries yet.
func calculateArmorPierce(monsterArmor int) int {
	return max(monsterArmor, 0)
}

// applyMonsterDamage is ApplyMonsterDamage's state half (monster.cpp:3873-3890):
// the damage word is in the 1/64 scale the pipeline returns, so it subtracts
// directly.
func applyMonsterDamage(monster *entities.Monster, damage int64) {
	monster.HitPoints -= int(damage)
}

// tagMonster is Monster::tag (monster.cpp:4981-4983): the kill mask records which
// player hit the monster, which is who shares the experience.
func tagMonster(monster *entities.Monster) {
	monster.WhoHit |= int8(1 << myPlayerID)
}
