package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	// laneTicks is how many passes the kernel test drives: a walk is four frames at
	// rate 1, so forty passes must carry several arrivals.
	laneTicks = 40
	// laneSeed is the kernel seed the binding test draws from.
	laneSeed = 7
)

// TestRegisterBindsTheRollStreamAndActsInsideTheKernelPass pins the production
// binding of the AI driver. ai.Register is the only path the boot uses
// (device_lane.go), and its handler is handed the kernel's OWN streams — so it must
// bind the state's roll source from the "monsters" stream itself. A state handed
// over with a nil Rnd is what the boot builds, and a nil source is a nil-func call
// the moment a monster with a strategy draws.
//
// The pass is the kernel's: KindProcessMonsters goes through Register/Submit/Pass, so
// the events are the trace's like any other handler's.
func TestRegisterBindsTheRollStreamAndActsInsideTheKernelPass(t *testing.T) {
	// given a registry with one placed monster, and a state with NO roll source
	h := newHarness(t)
	h.spawnWith(world.Tile{X: 30, Y: 30}, func(int) int { return 0 })

	// the walking strategy is the harness type's only behaviour, so the dispatch
	// table has one row
	strategies := map[string]ai.Strategy{"Test": walkEveryStand}
	state := &ai.State{World: h.world, Registry: h.reg, Profile: h.profile}

	k := kernel.New(nil, kernel.NewStreams(laneSeed, kernel.VanillaStream))
	ai.Register(k, state, strategies)

	// when the kernel runs the AI command for forty ticks
	for tick := range uint32(laneTicks) {
		k.Submit(kernel.Command{Kind: kernel.KindProcessMonsters})
		k.Pass(tick)
	}

	// then the handler bound the state's roll source from the kernel's stream
	if state.Rnd == nil {
		t.Fatal("state.Rnd is nil after the pass: ai.Register did not bind the stream")
	}

	// and the pass really acted: the trace carries stance changes and arrivals
	trace := k.Trace()
	if len(eventsOfKind(trace, kernel.KindMonsterModeChanged)) == 0 {
		t.Fatalf("the trace carries no KindMonsterModeChanged: %v", trace)
	}

	if len(eventsOfKind(trace, kernel.KindMonsterMoved)) == 0 {
		t.Fatalf("the trace carries no KindMonsterMoved over %d ticks: %v", laneTicks, trace)
	}
}

// walkEveryStand is the harness type's behaviour: one random walk per standing tick.
func walkEveryStand(s *ai.State, monster *entities.Monster) {
	if monster.Mode != ai.ModeStand {
		return
	}

	ai.RandomWalk(s, monster, int8(monster.Direction))
}
