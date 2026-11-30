package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
)

// Behaviour tags: the monstdat `ai` column spellings this pack ports. They are the
// kernel's dispatch keys (game/monsters/ai.Register), so a type row's Behaviour
// word has to match one of these exactly.
const (
	// BehaviourZombie is the monstdat `ai` spelling for MonsterAIID::Zombie.
	BehaviourZombie = "Zombie"
	// BehaviourSkeletonMelee is the spelling for MonsterAIID::SkeletonMelee.
	BehaviourSkeletonMelee = "SkeletonMelee"
	// BehaviourFallen is the spelling for MonsterAIID::Fallen.
	BehaviourFallen = "Fallen"
	// BehaviourScavenger is the spelling for MonsterAIID::Scavenger.
	BehaviourScavenger = "Scavenger"
)

// Strategies returns the four L1 strategies keyed by behaviour tag, ready for
// ai.Register / ai.ProcessMonsters.
func Strategies() map[string]ai.Strategy {
	return map[string]ai.Strategy{
		BehaviourZombie:        ZombieAi,
		BehaviourSkeletonMelee: SkeletonAi,
		BehaviourFallen:        FallenAi,
		BehaviourScavenger:     ScavengerAi,
	}
}
