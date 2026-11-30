package monsters

import "github.com/bmcszk/devilutionGo/internal/game/entities"

// HeroAttack is the hero-side word set every melee damage formula reads, derived
// from the hero entity and the placed target: the hero's class and level, the
// to-hit and armour-pierce terms, and the damage words its equipment contributes.
//
// The words are the generic entity data; what a game's formula MAKES of them is
// content (Diablo: combat.Ref and PlrHitMonstCore in internal/diablo/combat).
type HeroAttack struct {
	// Class is the hero's class ordinal.
	Class int
	// Level is the hero's character level.
	Level int
	// Petrified reports that the target keeps its own state and takes no blow.
	Petrified bool
	// ToHitBonus is the hero's melee to-hit: level, dexterity, item bonus, the
	// class's base and the armour-pierce bonus.
	ToHitBonus int
	// ArmorPierce is the bonus the target's own armour contributes, floored at
	// zero.
	ArmorPierce int
	// MinDam, MaxDam, BonusDamPct, BonusDamMod and DamageMod are the damage words:
	// the equipment's range, its percentage and flat bonuses, and the character's
	// difficulty-scaled damage modifier.
	MinDam, MaxDam           int
	BonusDamPct, BonusDamMod int
	DamageMod                int
}

// MeleeShape is the SHAPE of a melee attack's inputs: the class's base melee
// to-hit and the mode that counts as petrified, both supplied by the content pack
// (Diablo: baseMeleeToHit from playerdat.cpp:203 and MonsterMode::Petrified).
type MeleeShape struct {
	// BaseToHit is the class's base melee to-hit.
	BaseToHit int
	// Petrified is the target mode a blow cannot land through.
	Petrified uint8
}

// Words derives one melee attack's hero-side inputs from the hero and the target:
// the to-hit (GetMeleePiercingToHit, player.h:583-590), the armour pierce
// (CalculateArmorPierce, player.h:655-676) and the damage words.
func (s MeleeShape) Words(hero *entities.Player, target *entities.Monster) HeroAttack {
	return HeroAttack{
		Class:       int(hero.Class),
		Level:       int(hero.Level),
		Petrified:   target.Mode == s.Petrified,
		ToHitBonus:  MeleeToHit(hero, s.BaseToHit),
		ArmorPierce: ArmorPierce(int(target.ArmorClass)),
		MinDam:      hero.IMinDam,
		MaxDam:      hero.IMaxDam,
		BonusDamPct: hero.IBonusDam,
		BonusDamMod: hero.IBonusDamMod,
		DamageMod:   hero.DamageMod,
	}
}

// MeleeToHit is the hero's melee to-hit (GetMeleePiercingToHit, player.h:583-590):
// level + dexterity/2 + the item bonus + the class's base + the armour-pierce bonus.
func MeleeToHit(hero *entities.Player, baseToHit int) int {
	return int(hero.Level) + hero.Dexterity/2 + hero.IBonusToHit + baseToHit + hero.IEnAc
}

// ArmorPierce is CalculateArmorPierce for a melee blow (player.h:655-676): the
// target's armour, floored at zero.
func ArmorPierce(targetArmour int) int {
	return max(targetArmour, 0)
}
