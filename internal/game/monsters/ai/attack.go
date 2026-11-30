package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// fixedShift is the hit-point scale of one whole point, in the kernel's own
// integer word. Diablo supplies 6 (Fixed26_6, engine/fixed_point.hpp); the content
// pack overrides it through Profile when its scale differs.
const fixedShift = 6

// MonsterAttackPlayer is MonsterAttackPlayer (monster.cpp:1176-1262): a monster's
// melee blow lands on the hero.
//
// The roll order is the parity surface: hper = GenerateRnd(100), then the hit
// chance arithmetic, then — only on a hit — ONE damage draw of
// RandomIntBetween(min<<6, max<<6). The block and reflection branches need hero
// state (the block flag, the reflection charges) that this wave leaves at zero, so
// they are recorded deviations on the hero side.
//
// It reports the damage word and whether a blow landed at all.
func MonsterAttackPlayer(s *State, monster *entities.Monster, target HeroTarget) (bool, int) {
	if !blowIsPossible(monster, target) {
		return false, 0
	}

	hper := s.Rnd(100)
	if hper >= hitChance(s, monster, target) {
		return false, 0
	}

	return true, rollDamage(s, monster, target)
}

// TargetToHit is Monster::toHit for the normal difficulty (monster.cpp:5010-5027).
// The unique-monster override and the difficulty bonuses are the content pack's,
// which supplies the base word through the monster's own stat block.
func TargetToHit(s *State, monster *entities.Monster) int {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if !ok {
		return 0
	}

	return spec.ToHit
}

// AttackEnemy is MonsterAttackEnemy (monster.cpp:1264-1271): pick the enemy kind
// off the flag and resolve. The monster-vs-monster half needs a second placed
// monster as a target, which the L1 four never have (they are not minions and no
// golem fights for the hero), so it reports no events.
func AttackEnemy(s *State, monster *entities.Monster) []kernel.Event {
	if monster.Flags&FlagNoEnemy != 0 {
		return nil
	}

	if monster.Flags&FlagTargetsMonster != 0 {
		return nil
	}

	return attackPlayer(s, monster)
}

// blowIsPossible is MonsterAttackPlayer's guard pair (monster.cpp:1178-1183): the
// hero must be alive, not invincible and within melee reach.
func blowIsPossible(monster *entities.Monster, target HeroTarget) bool {
	if target.Invincible || target.Dead {
		return false
	}

	return Distance(monster.Position.Tile, target.Tile) < 2
}

// hitChance is the hit formula (monster.cpp:1189-1197): the content's to-hit plus
// the level differential plus 30, minus the hero's armour, floored at the
// level-dependent minimum.
func hitChance(s *State, monster *entities.Monster, target HeroTarget) int {
	hit := TargetToHit(s, monster) + 2*(monsterLevel(s, monster)-target.Level) + 30 - target.Armour

	return max(hit, target.MinHit)
}

// rollDamage is the damage word (monster.cpp:1218-1220): ONE draw across the closed
// range [min<<6, max<<6], plus the hero's own get-hit modifier, floored at one whole
// point.
func rollDamage(s *State, monster *entities.Monster, target HeroTarget) int {
	damage := randomIntBetween(s, int(monster.MinDamage)<<fixedShift, int(monster.MaxDamage)<<fixedShift)

	return max(damage+target.GetHit, 1<<fixedShift)
}

// randomIntBetween is RandomIntBetween (engine/random.hpp:403-406): the closed
// range [minValue,maxValue] in ONE draw, both ends included.
func randomIntBetween(s *State, minValue, maxValue int) int {
	if maxValue < minValue {
		return minValue
	}

	return s.Rnd(maxValue-minValue+1) + minValue
}

// monsterLevel is Monster::level for the normal difficulty (monster.cpp:5027-5048
// with the unique and difficulty terms reduced to their Normal values).
func monsterLevel(s *State, monster *entities.Monster) int {
	spec, ok := s.Registry.Type(monsterID(s, monster))
	if !ok {
		return 0
	}

	return spec.Level
}

// attackPlayer resolves one blow on the hero and announces it. The hero entity is
// the content pack's to own, so the pack supplies the target through the World's
// Hero query; a kernel with no hero wired resolves nothing.
func attackPlayer(s *State, monster *entities.Monster) []kernel.Event {
	target, ok := s.World.Hero()
	if !ok {
		return nil
	}

	landed, damage := MonsterAttackPlayer(s, monster, target)
	if !landed {
		return nil
	}

	s.World.DamageHero(damage)

	return []kernel.Event{attackedEvent(monster, damage)}
}

// attackedEvent is the event one landed blow announces.
func attackedEvent(monster *entities.Monster, damage int) kernel.Event {
	return kernel.Event{
		Kind: kernel.KindMonsterAttacked,
		A:    int32(monster.Enemy),
		B:    int32(damage),
	}
}
