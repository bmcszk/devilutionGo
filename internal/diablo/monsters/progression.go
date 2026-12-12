package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/experience"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/progression"
)

// ProgressionConfig carries the award inputs: the committed experience ladder, the
// class's level-up vitals and the game-mode flags the scaling reads.
type ProgressionConfig struct {
	// Ladder is the level → experience table (Experience.tsv).
	Ladder experience.Thresholds
	// Vitals are the class's level-up inputs (NextPlrLevel).
	Vitals ClassVitals
	// Flags are the game-mode flags _addExperience reads (SimFlags.Multiplayer
	// gates the power-levelling caps, player.cpp:2420-2426).
	Flags enums.SimFlags
}

// RegisterExperience wires the experience award as the SECOND handler on the
// KindMouseAttack chain, through the generic flow in game/progression: registration
// order is run order (ADR-018 law 3), so a kill the attack handler just recorded is
// awarded in the SAME pass, exactly as upstream runs
// MonsterDeath → AddPlrMonstExper inside one call stack (monster.cpp:4006).
//
// The Diablo pack supplies the CONTENT the flow needs: the ladder, the scaling and
// cap policy (1 + Δlevel/10, the 200×level and threshold/20 caps), the stat-point
// rule (CalcStatDiff, 5 points), the class vitals and the no-mana refill flag.
func RegisterExperience(k *kernel.Kernel, reg *monsters.Registry, hero *entities.Player, cfg ProgressionConfig) {
	progression.Register(k, reg, hero, ProgressionPolicy(cfg))
}

// RegisterExperienceOn is RegisterExperience over the pass that kills. The live
// hero kills inside its own per-tick pass (DoAttack -> HitMonster), so the award
// registers on KindProcessPlayers after the hero's handler: the same pass, in the
// order upstream's MonsterDeath -> AddPlrMonstExper runs them.
func RegisterExperienceOn(
	k *kernel.Kernel, kind kernel.Kind, reg *monsters.Registry, hero *entities.Player, cfg ProgressionConfig,
) {
	progression.RegisterOn(k, kind, reg, hero, ProgressionPolicy(cfg))
}

// ProgressionPolicy builds the generic flow's policy from Diablo's content: the
// committed ladder, the _addExperience scaling (player.cpp:2407-2445), the
// CalcStatDiff stat-point rule (player.cpp:2352-2376) and the class vitals.
func ProgressionPolicy(cfg ProgressionConfig) progression.Policy {
	policy := Policy(cfg.Vitals)
	policy.Ladder = cfg.Ladder
	policy.Scale = experience.Scaling{Flags: cfg.Flags, Ladder: cfg.Ladder}

	return policy
}
