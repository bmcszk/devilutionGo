package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// killMonster is the order-relevant half of a kill: the content's death state, the
// kill count, and the announcement carrying the monster's id and tile.
//
// The experience award is the NEXT handler in the same command's chain
// (progression.go), which is why this function only records the death; the kill
// count sits before it in that chain, while upstream counts it after the award —
// neither number feeds the other.
func killMonster(
	reg *Registry, id int, monster *entities.Monster, stream string, damage int64,
) []kernel.Event {
	tile := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}

	monsterDeathState(reg, monster)
	reg.countKill(id, int(monster.LevelType))

	if onDeathArea := reg.opts.Content.OnDeathArea; onDeathArea != nil {
		onDeathArea(reg, tile)
	}

	return []kernel.Event{{
		Kind: kernel.KindMonsterDied,
		A:    int32(id), B: int32(tile.X), C: int32(tile.Y),
		Stream: stream, Roll: uint32(damage),
	}}
}

// monsterDeathState is the state half of a kill: the hit points drop to zero, the
// position resets to where the monster stood, and the content's death hook writes
// whatever state its own monster kinds need (Diablo: the death animation and the
// cleared goal, unless the monster is petrified).
//
// The tile keeps its occupancy so the corpse stays findable.
func monsterDeathState(reg *Registry, monster *entities.Monster) {
	monster.HitPoints = 0

	if onDeath := reg.opts.Content.OnDeath; onDeath != nil {
		onDeath(monster)
	}

	monster.Position.Tile = monster.Position.Old
	monster.Position.Future = monster.Position.Old
}
