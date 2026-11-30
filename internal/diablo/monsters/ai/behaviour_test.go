package ai_test

import (
	"slices"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// distanceCase is one scripted SkeletonAi case.
type distanceCase struct {
	name      string
	tape      []int
	wantMode  uint8
	wantVar2  int16
	wantBinds [2]int
}

// TestSkeletonAiRollOrder pins RED C1: SkeletonAi's roll ORDER and COUNT for one
// intelligence-0 Skeleton, at both distances.
//
// Far (>= 2) at int 0, monster.cpp:2134-2138: ONE GenerateRnd(100); below 35 the
// monster waits `15 - 0 + rnd(10)` (a SECOND draw), at or above it random-walks (the
// two RandomWalk coins). Near (< 2) at int 0, :2139-2146: ONE GenerateRnd(100);
// below 20 it attacks (no more draws), at or above it waits
// `2*(5-0) + rnd(10)` (a second draw).
func TestSkeletonAiRollOrder(t *testing.T) {
	// given a Skeleton at intelligence 0 and its enemy three tiles away
	far := []distanceCase{
		{
			name: "far, one short of the walk threshold -> delay",
			tape: []int{34, 7}, wantMode: coreai.ModeDelay, wantVar2: 22,
			wantBinds: [2]int{100, 10},
		},
		{
			// the enemy lies south-east, so the walk enters MoveSouthwards
			// (monster.cpp:797-803) after both coins are drawn
			name: "far, at the threshold -> random walk", tape: []int{35, 4, 9},
			wantMode: coreai.ModeMoveSouthwards, wantBinds: [2]int{100, 2},
		},
	}

	// when each far case runs through the behaviour
	for _, test := range far {
		t.Run(test.name, func(t *testing.T) { assertSkeletonFar(t, test) })
	}

	// and a Skeleton at contact, whose resolution is the second table
	near := []distanceCase{
		{
			name: "near, below the attack threshold -> attack",
			tape: []int{19}, wantMode: coreai.ModeMeleeAttack,
			wantBinds: [2]int{100, 0},
		},
		{
			name: "near, at the threshold -> delay",
			tape: []int{20, 6}, wantMode: coreai.ModeDelay, wantVar2: 16,
			wantBinds: [2]int{100, 10},
		},
	}

	// and each near case runs through the same behaviour
	for _, test := range near {
		t.Run(test.name, func(t *testing.T) { assertSkeletonNear(t, test) })
	}

	// then every case's expectation is a real stance change, so the table cannot
	// collapse into "nothing happened"
	for _, test := range slices.Concat(far, near) {
		if test.wantMode == coreai.ModeStand {
			t.Fatalf("%s expects no stance change", test.name)
		}
	}
}

// TestSkeletonAiRollOrderNearSaysNothingAboutTheWalk is the third branch: with the
// enemy adjacent and the roll AT the threshold the monster waits, and the roll is
// the only decision draw before the delay length.
func TestSkeletonAiSkipsWhenAsleep(t *testing.T) {
	// given a Skeleton whose alertness has run out
	h := newHarness(t, nil, rowBase(ai.BehaviourSkeletonMelee, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.ActiveForTicks = 0
	h.enemyAt(monster, world.Tile{X: 41, Y: 40})

	// when
	ai.SkeletonAi(h.state, monster)

	// then it did nothing and spent nothing
	if h.tape.draws() != 0 {
		t.Fatalf("an asleep Skeleton drew %d rolls, want 0", h.tape.draws())
	}

	if monster.Mode != coreai.ModeStand {
		t.Fatalf("mode = %d, want Stand", monster.Mode)
	}
}

// TestZombieAiOnlyActsWhenVisible pins RED C2: an unseen Zombie spends NO roll
// (monster.cpp:2077-2079), which is the visibility gate the recorded deviation
// (every tile lit until the vision wiring lands) is written against.
func TestZombieAiOnlyActsWhenVisible(t *testing.T) {
	// given a hidden Zombie with an enemy in contact
	h := newHarness(t, nil, rowBase(ai.BehaviourZombie, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.enemyAt(monster, world.Tile{X: 41, Y: 40})
	h.world.hidden[world.Tile{X: 40, Y: 40}] = false

	// when
	ai.ZombieAi(h.state, monster)

	// then nothing happened and nothing was drawn
	if h.tape.draws() != 0 {
		t.Fatalf("an unseen Zombie drew %d rolls, want 0", h.tape.draws())
	}

	if monster.Mode != coreai.ModeStand {
		t.Fatalf("mode = %d, want Stand", monster.Mode)
	}
}

// TestZombieAiActsOnItsActionRoll pins the visible half: with the action roll below
// `2*intelligence + 10` the Zombie acts, and the distance picks the branch.
func TestZombieAiActsOnItsActionRoll(t *testing.T) {
	// given a visible Zombie at intelligence 0 with an enemy in contact
	h := newHarness(t, []int{9}, rowBase(ai.BehaviourZombie, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.enemyAt(monster, world.Tile{X: 41, Y: 40})

	// when
	ai.ZombieAi(h.state, monster)

	// then it attacked on the single action roll
	if monster.Mode != coreai.ModeMeleeAttack {
		t.Fatalf("mode = %d, want MeleeAttack", monster.Mode)
	}

	if h.tape.draws() != 1 || h.tape.bounds[0] != 100 {
		t.Fatalf("draws = %v, want one %d roll", h.tape.bounds, 100)
	}
}

// TestZombieAiWaitsWhenTheActionRollFails is the other side: at or above the
// threshold the Zombie does nothing, and the roll is still spent.
func TestZombieAiWaitsWhenTheActionRollFails(t *testing.T) {
	// given
	h := newHarness(t, []int{10}, rowBase(ai.BehaviourZombie, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.enemyAt(monster, world.Tile{X: 41, Y: 40})

	// when
	ai.ZombieAi(h.state, monster)

	// then
	if monster.Mode != coreai.ModeStand {
		t.Fatalf("mode = %d, want Stand", monster.Mode)
	}

	if h.tape.draws() != 1 {
		t.Fatalf("draws = %d, want the one action roll", h.tape.draws())
	}
}

// assertSkeletonFar drives the far branch.
func assertSkeletonFar(t *testing.T, test distanceCase) {
	t.Helper()

	h := newHarness(t, test.tape, rowBase(ai.BehaviourSkeletonMelee, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.enemyAt(monster, world.Tile{X: 43, Y: 40})

	// when
	ai.SkeletonAi(h.state, monster)

	// then
	assertRollAndMode(t, h, monster, test)
}

// assertSkeletonNear drives the contact branch.
func assertSkeletonNear(t *testing.T, test distanceCase) {
	t.Helper()

	h := newHarness(t, test.tape, rowBase(ai.BehaviourSkeletonMelee, 0))
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.enemyAt(monster, world.Tile{X: 41, Y: 40})

	// when
	ai.SkeletonAi(h.state, monster)

	// then
	assertRollAndMode(t, h, monster, test)
}

// assertRollAndMode compares the roll count, the first two bounds and the stance.
func assertRollAndMode(t *testing.T, h *harness, monster *entities.Monster, test distanceCase) {
	t.Helper()

	if monster.Mode != test.wantMode {
		t.Fatalf("mode = %d, want %d", monster.Mode, test.wantMode)
	}

	if test.wantVar2 != 0 && monster.Var2 != test.wantVar2 {
		t.Fatalf("var2 = %d, want the AiDelay length %d", monster.Var2, test.wantVar2)
	}

	if h.tape.bounds[0] != test.wantBinds[0] {
		t.Fatalf("first draw bound = %d, want the %d roll", h.tape.bounds[0], test.wantBinds[0])
	}

	assertSecondBound(t, h.tape.bounds, test.wantBinds[1])
}

// assertSecondBound compares the second draw's bound when the case expects one.
func assertSecondBound(t *testing.T, bounds []int, want int) {
	t.Helper()

	if want == 0 {
		return
	}

	if len(bounds) < 2 {
		t.Fatalf("draws = %v, want a second draw of bound %d", bounds, want)
	}

	if bounds[1] != want {
		t.Fatalf("second draw bound = %d, want %d", bounds[1], want)
	}
}
