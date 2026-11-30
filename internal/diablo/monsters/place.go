package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/spawn"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// PlacePack scatters a pack and submits ONE KindPlaceMonster per placed tile, in
// placement order, so the pass settles the whole pack at once (ADR-018 law 3).
//
// The scatter, the tile queries and the command submission are generic
// (monsters.PlacePack over monsters.StatePlacement); what this function supplies is
// Diablo's spawn profile (game/monsters/spawn's algorithm, run with
// monsterspawn.Profile: the 16..95 band, the 10 retries, the 100 scatter steps, the
// 4-tile leash and the vanilla cross-step quirk) and the type index the commands
// name.
//
// The scatter's draws come from rnd and each placement re-rolls the direction and the
// hit points at dispatch — upstream draws them inside PlaceMonster (monster.cpp:292-306).
// The generic wiring records that deviation; nothing about it is Diablo's.
func PlacePack(
	state *world.State, rnd kernel.Rnd, typeIndex int, req spawn.GroupRequest,
	submit func(kernel.Command) bool,
) []world.Tile {
	return monsters.PlacePack(state, rnd, monsters.PackPlacement{
		Profile: monsterspawn.Profile(), TypeIndex: typeIndex,
	}, req, submit)
}

// RegisterPlacement wires the monster placement verb on k over a session grid: the
// mechanism is generic (monsters.RegisterPlacement), so this is the verb's stream and
// nothing else.
func RegisterPlacement(k *kernel.Kernel, reg *monsters.Registry) {
	monsters.RegisterPlacement(k, reg, monsters.StreamPlacement)
}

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
