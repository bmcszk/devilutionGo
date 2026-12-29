package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

const (
	// StreamCombat is the RNG stream the combat roll pipeline draws from: the hit
	// roll, the damage roll and the critical roll. All three are PlrHitMonst's
	// GenerateRnd/RandomIntBetween draws on the ONE global LCG (player.cpp:543-578),
	// so the combat pipeline reads the kernel's vanilla stream.
	StreamCombat = kernel.VanillaStream
	// VerbIDAttack is the plain monster-id row of the attack command's B word: 0
	// is the id, 1 the tile and 2 the talk row.
	VerbIDAttack = 0
	// MyPlayerID is the local hero's id: the single entry in the player list for a
	// single-player game, which is also the bit Monster::tag sets. A multiplayer
	// pack supplies the caller's own id instead.
	MyPlayerID = 0
)

// AttackConfig carries the hero-side and stream inputs the attack handler cannot
// read off the entities: everything a fresh hero has zeroed, plus where the rolls
// come from.
type AttackConfig struct {
	// Stream is the RNG stream name the rolls are drawn from (StreamCombat).
	Stream string
	// Rnd overrides the roll source; nil means "draw from Stream".
	Rnd kernel.RndSource
}

// HitMonster resolves ONE hero blow on a monster id — the damage half of DoAttack
// (player.cpp:820-824, `if (didhit && DamageWeapon(player, 30))`): the same
// attackTarget guard, the same content Resolve and the same kill flow the click
// handler used to run inline, now called from the hero's action frame instead
// (internal/game/player's BlowResolver seam).
//
// It is the reason a click is no longer a blow: the click ARMS a destination and
// this runs on the frame the swing lands (_pAFNum-1).
func HitMonster(
	reg *Registry, hero *entities.Player, cfg AttackConfig, id int, streams *kernel.Streams,
) []kernel.Event {
	events, _ := HitMonsterOutcome(reg, hero, cfg, id, streams)

	return events
}

// HitMonsterOutcome is HitMonster reporting whether the blow landed.
func HitMonsterOutcome(
	reg *Registry, hero *entities.Player, cfg AttackConfig, id int, streams *kernel.Streams,
) ([]kernel.Event, bool) {
	command := kernel.Command{Kind: kernel.KindMouseAttack, B: VerbIDAttack, C: int32(id)}

	monster, spec, ok := attackTarget(reg, command)
	if !ok {
		return nil, false
	}

	// The roll happens ONLY once the content accepted the target: a corpse or an
	// unhittable monster consumes no draw (attackTarget's own clause).
	draw := attackRnd(cfg)(streams)

	return settleAttack(reg, command, AttackInput{Attacker: hero, Target: monster, Type: spec}, draw, cfg.Stream)
}

// RegisterAttack wires the DAMAGE verb on k: a KindMouseAttack command resolves
// the monster id, asks the content's Resolve for the damage word, applies it and
// announces a death (ADR-018 laws 2 and 3).
//
// It is the content layer's own one-blow verb — the damage formula's proof and
// the hand-built oracles' driver. The LIVE click path does not use it: a click
// arms a destination and the blow lands on the hero's action frame, which is
// HitMonster's caller (internal/game/player). A session that registered both
// this verb and the click verb on one kind would strike twice per click.
//
// The resolution itself is content (ADR-022's Resolver seam): Diablo's
// PlrHitMonstCore lives in internal/diablo/combat and the diablo pack injects it.
func RegisterAttack(k *kernel.Kernel, reg *Registry, hero *entities.Player, cfg AttackConfig) {
	k.Register(kernel.KindMouseAttack, attackHandler(reg, hero, cfg))
}

// attackHandler applies one KindMouseAttack command: A is the ranged flag (unused
// here), B the verb word and C the monster id.
func attackHandler(reg *Registry, hero *entities.Player, cfg AttackConfig) kernel.Handler {
	draw := attackRnd(cfg)

	return func(c kernel.Command, streams *kernel.Streams) []kernel.Event {
		monster, spec, ok := attackTarget(reg, c)
		if !ok {
			return nil
		}

		events, _ := settleAttack(reg, c, AttackInput{Attacker: hero, Target: monster, Type: spec}, draw(streams),
			cfg.Stream)

		return events
	}
}

// attackRnd resolves the handler's roll source: the configured override, or the
// named kernel stream.
func attackRnd(cfg AttackConfig) kernel.RndSource {
	if cfg.Rnd != nil {
		return cfg.Rnd
	}

	stream := cfg.Stream

	return func(streams *kernel.Streams) kernel.Rnd { return kernel.StreamRnd(streams, stream) }
}

// attackTarget resolves one command's target: only the plain id verb addresses a
// monster, and only a monster that is possible to hit can be attacked — a
// content clause runs before ANY roll, so a corpse consumes no draw.
func attackTarget(reg *Registry, c kernel.Command) (*entities.Monster, Type, bool) {
	if c.B != VerbIDAttack {
		return nil, Type{}, false
	}

	monster, spec, ok := reg.Target(int(c.C))
	if !ok || reg.hasNoLife(monster) {
		return nil, Type{}, false
	}

	if hittable := reg.opts.Content.Hittable; hittable != nil && !hittable(monster) {
		return nil, Type{}, false
	}

	return monster, spec, true
}

// settleAttack rolls the content's damage formula, applies its word and announces
// the death a lethal blow leaves.
func settleAttack(
	reg *Registry, c kernel.Command, in AttackInput, rnd kernel.Rnd, stream string,
) ([]kernel.Event, bool) {
	hit, damage := reg.opts.Content.Resolve(in, rnd)
	if !hit {
		return nil, false
	}

	in.Target.HitPoints -= int(damage)
	tagMonster(in.Target)

	if !reg.hasNoLife(in.Target) {
		return hitEvents(reg, c, in.Target, int(damage)), true
	}

	// The kill announces the stream the blow drew from, so the death flow re-anchors
	// the generator the combat rolls actually used.
	return killMonster(reg, int(c.C), in.Target, stream, damage), true
}

// hitEvents runs the content's non-lethal-hit hook and announces the stance the
// hook moved the monster into. The transition is a real state change, so ADR-018 law
// 2 makes it an event: KindMonsterModeChanged, in the shape the AI driver's own mode
// announcements use, so a presentation consumer sees a hit reaction the same way it
// sees any other stance change.
func hitEvents(reg *Registry, c kernel.Command, monster *entities.Monster, damage int) []kernel.Event {
	onHit := reg.opts.Content.OnHit
	if onHit == nil {
		return nil
	}

	before := monster.Mode
	onHit(reg, int(c.C), damage)

	if monster.Mode == before {
		return nil
	}

	return []kernel.Event{{
		Kind: kernel.KindMonsterModeChanged,
		A:    int32(c.C),
		B:    int32(monster.Mode),
	}}
}

// tagMonster is Monster::tag (monster.cpp:4981-4983): the kill mask records which
// player hit the monster, which is who shares the experience.
func tagMonster(monster *entities.Monster) {
	monster.WhoHit |= int8(1 << MyPlayerID)
}
