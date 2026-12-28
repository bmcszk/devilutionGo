// Package objects is the object-grid mechanism over the session grid.
package objects

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Loaded is a save's object records and active slot list.
type Loaded struct {
	Objects   []entities.Object
	ActiveIDs []int8
}

// Registry holds the object array over the session grid.
type Registry struct {
	state  *world.State
	objs   [entities.MaxObjects]entities.Object
	active [entities.MaxObjects]bool
}

// NewRegistry binds the object registry to the grid it hydrates.
func NewRegistry(state *world.State) *Registry {
	return &Registry{state: state}
}

// Restore writes the saved objects into the array and the grid's walkability flags.
func (r *Registry) Restore(loaded Loaded) int {
	r.objs = [entities.MaxObjects]entities.Object{}
	r.active = [entities.MaxObjects]bool{}
	r.markActive(loaded.ActiveIDs)
	copy(r.objs[:], loaded.Objects)
	if r.state != nil {
		r.state.Grid().Objects = r.gridFlags()
	}
	return r.activeCount()
}

// At returns the object in slot id for an active slot.
func (r *Registry) At(id int) (*entities.Object, bool) {
	if id < 0 || id >= entities.MaxObjects || !r.active[id] {
		return nil, false
	}

	return &r.objs[id], true
}

// IDAt resolves the object id covering tile, including a large object's negative cells.
func (r *Registry) IDAt(tile world.Tile) (int, bool) {
	if r.state == nil || !world.InDungeonBounds(tile.X, tile.Y) {
		return 0, false
	}

	cell := r.state.Grid().Occupancy.Object[tile.Y][tile.X]
	if cell == 0 {
		return 0, false
	}
	if cell < 0 {
		cell = -cell
	}

	id := cell - 1
	if id < 0 || id >= entities.MaxObjects || !r.active[id] {
		return 0, false
	}

	return id, true
}

// MarkNonInteractive clears the grid's can-interact flag after an operation.
func (r *Registry) MarkNonInteractive(id int) {
	if r.state == nil {
		return
	}
	grid := r.state.Grid()
	if id >= 0 && id < len(grid.Objects) {
		grid.Objects[id].Interactive = false
	}
}

func (r *Registry) markActive(ids []int8) {
	for _, id := range ids {
		if id >= 0 && int(id) < entities.MaxObjects {
			r.active[int(id)] = true
		}
	}
}

func (r *Registry) gridFlags() []world.WorldObject {
	flags := make([]world.WorldObject, entities.MaxObjects)
	for i, o := range r.objs {
		flags[i] = world.WorldObject{
			SolidFlag: o.SolidFlag, IsDoor: o.DoorFlag, MissFlag: o.MissFlag,
			Breakable: o.Break == 1, Interactive: o.SelectionRegion != 0,
		}
	}
	return flags
}

func (r *Registry) activeCount() int {
	count := 0
	for _, on := range r.active {
		if on {
			count++
		}
	}
	return count
}
