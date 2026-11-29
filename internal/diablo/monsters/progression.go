package monsters

import (
	"math/bits"

	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/experience"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// myPlayerBit is the kill-mask bit of MyPlayer (1 << myPlayerID).
const myPlayerBit int8 = 1 << myPlayerID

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
// KindMouseAttack chain. Registration order is run order (ADR-018 law 3), so a
// kill the attack handler just recorded is awarded in the SAME pass, exactly as
// upstream runs MonsterDeath → AddPlrMonstExper inside one call stack
// (monster.cpp:4006).
func RegisterExperience(k *kernel.Kernel, reg *Registry, hero *entities.Player, cfg ProgressionConfig) {
	k.Register(kernel.KindMouseAttack, experienceHandler(reg, hero, cfg))
}

// experienceHandler drains the kills the attack handler recorded in this command's
// chain and awards each one. One attack targets one id, so the drain holds at most
// one monster; the loop keeps the order explicit.
func experienceHandler(reg *Registry, hero *entities.Player, cfg ProgressionConfig) kernel.Handler {
	return func(kernel.Command, *kernel.Streams) []kernel.Event {
		events := make([]kernel.Event, 0, 1)

		for _, id := range reg.DrainDied() {
			events = append(events, awardKill(reg, hero, id, cfg)...)
		}

		return events
	}
}

// awardKill ports AddPlrMonstExper for the local player (player.cpp:2446-2460) over
// one killed monster: the share of its experience, then _addExperience's scaling and
// level loop (player.cpp:2407-2445).
//
// A player-summoned minion awards nothing (monster.cpp:4005).
func awardKill(reg *Registry, hero *entities.Player, id int, cfg ProgressionConfig) []kernel.Event {
	monster, stats, ok := reg.target(id)
	if !ok {
		return nil
	}

	if isPlayerMinion(monster) {
		return nil
	}

	share, mine := experience.SplitMonsterExperience(
		stats.Exp, bits.OnesCount8(uint8(monster.WhoHit)), monster.WhoHit&myPlayerBit != 0,
	)
	if !mine {
		return nil
	}

	levels := make([]int, 0, 1)
	after := experience.AddExperience(
		experience.Progress{Experience: hero.Experience, Level: int(hero.PlrLevel)},
		experience.Award{Experience: share, LevelDelta: stats.Level - int(hero.PlrLevel), Alive: hero.HitPoints > 0},
		cfg.Ladder, cfg.Flags,
		func(level int) {
			levels = append(levels, level)
			NextPlrLevel(hero, cfg.Vitals)
		},
	)

	hero.Experience = after.Experience
	hero.PlrLevel = uint8(after.Level)

	events := make([]kernel.Event, 0, 1+len(levels))
	events = append(events, kernel.Event{
		Kind: kernel.KindExperienceGained, A: int32(share), B: int32(after.Experience),
	})

	for _, level := range levels {
		events = append(events, kernel.Event{Kind: kernel.KindLevelUp, A: int32(level)})
	}

	return events
}

// isPlayerMinion is Monster::isPlayerMinion (monster.cpp:4967-4970) reduced to the
// check this slice can make: upstream tests the MFLAG_GOLEM bit with MFLAG_BERSERK
// clear, and the ability-flag packing is deferred, so a player-summoned golem is
// recognised by its AI id — a golem monster is created from the Golem row alone.
func isPlayerMinion(monster *entities.Monster) bool {
	return monster.AI == AIGolem
}
