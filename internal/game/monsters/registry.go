package monsters

import (
	"slices"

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
	// MonsterIDAt resolves a tile's monster cell to a 0-based id, ok=false for
	// an empty tile and for one whose cell is negative (a monster in flight).
	MonsterIDAt(tile world.Tile) (id int, ok bool)
}

// TileOccupancySetter is the grid surface the movement primitives need beyond the
// placement verbs: the ability to write a tile's monster cell NEGATIVE, which is
// how upstream marks a monster in flight (monster.cpp:5045-5050).
type TileOccupancySetter interface {
	// OccupyMonsterCell writes the cell as a standing monster's: the id + 1.
	OccupyMonsterCell(id int, tile world.Tile)
	// OccupyMonsterCellMoving writes the cell as an in-flight monster's: the
	// id + 1, negated.
	OccupyMonsterCellMoving(id int, tile world.Tile)
}

// LoadedMonsters is one save's monster half: the live monsters in id order and
// MonsterKillCounts as the save carries it (loadsave.cpp:2811-2816).
type LoadedMonsters struct {
	Monsters   []entities.Monster
	KillCounts []int32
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
	// order is ActiveMonsters: the live iteration order after DeleteMonsterList's
	// swap removals (monster.cpp:4228-4250).
	order []int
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

// ActiveIDs returns upstream's ActiveMonsters order, which ProcessMonsters
// iterates (monster.cpp:4270-4271). The slice is a copy.
func (r *Registry) ActiveIDs() []int { return slices.Clone(r.order) }

// PruneInvalid is DeleteMonsterList (monster.cpp:4228-4250): invalid monsters
// after the reserved leading slots leave ActiveMonsters by a swap with the last
// active slot; a monster targeting the removed id loses its enemy.
func (r *Registry) PruneInvalid() {
	for i := r.opts.ReservedSlots; i < len(r.order); {
		if !r.slotIsInvalid(r.order[i]) {
			i++
			continue
		}
		r.removeActive(i)
	}
}

// OccupantAt resolves the monster id standing on a tile through the grid's
// occupancy, ok=false for an empty tile or one whose cell is negative (a monster
// in flight reports no standing occupant).
func (r *Registry) OccupantAt(tile world.Tile) (int, bool) { return r.tiles.MonsterIDAt(tile) }

// MoveOccupancy applies one step's occupancy change: the origin cell clears and
// the destination holds the monster positively (MonsterWalk's
// `dMonster[tile] = 0` then `occupyTile(tile, false)`, monster.cpp:1097-1102).
// It reports false when the destination cannot host the monster.
func (r *Registry) MoveOccupancy(id int, from, to world.Tile) bool {
	if !r.tiles.ReleaseMonster(id, from) {
		return false
	}

	return r.tiles.OccupyMonster(id, to)
}

// ReleaseMonster clears one monster's occupancy through the registry's grid.
func (r *Registry) ReleaseMonster(id int, tile world.Tile) bool {
	return r.tiles.ReleaseMonster(id, tile)
}

// OccupyAt marks a tile as hosting a STANDING monster — Monster::occupyTile with
// isMoving = false (monster.cpp:5045-5050).
func (r *Registry) OccupyAt(id int, tile world.Tile) {
	if setter, ok := r.tiles.(TileOccupancySetter); ok {
		setter.OccupyMonsterCell(id, tile)
	}
}

// OccupyAtMoving marks a tile as hosting a monster IN FLIGHT — Monster::occupyTile
// with isMoving = true, the negative cell.
func (r *Registry) OccupyAtMoving(id int, tile world.Tile) {
	if setter, ok := r.tiles.(TileOccupancySetter); ok {
		setter.OccupyMonsterCellMoving(id, tile)
	}
}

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
//
// next is the raw-word source the spawn takes InitMonster's two seeds from
// (monster.cpp:227-228). It is separate from rnd because a seed is a generator
// word, not a bounded draw (engine/random.cpp:83-94); a nil next leaves both
// seeds zero.
func (r *Registry) Add(
	typeIndex int, tile world.Tile, dir uint8, rnd kernel.Rnd, next kernel.Next,
) (int, bool) {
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

	r.spawn(&r.slots[id], spec, typeIndex, dir, tile, rnd, next)
	r.active = append(r.active, id)
	r.order = append(r.order, id)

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

// Restore replaces the registry's live set with the monsters a decoded save
// carries, in the save's own id order, and returns how many it wrote. It is the
// loaded sibling of Add and it consumes NO RNG draw: the seeds, the hit points
// and the animation frames are the save's words, not fresh rolls
// (loadsave.cpp:1508-1620 restores every one of them).
//
// It writes NO occupancy: the save's grid is the occupancy authority — an in-flight monster's cell is negative.
//
// It is idempotent per call only in the sense that it REPLACES: a second call
// re-writes the same slots. The exclusivity of the two boot paths is the gate's
// rule (world.RuleAlreadyLoaded), not this method's.
func (r *Registry) Restore(monsters []entities.Monster, killCounts []int32) int {
	r.active = r.active[:0]
	r.order = r.order[:0]
	r.died = nil

	if len(r.slots) < len(monsters) {
		r.slots = make([]entities.Monster, len(monsters))
	}

	for i := range monsters {
		if i >= len(r.slots) {
			break
		}

		r.slots[i] = monsters[i]
		r.active = append(r.active, i)
		r.order = append(r.order, i)
	}

	for i, count := range killCounts {
		if i < len(r.killCounts) {
			r.killCounts[i] = count
		}
	}

	return len(r.active)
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

	if r.opts.KillSink != nil {
		r.opts.KillSink(typeIndex, r.killCounts[typeIndex])
	}
}

func (r *Registry) slotIsInvalid(id int) bool {
	return id >= len(r.slots) || r.slots[id].IsInvalid
}

func (r *Registry) removeActive(i int) {
	id := r.order[i]
	r.order[i] = r.order[len(r.order)-1]
	r.order = r.order[:len(r.order)-1]
	for _, otherID := range r.order {
		other := &r.slots[otherID]
		if other.Flags&1<<4 != 0 && int(other.Enemy) == id {
			other.Flags |= 1 << 10
		}
	}
}
