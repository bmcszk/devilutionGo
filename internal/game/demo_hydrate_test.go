package game_test

// Slice 1d's pins: the demo replay boots FROM the save. Upstream sets
// gbLoadGame = true and calls StartGame, so the hero at tick 0 is the reference
// save's and not a fresh raise (timedemo_test.cpp:69-76 -> diablo.cpp:2712-2715).
// The Go replay had no such boot: it replayed a tape into an empty kernel.

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// emptyTraceHash is FNV-1a 64's offset basis: the hash of a trace with no event.
// It is the value an empty session's tape reports, which is why the boot has to be
// judged by the event and not by this number.
const emptyTraceHash uint64 = 0xcbf29ce484222325

// hydrateSpy is the HydrateSource a test scripts: one command, plus a count of
// how often it was asked.
type hydrateSpy struct {
	command kernel.Command
	asked   int
}

// HydrateCommand implements game.HydrateSource.
func (s *hydrateSpy) HydrateCommand() (kernel.Command, bool) {
	s.asked++

	return s.command, true
}

// TestDemoReplayHydratesBeforeTheFirstInput pins the boot order AND the observable
// boot: the hydrate's pass comes before the tape's first recorded command, it
// emits KindSessionHydrated at tick 0, and the trace is not the empty-session
// hash.
func TestDemoReplayHydratesBeforeTheFirstInput(t *testing.T) {
	// given a replay whose kernel carries the hydrate handler
	spy := &hydrateSpy{command: kernel.Command{Kind: kernel.KindHydrateSession}}
	k := kernel.New(nil, nil)
	registerAnnouncingHydrate(k)
	replay := game.NewDemoReplay(k).WithHydrate(spy)

	// when the committed tape replays
	hash, err := replay.ReplayUpstream(bytes.NewReader(readDemoTape(t)))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	// then the accounting says the boot happened
	if !replay.Stats().Hydrated {
		t.Fatal("the replay did not record a hydrate boot")
	}

	// and the hydrate was asked exactly once, however long the tape is
	if spy.asked != 1 {
		t.Fatalf("hydrate source asked %d times, want 1", spy.asked)
	}

	// and the boot led the tape at tick 0, on a trace that is not empty
	assertHydrateLedTickZero(t, k)
	assertRealTraceHash(t, hash)
}

// TestDemoReplayWithoutAHydrateHandlerBootsNothing pins the trap this adapter now
// refuses to fall into: a command accepted by a kernel with NO registered handler
// dispatches into an empty chain, so the boot is judged by the EVENT it emitted,
// never by the Submit that accepted it.
func TestDemoReplayWithoutAHydrateHandlerBootsNothing(t *testing.T) {
	// given a replay over a kernel with no hydrate handler
	spy := &hydrateSpy{command: kernel.Command{Kind: kernel.KindHydrateSession}}
	replay := game.NewDemoReplay(kernel.New(nil, nil)).WithHydrate(spy)

	// when the committed tape replays
	hash, err := replay.ReplayUpstream(bytes.NewReader(readDemoTape(t)))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	// then the command was submitted and nothing claims it booted
	if spy.asked != 1 {
		t.Fatalf("hydrate source asked %d times, want 1", spy.asked)
	}

	if replay.Stats().Hydrated {
		t.Fatal("a handler-less kernel reported a hydrate boot")
	}

	// and the trace is exactly the empty-trace basis
	if hash != emptyTraceHash {
		t.Fatalf("handler-less trace hash = %#x, want the empty basis %#x", hash, emptyTraceHash)
	}
}

// TestDemoReplayWithoutHydrateBootsAsBefore pins the untouched path: a replay
// with no source submits no hydrate and records none.
func TestDemoReplayWithoutHydrateBootsAsBefore(t *testing.T) {
	// given a replay with no hydrate source
	replay := game.NewDemoReplay(kernel.New(nil, nil))

	// when the committed tape replays
	if _, err := replay.ReplayUpstream(bytes.NewReader(readDemoTape(t))); err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	// then nothing claims a boot
	if replay.Stats().Hydrated {
		t.Fatal("a replay with no source reported a hydrate boot")
	}
}

// TestDemoReplayHydrateIsOnce pins the one-shot contract: two replays on the
// same adapter boot once, so the second does not re-write the session the first
// one's tape already played on.
func TestDemoReplayHydrateIsOnce(t *testing.T) {
	// given one adapter and one source
	spy := &hydrateSpy{command: kernel.Command{Kind: kernel.KindHydrateSession}}
	k := kernel.New(nil, nil)
	registerAnnouncingHydrate(k)
	replay := game.NewDemoReplay(k).WithHydrate(spy)

	// when the same tape replays twice
	raw := readDemoTape(t)

	for range 2 {
		if _, err := replay.ReplayUpstream(bytes.NewReader(raw)); err != nil {
			t.Fatalf("ReplayUpstream: %v", err)
		}
	}

	// then the source was asked once
	if spy.asked != 1 {
		t.Fatalf("hydrate source asked %d times over two replays, want 1", spy.asked)
	}
}

// TestDemoReplayHydrateGateAcceptsTheSaveBoot pins the other end of the two-boot
// law on the demo path: the lane's save boot raises NO hero, so the hydrate gate
// rule lets the tape's boot through.
func TestDemoReplayHydrateGateAcceptsTheSaveBoot(t *testing.T) {
	// given a session the save boot leaves with no hero
	state := world.NewState()

	// and the gate the lane wires over it
	gate := world.NewSessionGate(state, state, 0)
	gate.SetHydrateView(state)

	// when the demo boot's hydrate command is judged
	rule := gate.Reject(kernel.Command{Kind: kernel.KindHydrateSession})

	// then it is accepted: nothing has booted yet
	if rule != world.RuleAccepted {
		t.Fatalf("the save boot's hydrate judged %q, want accepted", rule)
	}
}

// assertHydrateLedTickZero pins the boot's position in the trace: the hydrate's
// command opened the first pass and its event opened the trace.
func assertHydrateLedTickZero(t *testing.T, k *kernel.Kernel) {
	t.Helper()

	first := k.TraceCommandsAt(0)
	if len(first) == 0 || first[0].Kind != kernel.KindHydrateSession {
		t.Fatalf("tick 0 dispatched %v, want the hydrate command first", commandKinds(first))
	}

	events := k.TraceEventsAt(0)
	if len(events) == 0 || events[0].Kind != kernel.KindSessionHydrated {
		t.Fatalf("tick 0 emitted %d events, want KindSessionHydrated first", len(events))
	}
}

// assertRealTraceHash refuses FNV-1a's offset basis: it is the hash of a trace
// with no event, i.e. the signature of a tape whose commands reached no handler.
func assertRealTraceHash(t *testing.T, hash uint64) {
	t.Helper()

	if hash == emptyTraceHash {
		t.Fatal("the replay's trace hash is the empty-trace basis: the pass emitted no event")
	}
}

// commandKinds names a command slice for a failure message.
func commandKinds(commands []kernel.Command) []kernel.Kind {
	kinds := make([]kernel.Kind, 0, len(commands))

	for _, command := range commands {
		kinds = append(kinds, command.Kind)
	}

	return kinds
}

// registerAnnouncingHydrate registers the hydrate handler a REAL session boots
// with: one command in, one KindSessionHydrated event out (ADR-018 law 2). The
// production handler is session.RegisterHydrate; this stand-in exists because the
// adapter's contract is the EVENT, not the handler's identity.
func registerAnnouncingHydrate(k *kernel.Kernel) {
	k.Register(kernel.KindHydrateSession, func(kernel.Command, *kernel.Streams) []kernel.Event {
		return []kernel.Event{{Kind: kernel.KindSessionHydrated, A: 1, B: 49*112 + 63, C: 88}}
	})
}
