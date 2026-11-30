package main

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// gamemonstersPlayerID is MyPlayerId's single-player value (the one entry in the
// player list).
const gamemonstersPlayerID = 0

// unusedEntity keeps the entities import visible to the helper set above.
var _ = entities.Monster{}

// laneAIWorld is the AI kernel's World over the boot's session grid: the tile
// predicates, the transparency region and the occupancy. It carries no scroll state
// and no clock, so the AI never reads presentation.
//
// The enemy search, the hero query and the damage write are wired by the session
// slices that own them: the boot has one hero whose entity lives in the state, so
// these answer from the state's hero tile and leave the damage for the hero-state
// slice. Recorded deviations, each named at its method.
type laneAIWorld struct {
	state *world.State
}

// MonsterStep implements ai.World: IsTileAvailable's occupied half plus the tile's
// solidity (monster.cpp:1794-1801, :3125-3155).
//
// It refuses on the RAW dMonster cell, not on a resolved occupant: the cell is
// NON-ZERO for a standing monster (id + 1) AND for one in flight into the tile
// (the negated id WalkInDirection writes, monster.cpp:5045-5050), and upstream
// refuses both. It also refuses a dPlayer cell, which is the hero's own tile.
func (w laneAIWorld) MonsterStep(tile world.Tile) bool {
	if !world.InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	grid := w.state.Grid()
	if grid.Occupancy.Monster[tile.Y][tile.X] != 0 || grid.Occupancy.Player[tile.Y][tile.X] != 0 {
		return false
	}

	return grid.IsTileWalkable(tile.X, tile.Y)
}

// Solid implements ai.World.
func (w laneAIWorld) Solid(tile world.Tile) bool {
	return w.state.Grid().IsTileSolid(tile.X, tile.Y)
}

// LineNotSolid implements ai.World: the engine's line walk over the grid's solidity.
func (w laneAIWorld) LineNotSolid(from, to coreai.Point) bool {
	return lineClear(w.state, from, to)
}

// Region implements ai.World.
func (w laneAIWorld) Region(tile coreai.Point) int8 {
	return w.state.RegionAt(world.Tile{X: tile.X, Y: tile.Y})
}

// Visible implements ai.World.
//
// RECORDED DEVIATION: the vision pass is not wired into the boot yet, so every tile
// reports visible. Home: the vision-into-the-session draft. The query is injected, so
// wiring vision changes this method alone.
func (laneAIWorld) Visible(coreai.Point) bool { return true }

// TileLit implements ai.World.
//
// RECORDED DEVIATION: as Visible — the light pass is not wired into the boot.
func (laneAIWorld) TileLit(coreai.Point) bool { return true }

// Targets implements ai.World: the boot's one hero, when it stands inside the
// dungeon.
func (w laneAIWorld) Targets() []coreai.Target {
	hero := w.state.Hero()

	return []coreai.Target{{
		ID:     gamemonstersPlayerID,
		Tile:   coreai.Point{X: hero.X, Y: hero.Y},
		Future: coreai.Point{X: hero.X, Y: hero.Y},
	}}
}

// Occupant implements ai.World.
func (w laneAIWorld) Occupant(tile world.Tile) (int, bool) { return w.state.MonsterIDAt(tile) }

// Hero implements ai.World.
//
// RECORDED DEVIATION: the boot has no live entity.Player carrying the armour and
// level words the damage formula reads, so the hero query reports none and a monster's
// blow resolves nothing. Home: the load-the-save bean, which is what puts a real hero
// entity into the session.
func (laneAIWorld) Hero() (coreai.HeroTarget, bool) { return coreai.HeroTarget{}, false }

// DamageHero implements ai.World: no-op for the same reason as Hero.
func (laneAIWorld) DamageHero(int) {}

// lineClear is LineClear (missiles/line.cpp:11-37) reduced to a grid walk: every
// tile strictly between the endpoints must be non-solid.
func lineClear(state *world.State, from, to coreai.Point) bool {
	for tile := range walkLine(from, to) {
		if state.Grid().IsTileSolid(tile.X, tile.Y) {
			return false
		}
	}

	return true
}

// walkLine yields the tiles strictly between two points, exclusive of both ends.
func walkLine(from, to coreai.Point) func(yield func(coreai.Point) bool) {
	return func(yield func(coreai.Point) bool) {
		dx, dy := to.X-from.X, to.Y-from.Y
		steps := max(abs(dx), abs(dy))

		for i := 1; i < steps; i++ {
			x := from.X + dx*i/steps
			y := from.Y + dy*i/steps

			if !yield(coreai.Point{X: x, Y: y}) {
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
