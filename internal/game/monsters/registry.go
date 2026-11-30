package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// MonsterTiles is the grid surface the registry reads and writes monster
// occupancy through. internal/game/world.State implements it, so the registry
// owns no grid array of its own.
type MonsterTiles interface {
	// OccupyMonster writes the monster's id + 1 onto its tile and reports false
	// when the tile cannot host it.
	OccupyMonster(id int, tile world.Tile) bool
	// ReleaseMonster clears the occupancy this monster holds.
	ReleaseMonster(id int, tile world.Tile) bool
	// CanPlaceMonster reports whether a tile can host a monster.
	CanPlaceMonster(tile world.Tile) bool
}

// Registry is the live monster set: the game's monster array plus its active
// count. Slots are assigned in placement order, so an id is stable for the life
// of the session and a trace hash over placed ids is reproducible.
//
// The capacity is injected (Options.Capacity), not a constant: how many monsters
// a level may hold is the game's content decision.
type Registry struct {
	types TypeSource
	tiles MonsterTiles
	opts  Options
	slots []entities.Monster
	// active holds the ids of every monster ever placed, in placement order.
	active []int
	// killCounts is per type index: how many of each type the session killed,
	// which a save game writes.
	killCounts []int32
	// died holds the ids the current command's chain killed, in kill order: the
	// attack handler appends and the experience handler next in the chain drains
	// (ADR-018 law 3). One command kills at most one monster.
	died []int
}

// NewRegistry builds an empty registry over a type source, the grid the
// occupancy is written through and the content pack's options.
func NewRegistry(types TypeSource, tiles MonsterTiles, opts Options) *Registry {
	return &Registry{
		types:      types,
		tiles:      tiles,
		opts:       opts,
		slots:      make([]entities.Monster, opts.Capacity),
		killCounts: make([]int32, opts.Capacity),
	}
}

// Count is how many monsters the level holds.
func (r *Registry) Count() int { return len(r.active) }

// Capacity reports the monster budget the game injected.
func (r *Registry) Capacity() int { return r.opts.Capacity }

// MonsterBudget implements world.PlacementView: the live count and the injected
// capacity.
func (r *Registry) MonsterBudget() (active, total int) { return r.Count(), r.opts.Capacity }

// CanPlaceMonster implements world.PlacementView by delegating to the grid.
func (r *Registry) CanPlaceMonster(tile world.Tile) bool { return r.tiles.CanPlaceMonster(tile) }

// Add places one monster of type typeIndex on tile facing dir: the budget guard
// first, then the tile occupancy, then the spawn. It reports false without
// consuming a draw when the budget is full, the type is unknown or the tile is
// taken.
func (r *Registry) Add(typeIndex int, tile world.Tile, dir uint8, rnd kernel.Rnd) (int, bool) {
	if r.Count() >= r.opts.Capacity {
		return 0, false
	}

	spec, ok := r.types.At(typeIndex)
	if !ok {
		return 0, false
	}

	id := r.nextSlot()
	if !r.tiles.OccupyMonster(id, tile) {
		return 0, false
	}

	r.spawn(&r.slots[id], spec, typeIndex, dir, tile, rnd)
	r.active = append(r.active, id)

	return id, true
}

// Type resolves the type row the monster was placed from: Monster.LevelType
// carries the type index.
func (r *Registry) Type(id int) (Type, bool) {
	monster, ok := r.At(id)
	if !ok {
		return Type{}, false
	}

	return r.types.At(int(monster.LevelType))
}

// KillCount is the session's kill count for one type index.
func (r *Registry) KillCount(typeIndex int) int32 {
	if typeIndex < 0 || typeIndex >= len(r.killCounts) {
		return 0
	}

	return r.killCounts[typeIndex]
}

// DrainDied returns and clears the ids the current command's chain killed. The
// experience handler is the only consumer: it runs after the attack handler in
// the same command's chain, so a kill is awarded on the tick it happened.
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

// Alive reports whether the monster still has life: fewer than one whole hit
// point on the injected scale.
func (r *Registry) Alive(id int) bool {
	monster, ok := r.At(id)
	if !ok {
		return false
	}

	return !r.hasNoLife(monster)
}

// MonsterAt implements world.MonsterView: the liveness the grid slice reads.
func (r *Registry) MonsterAt(id int) (alive, ok bool) {
	monster, known := r.At(id)
	if !known {
		return false, false
	}

	return !r.hasNoLife(monster), true
}

// Target resolves one attack target: the monster, its type row and ok=false when
// the id is unassigned or the row is missing.
func (r *Registry) Target(id int) (*entities.Monster, Type, bool) {
	monster, ok := r.At(id)
	if !ok {
		return nil, Type{}, false
	}

	spec, ok := r.types.At(int(monster.LevelType))
	if !ok {
		return nil, Type{}, false
	}

	return monster, spec, true
}

// hasNoLife reports fewer than one whole hit point on the injected scale.
func (r *Registry) hasNoLife(monster *entities.Monster) bool {
	return monster.HitPoints>>r.opts.HitPointsShift <= 0
}

// nextSlot is the next free monster slot: placements are append-only, so the
// active count is also the next index.
func (r *Registry) nextSlot() int { return len(r.active) }

// countKill records one kill of the type and queues the id for the experience
// handler.
func (r *Registry) countKill(id, typeIndex int) {
	r.died = append(r.died, id)

	if typeIndex < 0 || typeIndex >= len(r.killCounts) {
		return
	}

	r.killCounts[typeIndex]++
}
