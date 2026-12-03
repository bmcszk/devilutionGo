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

// TestDemoReplayHydratesBeforeTheFirstInput pins the boot order: the hydrate
// command's pass comes BEFORE the tape's first recorded command, not after.
func TestDemoReplayHydratesBeforeTheFirstInput(t *testing.T) {
	// given a replay wired to a hydrate source
	spy := &hydrateSpy{command: kernel.Command{Kind: kernel.KindHydrateSession}}
	k := kernel.New(nil, nil)
	replay := game.NewDemoReplay(k).WithHydrate(spy)

	// when the committed tape replays
	if _, err := replay.ReplayUpstream(bytes.NewReader(readDemoTape(t))); err != nil {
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

	// and the FIRST pass of the trace dispatched it — nothing preceded the boot
	first := k.TraceCommandsAt(0)
	if len(first) == 0 || first[0].Kind != kernel.KindHydrateSession {
		t.Fatalf("tick 0 dispatched %v, want the hydrate command first", commandKinds(first))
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
	replay := game.NewDemoReplay(kernel.New(nil, nil)).WithHydrate(spy)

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

// commandKinds names a command slice for a failure message.
func commandKinds(commands []kernel.Command) []kernel.Kind {
	kinds := make([]kernel.Kind, 0, len(commands))

	for _, command := range commands {
		kinds = append(kinds, command.Kind)
	}

	return kinds
}
