// Package monsters is the generic ARPG monster mechanism (ADR-022): the monster
// registry with stable ids, their tile occupancy, the placement verb, the pack
// placement wiring, the kill path and the death flow — and the SHAPES a content
// pack parameterises, all over an injected world, an injected random source and an
// injected content seam.
//
// The generic MEAT:
//
//   - registry.go: the slot array, the budget guard, the occupancy writes, the kill
//     counts and the died queue;
//   - attack.go, death.go: the kill path (resolve the target, ask the content's
//     Resolve, apply the word, tag, announce) and the death flow;
//   - place.go: the placement verb and the pack placement wiring (StatePlacement
//     adapts a session grid to the pure spawn algorithm);
//   - spawn.go: what every ARPG writes when it puts a monster on a tile;
//   - hitpoints.go, stagger.go, modes.go, melee.go, placement.go: the SHAPES — the
//     hit-point roll, the melee-stagger threshold, the death state, the hero-side
//     melee inputs, and the stat words a placed monster copies;
//   - types.go, type.go: the nil-safe type table, its row readers, and the Type row
//     every pack emits;
//   - ai/: the behaviour kernel the content pack's strategies plug into.
//
// What is NOT here: any game's monster DATA. A content pack supplies its type rows,
// the numbers the shapes are configured with, its damage formula and its state hooks
// through Options; internal/diablo/monsters is the first such pack.
//
// PLACEMENT LAW (binding, from the owner's 2026-11-29 directive): a function that
// would be true of every ARPG lives in internal/game. internal/diablo keeps only what
// is true of Diablo — its corpus schema, the constants fed into these shapes, and the
// monster families that exist only there. cmd assembles and supplies data; it
// implements no mechanism.
//
// The kernel vocabulary (KindPlaceMonster, KindMonsterPlaced, KindMonsterDied)
// lives in game/kernel and does not change here, so no trace hash moves.
//
// Recorded deviations that travel with this mechanism (each with its home):
//
//   - Slot reuse: upstream keeps a ping-pong list
//     (Monsters[ActiveMonsters[ActiveMonsterCount++]]) so a dead monster's slot
//     is handed out again. This registry is append-only, so an id is stable for
//     the life of the session and a trace hash over placed ids is reproducible.
//     Home: the monster-movement slice, which is what makes the ping-pong list
//     observable.
//   - A non-lethal hit emits no event. Upstream announces the death
//     (CMD_MONSTDEATH) and the damage only to the net (CMD_MONDMG, a no-op in
//     single player), so the event vocabulary carries the death alone; the hit
//     points still change.
package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// AnimationStand is the index of a type's standing sequence inside Type.Animation.
// Every content pack orders its six sequences with the standing one first
// (Diablo: MonsterGraphic::Stand, monster.h:113), which is the sequence a
// freshly placed monster plays (ChangeAnimationData(MonsterGraphic::Stand),
// monster.cpp:203).
const AnimationStand = 0

// Type is one monster type's stat block: every field here is true of any ARPG's
// monster types. Whatever only one game's monsters have (Diablo's AI ordinal and
// its undead/demon/animal class) rides in Payload, which this package never
// reads and the content pack's own seams decode.
type Type struct {
	// ID is the content key ("MT_RFALLSP"), unique within a content pack.
	ID string
	// Index is the global monstdat row: the MonsterKillCounts row this type increments.
	Index int
	// Name is the display name.
	Name string
	// Behaviour is the content-defined behaviour tag (the monstdat `ai` spelling
	// for Diablo). The future behaviour classes (melee/ranged/caster) dispatch on
	// it; nothing reads it yet.
	Behaviour string
	// Level is the monster's own level, which experience scaling differences
	// against the killer's.
	Level int
	// Experience is the award for killing one of them at Normal difficulty.
	Experience uint32
	// MinHP and MaxHP bound the content's hit-point roll.
	MinHP, MaxHP int
	// MinDamage and MaxDamage bound its melee damage roll; the Special pair
	// carries the second attack a monster may have.
	MinDamage, MaxDamage               int
	MinDamageSpecial, MaxDamageSpecial int
	// Armour is the armour class the damage formula reads.
	Armour int
	// Intelligence is the aggression driver copied onto the monster.
	Intelligence int
	// ToHit is the monster's own chance to hit at Normal difficulty (Diablo: the
	// monstdat toHit column, Monster::toHit monster.cpp:5010-5027).
	ToHit int
	// Frames is the stand animation's frame count.
	Frames int
	// Animation is the row's six animation sequences' frame counts, their tick
	// rates and the attack sequence's action frame (Diablo: the monstdat
	// frames[6]/rate[6]/animFrameNum columns, indexed by MonsterGraphic —
	// monster.h:113-120). A sequence with zero frames does not exist for the
	// type, which is how a monster declares it cannot walk or attack.
	Animation Animation
	// SelectionRegion is the set of cursor regions a click may select the
	// type through (Diablo: the monstdat selectionRegion column, a bit set of
	// SelectionRegion, cursor_defs.hpp:14-19). Zero means the type is not
	// click-selectable at all.
	SelectionRegion uint8
	// LevelBand is the dungeon-level range the type spawns on, inclusive
	// (Diablo: the monstdat minDunLvl/maxDunLvl columns).
	LevelBand LevelBand
	// Availability is the type's spawn class (Diablo: the monstdat
	// availability column; the ordinals are content's, and the content pack
	// converts through its own spawn gate).
	Availability uint8
	// Payload is the content pack's own per-type data. This package passes it
	// through by pointer identity and never inspects it.
	Payload any
}

// Animation is one monster type's animation table: the frame counts and tick
// rates of its six animation sequences, indexed by the content's MonsterGraphic
// ordinal, plus the attack sequence's action frame.
//
// A sequence's frame count of zero means the type has no such animation, which is
// how upstream's hasAnim answers (monster.h:176-179): the mode machine refuses a
// mode whose sequence does not exist instead of playing an empty one.
type Animation struct {
	// Frames is frames[6] (monster.h:113-120 order: Stand, Walk, Attack,
	// GotHit, Death, Special).
	Frames [6]int8
	// Rate is rate[6], the game ticks one frame of the matching sequence takes.
	Rate [6]int8
	// AttackFrame is animFrameNum, the frame of the Attack sequence on which the
	// blow lands (monster.cpp:1293: currentFrame == animFrameNum - 1).
	AttackFrame int8
	// SpecialAttackFrame is animFrameNumSpecial, the frame of the Special
	// sequence on which the special blow lands (monster.cpp:1362).
	SpecialAttackFrame int8
}

// LevelBand is the inclusive dungeon-level range a type spawns on.
type LevelBand struct {
	// Min and Max bound the band: IsMonsterAvailable admits Min <= level <= Max
	// (monster.cpp:3166).
	Min, Max int
}

// TypeSource resolves a type index to its stat block. Row order is the content
// pack's order, so an index is stable for a given content corpus.
type TypeSource interface {
	// At returns the type at index, ok=false outside the table.
	At(index int) (Type, bool)
}

// TypeSet is the TypeSource a content pack builds from its own corpus: a slice
// in corpus order.
type TypeSet struct {
	types []Type
}

// AttackInput is everything a damage formula receives: the attacker, the target
// and the target's type. Content reads whichever fields its formula needs; this
// package passes the entities through untouched.
type AttackInput struct {
	// Attacker is the hero the command was submitted for.
	Attacker *entities.Player
	// Target is the placed monster the command addressed.
	Target *entities.Monster
	// Type is the target's type row.
	Type Type
}

// Content is the content pack's half of the monster mechanism: the questions
// only content can answer. The generic flow asks, the content pack answers; a nil
// hook is the generic default, which is what a barebones ARPG needs.
type Content struct {
	// Place writes the content fields a freshly placed monster carries beyond the
	// generic stat words (Diablo: InitMonster's AI ordinal, goal and the damage
	// and armour words).
	Place func(m *entities.Monster, t Type)
	// Hittable reports whether a placed monster may be attacked at all; the
	// generic flow has already refused a monster without life (Diablo:
	// Monster::isPossibleToHit's non-life clauses, monster.cpp:4972-4979).
	Hittable func(m *entities.Monster) bool
	// Resolve rolls one attack (ADR-022's Resolver seam): whether it hit and the
	// damage word in the content's own scale.
	Resolve func(in AttackInput, rnd kernel.Rnd) (hit bool, damage int64)
	// OnDeath writes the content's death state (Diablo: MonsterMode::Death and
	// MonsterGoal::None unless the monster is petrified).
	OnDeath func(m *entities.Monster)
	// StartDeath binds the death animation after OnDeath (Diablo: NewMonsterAnim
	// Death, monster.cpp:4020-4027). A nil hook leaves the current animation.
	StartDeath func(reg *Registry, id int, m *entities.Monster)
	// OnHit is the non-lethal-hit hook: it runs after the damage word lands on a
	// monster that is still alive, so the content can start the hit-recovery
	// stance (Diablo: M_StartHit -> StartMonsterGotHit on a hard hit,
	// monster.cpp:3968-3986). The generic flow cannot do it itself because
	// "hard" is a content rule. A nil hook changes nothing.
	OnHit func(reg *Registry, id, damage int)
	// OnDeathArea is the death-flow AREA hook: it runs AFTER the kill count, with
	// the tile the monster died on, so a behaviour can react to a pack mate's death
	// (Diablo: M_FallenFear scatters the Fallen around the death tile,
	// monster.cpp:4459-4476). A nil hook reacts to nothing.
	OnDeathArea func(reg *Registry, tile world.Tile)
	// Loot is the death-flow LOOT hook (Diablo: SpawnLoot, monster.cpp:911-944): it
	// runs AFTER the stream re-anchor, on the re-anchored stream, so the drop's
	// rolls are a function of the dying monster's seed. A nil hook drops nothing.
	// The stream name is the one the reseed re-anchored.
	//
	// The hook RETURNS the events its placement raises (Diablo: the drop's
	// CMD_ITEM announcement), and the kill flow carries them on the same pass: a
	// drop nobody announces is invisible to a replay and to every reader of the
	// floor (ADR-018 law 5).
	Loot func(reg *Registry, id int, tile world.Tile, stream string) []kernel.Event
	// QuestKill is the death-flow QUEST hook (Diablo: CheckQuestKill,
	// quests.cpp:229-243): it runs after the loot and before the area reaction,
	// the position upstream gives it (monster.cpp:4036). A nil hook is inert.
	QuestKill func(reg *Registry, id int)
}

// Options carries the content pack's inputs to the mechanism. Nothing in it is a
// constant of this package: the budget, the hit-point scale and every content
// question come from the game.
type Options struct {
	// Capacity is the monster array size the game budgets (Diablo: MaxMonsters =
	// 200, monster.h:38).
	Capacity int
	// ReservedSlots is the leading slot count DeleteMonsterList never removes
	// (Diablo: ReservedMonsterSlotsForGolems = 4, monster.cpp:129, :4230).
	ReservedSlots int
	// HitPointsShift is the scale of one whole hit point in the monster's hit
	// point word (Diablo: 6, Fixed26_6; engine/fixed_point.hpp).
	HitPointsShift uint
	// RollHP is the content's hit-point rule: the monster's starting hit points in
	// that scale, consuming exactly the draws the content declares.
	RollHP func(t Type, rnd kernel.Rnd) int
	// KillSink receives each kill's type index and count: the save's kill table is the live one (nil = local only).
	KillSink func(typeIndex int, count int32)
	// Reseed re-anchors the RNG stream a kill's drop roll reads
	// (Diablo: SetRndSeed(monster.rndItemSeed), monster.cpp:4013). nil leaves the
	// stream where it stood. The session supplies the kernel's Streams.Reseed.
	Reseed func(stream string, seed uint32)
	// Content is the content pack's half of the mechanism.
	Content Content
}

// NewTypeSet builds a type set over types, in the caller's order.
func NewTypeSet(types []Type) *TypeSet { return &TypeSet{types: types} }

// At returns the type at index, ok=false outside the set.
func (s *TypeSet) At(index int) (Type, bool) {
	if s == nil || index < 0 || index >= len(s.types) {
		return Type{}, false
	}

	return s.types[index], true
}

// IndexOf resolves a type id to its index.
func (s *TypeSet) IndexOf(id string) (int, bool) {
	if s == nil {
		return 0, false
	}

	for i := range s.types {
		if s.types[i].ID == id {
			return i, true
		}
	}

	return 0, false
}

// Len reports how many types the set holds.
func (s *TypeSet) Len() int {
	if s == nil {
		return 0
	}

	return len(s.types)
}
