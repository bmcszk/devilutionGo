package main

import "github.com/bmcszk/devilutionGo/internal/game/world"

// lanePackSource is the PackSource the create verb serves. The untagged default is the
// warrior-only boot source below; the windowed boot installs the data-built classdat
// source (classdat_pack_source.go, review R1 F9). The variable indirection keeps the
// untagged boot out of the scene dependency.
var lanePackSource world.PackSource = bootPackSource{}

// bootPackSource is the boot's starting pack: the warrior class and no other, which is
// the only class the first demo raises.
type bootPackSource struct{}

// StartingPack implements world.PackSource: the warrior class and no other.
// The diablo loaders own the numbers (player.cpp:2287-2330
// calculateBaseLife/calculateBaseMana); the values below are the scripted
// walk's frozen warrior pack
// (internal/integration/session_stage_test.go:warriorStartingPack).
func (bootPackSource) StartingPack(class int) (world.StartingPack, bool) {
	if class != 0 {
		return world.StartingPack{}, false
	}

	return world.StartingPack{
		Class: 0, BaseStr: 30, BaseMag: 10, BaseDex: 20, BaseVit: 25,
		HPBase: 96, MaxHPBase: 128, ManaBase: 8, MaxManaBase: 8,
	}, true
}
