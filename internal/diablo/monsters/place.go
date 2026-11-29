package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// StreamPlacement is the RNG stream the placement verb draws from: the direction
// roll PlaceMonster makes (monster.cpp:303) and the hit-point roll InitMonster
// makes (monster.cpp:207).
const StreamPlacement = "placement"

// placeWorld adapts the world slice to PlaceGroup's tile queries
// (monsterspawn.PlacementWorld).
type placeWorld struct {
	tiles *world.State
}

// RegisterPlacement wires the monster placement verb on k: a KindPlaceMonster
// command occupies the tile, runs InitMonster and announces the placed monster
// (ADR-018 laws 2 and 3). The gate has already refused a placement past the
// budget or onto an unusable tile, so a refusal here leaves no event.
func RegisterPlacement(k *kernel.Kernel, reg *Registry, stream string) {
	k.Register(kernel.KindPlaceMonster, placeMonsterHandler(reg, stream))
}

// PlacePack scatters a pack through the landed pure monsterspawn.PlaceGroup and
// submits ONE KindPlaceMonster per placed tile, in placement order, so the pass
// settles the whole pack at once (ADR-018 law 3).
//
// The scatter's own draws come from rnd (the caller's stream adapter), and each
// placement re-rolls the direction and the hit points at dispatch: upstream draws
// them inside PlaceMonster, i.e. at the same point in its call (monster.cpp:292-306).
// The two draw sequences are not interchangeable with the C++ global stream — the
// kernel keeps one generator per named stream (doc.go, ADR-015) — so this is a
// recorded deviation, not a silent one.
func PlacePack(
	state *world.State, rnd Rnd, typeIndex int, req monsterspawn.GroupRequest,
	submit func(kernel.Command) bool,
) []world.Tile {
	placement := monsterspawn.PlaceGroup(placeWorld{tiles: state}, spawnRnd(rnd), req)

	tiles := make([]world.Tile, 0, len(placement.Tiles))
	for _, placed := range placement.Tiles {
		tile := world.Tile{X: placed.X, Y: placed.Y}
		submit(kernel.Command{
			Kind: kernel.KindPlaceMonster, A: int32(typeIndex), B: int32(tile.X), C: int32(tile.Y),
		})
		tiles = append(tiles, tile)
	}

	return tiles
}

// placeMonsterHandler applies one KindPlaceMonster command: A is the type index,
// B and C the tile.
func placeMonsterHandler(reg *Registry, stream string) kernel.Handler {
	return func(c kernel.Command, streams *kernel.Streams) []kernel.Event {
		rnd := StreamRnd(streams, stream)
		tile := world.Tile{X: int(c.B), Y: int(c.C)}
		dir := uint8(rnd(DirectionCount))

		id, ok := reg.Add(int(c.A), tile, dir, rnd)
		if !ok {
			return nil
		}

		// The direction roll is the draw this pass made for the placement, so it
		// rides the trace: the same seed and the same commands re-place the same
		// monster (ADR-018 law 4).
		return []kernel.Event{{
			Kind: kernel.KindMonsterPlaced,
			A:    int32(id), B: c.A, C: int32(tile.Y*world.MAXDUNX + tile.X),
			Stream: stream, Roll: uint32(dir),
		}}
	}
}

// CanPlaceMonster implements monsterspawn.PlacementWorld.
func (p placeWorld) CanPlaceMonster(x, y int) bool {
	return p.tiles.CanPlaceMonster(world.Tile{X: x, Y: y})
}

// TransAt is dTransVal, the transparency region the scatter stays inside
// (monster.cpp:343). The world grid carries no dTransVal yet, so every tile
// reports the same region and the check never refuses — a recorded deviation with
// the level-generation wave.
func (placeWorld) TransAt(int, int) int8 { return 0 }

// spawnRnd adapts the package's Rnd to PlaceGroup's int32 source.
func spawnRnd(rnd Rnd) monsterspawn.Rnd {
	return monsterspawn.Rnd{GenerateRnd: func(bound int32) int32 { return int32(rnd(int(bound))) }}
}
