package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// noLeader is the sentinel a monster with no pack leader carries (Diablo:
// Monster::NoLeader, monster.h:294, uint8 -1).
const noLeader uint8 = 255

// leaderRelationNone is no leader relation (Diablo: LeaderRelation::None,
// monster.h:145-146).
const leaderRelationNone uint8 = 0

// Spawn initialises a placed monster: the position, the standing mode, the
// content's hit-point roll and the content's own stat words.
//
// Spawn is the generic half of a placement: what every ARPG does when it puts a
// monster on a tile. The hit-point RULE is content's (Options.RollHP) and so is
// every stat word only one game's monsters carry (Content.Place); the corpus's
// type index is written by the caller that knows it.
func Spawn(m *entities.Monster, t Type, dir uint8, tile world.Tile, rnd kernel.Rnd, opts Options) {
	m.Direction = dir
	m.Position.Tile = engine.Point{X: tile.X, Y: tile.Y}
	m.Position.Future = m.Position.Tile
	m.Position.Old = m.Position.Tile
	m.Mode = 0 // the standing mode
	m.MaxHitPoints = opts.RollHP(t, rnd)
	m.HitPoints = m.MaxHitPoints
	m.IsInvalid = false
	m.ActiveForTicks = 0
	m.WhoHit = 0
	m.PathCount = 0
	m.Enemy = 0
	m.Leader = noLeader
	m.LeaderRelation = leaderRelationNone

	if opts.Content.Place != nil {
		opts.Content.Place(m, t)
	}
}

// spawn is the registry's placement path: the type index the monster was placed
// from lands in LevelType, and Spawn writes the rest.
func (r *Registry) spawn(monster *entities.Monster, spec Type, typeIndex int, dir uint8,
	tile world.Tile, rnd kernel.Rnd,
) {
	Spawn(monster, spec, dir, tile, rnd, r.opts)
	// Monster.LevelType holds the TYPE INDEX, not a dungeon type.
	monster.LevelType = uint8(typeIndex)
}
