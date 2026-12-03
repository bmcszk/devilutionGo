package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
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

// Register wires the per-tick AI driver over one session: the strategies, the world
// surface the behaviours read, the registry they act on, and Diablo's profile (the
// leash radius, IsHardHit's policy and the per-tick regeneration). The roll source is
// the kernel's own VANILLA stream (`kernel.VanillaStream`), which ai.Register binds —
// upstream's one global LCG, the generator a kill's SetRndSeed re-anchors.
//
// It is the composition root's one call: cmd builds the world and the registry and
// this binds the pack's four L1 behaviours to them.
func Register(k *kernel.Kernel, world ai.World, registry *ai.Monsters) {
	ai.Register(k, &ai.State{World: world, Registry: registry, Profile: Profile(registry)}, Strategies())
}
