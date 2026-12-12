// Package monsters is Diablo's content pack for the generic monster mechanism in
// internal/game/monsters (ADR-022). It supplies the DATA and the OVERRIDES:
//
//   - the monstdat.tsv type table, read by header name, emitted as generic
//     game/monsters.Type rows with Diablo's own payload (the MonsterAIID ordinal
//     and the undead/demon/animal class);
//   - the constants the generic SHAPES take as configuration: the 1/64 hit-point
//     scale, InitMonster's single-player halving, the melee-stagger margin, the
//     monster-mode ordinals, the damage formula's weapon and class terms;
//   - the monster-family EXCEPTIONS: the Sneak family's always-hard blows and the
//     Gargoyle's kept animation;
//   - the damage formula: combat.PlrHitMonstCore, fed through the generic
//     mechanism's Resolve seam;
//   - the experience ladder's numbers and the class vitals (levelup.go,
//     progression.go).
//
// The generic shapes themselves (the hit-point roll, the stagger threshold, the
// death state, the melee input derivation, the placed stat words) live in
// internal/game/monsters and take this package's constants as config. The generic
// FLOW (registry, placement verb, kill path, death flow) lives there too and is not
// duplicated here.
//
// CHARTER (binding, owner directive 2026-11-29): this package holds SCHEMA +
// CONSTANTS + EXCEPTIONS and nothing else —
//
//   - SCHEMA: the monstdat column mapping by header name (inittypes.go), its
//     enum-name tables, and the Payload it emits;
//   - CONSTANTS: the 1/64 scale, InitMonster's halving, the melee-stagger margin, the
//     mode/goal ordinals, the monster budget, the class vitals and the experience
//     numbers (adapter.go, levelup.go, progression.go, place.go);
//   - EXCEPTIONS: the families that exist only in this game — the Sneak family's
//     always-hard blows, the Gargoyle's kept animation, the Golem's summon row.
//
// A function that would be true of every ARPG does not belong here: it belongs in
// internal/game/monsters (PLACEMENT LAW). cmd assembles; it implements nothing.
//
// Recorded deviations from monster.cpp, each with its home:
//
//   - InitMonster's animation draws: upstream rolls
//     animInfo.tickCounterOfCurrentFrame = GenerateRnd(ticksPerFrame - 1) and
//     animInfo.currentFrame = GenerateRnd(numberOfFrames - 1) before the hit
//     point roll (monster.cpp:203-204), and advances the global seed twice for
//     the item-drop and AI seeds (monster.cpp:230-231 AdvanceRndSeed). This port
//     draws the hit-point roll first and leaves both animation fields and the two
//     seeds zero, because the animation tables and the shared global seed are not
//     wired. Home: the animation wave and the item-drop wave. None of the four
//     draws changes hit points, death or the experience award.
//   - Difficulty scaling: only Normal is ported (monster.cpp:257-278 scales hit
//     points and damage for Nightmare and Hell). Home: the difficulty bean; the
//     demo tape and this wave's oracle both run Normal.
//   - Ability flags and resistances from the monstdat row stay zero on the
//     monster: the columns carry enum-name lists (SEARCH, CAN_OPEN_DOOR,
//     IMMUNE_MAGIC, …) whose bit layout lands with the AI and spell waves.
//   - Pack leaders (PlaceGroup's `leader` argument): the scatter's leader-minion
//     transform (doubled hit points, inherited intelligence, leash bookkeeping)
//     needs a placed leader monster, which lands with unique/pack-leader
//     placement. PlacePack places unled groups, which is every group this wave's
//     oracle spawns.
//   - Unique-monster placement (PlaceUniqueMonst/PlaceUniqueMonsters) stays open
//     on the placement bean: it is gated on quest and level-type state.
//   - The item-effect block of PlrHitMonst (SpectralArrow, Devastation,
//     Doppelganger, Jesters, Peril, life/mana steal, knockback) is not ported:
//     every branch reads _pIFlags / pDamAcFlags, which are zero for an unequipped
//     hero, so the word is identical. Home: the item-effect bean.
//   - M_StartHit's KNOCKBACK is not ported: it needs the hero-side item flags
//     (ISPLKNOCK / pDamAcFlags), which are zero for an unequipped hero. Home: the
//     item-effect bean. The hit's STANCE transition IS wired, through
//     AttackConfig.OnHit: the composition root passes the AI pack's hook
//     (diablo/monsters/ai's HitHook, which runs M_StartHit's Scavenger-goal reset and
//     StartMonsterGotHitIfHard with THIS package's HardHit policy). A registry built
//     without a hook simply never interrupts a monster.
//   - The summon flag is recognised by AI id instead of the MFLAG_GOLEM bit, because
//     the monstdat ability-flag packing is deferred: a golem monster is created from
//     the Golem row alone, so placeMonster sets the generic Summoned flag from that
//     row's AI. The generic mechanism (and game/monsters/ai) reads the flag, never
//     the AI ordinal.
//   - SpawnLoot, the death sound, NewMonsterAnim, CheckQuestKill and the acid
//     puddle are deferrals; none of them changes the hit points, the death or the
//     experience award.
//   - M_FallenFear is NOT this package's to wire: the hook lives in
//     internal/diablo/monsters/ai, which imports this package's Type rows rather than
//     the other way round, so the composition root (cmd) passes it in through
//     AttackConfig.OnDeathArea. A registry built without a hook has no death-flow area
//     effect at all.
//   - IsHardHit's `(dam>>6) >= level + 3` rides the generic HardHitRule, and the Sneak
//     family's always-true rows are this package's exception in front of it; the AI
//     pack injects the composition as the generic Profile.HardHit policy.
package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// fixedPointShift is the Fixed26_6 scale: one whole hit point is
	// 1 << 6 raw units (engine/fixed_point.hpp Fixed26_6).
	fixedPointShift = 6
	// textNone is TEXT_NONE (tables/textdat.h:427).
	textNone int16 = -1
	// MonsterMode ordinals this pack writes (monster.h:77-99).
	monsterModeDeath     = 6
	monsterModePetrified = 15
	// monsterGoalNone is MonsterGoal::None (monster.h:121).
	monsterGoalNone = 0
	// noLight is NO_LIGHT (engine/lighting_defs.hpp:9): a monster with no light
	// source of its own.
	noLight int8 = -1
	// maxMonsters is MaxMonsters (monster.h:38), the fixed monster array size: the
	// capacity the Diablo game hands the generic registry.
	maxMonsters = 200
	// hardHitMargin is IsHardHit's `level + 3` headroom (monster.cpp:986-998).
	hardHitMargin = 3
)

// The FEAR_AURA rows' type indices (monster.h's _monster_id order, monstdat.cpp).
const (
	mtSneak   = 29
	mtStalker = 30
	mtUnseen  = 31
	mtIllweav = 32
)

// The Diablo constants, shaped for the generic mechanism's seams: every number lives
// in the const block above and every shape in internal/game/monsters.
var (
	// singlePlayerHitPoints is InitMonster's hit-point rule: the 1/64 scale and the
	// single-player halving (monster.cpp:207-211).
	singlePlayerHitPoints = monsters.HitPointRule{Shift: fixedPointShift, Halve: true}
	// multiPlayerHitPoints is InitMonsterMultiplayer's rule: the same roll without
	// the halving (monster.cpp:210-211).
	multiPlayerHitPoints = monsters.HitPointRule{Shift: fixedPointShift}
	// modeState is the kill flow's state shape as Diablo writes it (monster.h:77-121).
	modeState = monsters.ModeState{
		Death: monsterModeDeath, Petrified: monsterModePetrified, NoGoal: monsterGoalNone,
	}
	// hardHit is IsHardHit's threshold (monster.cpp:986-998).
	hardHit = monsters.HardHitRule{Shift: fixedPointShift, Margin: hardHitMargin}
)

// AttackConfig carries the hero-side inputs Diablo's damage formula needs: the
// class's base melee to-hit and the equipped weapon type.
type AttackConfig struct {
	// BaseMeleeToHit is the class's baseMeleeToHit (playerdat.cpp:203; the
	// committed warrior row carries 70), the constant term of GetMeleeToHit.
	BaseMeleeToHit int
	// Weapon is the equipped weapon type PlrHitMonst's class modifiers branch on;
	// an unequipped hero has WeaponNone.
	Weapon combat.WeaponType
	// OnHit is the non-lethal-hit hook: it runs after a damage word lands on a
	// monster that still has life (Diablo: M_StartHit's Scavenger-goal reset plus
	// StartMonsterGotHit on a hard hit, monster.cpp:3970-3986). nil leaves the hit
	// with no stance transition.
	OnHit func(reg *monsters.Registry, id, damage int)
	// OnDeathArea is the death-flow area hook; nil leaves it unwired.
	OnDeathArea func(reg *monsters.Registry, tile world.Tile)
	// Reseed re-anchors the RNG stream the loot path reads, which MonsterDeath
	// does BEFORE SpawnLoot (monster.cpp:4013-4015). nil leaves the stream where
	// it stood. The session supplies kernel.Streams.Reseed.
	Reseed func(stream string, seed uint32)
	// Loot is the death-flow loot hook (SpawnLoot, monster.cpp:911-944); nil
	// drops nothing. It returns the events its placement raises, so the kill pass
	// announces the drop.
	Loot func(reg *monsters.Registry, id int, tile world.Tile, stream string) []kernel.Event
	// QuestKill is the death-flow quest hook (CheckQuestKill, quests.cpp:229-243);
	// nil is inert, which is the shareware answer.
	QuestKill func(reg *monsters.Registry, id int)
	// KillSink receives each kill's type entry for the session's MonsterKillCounts
	// (loadsave.cpp:2822-2827); nil keeps the count in the registry only.
	KillSink func(typeIndex int, count int32)
}

// Payload is the per-type data Diablo's mechanism needs beyond the generic row: the
// MonsterAIID ordinal and the undead/demon/animal class.
type Payload struct {
	// AI is the MonsterAIID ordinal (monster.h:252).
	AI int8
	// Class is Diablo's monster class triad.
	Class combat.MonsterClass
}

// HardHit is IsHardHit (monster.cpp:986-998): the Sneak family always takes a hard
// hit, and every other monster does when `(damage >> 6) >= level + 3` — the generic
// stagger shape, fed this pack's scale and margin.
//
// The monster's own level is the content's to resolve, so the policy takes it as a
// parameter: the kernel's Profile.HardHit signature is `(m, damage)`, and the
// composition root closes over the type table's level for the monster.
func HardHit(level int, monster *entities.Monster, damage int) bool {
	if sneakFamily(monster) {
		return true
	}

	return hardHit.Hits(level, damage)
}

// Options builds the generic mechanism's options for the Diablo game: the monster
// budget, the 1/64 hit-point scale, InitMonster's hit-point rule and the content
// hooks.
func Options(cfg AttackConfig) monsters.Options {
	return monsters.Options{
		Capacity:       maxMonsters,
		HitPointsShift: fixedPointShift,
		RollHP:         RollHitPoints,
		Reseed:         cfg.Reseed,
		KillSink:       cfg.KillSink,
		Content: monsters.Content{
			Place:       placeMonster,
			Hittable:    PossibleToHit,
			Resolve:     Resolver(cfg),
			OnDeath:     monsterDeathState,
			OnHit:       cfg.OnHit,
			OnDeathArea: cfg.OnDeathArea,
			Loot:        cfg.Loot,
			QuestKill:   cfg.QuestKill,
		},
	}
}

// RollHitPoints is InitMonster's hit-point rule for single player
// (monster.cpp:207-211): ONE GenerateRnd(hpMax-hpMin+1) draw, shifted to the
// 1/64 scale, then halved with a floor of one whole hit point.
//
// RollHitPointsMultiplayer is the variant that skips the halving; the multiplayer
// wave picks it via monsters.Options.RollHP.
func RollHitPoints(t monsters.Type, rnd kernel.Rnd) int {
	return singlePlayerHitPoints.Roll(t, rnd)
}

// RollHitPointsMultiplayer is InitMonsterMultiplayer's rule: the same roll without
// the single-player halving (monster.cpp:210-211).
func RollHitPointsMultiplayer(t monsters.Type, rnd kernel.Rnd) int {
	return multiPlayerHitPoints.Roll(t, rnd)
}

// PossibleToHit is Monster::isPossibleToHit (monster.cpp:4972-4979) for the
// conditions this port carries: a monster outside the death animation is
// addressable (the generic flow has already refused one without life).
//
// The talk-message, IllWeav-retreat and councillor-goal clauses need quest/town
// state that is not wired yet, so they are recorded deviations; none of them can be
// true for a freshly placed dungeon monster.
func PossibleToHit(monster *entities.Monster) bool {
	return modeState.Hittable(monster)
}

// Resolver adapts Diablo's damage formula to the generic mechanism's Resolve seam:
// it derives the hero-side words off the attacker and the target (the generic melee
// shape) and runs the landed 1:1 PlrHitMonstCore pipeline.
func Resolver(cfg AttackConfig) func(monsters.AttackInput, kernel.Rnd) (hit bool, damage int64) {
	return func(in monsters.AttackInput, rnd kernel.Rnd) (bool, int64) {
		return combat.PlrHitMonstCore(combatRef(in, cfg), rnd)
	}
}

// sneakFamily reports the four FEAR_AURA rows IsHardHit short-circuits
// (monster.cpp:990-993: MT_SNEAK, MT_STALKER, MT_UNSEEN, MT_ILLWEAV).
func sneakFamily(monster *entities.Monster) bool {
	switch monster.LevelType {
	case mtSneak, mtStalker, mtUnseen, mtIllweav:
		return true
	default:
		return false
	}
}

// placeMonster writes the stat block monster.cpp:195-278 leaves on the monster: the
// generic type words first, then the fields only Diablo's monster kinds carry.
func placeMonster(monster *entities.Monster, t monsters.Type) {
	payload, ok := t.Payload.(Payload)
	if !ok {
		return
	}

	monsters.PlaceTypeWords(monster, t)

	monster.AI = payload.AI
	// Diablo has no summon bit until the ability-flag packing lands, so the one
	// summon the game creates (the Golem, and it is created from the Golem row
	// alone) is recognised by its AI id. The generic flow reads the flag, never
	// the AI ordinal (ADR-022, taxonomy row 26).
	monster.Summoned = payload.AI == AIGolem
	monster.Goal = uint8(entities.GoalNormal)
	monster.GoalVar1, monster.GoalVar2, monster.GoalVar3 = 0, 0, 0
	monster.UniqueType = entities.UniqueMonsterNone
	monster.TalkMsg = textNone
	monster.LightID = noLight
}

// monsterDeathState is the state half of MonsterDeath (monster.cpp:4008-4037): a
// non-petrified monster enters the death animation with no goal.
func monsterDeathState(monster *entities.Monster) {
	modeState.SetDeathState(monster)
}

// combatRef derives PlrHitMonst's inputs from the hero-side words the generic melee
// shape derives (player.cpp:529-600) and the Diablo-specific terms: the equipped
// weapon and the monster's undead/demon/animal class.
func combatRef(in monsters.AttackInput, cfg AttackConfig) combat.Ref {
	words := meleeShape(cfg).Words(in.Attacker, in.Target)

	return combat.Ref{
		Class:       combat.Class(words.Class),
		Level:       words.Level,
		Adjacent:    false,
		Petrified:   words.Petrified,
		ToHitBonus:  words.ToHitBonus,
		ArmorPierce: words.ArmorPierce,
		MinDam:      words.MinDam,
		MaxDam:      words.MaxDam,
		BonusDamPct: words.BonusDamPct,
		BonusDamMod: words.BonusDamMod,
		DamageMod:   words.DamageMod,
		Weapon:      cfg.Weapon,
		MClass:      monsterClass(in.Type),
		TripleDemon: false,
	}
}

// meleeShape is this pack's configuration of the generic melee input shape: the
// class's base to-hit and MonsterMode::Petrified.
func meleeShape(cfg AttackConfig) monsters.MeleeShape {
	return monsters.MeleeShape{BaseToHit: cfg.BaseMeleeToHit, Petrified: monsterModePetrified}
}

// monsterClass reads the undead/demon/animal class off the type payload, the triad
// Diablo's weapon modifiers branch on. A row without the payload answers the zero
// class, which is Undead.
func monsterClass(t monsters.Type) combat.MonsterClass {
	payload, ok := t.Payload.(Payload)
	if !ok {
		return combat.Undead
	}

	return payload.Class
}
