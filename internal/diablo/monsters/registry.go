package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// MonsterTiles is the grid surface the registry reads and writes monster
// occupancy through. internal/game/world.State implements it, so the registry
// owns no grid array of its own (ADR-008).
type MonsterTiles interface {
	// OccupyMonster writes the monster's id + 1 onto its tile and reports false
	// when the tile cannot host it (monster.cpp:5045-5050).
	OccupyMonster(id int, tile world.Tile) bool
	// ReleaseMonster clears the occupancy this monster holds (M_ClearSquares,
	// monster.cpp:3948-3955).
	ReleaseMonster(id int, tile world.Tile) bool
	// CanPlaceMonster reports whether a tile can host a monster
	// (monster.cpp:282-290).
	CanPlaceMonster(tile world.Tile) bool
}

// Registry is the live monster set: upstream's Monsters[MaxMonsters] array plus
// ActiveMonsterCount (monster.h:38, :496). Slots are assigned in placement order,
// so an id is stable for the life of the session and a trace hash over placed ids
// is reproducible.
//
// The ping-pong list this port does not reproduce
// (Monsters[ActiveMonsters[ActiveMonsterCount++]]) is upstream's slot reuse for
// dead monsters; this slice never reuses a slot, which changes no observable
// field of a live monster.
type Registry struct {
	types  *TypeTable
	tiles  MonsterTiles
	slots  [entities.MaxMonsters]entities.Monster
	active []int
	// killCounts is MonsterKillCounts[type] (monster.h:496): how many monsters of
	// each level type the session has killed, which the save game writes
	// (loadsave.cpp:2811-2816).
	killCounts [entities.MaxMonsters]int32
	// died holds the ids the current command's chain killed, in kill order: the
	// attack handler appends and the experience handler next in the chain drains
	// (ADR-018 law 3). One command kills at most one monster.
	died []int
}

// NewRegistry builds an empty registry over the type table and the grid the
// occupancy is written through.
func NewRegistry(types *TypeTable, tiles MonsterTiles) *Registry {
	return &Registry{types: types, tiles: tiles}
}

// Count is ActiveMonsterCount: how many monsters the level holds.
func (r *Registry) Count() int { return len(r.active) }

// MonsterBudget implements world.PlacementView: the live count and MaxMonsters
// (monster.h:38).
func (r *Registry) MonsterBudget() (active, total int) {
	return r.Count(), entities.MaxMonsters
}

// CanPlaceMonster implements world.PlacementView by delegating to the grid.
func (r *Registry) CanPlaceMonster(tile world.Tile) bool { return r.tiles.CanPlaceMonster(tile) }

// Add places one monster of type typeIndex on tile facing dir — AddMonster with
// inMap (monster.cpp:3782-3793): the budget guard first, then the tile
// occupancy, then InitMonster. It reports false without consuming a draw when the
// budget is full, the type is unknown or the tile is taken.
func (r *Registry) Add(typeIndex int, tile world.Tile, dir uint8, rnd Rnd) (int, bool) {
	if r.Count() >= entities.MaxMonsters {
		return 0, false
	}

	stats, ok := r.types.At(typeIndex)
	if !ok {
		return 0, false
	}

	id := r.nextSlot()
	if !r.tiles.OccupyMonster(id, tile) {
		return 0, false
	}

	monster := &r.slots[id]
	InitMonster(monster, stats, dir, tile, rnd)
	monster.LevelType = uint8(typeIndex)

	r.active = append(r.active, id)

	return id, true
}

// Stats resolves the type row the monster was placed from: Monster.LevelType
// carries the type index (monster.cpp:200).
func (r *Registry) Stats(id int) (TypeStats, bool) {
	monster, ok := r.At(id)
	if !ok {
		return TypeStats{}, false
	}

	return r.types.At(int(monster.LevelType))
}

// KillCount is MonsterKillCounts[typeIndex].
func (r *Registry) KillCount(typeIndex int) int32 {
	if typeIndex < 0 || typeIndex >= len(r.killCounts) {
		return 0
	}

	return r.killCounts[typeIndex]
}

// DrainDied returns and clears the ids the current command's chain killed. The
// experience handler is the only consumer: it runs after the attack handler in the
// same command's chain, so a kill is awarded on the tick it happened.
func (r *Registry) DrainDied() []int {
	died := r.died
	r.died = nil

	return died
}

// At returns the monster with this id, ok=false for an id no placement assigned.
func (r *Registry) At(id int) (*entities.Monster, bool) {
	if id < 0 || id >= len(r.active) {
		return nil, false
	}

	return &r.slots[id], true
}

// Alive reports whether the monster still has life: Monster::hasNoLife is
// hitPoints.whole() <= 0, i.e. fewer than one whole hit point on the 1/64 scale
// (monster.h:488-491).
func (r *Registry) Alive(id int) bool {
	monster, ok := r.At(id)
	if !ok {
		return false
	}

	return !hasNoLife(monster)
}

// MonsterAt implements world.MonsterView: the liveness the grid slice reads.
func (r *Registry) MonsterAt(id int) (alive, ok bool) {
	monster, known := r.At(id)
	if !known {
		return false, false
	}

	return !hasNoLife(monster), true
}

// nextSlot is the next free monster slot: placements are append-only, so the
// active count is also the next index.
func (r *Registry) nextSlot() int { return len(r.active) }

// hasNoLife is Monster::hasNoLife (monster.h:488-491).
func hasNoLife(monster *entities.Monster) bool {
	return monster.HitPoints>>fixedPointShift <= 0
}

// target resolves one attack target: the monster, its type row and ok=false when
// the id is unassigned or the row is missing.
func (r *Registry) target(id int) (*entities.Monster, TypeStats, bool) {
	monster, ok := r.At(id)
	if !ok {
		return nil, TypeStats{}, false
	}

	stats, ok := r.Stats(id)
	if !ok {
		return nil, TypeStats{}, false
	}

	return monster, stats, true
}

// countKill records one kill of the type (MonsterKillCounts[type]++,
// monster.cpp:4008) and queues the id for the experience handler.
func (r *Registry) countKill(id, typeIndex int) {
	r.died = append(r.died, id)

	if typeIndex < 0 || typeIndex >= len(r.killCounts) {
		return
	}

	r.killCounts[typeIndex]++
}
