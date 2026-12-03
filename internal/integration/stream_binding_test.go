// The consumer-binding pin (review finding F4): the kernel's tests prove the
// vanilla stream's law and the kill coupling, but they hand the stream NAME to the
// kernel themselves, and the session tests run a scripted roll source. Nothing
// pinned that the PRODUCTION consumers — placement, combat, loot and the AI driver
// — are the ones wired to that one stream, so a later edit could re-point a
// consumer constant at a named side stream and every kernel test would stay green.
package integration_test

import (
	"testing"

	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
)

// laneBindingSeed is the book seed the AI binding sub-test reads: the same 2588 the
// kernel goldens use, so its vanilla fold is already hand-derived there (first word
// 2901319629 = int32 -1393647667, magnitude 1393647667 >> 16 = 21265, 21265 % 100
// = 65).
const laneBindingSeed = uint32(2588)

// TestEveryProductionConsumerBindsTheVanillaStream pins the four consumer wirings
// the RNG decision is about: the three exported stream constants, and the AI
// driver's own binding, all resolve to kernel.VanillaStream — the ONE generator
// upstream's global LCG (random.cpp:17) gives every consumer.
func TestEveryProductionConsumerBindsTheVanillaStream(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream string
	}{
		{name: "placement", stream: gamemonsters.StreamPlacement},
		{name: "combat", stream: gamemonsters.StreamCombat},
		{name: "loot", stream: gameitems.StreamLoot},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// given the production constant this consumer is wired to
			stream := tc.stream

			// when it is compared with the kernel's one stream name
			isVanilla := stream == kernel.VanillaStream

			// then the consumer reads that one global LCG, not a side name
			if !isVanilla {
				t.Fatalf("%s stream = %q, want %q: the consumer must read the one global LCG",
					tc.name, stream, kernel.VanillaStream)
			}
		})
	}

	t.Run("ai driver", func(t *testing.T) {
		assertTheAIDriverBindsVanilla(t)
	})
}

// assertTheAIDriverBindsVanilla pins the fourth wiring: ai.Register installs the
// state's roll source from the kernel's VANILLA stream, not from a declared side
// stream the book also serves.
func assertTheAIDriverBindsVanilla(t *testing.T) {
	t.Helper()

	// given a kernel book that also declares a side stream nobody draws from, and
	// the AI state the boot builds: no roll source of its own
	book := kernel.NewStreams(laneBindingSeed, "movement")
	state := &ai.State{Registry: gamemonsters.NewRegistry(nil, nil, gamemonsters.Options{})}

	k := kernel.New(nil, book)
	ai.Register(k, state, map[string]ai.Strategy{})

	// when one pass runs the AI handler over an empty monster set, so the book is
	// still at its seed
	k.Submit(kernel.Command{Kind: kernel.KindProcessMonsters})
	k.Pass(1)

	// then the bound source is the vanilla stream's own fold ...
	got := state.Rnd(100)
	if got != 65 {
		t.Fatalf("the AI's first roll = %d, want the vanilla fold of seed %d = 65", got, laneBindingSeed)
	}

	// ... and not the declared side stream's, whose first fold is another value: the
	// two numbers differ, so this probe really tells the bindings apart
	if sideRoll := kernel.StreamRnd(book, "movement")(100); sideRoll == got {
		t.Fatalf("the side stream's first roll also = %d: this probe cannot tell the bindings apart", sideRoll)
	}
}
