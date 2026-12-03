package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/spawn"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// DirectionCount is the size of the direction enum (engine/direction.hpp:11-21):
// a placed monster is faced with a roll below it.
const DirectionCount = 8

// StreamPlacement is the RNG stream the placement verb draws from: the direction
// roll a placement makes, the two InitMonster animation draws, the hit-point roll
// the content's RollHP declares and the two seed words. Every one of those is
// upstream's GenerateRnd/AdvanceRndSeed on the ONE global LCG (monster.cpp:203-228),
// so the placement draws from the kernel's vanilla stream.
const StreamPlacement = kernel.VanillaStream

// StatePlacement adapts a world.State to the pack algorithm's tile queries
// (spawn.PlacementWorld).
type StatePlacement struct {
	// State is the session grid the queries read.
	State *world.State
}

// PackPlacement is one pack placement's content inputs: the spawn profile the
// algorithm runs with and the type index the placement commands carry.
type PackPlacement struct {
	// Profile is the game's placement tuning (band, budgets, leash, the vanilla
	// cross-step quirk).
	Profile spawn.Profile
	// TypeIndex is the monster type every placed command names.
	TypeIndex int
}

// CanPlaceMonster implements spawn.PlacementWorld through the grid's own admission
// rule (world.State.CanPlaceMonster: bounds, occupancy, visibility, set pieces and
// tile solidity).
func (p StatePlacement) CanPlaceMonster(x, y int) bool {
	return p.State.CanPlaceMonster(world.Tile{X: x, Y: y})
}

// TransAt implements spawn.PlacementWorld: dTransVal, the transparency region the
// scatter stays inside (monster.cpp:343), read off the session grid's own region
// array (world.Grid.RegionAt). A level loaded without transparency data leaves every
// cell zero, so the whole level is one room and the check never refuses — which is
// also upstream's answer for a level whose InitTrans has not run.
func (p StatePlacement) TransAt(x, y int) int8 {
	return p.State.RegionAt(world.Tile{X: x, Y: y})
}

// PlacePack scatters a pack through the pure spawn.PlaceGroup and submits ONE
// KindPlaceMonster per placed tile, in placement order, so the pass settles the whole
// pack at once (ADR-018 law 3).
//
// The scatter's own draws come from rnd (the caller's stream adapter), and each
// placement re-rolls the direction and the hit points at dispatch: upstream draws
// them inside PlaceMonster, i.e. at the same point in its call (monster.cpp:292-306).
// Both read the ONE vanilla stream, so the two sequences ARE the same global chain
// upstream draws from (ADR-015's amendment): the scatter's draws move the LCG the
// placement command's direction roll continues from.
func PlacePack(
	state *world.State, rnd kernel.Rnd, pack PackPlacement, req spawn.GroupRequest,
	submit func(kernel.Command) bool,
) []world.Tile {
	placement := spawn.PlaceGroup(StatePlacement{State: state}, spawnRnd(rnd), pack.Profile, req)

	tiles := make([]world.Tile, 0, len(placement.Tiles))
	for _, placed := range placement.Tiles {
		tile := world.Tile{X: placed.X, Y: placed.Y}
		submit(kernel.Command{
			Kind: kernel.KindPlaceMonster, A: int32(pack.TypeIndex), B: int32(tile.X), C: int32(tile.Y),
		})
		tiles = append(tiles, tile)
	}

	return tiles
}

// RegisterPlacement wires the monster placement verb on k: a KindPlaceMonster
// command occupies the tile, spawns the monster and announces the placement
// (ADR-018 laws 2 and 3). The gate has already refused a placement past the
// budget or onto an unusable tile, so a refusal here leaves no event.
func RegisterPlacement(k *kernel.Kernel, reg *Registry, stream string) {
	k.Register(kernel.KindPlaceMonster, placeMonsterHandler(reg, stream))
}

// placeMonsterHandler applies one KindPlaceMonster command: A is the type index,
// B and C the tile.
//
// The placement announces the DIRECTION roll it drew (upstream draws it in
// PlaceMonster, monster.cpp:302) plus the item seed InitMonster minted for the
// monster: the seed is a save-game byte (loadsave.cpp:1571) and the anchor every
// later kill's drop roll starts from (monster.cpp:4013), so the trace carries it
// and a dropped seed fails the hash instead of silently changing the loot
// stream.
func placeMonsterHandler(reg *Registry, stream string) kernel.Handler {
	return func(c kernel.Command, streams *kernel.Streams) []kernel.Event {
		rnd := kernel.StreamRnd(streams, stream)
		tile := world.Tile{X: int(c.B), Y: int(c.C)}
		dir := uint8(rnd(DirectionCount))

		id, ok := reg.Add(int(c.A), tile, dir, rnd, kernel.StreamNext(streams, stream))
		if !ok {
			return nil
		}

		// The direction roll is the draw this pass made for the placement, so it
		// rides the trace: the same seed and the same commands re-place the same
		// monster (ADR-018 law 4).
		return []kernel.Event{{
			Kind: kernel.KindMonsterPlaced,
			A:    int32(id), B: c.A, C: int32(tile.Y*world.SizeX + tile.X),
			Stream: stream, Roll: uint32(dir),
		}}
	}
}

// spawnRnd adapts a bound random source to the pack algorithm's int32 source.
func spawnRnd(rnd kernel.Rnd) spawn.Rnd {
	return spawn.Rnd{GenerateRnd: func(bound int32) int32 { return int32(rnd(int(bound))) }}
}
