package ai

import "github.com/bmcszk/devilutionGo/internal/game/world"

// MyPlayerID is the local hero's id in a single-player session: the one entry in the
// player list. A multiplayer session supplies its own id in Target.ID instead.
const MyPlayerID = 0

// SightView is the vision and light surface the behaviours query: whether the player
// can see a tile and whether it is drawn lit (monster.cpp:4288-4326 reads both).
//
// A session supplies it through NewSight, which reads the grid's flags; a bare test
// world scripts its own.
type SightView interface {
	// Visible is IsTileVisible.
	Visible(tile Point) bool
	// TileLit is IsTileLit.
	TileLit(tile Point) bool
}

// HeroView is the hero surface: the hero a monster attacks and the damage write it
// lands. A game with no live hero entity supplies neither.
type HeroView interface {
	// Hero is the hero a monster attacks, ok=false when the game has no hero wired.
	Hero() (HeroTarget, bool)
	// DamageHero applies a damage word to the hero, in the game's hit-point scale.
	DamageHero(damage int)
}

// StateWorld is the generic World over a session grid: the tile predicates, the
// transparency region, the occupancy and the hero's tile all come from the
// world.State, so a game with no extra surfaces needs nothing but the state.
//
// Sight (vision and light) is bound to the grid by NewSight — the session grid
// carries dFlags, so the query needs no wiring beyond the state. Heroes stays a
// delegate: the hero entity lives above this layer, so a nil Heroes reports no hero
// and drops the damage, which is what a world without a damage formula must answer.
type StateWorld struct {
	// State is the session grid the queries read.
	State *world.State
	// Sight is the vision and light query; nil answers every tile visible and lit.
	Sight SightView
	// Heroes is the hero surface; nil reports no hero and drops the damage.
	Heroes HeroView
}

// gridSight is SightView over the session grid's own flags: the two predicates
// upstream's monster pass and cursor read (levels/dun_tile_data.hpp:204-217).
type gridSight struct{ state *world.State }

// NewSight binds the vision and light query to a session grid, so a world built
// over a live session answers the flags the reveal pass wrote instead of the
// every-tile-visible default.
func NewSight(state *world.State) SightView { return gridSight{state: state} }

// Visible is IsTileVisible (levels/dun_tile_data.hpp:204-207).
func (g gridSight) Visible(tile Point) bool { return g.state.Grid().IsTileVisible(tile.X, tile.Y) }

// TileLit is IsTileLit (levels/dun_tile_data.hpp:214-217).
func (g gridSight) TileLit(tile Point) bool { return g.state.Grid().IsTileLit(tile.X, tile.Y) }

// MonsterStep implements World: IsTileAvailable's occupied half plus the tile's
// solidity (monster.cpp:1794-1801, :3125-3155).
//
// It refuses on the RAW occupancy cells, not on a resolved occupant: a monster cell is
// NON-ZERO for a standing monster (id + 1) AND for one in flight into the tile (the
// negated id WalkInDirection writes, monster.cpp:5045-5050), and upstream refuses
// both. It also refuses a player cell, which is the hero's own tile.
func (w StateWorld) MonsterStep(tile world.Tile) bool {
	if !world.InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	grid := w.State.Grid()
	if grid.Occupancy.Monster[tile.Y][tile.X] != 0 || grid.Occupancy.Player[tile.Y][tile.X] != 0 {
		return false
	}

	if w.State.HeroFuture() == tile {
		return false
	}

	return grid.IsTileWalkable(tile.X, tile.Y)
}

// Solid implements World.
func (w StateWorld) Solid(tile world.Tile) bool {
	return w.State.Grid().IsTileSolid(tile.X, tile.Y)
}

// LineNotSolid implements World: the line walk over the grid's solidity.
func (w StateWorld) LineNotSolid(from, to Point) bool {
	return lineClear(w.State, from, to)
}

// Region implements World.
func (w StateWorld) Region(tile Point) int8 {
	return w.State.RegionAt(world.Tile{X: tile.X, Y: tile.Y})
}

// Visible implements World.
//
// A nil Sight answers TRUE for every tile: a kernel built by hand for a probe that
// cares about monster behaviour and not about light. A session binds NewSight.
func (w StateWorld) Visible(tile Point) bool {
	if w.Sight == nil {
		return true
	}

	return w.Sight.Visible(tile)
}

// TileLit implements World.
//
// A nil Sight answers TRUE for every tile, for the same reason as Visible.
func (w StateWorld) TileLit(tile Point) bool {
	if w.Sight == nil {
		return true
	}

	return w.Sight.TileLit(tile)
}

// Targets implements World: the hero, as the one enemy candidate a single-player
// session holds.
func (w StateWorld) Targets() []Target {
	hero := w.State.Hero()
	future := w.State.HeroFuture()

	return []Target{{
		ID:     MyPlayerID,
		Tile:   Point{X: hero.X, Y: hero.Y},
		Future: Point{X: future.X, Y: future.Y},
	}}
}

// Occupant implements World.
func (w StateWorld) Occupant(tile world.Tile) (int, bool) { return w.State.MonsterIDAt(tile) }

// Hero implements World.
//
// A nil Heroes reports NO hero: the recorded deviation of a build whose session has
// no live entity.Player carrying the armour and level words the damage formula reads,
// so a monster's blow resolves nothing.
func (w StateWorld) Hero() (HeroTarget, bool) {
	if w.Heroes == nil {
		return HeroTarget{}, false
	}

	return w.Heroes.Hero()
}

// DamageHero implements World: a nil Heroes drops the damage, for the same reason as
// Hero.
func (w StateWorld) DamageHero(damage int) {
	if w.Heroes == nil {
		return
	}

	w.Heroes.DamageHero(damage)
}

// lineClear is LineClear (missiles/line.cpp:11-37) reduced to a grid walk: every
// tile strictly between the endpoints must be non-solid.
func lineClear(state *world.State, from, to Point) bool {
	for tile := range walkLine(from, to) {
		if state.Grid().IsTileSolid(tile.X, tile.Y) {
			return false
		}
	}

	return true
}

// walkLine yields the tiles strictly between two points, exclusive of both ends.
func walkLine(from, to Point) func(yield func(Point) bool) {
	return func(yield func(Point) bool) {
		dx, dy := to.X-from.X, to.Y-from.Y
		steps := max(abs(dx), abs(dy))

		for i := 1; i < steps; i++ {
			x := from.X + dx*i/steps
			y := from.Y + dy*i/steps

			if !yield(Point{X: x, Y: y}) {
				return
			}
		}
	}
}

// abs is the absolute value of an int.
func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}
