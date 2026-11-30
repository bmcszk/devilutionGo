package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Attack verb words (command.go KindMouseAttack B): 0 is the plain id attack,
// 1 the tile attack and 2 the talk row (diablo.cpp:277-316).
const attackVerbID = 0

// combatSim is one kernel wired for the kill path: the registry, the gate, the
// attack handler and a scripted combat source.
type combatSim struct {
	state  *world.State
	reg    *gamemonsters.Registry
	hero   *entities.Player
	kernel *kernel.Kernel
	rnd    *countingRnd
	// pass is the last settled tick, so a test can submit successive attacks.
	pass uint32
}

// TestAttackMissChangesNothing pins the miss branch: a hit roll at or above the
// clamped hit percent emits nothing, changes nothing and consumes exactly the
// HIT roll (player.cpp:542-558 — the damage and critical rolls are downstream of
// the miss).
func TestAttackMissChangesNothing(t *testing.T) {
	// given a monster and a scripted roll that misses (99 >= the clamped hper)
	sim := newCombatSim(t, 99)
	id := placeFallenOne(t, sim)
	before := monsterHitPoints(t, sim, id)

	// when the attack settles
	events := attackOnce(sim, id)

	// then nothing was announced or changed, and only the hit roll was drawn
	if len(events) != 0 {
		t.Fatalf("pass emitted %v, want no event for a miss", events)
	}

	if got := monsterHitPoints(t, sim, id); got != before {
		t.Fatalf("HitPoints = %d after a miss, want the unchanged %d", got, before)
	}

	if draws := len(sim.rnd.bounds); draws != 1 {
		t.Fatalf("miss drew %d values %v, want exactly 1 (the hit roll)", draws, sim.rnd.bounds)
	}

	// and the kill mask is untouched: Monster::tag runs past the miss return
	monster, _ := sim.reg.At(id)
	if monster.WhoHit != 0 {
		t.Fatalf("WhoHit = %d after a miss, want 0: player.cpp returns before tag", monster.WhoHit)
	}

	if sim.rnd.bounds[0] != 100 {
		t.Fatalf("hit roll bound = %d, want 100 (GenerateRnd(100), player.cpp:542)", sim.rnd.bounds[0])
	}
}

// TestAttackDamageIsThePipelineWord pins that the handler feeds the landed
// 1:1 pipeline instead of a bespoke formula: hit roll 0 hits, the damage roll 2
// over 1..3 is 3 whole damage, the warrior's critical roll 50 misses (level 1),
// an unarmed warrior gets no class modifier on an Animal and the word is shifted
// to the 1/64 scale ⇒ exactly 3 << 6 = 192 raw hit points removed.
func TestAttackDamageIsThePipelineWord(t *testing.T) {
	// given a monster with room to survive one blow
	sim := newCombatSim(t, 0, 2, 50)
	id := placeFallenOne(t, sim)
	monster, _ := sim.reg.At(id)
	monster.HitPoints = 1000

	// when the attack settles
	events := attackOnce(sim, id)

	// then the pipeline's own word was subtracted and nothing died
	if got := monsterHitPoints(t, sim, id); got != 1000-192 {
		t.Fatalf("HitPoints = %d after the hit, want 1000-192 (the pipeline word 3<<6)", got)
	}

	if len(events) != 0 {
		t.Fatalf("pass emitted %v, want no event for a non-lethal hit", events)
	}

	if draws := len(sim.rnd.bounds); draws != 3 {
		t.Fatalf("hit drew %d values %v, want 3 (hit, damage, critical)", draws, sim.rnd.bounds)
	}
}

// TestLethalBlowKillsOnTheSameTick pins the kill: one pass emits exactly one
// KindMonsterDied{id, x, y}, the monster has no life left, its tile reports
// (alive=false, ok=true) so the gate's dead-target rule still sees the corpse,
// and a second attack on the same id is unaddressable.
func TestLethalBlowKillsOnTheSameTick(t *testing.T) {
	// given a one-hit-point monster and a lethal scripted roll
	sim := newCombatSim(t, 0, 2, 50)
	id := placeFallenOne(t, sim)
	tile := monsterTile(t, sim, id)

	// when the lethal blow settles
	events := attackOnce(sim, id)

	// then one pass announced the death with the monster's id and tile
	if len(events) != 1 || events[0].Kind != kernel.KindMonsterDied {
		t.Fatalf("pass emitted %v, want one %q", events, kernel.KindMonsterDied)
	}

	if events[0].A != int32(id) || events[0].B != int32(tile.X) || events[0].C != int32(tile.Y) {
		t.Fatalf("death payload = (%d,%d,%d), want (%d,%d,%d)",
			events[0].A, events[0].B, events[0].C, id, tile.X, tile.Y)
	}

	// and the monster has no life while its tile still holds the corpse
	if sim.reg.Alive(id) {
		t.Fatalf("Alive(%d) = true after the lethal blow, want false", id)
	}

	alive, occupied := sim.state.TargetAt(tile)
	if alive || !occupied {
		t.Fatalf("TargetAt(corpse) = (%t,%t), want (false,true)", alive, occupied)
	}

	// and a second attack on the dead id is unaddressable
	assertSecondAttackIsUnaddressable(t, sim, id)
}

// TestAttackOnAnUnknownIdIsUnaddressable pins the resolution guard: an id the
// registry never assigned consumes no roll and announces nothing.
func TestAttackOnAnUnknownIdIsUnaddressable(t *testing.T) {
	// given a sim with one placed monster
	sim := newCombatSim(t, 0, 2, 50)
	id := placeFallenOne(t, sim)

	// when an unassigned id is attacked
	events := attackOnce(sim, id+5)

	// then nothing happened and no roll was consumed
	if len(events) != 0 {
		t.Fatalf("attack on an unknown id emitted %v, want nothing", events)
	}

	if draws := len(sim.rnd.bounds); draws != 0 {
		t.Fatalf("attack on an unknown id drew %d values %v, want 0", draws, sim.rnd.bounds)
	}
}

// assertSecondAttackIsUnaddressable pins that a corpse consumes no roll: upstream
// returns on isPossibleToHit before GenerateRnd(100) (player.cpp:534 precedes :542).
func assertSecondAttackIsUnaddressable(t *testing.T, sim *combatSim, id int) {
	t.Helper()

	sim.rnd.bounds = nil
	if again := attackOnce(sim, id); len(again) != 0 {
		t.Fatalf("second attack emitted %v, want nothing for a dead target", again)
	}

	if draws := len(sim.rnd.bounds); draws != 0 {
		t.Fatalf("second attack drew %d values %v, want 0 (isPossibleToHit precedes the hit roll)",
			draws, sim.rnd.bounds)
	}
}

// newCombatSim builds the kill-path wiring with a scripted combat source: the
// values are answered in order, and a run out of values fails the test loudly.
func newCombatSim(t *testing.T, rolls ...int) *combatSim {
	t.Helper()

	state := openState(t)
	reg := gamemonsters.NewRegistry(monsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	state.SetMonsterView(reg)

	rnd := &countingRnd{values: rolls}
	gate := world.NewGate(state, 0)
	gate.SetPlacementView(reg)
	k := kernel.New(gate, kernel.NewStreams(5, gamemonsters.StreamCombat))

	hero := warriorHero()
	gamemonsters.RegisterAttack(k, reg, hero, gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
		Rnd:    func(*kernel.Streams) kernel.Rnd { return rnd.rnd() },
	})

	return &combatSim{state: state, reg: reg, hero: hero, kernel: k, rnd: rnd}
}

// placeFallenOne places one Fallen One through the registry and reports its id.
func placeFallenOne(t *testing.T, sim *combatSim) int {
	t.Helper()

	id, ok := sim.reg.Add(0, tile(20, 20), 0, func(int) int { return 0 })
	if !ok {
		t.Fatal("Add: the Fallen One was not placed")
	}

	return id
}

// attackOnce submits one plain-id attack command and settles one pass.
func attackOnce(sim *combatSim, id int) []kernel.Event {
	sim.kernel.Submit(kernel.Command{
		Kind: kernel.KindMouseAttack, A: 0, B: attackVerbID, C: int32(id),
	})

	sim.pass++

	return sim.kernel.Pass(sim.pass)
}

// monsterHitPoints reports the monster's current hit points.
func monsterHitPoints(t *testing.T, sim *combatSim, id int) int {
	t.Helper()

	monster, ok := sim.reg.At(id)
	if !ok {
		t.Fatalf("At(%d) = false, want the placed monster", id)
	}

	return monster.HitPoints
}

// monsterTile reports the tile the monster stands on.
func monsterTile(t *testing.T, sim *combatSim, id int) world.Tile {
	t.Helper()

	monster, ok := sim.reg.At(id)
	if !ok {
		t.Fatalf("At(%d) = false, want the placed monster", id)
	}

	return world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}
}
