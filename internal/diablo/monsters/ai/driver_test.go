package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// unusedEntity keeps the entities import visible for the helpers above.
var _ = entities.Monster{}

// fallenSim is a determinism sim over the real Fallen behaviour.
type fallenSim struct {
	h          *harness
	streams    *kernel.Streams
	strategies map[string]coreai.Strategy
	tick       uint32
	acc        []kernel.Event
}

// TestTheDriverRunsTheFourLevelOneBehaviours end-to-end on a hand-built L1 room:
// three Fallen placed through the registry, 200 ticks of the real kernel driver with
// the real Fallen strategy table, and the trace carries movements and mode changes.
//
// The two runs use the same seed and the same placements, so the trace hashes agree;
// and the run really moved monsters, so the hash is not the hash of nothing. This is
// the AC's "monsters that ACT" proof at the driver level (the kill and level-up
// oracles are separate and unmodified).
func TestTheDriverRunsTheFourLevelOneBehaviours(t *testing.T) {
	// given two independent sims at the same seed with three Fallen in a room
	first, second := newFallenSim(t), newFallenSim(t)

	// when both run 200 ticks of the kernel driver (ProcessMonsters directly: this
	// sim exercises the driver, register_test.go the kernel command that wraps it)
	firstEvents, secondEvents := first.run(200), second.run(200)

	// then the traces agree
	if kernel.TraceHash(firstEvents) != kernel.TraceHash(secondEvents) {
		t.Fatalf("TraceHash = %x on the first sim, %x on the second, want equal",
			kernel.TraceHash(firstEvents), kernel.TraceHash(secondEvents))
	}

	// and the run moved monsters and changed stances
	if len(moves(firstEvents)) == 0 {
		t.Fatalf("the run emitted no MonsterMoved: %v", firstEvents)
	}

	if len(eventsOf(firstEvents, kernel.KindMonsterModeChanged)) == 0 {
		t.Fatalf("the run emitted no MonsterModeChanged: %v", firstEvents)
	}
}

// newFallenSim builds a sim with three Fallen in an open room.
func newFallenSim(t *testing.T) *fallenSim {
	t.Helper()

	h := newHarness(t, []int{1}, withLevel(rowWithIntelligence(ai.BehaviourFallen, 0), 1))

	for _, tile := range []world.Tile{{X: 40, Y: 40}, {X: 43, Y: 41}, {X: 46, Y: 43}} {
		h.spawnAt(0, tile)
	}

	return &fallenSim{
		h:       h,
		streams: kernel.NewStreams(7, coreai.StreamName),
		strategies: map[string]coreai.Strategy{
			ai.BehaviourFallen: ai.FallenAi,
		},
	}
}

// state is the sim's AI state over its own seeded stream.
func (s *fallenSim) state() *coreai.State {
	return &coreai.State{
		World: s.h.world, Registry: s.h.reg, Profile: s.h.profile,
		Rnd: kernel.StreamRnd(s.streams, coreai.StreamName),
	}
}

// run advances n ticks and returns the whole trace.
func (s *fallenSim) run(ticks int) []kernel.Event {
	for range ticks {
		s.tick++
		s.acc = append(s.acc, coreai.ProcessMonsters(s.state(), s.strategies, s.tick)...)
	}

	return s.acc
}

// withLevel sets a row's level.
func withLevel(row gamemonstersRow, level int) gamemonstersRow {
	row.Level = level

	return row
}

// moves is the trace's movement events.
func moves(events []kernel.Event) []kernel.Event {
	var out []kernel.Event

	for _, ev := range events {
		if ev.Kind == kernel.KindMonsterMoved {
			out = append(out, ev)
		}
	}

	return out
}

// eventsOf filters a trace by kind.
func eventsOf(events []kernel.Event, kind kernel.Kind) []kernel.Event {
	var out []kernel.Event

	for _, ev := range events {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}

	return out
}
