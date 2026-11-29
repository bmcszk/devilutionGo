package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// DirectionCount is the size of Direction (engine/direction.hpp:11-21):
	// PlaceMonster faces a placed monster with GenerateRnd(8) (monster.cpp:303).
	DirectionCount = 8
	// noLeader is Monster::NoLeader (monster.h:294), uint8 -1.
	noLeader uint8 = 255
	// leaderRelationNone is LeaderRelation::None (monster.h:145-146).
	leaderRelationNone uint8 = 0
	// textNone is TEXT_NONE (tables/textdat.h:427).
	textNone int16 = -1
	// fixedPointShift is the Fixed26_6 scale: one whole hit point is
	// 1 << 6 raw units (engine/fixed_point.hpp Fixed26_6).
	fixedPointShift = 6
)

// Rnd is the injected random source: upstream's GenerateRnd (random.cpp:96-103).
// It returns a value in [0,bound). The draw count and order are part of the
// parity contract, so tests script it.
type Rnd func(bound int) int

// InitMonster ports InitMonster's stat half for single player
// (monster.cpp:195-278): direction, position, mode, the hit-point roll with the
// single-player halving, and every stat field the kill path reads.
//
// The animation draws, the two AdvanceRndSeed calls and the difficulty scaling
// are the package's recorded deviations (doc.go): the hit-point roll is the ONLY
// draw this port consumes.
func InitMonster(monster *entities.Monster, stats TypeStats, dir uint8, tile world.Tile, rnd Rnd) {
	initMonsterStats(monster, stats, dir, tile, rnd)
	monster.MaxHitPoints = max(monster.MaxHitPoints/2, 1<<fixedPointShift)
	monster.HitPoints = monster.MaxHitPoints
}

// InitMonsterMultiplayer is the multiplayer variant: upstream skips the
// single-player hit-point halving when gbIsMultiplayer is set
// (monster.cpp:210-211).
func InitMonsterMultiplayer(monster *entities.Monster, stats TypeStats, dir uint8, tile world.Tile, rnd Rnd) {
	initMonsterStats(monster, stats, dir, tile, rnd)
}

// StreamRnd adapts a named kernel stream to Rnd: the drawn word modulo the bound,
// the adapter the staged combat test already uses. An unknown stream draws
// nothing and answers 0, so a handler keeps its place in the tape instead of
// inventing a generator (kernel.Streams.Draw).
func StreamRnd(streams *kernel.Streams, name string) Rnd {
	return func(bound int) int {
		if bound <= 0 {
			return 0
		}

		drawn, ok := streams.Draw(name)
		if !ok {
			return 0
		}

		return int(drawn) % bound
	}
}

// initMonsterStats is the shared body up to the hit-point rule: every field
// monster.cpp:195-278 writes, with the rolled hit points in the 1/64 scale.
func initMonsterStats(monster *entities.Monster, stats TypeStats, dir uint8, tile world.Tile, rnd Rnd) {
	monster.Direction = dir
	monster.Position.Tile = engine.Point{X: tile.X, Y: tile.Y}
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile
	// Monster.LevelType holds the TYPE INDEX, not a dungeon type (monster.cpp:200
	// keeps `monster.levelType = static_cast<uint8_t>(typeIndex)`); the registry
	// writes it because only the caller knows the placed index.
	monster.Mode = 0 // MonsterMode::Stand
	monster.MaxHitPoints = rollHitPoints(stats, rnd)
	monster.HitPoints = monster.MaxHitPoints
	monster.AI = stats.AI
	monster.Intelligence = uint8(stats.Intelligence)
	monster.Goal = uint8(entities.GoalNormal)
	monster.GoalVar1, monster.GoalVar2, monster.GoalVar3 = 0, 0, 0
	monster.PathCount = 0
	monster.Enemy = 0
	monster.IsInvalid = false
	monster.UniqueType = entities.UniqueMonsterNone
	monster.ActiveForTicks = 0
	monster.LightID = -1 // NO_LIGHT (engine/lighting_defs.hpp:9)
	monster.WhoHit = 0
	monster.MinDamage = uint8(stats.MinDamage)
	monster.MaxDamage = uint8(stats.MaxDamage)
	monster.MinDamageSpecial = uint8(stats.MinDamageSpecial)
	monster.MaxDamageSpecial = uint8(stats.MaxDamageSpecial)
	monster.ArmorClass = uint8(stats.ArmorClass)
	monster.Leader = noLeader
	monster.LeaderRelation = leaderRelationNone
	monster.TalkMsg = textNone
}

// rollHitPoints is monster.cpp:207-209:
//
//	maxhp := RandomIntBetween(hitPointsMinimum, hitPointsMaximum)
//	monster.maxHitPoints = Fixed26_6::fromInt(maxhp)
//
// exactly ONE draw, whose bound is hpMax-hpMin+1.
func rollHitPoints(stats TypeStats, rnd Rnd) int {
	return (stats.HPMin + rnd(stats.HPMax-stats.HPMin+1)) << fixedPointShift
}
