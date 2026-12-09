package main

// The production proof for the tape boot: `-headless -tape` must HYDRATE the
// session from the committed reference save, not dispatch a bare command into an
// empty handler chain. The earlier wave's log reported `hydrated=true` and a hash
// of 0xcbf29ce484222325 — FNV-1a's offset basis, i.e. the hash of ZERO events over
// 14560 passes. These pins judge the session's OBSERVABLE state after a real run.

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// The committed reference's own numbers, read off the fixtures the lane decodes —
// they are the OBSERVABLE state a real boot must reproduce, not restated facts:
//
//   - the tape of timerun demo 0, replayed here through the same reader the
//     command line uses;
//   - the census rows internal/testdata/demo/demo_0.reference_census.tsv measured
//     once from the reference archive (active_monsters 88, dropped_items 17);
//   - the census rows internal/testdata/demo/demo_0.reference_items.tsv measured
//     once from the same archive (_pGold 226, and the save's own start_level).
const (
	// tapeFixturePath is the committed tape of timerun demo 0.
	tapeFixturePath = "../../internal/testdata/demo/demo_0.dmo.hex"
	// emptyTraceHash is FNV-1a 64's offset basis, the empty session's trace hash:
	// the number a tape reports when its commands reach no handler.
	emptyTraceHash uint64 = 0xcbf29ce484222325
)

// referenceMonsterCount, referenceFloorCount, referenceHeroGold and referenceLevel
// are the reference save's own census values, typed here because this package may
// not link the test-side TSV readers (the headless binary is display-free and its
// tests keep to plain file reads). The pin one layer down —
// internal/integration's TestImportEqualsExportZeroTicks — reads the same numbers
// out of the committed TSVs at runtime; here they are the fixed expectation of a
// fixed committed fixture.
const (
	referenceMonsterCount = 88
	referenceFloorCount   = 17
	referenceHeroGold     = 226
	referenceLevel        = 1
)

// tapeBoot is one real tape run over the save boot the command line wires.
type tapeBoot struct {
	replay *game.DemoReplay
	lane   *deviceLane
	hash   uint64
}

// TestHeadlessTapeBootsFromTheReferenceSave is the end-to-end pin: after a real
// replay, the session carries the reference save's own numbers — the registry's
// 88 monsters, the floor's 17 items, the save's level and the hero's 226 gold —
// and the trace hash is a real one.
func TestHeadlessTapeBootsFromTheReferenceSave(t *testing.T) {
	// when the committed tape replays through the lane the command line wires
	boot := bootTapeLikeTheCommandLine(t)

	// then the session hydrated from the save and carries its observable state
	if !boot.replay.Stats().Hydrated {
		t.Fatal("the tape's hydrate emitted no KindSessionHydrated event")
	}

	assertTapeLoadState(t, boot)

	// and the trace is not the empty-session basis
	if boot.hash == emptyTraceHash {
		t.Fatal("the tape's trace hash is the empty-trace basis: no command reached a handler")
	}

	// and the tape's clicks are NOT vacuous: the lane's real screen-to-tile seam
	// resolves recorded presses onto tiles the hero does not stand on, so walk
	// commands reach the destination machine (review F3: the stub resolved every
	// press to the hero's own tile and armed nothing)
	if got := boot.walkCommands(); got == 0 {
		t.Fatal("the replay dispatched no walk command, want the tape's clicks armed as paths")
	}
}

// TestHeadlessTapeHydratesAtTickZero pins the ORDER on the production wiring: the
// hydrate's event is the FIRST event of the run, so the tape plays on the loaded
// session and not on an empty one that the boot then overwrote.
func TestHeadlessTapeHydratesAtTickZero(t *testing.T) {
	// when the committed tape replays through the lane the command line wires
	boot := bootTapeLikeTheCommandLine(t)

	// then the boot's command led the first pass
	commands := boot.lane.game.Kernel.TraceCommandsAt(0)
	if len(commands) == 0 || commands[0].Kind != kernel.KindHydrateSession {
		t.Fatalf("tick 0 commands = %v, want the hydrate first", commands)
	}

	// and its event is the first event of the trace, carrying the save's own
	// level, hero tile and monster count
	events := boot.lane.game.Kernel.TraceEventsAt(0)
	if len(events) == 0 || events[0].Kind != kernel.KindSessionHydrated {
		t.Fatalf("tick 0 events = %v, want KindSessionHydrated first", events)
	}

	hydrated := events[0]
	if hydrated.A != referenceLevel {
		t.Fatalf("hydrated level = %d, want %d", hydrated.A, referenceLevel)
	}

	if hydrated.C != referenceMonsterCount {
		t.Fatalf("hydrated monster count = %d, want %d", hydrated.C, referenceMonsterCount)
	}
}

// TestHeadlessTapeWithoutTheHydrateRegistrationBootsNothing is the RED-when-
// reverted half: the same lane WITHOUT the handler registration and the load
// source reproduces exactly the defect the review found — Submit accepted, no
// event, no state, and the empty-trace hash.
func TestHeadlessTapeWithoutTheHydrateRegistrationBootsNothing(t *testing.T) {
	// given the lane's save boot with the hydrate verb NOT registered
	raw, err := readTapeBytes(tapeFixturePath)
	if err != nil {
		t.Fatalf("readTapeBytes: %v", err)
	}

	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLaneFromSave(src, g)

	replay := game.NewDemoReplay(g.Kernel).WithHydrate(lane.demoHydrate())

	// when the tape replays
	hash, err := replay.ReplayUpstream(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	// then nothing booted: no flag, no monsters, no hero, and the empty basis
	if replay.Stats().Hydrated {
		t.Fatal("an unregistered hydrate reported a boot")
	}

	if got := lane.monsters.Count(); got != 0 {
		t.Fatalf("registry holds %d monsters without a hydrate, want 0", got)
	}

	if hash != emptyTraceHash {
		t.Fatalf("trace hash = %#x, want the empty basis %#x", hash, emptyTraceHash)
	}
}

// walkCommands counts the walk commands the replay dispatched over every pass.
func (b tapeBoot) walkCommands() int {
	total := 0

	for tick := range uint32(b.replay.Stats().Ticks) {
		for _, command := range b.lane.game.Kernel.TraceCommandsAt(tick) {
			if command.Kind == kernel.KindMouseWalk || command.Kind == kernel.KindMouseAttack {
				total++
			}
		}
	}

	return total
}

// assertTapeLoadState pins the session's OBSERVABLE state after the run: the
// hydrated monster set, floor, level and hero — never the Submit that queued the
// command.
func assertTapeLoadState(t *testing.T, boot tapeBoot) {
	t.Helper()

	if got := boot.lane.monsters.Count(); got != referenceMonsterCount {
		t.Fatalf("registry holds %d monsters after the tape, want the save's %d", got, referenceMonsterCount)
	}

	if got := boot.lane.floor.Count(); got != referenceFloorCount {
		t.Fatalf("floor holds %d items after the tape, want the save's %d", got, referenceFloorCount)
	}

	level, _, ok := boot.lane.state.Level()
	if !ok || level != referenceLevel {
		t.Fatalf("session level = %d (loaded %v), want the save's %d", level, ok, referenceLevel)
	}

	if boot.lane.hero == nil {
		t.Fatal("the lane holds no hero after the tape")
	}

	if got := boot.lane.hero.Gold; got != referenceHeroGold {
		t.Fatalf("hero gold = %d, want the save's %d", got, referenceHeroGold)
	}
}

// bootTapeLikeTheCommandLine builds the lane exactly as runHeadlessTape does and
// replays the committed tape through it.
func bootTapeLikeTheCommandLine(t *testing.T) tapeBoot {
	t.Helper()

	raw, err := readTapeBytes(tapeFixturePath)
	if err != nil {
		t.Fatalf("readTapeBytes: %v", err)
	}

	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLaneFromSave(src, g)

	if err := lane.registerHydrateFromReference(); err != nil {
		t.Fatalf("registerHydrateFromReference: %v", err)
	}

	// the command line's own wiring: the per-tick verbs (the hero's pass, the
	// monsters' AI pass and the reveal pass) and the click router that resolves a
	// recorded press through the lane's real screen-to-tile seam (review F3 — a
	// boot without them would not exercise the lane the binary runs).
	replay := game.NewDemoReplay(g.Kernel).
		WithHydrate(lane.demoHydrate()).
		WithPerTickVerbs(lane.perTickVerbs).
		WithClickRouter(lane.clickRouter())

	hash, err := replay.ReplayUpstream(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	return tapeBoot{replay: replay, lane: lane, hash: hash}
}
