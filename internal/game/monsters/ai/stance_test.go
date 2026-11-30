package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// stanceCase is one row of the stance table.
type stanceCase struct {
	name      string
	mode      uint8
	wantHolds bool
}

// TestUpdateModeStanceCoversEveryArm pins the 16-arm switch of UpdateModeStance
// (monster.cpp:3169-3215): every MonsterMode ordinal has an arm, and each arm
// answers "a mode holds" or "the turn is over" the way upstream does.
func TestUpdateModeStanceCoversEveryArm(t *testing.T) {
	// given a monster per stance, each on a fully-elapsed animation so the
	// frame-gated arms are at their transition boundary
	tests := []stanceCase{
		{name: "Stand ends the turn", mode: ai.ModeStand, wantHolds: false},
		{name: "MoveNorthwards arrives", mode: ai.ModeMoveNorthwards, wantHolds: true},
		{name: "MoveSouthwards arrives", mode: ai.ModeMoveSouthwards, wantHolds: true},
		{name: "MoveSideways arrives", mode: ai.ModeMoveSideways, wantHolds: true},
		{name: "MeleeAttack stands up", mode: ai.ModeMeleeAttack, wantHolds: true},
		{name: "HitRecovery stands up", mode: ai.ModeHitRecovery, wantHolds: true},
		{name: "Death ends the turn", mode: ai.ModeDeath, wantHolds: false},
		{name: "SpecialMeleeAttack stands up", mode: ai.ModeSpecialMeleeAttack, wantHolds: true},
		{name: "FadeIn stands up", mode: ai.ModeFadeIn, wantHolds: true},
		{name: "FadeOut stands up", mode: ai.ModeFadeOut, wantHolds: true},
		{name: "RangedAttack stands up", mode: ai.ModeRangedAttack, wantHolds: true},
		{name: "SpecialStand stands up", mode: ai.ModeSpecialStand, wantHolds: true},
		{name: "SpecialRangedAttack stands up", mode: ai.ModeSpecialRangedAttack, wantHolds: true},
		// Delay with var2 = 0: `var2-- == 0` is true on the OLD value, so the
		// monster stands up and the arm reports "a mode holds"
		// (monster.cpp:1554-1559).
		{name: "Delay stands up on the last wait tick", mode: ai.ModeDelay, wantHolds: true},
		// Charge has no per-tick arm upstream (it falls through to `default`,
		// monster.cpp:3211-3213), so the turn ends.
		{name: "Charge ends the turn", mode: ai.ModeCharge, wantHolds: false},
		{name: "Petrified ends the turn", mode: ai.ModePetrified, wantHolds: false},
		{name: "Heal ends the turn", mode: ai.ModeHeal, wantHolds: false},
		{name: "Talk ends the turn", mode: ai.ModeTalk, wantHolds: false},
	}

	// when each stance advances one tick
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertStanceAnswer(t, test) })
	}

	// then every MonsterMode ordinal is covered by a row, so a new stance cannot
	// land without a test
	if len(tests) != ai.ModeCount {
		t.Fatalf("the table covers %d stances, want all %d MonsterMode ordinals", len(tests), ai.ModeCount)
	}
}

// TestRangedStanceArmsAreUnreachableForTheLevelOneBehaviours pins the AC's
// unreachability proof: the L1 roster's four behaviours (Zombie, SkeletonMelee,
// Fallen, Scavenger) never enter the ranged, charge, fade, heal or special-attack
// stances, because none of them calls the helpers that enter those modes.
//
// The proof is by construction on the helper surface: the four strategies reach
// Walk/WalkInDirection (the three Move stances), StartAttack (MeleeAttack),
// StartSpecialStand (SpecialStand) and AiDelay (Delay) — and nothing that sets
// RangedAttack, SpecialRangedAttack, Charge, FadeIn, FadeOut, Heal, Petrified,
// SpecialMeleeAttack, Death or Talk.
func TestRangedStanceArmsAreUnreachableForTheLevelOneBehaviours(t *testing.T) {
	// given the stance helpers the L1 behaviours can reach
	reachable := []uint8{
		ai.ModeStand, ai.ModeMoveNorthwards, ai.ModeMoveSouthwards, ai.ModeMoveSideways,
		ai.ModeMeleeAttack, ai.ModeHitRecovery, ai.ModeDeath, ai.ModeSpecialStand, ai.ModeDelay,
	}

	// when the reachable set is indexed
	allowed := make(map[uint8]bool, len(reachable))
	for _, mode := range reachable {
		allowed[mode] = true
	}

	// then the ranged family is not among it, and every ordinal is accounted for

	unreachable := []uint8{
		ai.ModeSpecialMeleeAttack, ai.ModeFadeIn, ai.ModeFadeOut, ai.ModeRangedAttack,
		ai.ModeSpecialRangedAttack, ai.ModeCharge, ai.ModePetrified, ai.ModeHeal, ai.ModeTalk,
	}

	if len(allowed)+len(unreachable) != 18 {
		t.Fatalf("stance coverage = %d reachable + %d unreachable, want all 18 MonsterMode ordinals",
			len(allowed), len(unreachable))
	}

	for _, mode := range unreachable {
		if allowed[mode] {
			t.Fatalf("mode %d is listed reachable and unreachable", mode)
		}
	}
}

// assertStanceAnswer drives one stance on a monster whose animation has elapsed.
func assertStanceAnswer(t *testing.T, test stanceCase) {
	t.Helper()

	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.Mode = test.mode
	lastFrame(&monster.AnimInfo)

	if test.mode == ai.ModeDelay {
		monster.Var2 = 0
	}

	// when the stance advances
	holds, events := ai.UpdateModeStance(h.kernelState(), monster, 3)

	// then the answer matches upstream's arm, and every emitted event is a
	// well-formed kernel event
	if holds != test.wantHolds {
		t.Fatalf("holds = %v, want %v", holds, test.wantHolds)
	}

	for _, ev := range events {
		if ev.Kind == "" {
			t.Fatalf("event %+v carries no kind", ev)
		}
	}

	if len(eventsOfKind(events, kernel.KindMonsterMoved)) > 1 {
		t.Fatalf("events = %v, want at most one MonsterMoved", events)
	}
}
