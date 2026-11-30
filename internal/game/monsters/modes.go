package monsters

import "github.com/bmcszk/devilutionGo/internal/game/entities"

// ModeState is a content pack's monster-mode ordinals as the mechanism's state
// shapes read them: the death animation a kill enters, the immobile state that keeps
// its own animation, and the goal ordinal a dead monster carries.
//
// The ordinals are content (Diablo: MonsterMode::Death = 6,
// MonsterMode::Petrified = 15, MonsterGoal::None = 0, monster.h:77-121); the SHAPES
// below are what every ARPG's kill flow does.
type ModeState struct {
	// Death is the mode a monster enters when it is killed.
	Death uint8
	// Petrified is the mode that outlives a kill: a petrified monster keeps its own
	// state and its animation.
	Petrified uint8
	// NoGoal is the goal a dead monster carries.
	NoGoal uint8
}

// Hittable is the state clause of Monster::isPossibleToHit: a monster outside its
// death animation is addressable. The generic flow has already refused a monster
// without life, so this is the content clause that runs before any roll.
func (m ModeState) Hittable(monster *entities.Monster) bool {
	return monster.Mode != m.Death
}

// SetDeathState is the state half of a kill: a non-petrified monster enters the
// content's death animation, a petrified one keeps its own state, and every corpse
// carries no goal and no first variable.
func (m ModeState) SetDeathState(monster *entities.Monster) {
	if monster.Mode != m.Petrified {
		monster.Mode = m.Death
	}

	monster.Goal = m.NoGoal
	monster.Var1 = 0
}
