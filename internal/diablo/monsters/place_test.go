package monsters_test

import (
	"slices"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// placementSim is one kernel wired for placement: the world slice, the registry
// the gate and the handler resolve through, and the kernel itself.
type placementSim struct {
	state  *world.State
	reg    *gamemonsters.Registry
	kernel *kernel.Kernel
}

// TestPlacePackSettlesThroughKernelInOnePass pins the pack half of the placement
// verb: the landed pure PlaceGroup scatters the pack and every returned tile
// becomes ONE KindPlaceMonster command, all settled in a single ordered pass in
// placement order (ADR-018 laws 1 and 3).
func TestPlacePackSettlesThroughKernelInOnePass(t *testing.T) {
	// given a fresh placement sim and a three-monster pack request
	sim := newPlacementSim(t, 7)
	request := monsterspawn.GroupRequest{Num: 3, Active: 0, Total: 200, Base: monsters.PlacementStats(fallenOne())}

	// when the pack is scattered and the tick runs
	tiles := monsters.PlacePack(sim.state, zeroRnd, 0, request, sim.kernel.Submit)
	events := sim.kernel.Pass(1)

	// then the pure function's three tiles were submitted in order
	want := []world.Tile{{X: 16, Y: 16}, {X: 17, Y: 17}, {X: 18, Y: 18}}
	if !slices.Equal(tiles, want) {
		t.Fatalf("PlacePack tiles = %v, want the pure function's %v", tiles, want)
	}

	// and one pass announced exactly those placements, in order
	assertPlacementEvents(t, events, want)

	// and the grid now carries the occupancy the placement wrote
	for id, placed := range want {
		assertPlacedOn(t, sim, id, placed)
	}
}

// TestPlacePackTraceHashIsDeterministic pins the kernel determinism contract
// (ADR-015/ADR-018): the same seed and the same placement commands produce the
// same trace hash and the same monster state on a fresh kernel.
func TestPlacePackTraceHashIsDeterministic(t *testing.T) {
	// given two independent sims at the same seed
	first, second := newPlacementSim(t, 11), newPlacementSim(t, 11)

	// when the same pack request runs on both
	placePackOn(t, first)
	placePackOn(t, second)

	// then the trace hashes agree
	if first.kernel.TraceHash() != second.kernel.TraceHash() {
		t.Fatalf("TraceHash = %x on the first sim, %x on the second, want equal",
			first.kernel.TraceHash(), second.kernel.TraceHash())
	}

	// and the drawn monster state agrees, which the event trace alone cannot show
	for id := range 3 {
		assertSameMonster(t, first, second, id)
	}
}

// TestPlaceMonsterRefusedPastMaxMonsters pins the budget law on the verb: with
// the registry full, the gate drops the placement before dispatch and the pass
// announces nothing (ADR-018 law 6).
func TestPlaceMonsterRefusedPastMaxMonsters(t *testing.T) {
	// given a sim whose registry already holds MaxMonsters
	sim := newPlacementSim(t, 3)
	zero := func(int) int { return 0 }

	for i := range entities.MaxMonsters {
		if _, ok := sim.reg.Add(0, tile(i%world.SizeX, i/world.SizeX), 0, zero); !ok {
			t.Fatalf("Add #%d refused before the budget", i)
		}
	}

	// when one more placement is submitted and the tick runs
	accepted := sim.kernel.Submit(kernel.Command{Kind: kernel.KindPlaceMonster, A: 0, B: 60, C: 60})
	events := sim.kernel.Pass(1)

	// then the gate dropped it and nothing was announced
	if accepted {
		t.Fatal("Submit past MaxMonsters = true, want the gate to drop it")
	}

	if len(events) != 0 {
		t.Fatalf("pass emitted %v, want no event for a dropped placement", events)
	}
}

// assertPlacementEvents pins one pass's announcements against the placed tiles.
func assertPlacementEvents(t *testing.T, events []kernel.Event, want []world.Tile) {
	t.Helper()

	if len(events) != len(want) {
		t.Fatalf("pass emitted %d events %v, want %d KindMonsterPlaced", len(events), events, len(want))
	}

	for i, event := range events {
		assertPlacementEvent(t, event, i, want[i])
	}
}

// assertPlacementEvent pins one KindMonsterPlaced event: its id, its type index
// and the tile word it packs.
func assertPlacementEvent(t *testing.T, event kernel.Event, id int, placed world.Tile) {
	t.Helper()

	if event.Kind != kernel.KindMonsterPlaced {
		t.Fatalf("event %d = %q, want %q", id, event.Kind, kernel.KindMonsterPlaced)
	}

	if event.A != int32(id) || event.B != 0 {
		t.Fatalf("event %d payload (id,type) = (%d,%d), want (%d,0)", id, event.A, event.B, id)
	}

	if got, want := event.C, int32(placed.Y*world.SizeX+placed.X); got != want {
		t.Fatalf("event %d tile word = %d, want the packed %v (%d)", id, got, placed, want)
	}
}

// assertPlacedOn pins one placed monster's grid occupancy and liveness.
func assertPlacedOn(t *testing.T, sim *placementSim, id int, placed world.Tile) {
	t.Helper()

	occupant, ok := sim.state.Grid().MonsterIDAt(placed)
	if !ok || occupant != id {
		t.Fatalf("grid tile %v holds (%d,%t), want monster %d", placed, occupant, ok, id)
	}

	if !sim.reg.Alive(id) {
		t.Fatalf("monster %d is not alive after the placement", id)
	}
}

// assertSameMonster pins that two sims drew the same monster state for one id.
func assertSameMonster(t *testing.T, first, second *placementSim, id int) {
	t.Helper()

	one, oneOK := first.reg.At(id)
	two, twoOK := second.reg.At(id)

	if !oneOK || !twoOK {
		t.Fatalf("monster %d addressable = (%t,%t), want (true,true)", id, oneOK, twoOK)
	}

	if one.HitPoints != two.HitPoints || one.Direction != two.Direction {
		t.Fatalf("monster %d = (hp %d, dir %d) then (hp %d, dir %d), want equal",
			id, one.HitPoints, one.Direction, two.HitPoints, two.Direction)
	}
}

// newPlacementSim builds the wiring the production lane uses.
func newPlacementSim(t *testing.T, seed uint32) *placementSim {
	t.Helper()

	state := openState(t)
	reg := gamemonsters.NewRegistry(monsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	gate := world.NewGate(state, 0)
	gate.SetPlacementView(reg)
	k := kernel.New(gate, kernel.NewStreams(seed, gamemonsters.StreamPlacement))
	gamemonsters.RegisterPlacement(k, reg, gamemonsters.StreamPlacement)

	return &placementSim{state: state, reg: reg, kernel: k}
}

// placePackOn scatters and settles the three-monster pack on one sim.
func placePackOn(t *testing.T, sim *placementSim) {
	t.Helper()

	request := monsterspawn.GroupRequest{Num: 3, Active: 0, Total: 200, Base: monsters.PlacementStats(fallenOne())}
	monsters.PlacePack(sim.state, zeroRnd, 0, request, sim.kernel.Submit)
	sim.kernel.Pass(1)
}

// zeroRnd is the constant random source: every GenerateRnd answers 0. With it
// the landed pure PlaceGroup anchors at the band origin (16,16) and walks the
// vanilla diagonal step, so the pack lands on (16,16), (17,17), (18,18) in
// placement order — a hand-derivable tape.
func zeroRnd(int) int { return 0 }
