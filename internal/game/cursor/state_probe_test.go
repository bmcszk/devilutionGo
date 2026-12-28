package cursor_test

// Slice 3c: the PRODUCTION probe. Until this slice the cursor's light gate was
// only ever scripted (`!w.unlit[tile]`, resolve_test.go:25) and the live click
// path had no probe at all — the TileLit question had no production answer. This
// file pins the probe the session builds: it reads the monster registry for the
// selection words and the SESSION GRID's own Lit flag for the gate
// (IsTileLit, cursor.cpp:88).

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// probeTypeIndex is the row the probe's monster carries in the test table.
	probeTypeIndex = 0
	// probeMonsterTile is where the probe's monster stands.
	probeMonsterX = 30
	probeMonsterY = 40
	// probeRegions is the type row's selectionRegion: Bottom|Middle, the two
	// regions the seven-offset probe asks about for a floor-standing monster
	// (cursor_defs.hpp:14-19).
	probeRegions uint8 = cursor.RegionBottom | cursor.RegionMiddle
)

// probeRig is one session with the production probe over it.
type probeRig struct {
	state    *world.State
	registry *monsters.Registry
	probe    cursor.Probe
}

// TestGridProbeRefusesAnUnlitMonster is slice 3c's RED: the production probe's
// TileLit reads the grid's Lit flag, so the same monster is refused on a dark
// tile and selected on a lit one — the gate upstream applies at cursor.cpp:88.
func TestGridProbeRefusesAnUnlitMonster(t *testing.T) {
	tests := []struct {
		name  string
		flags world.DungeonFlag
		want  int
	}{
		{name: "a monster on a dark tile is refused", flags: 0, want: cursor.None},
		{name: "a monster on a lit tile is selected", flags: world.FlagLit, want: probeTypeIndex},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// given a session holding one selectable monster on a tile whose light
			// the case sets
			rig := newProbeRig(t)
			rig.state.Grid().Flags[probeMonsterY][probeMonsterX] = test.flags

			// when the real resolver probes the monster's own tile
			resolved := cursor.Select(rig.probe, world.Tile{X: probeMonsterX, Y: probeMonsterY})

			// then the light gate decided it
			if resolved.Monster != test.want {
				t.Fatalf("selected monster = %d with tile flags %#x, want %d",
					resolved.Monster, test.flags, test.want)
			}
		})
	}
}

// TestGridProbeAnswersTheSelectionWords pins the rest of the production probe's
// answer: the registry's id and its type row's selection region.
func TestGridProbeAnswersTheSelectionWords(t *testing.T) {
	// given a live monster on a lit tile
	rig := newLitProbeRig(t)

	// when the probe answers for its tile
	selection, found := rig.probe.MonsterAt(world.Tile{X: probeMonsterX, Y: probeMonsterY})

	// then it carries the registry id and the type row's region
	if !found || selection.ID != 0 {
		t.Fatalf("MonsterAt = (%+v, %v), want id 0", selection, found)
	}

	if selection.Region != probeRegions {
		t.Fatalf("selection region = %#x, want the type row's %#x", selection.Region, probeRegions)
	}

	// and it is selectable while alive
	if !selection.Selectable {
		t.Fatal("a live monster is not selectable")
	}

	// and an empty tile answers nothing
	if _, found := rig.probe.MonsterAt(world.Tile{X: 2, Y: 2}); found {
		t.Fatal("an empty tile reported a monster")
	}
}

// TestGridProbeRefusesADeadMonsterOrAMinion is IsValidMonsterForSelection
// (cursor.cpp:70-78): a monster with no life and a player's minion are not
// selectable, though both are still addressable by id.
func TestGridProbeRefusesADeadMonsterOrAMinion(t *testing.T) {
	// given a live monster on a lit tile
	rig := newLitProbeRig(t)
	tile := world.Tile{X: probeMonsterX, Y: probeMonsterY}

	monster, ok := rig.registry.At(0)
	if !ok {
		t.Fatal("the rig's monster is not addressable")
	}

	// when it has no life (hasNoLife, cursor.cpp:71-72)
	monster.HitPoints = 0

	// then it is not selectable
	if selection, _ := rig.probe.MonsterAt(tile); selection.Selectable {
		t.Fatal("a monster with no life is selectable")
	}

	// and a living player's minion (isPlayerMinion, cursor.cpp:76-77) is not either
	monster.HitPoints = 1 << 6
	monster.Summoned = true

	if selection, _ := rig.probe.MonsterAt(tile); selection.Selectable {
		t.Fatal("a player's minion is selectable")
	}
}

// TestGridProbeSelectsAWalkingMonsterThroughItsInFlightCell pins TrySelectMonster's
// `abs(dMonster) - 1` (cursor.cpp:85-87): a monster stepping INTO a tile is still
// selectable from that tile's negative cell.
func TestGridProbeSelectsAWalkingMonsterThroughItsInFlightCell(t *testing.T) {
	// given a monster walking into its future tile (the negative dMonster cell)
	rig := newLitProbeRig(t)
	future := world.Tile{X: probeMonsterX + 1, Y: probeMonsterY}
	rig.state.OccupyMonsterCellMoving(0, future)

	// when the probe reads the future tile
	selection, found := rig.probe.MonsterAt(future)

	// then the in-flight monster is the answer
	if !found || selection.ID != 0 || !selection.Selectable {
		t.Fatalf("MonsterAt(%v) = (%+v, %v), want monster 0 selectable through the in-flight cell",
			future, selection, found)
	}
}

// TestStateProbeAnswersObjectAt pins the production ObjectProbe implementer.
func TestStateProbeAnswersObjectAt(t *testing.T) {
	// given a session whose grid references one selectable object
	rig := newProbeRig(t)
	tile := world.Tile{X: 5, Y: 7}
	rig.state.Grid().Occupancy.Object[tile.Y][tile.X] = 1
	reg := objects.NewRegistry(rig.state)
	loaded := objects.Loaded{Objects: make([]entities.Object, entities.MaxObjects), ActiveIDs: []int8{0}}
	loaded.Objects[0] = entities.Object{Otype: 48, SelectionRegion: 3}
	reg.Restore(loaded)

	// when the production probe with the object registry answers
	probe := cursor.NewStateProbe(rig.state, rig.registry).WithObjects(reg)
	sel, ok := probe.ObjectAt(tile)

	// then it carries the object slot id and selection region
	if !ok || sel.ID != 0 || sel.Region != 3 {
		t.Fatalf("ObjectAt = (%+v,%v), want id 0 region 3", sel, ok)
	}
	if _, found := probe.ObjectAt(world.Tile{X: 2, Y: 2}); found {
		t.Fatal("empty tile reported an object")
	}
}

// newLitProbeRig is the probe rig with the monster's tile lit.
func newLitProbeRig(t *testing.T) *probeRig {
	t.Helper()

	rig := newProbeRig(t)
	rig.state.Grid().Flags[probeMonsterY][probeMonsterX] = world.FlagLit

	return rig
}

// newProbeRig builds the session the probe cases probe: one placed monster.
func newProbeRig(t *testing.T) *probeRig {
	t.Helper()

	state := world.NewState()
	registry := monsters.NewRegistry(
		monsters.NewTypeTable([]monsters.Type{{
			ID: "MT_PROBE", Name: "probe", Level: 1,
			MinHP: 4, MaxHP: 4, SelectionRegion: probeRegions,
			LevelBand: monsters.LevelBand{Min: 1, Max: 16},
		}}),
		state,
		monsters.Options{
			Capacity:       4,
			HitPointsShift: 6,
			RollHP:         func(monsters.Type, kernel.Rnd) int { return 1 << 6 },
		},
	)

	state.SetMonsterView(registry)

	if _, ok := registry.Add(probeTypeIndex, world.Tile{X: probeMonsterX, Y: probeMonsterY}, 0, nil, nil); !ok {
		t.Fatal("the rig's monster was not placed")
	}

	return &probeRig{state: state, registry: registry, probe: cursor.NewStateProbe(state, registry)}
}
