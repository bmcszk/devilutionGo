package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// DirectionCount is the size of the direction enum (engine/direction.hpp:11-21):
// a placed monster is faced with a roll below it.
const DirectionCount = 8

// StreamPlacement is the RNG stream the placement verb draws from: the direction
// roll a placement makes and the hit-point roll the content's RollHP declares.
const StreamPlacement = "placement"

// RegisterPlacement wires the monster placement verb on k: a KindPlaceMonster
// command occupies the tile, spawns the monster and announces the placement
// (ADR-018 laws 2 and 3). The gate has already refused a placement past the
// budget or onto an unusable tile, so a refusal here leaves no event.
func RegisterPlacement(k *kernel.Kernel, reg *Registry, stream string) {
	k.Register(kernel.KindPlaceMonster, placeMonsterHandler(reg, stream))
}

// placeMonsterHandler applies one KindPlaceMonster command: A is the type index,
// B and C the tile.
func placeMonsterHandler(reg *Registry, stream string) kernel.Handler {
	return func(c kernel.Command, streams *kernel.Streams) []kernel.Event {
		rnd := kernel.StreamRnd(streams, stream)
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
			A:    int32(id), B: c.A, C: int32(tile.Y*world.SizeX + tile.X),
			Stream: stream, Roll: uint32(dir),
		}}
	}
}
