package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/spawn"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// placeWorld adapts the world slice to PlaceGroup's tile queries
// (monsterspawn.PlacementWorld).
type placeWorld struct {
	tiles *world.State
}

// PlacePack scatters a pack through the landed pure monsterspawn.PlaceGroup and
// submits ONE KindPlaceMonster per placed tile, in placement order, so the pass
// settles the whole pack at once (ADR-018 law 3).
//
// The scatter's own draws come from rnd (the caller's stream adapter), and each
// placement re-rolls the direction and the hit points at dispatch: upstream draws
// them inside PlaceMonster, i.e. at the same point in its call (monster.cpp:292-306).
// The two draw sequences are not interchangeable with the C++ global stream — the
// kernel keeps one generator per named stream (ADR-018, ADR-015) — so this is a
// recorded deviation, not a silent one.
//
// This stays in the Diablo pack for now: PlaceGroup itself is still
// monsterspawn.PlaceGroup (the pure diablo/gamedata function) and moves to the
// generic layer in its own wave (goal4 W3).
func PlacePack(
	state *world.State, rnd kernel.Rnd, typeIndex int, req spawn.GroupRequest,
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

// CanPlaceMonster implements monsterspawn.PlacementWorld.
func (p placeWorld) CanPlaceMonster(x, y int) bool {
	return p.tiles.CanPlaceMonster(world.Tile{X: x, Y: y})
}

// TransAt is dTransVal, the transparency region the scatter stays inside
// (monster.cpp:343), read off the session grid's own region array
// (world.Grid.RegionAt). A level loaded without transparency data leaves every
// cell zero, so the whole level is one room and the check never refuses — which
// is also upstream's answer for a level whose InitTrans has not run.
func (p placeWorld) TransAt(x, y int) int8 { return p.tiles.RegionAt(world.Tile{X: x, Y: y}) }

// PlacementStats is the stat block PlaceGroup reads for this type. The hit-point
// block is the SMALLEST value InitMonster can leave (the minimum roll,
// single-player halved), because each placed monster's own hit points are rolled
// when its placement command settles; PlaceGroup uses the block only for a
// leader's minion doubling and for the Gargoyle/frames decision.
func PlacementStats(spec monsters.Type) spawn.Stats {
	hitPoints := RollHitPoints(monsters.Type{MinHP: spec.MinHP, MaxHP: spec.MinHP}, zeroRnd)

	return spawn.Stats{
		MaxHitPoints:   hitPoints,
		HitPoints:      hitPoints,
		Intelligence:   spec.Intelligence,
		Frames:         spec.Frames,
		KeepsAnimation: gargoyle(spec),
	}
}

// gargoyle reports `ai == MonsterAIID::Gargoyle`: the one AI that keeps its
// animation instead of resetting to Stand (monster.cpp:357-362).
func gargoyle(spec monsters.Type) bool {
	payload, ok := spec.Payload.(Payload)

	return ok && payload.AI == AIGargoyle
}

// zeroRnd is the constant random source PlacementStats uses to ask RollHitPoints
// for the smallest roll it can leave (the roll's floor is always picked).
func zeroRnd(int) int { return 0 }
