package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// flowSim is a kernel wired exactly like the production lane: the Diablo pack's
// options with BOTH AI hooks (the non-lethal hit and the death-flow area) closed over
// a world, the production attack handler, and a scripted roll source.
type flowSim struct {
	world  *flatWorld
	reg    *gamemonsters.Registry
	hero   *entities.Player
	kernel *kernel.Kernel
	tape   *tape
	pass   uint32
}

// TestAHardHitPutsAFallenInHitRecovery pins the hero->monster interrupt through the
// production flow: a NON-LETHAL hard player blow on a Fallen runs M_StartHit
// (monster.cpp:3970-3986), which enters the HitRecovery stance, and the pass
// announces the stance change.
//
// Hand-derived literals at the row's values (Fallen One: level 1, 1..4 hit points):
//
//	hit roll 0  -> 0 < the warrior's clamped hper, so the blow lands
//	damage roll 2 over 1..3 -> 3 whole damage, shifted to 3 << 6 = 192 raw
//	critical roll 50 at level 1 -> 50 >= 1, no crit
//	192 >> 6 = 3 >= level 1 + 3 = 4? NO — so the pool must be raised to make it hard.
//
// A 4-damage blow is used instead (damage roll 3 over 1..3): 4 >= 1+3, a HARD hit.
// The pool is raised to 24 whole points so the monster survives.
func TestAHardHitPutsAFallenInHitRecovery(t *testing.T) {
	// given a Fallen with a pool deep enough to survive a hard blow
	sim := newFlowSim(t, 0, 3, 50)
	id := sim.placeFallen(world.Tile{X: 30, Y: 30})
	monster, _ := sim.reg.At(id)
	monster.MaxHitPoints = 24 << 6
	monster.HitPoints = 24 << 6
	monster.Mode = coreai.ModeStand

	// when the hero's blow settles through the production attack handler
	events := sim.attack(id)

	// then the monster took the word, still has life, and is in HitRecovery
	if monster.HitPoints != (24<<6)-(4<<6) {
		t.Fatalf("hit points = %d, want the pool less the 4<<6 word", monster.HitPoints)
	}

	if monster.Mode != coreai.ModeHitRecovery {
		t.Fatalf("mode = %d after a hard hit, want HitRecovery (%d)", monster.Mode, coreai.ModeHitRecovery)
	}

	// and the stance change is in the pass's trace
	modeChanges := eventsOf(events, kernel.KindMonsterModeChanged)
	if len(modeChanges) != 1 || modeChanges[0].B != int32(coreai.ModeHitRecovery) {
		t.Fatalf("events = %v, want one MonsterModeChanged naming HitRecovery", events)
	}

	// and nothing died
	if len(eventsOf(events, kernel.KindMonsterDied)) != 0 {
		t.Fatalf("events = %v, want no death from a non-lethal blow", events)
	}
}

// TestASoftHitLeavesTheMonsterStanding is the other half of IsHardHit: a blow below
// `level + 3` whole points does NOT interrupt, so the mode is unchanged and no stance
// event is emitted (monster.cpp:986-998, :3974).
func TestASoftHitLeavesTheMonsterStanding(t *testing.T) {
	// given a Fallen whose pool survives, attacked with a 2-whole-damage blow
	// (2 >= level 1 + 3 = 4? no)
	sim := newFlowSim(t, 0, 1, 50)
	id := sim.placeFallen(world.Tile{X: 30, Y: 30})
	monster, _ := sim.reg.At(id)
	monster.MaxHitPoints = 24 << 6
	monster.HitPoints = 24 << 6
	monster.Mode = coreai.ModeStand

	// when
	events := sim.attack(id)

	// then the word landed and the stance did not move
	if monster.HitPoints != (24<<6)-(2<<6) {
		t.Fatalf("hit points = %d, want the pool less the 2<<6 word", monster.HitPoints)
	}

	if monster.Mode != coreai.ModeStand {
		t.Fatalf("mode = %d after a soft hit, want the unchanged Stand", monster.Mode)
	}

	if len(eventsOf(events, kernel.KindMonsterModeChanged)) != 0 {
		t.Fatalf("events = %v, want no stance change from a soft hit", events)
	}
}

// TestAFallensDeathScattersThePackThroughTheFlow pins M_FallenFear INSIDE the death
// flow, not as a direct call: a lethal blow on one Fallen gives every live Fallen in
// the 9x9 square around it the Retreat goal (monster.cpp:4459-4476), and the hook
// runs after the kill count.
func TestAFallensDeathScattersThePackThroughTheFlow(t *testing.T) {
	// given two Fallen, the victim on a one-point pool and its pack mate two tiles
	// away
	sim := newFlowSim(t, 0, 2, 50)

	victim := sim.placeFallen(world.Tile{X: 30, Y: 30})
	survivor := sim.placeFallen(world.Tile{X: 32, Y: 30})

	dead, _ := sim.reg.At(victim)
	dead.HitPoints = 1 << 6

	mate, _ := sim.reg.At(survivor)

	// when the lethal blow settles
	events := sim.attack(victim)

	// then the victim died
	if len(eventsOf(events, kernel.KindMonsterDied)) != 1 {
		t.Fatalf("events = %v, want one death", events)
	}

	// and the pack mate took the Retreat goal, `max(8 - level, 2)` ticks, away from
	// the death tile
	if mate.Goal != coreai.GoalRetreat {
		t.Fatalf("pack mate goal = %d, want Retreat", mate.Goal)
	}

	if mate.GoalVar1 != 7 {
		t.Fatalf("pack mate goalVar1 = %d, want max(8-1, 2) = 7", mate.GoalVar1)
	}
}

// newFlowSim wires the production path: the Diablo options with both AI hooks, the
// attack handler and a scripted roll source.
func newFlowSim(t *testing.T, rolls ...int) *flowSim {
	t.Helper()

	w := newWorld()
	scripted := &tape{values: rolls, t: t}

	options := monsters.Options(monsters.AttackConfig{
		OnHit:       ai.HitHook(w),
		OnDeathArea: ai.DeathHook(w),
	})
	options.Content.Place = placeRow

	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeSet([]gamemonsters.Type{
		fallenRowAt(0), rowBase(ai.BehaviourZombie, 0),
	}), w, options)

	k := kernel.New(nil, kernel.NewStreams(9, gamemonsters.StreamCombat))
	gamemonsters.RegisterAttack(k, reg, flowHero(), gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
		Rnd:    func(*kernel.Streams) kernel.Rnd { return scripted.rnd() },
	})

	return &flowSim{world: w, reg: reg, hero: flowHero(), kernel: k, tape: scripted}
}

// placeFallen adds one Fallen (type index 0) on a tile and returns its id.
func (s *flowSim) placeFallen(tile world.Tile) int {
	id, ok := s.reg.Add(0, tile, 0, func(int) int { return 0 }, nil)
	if !ok {
		panic("flowSim: the monster was not placed")
	}

	return id
}

// attack submits one plain-id attack through the production handler and settles the
// pass.
func (s *flowSim) attack(id int) []kernel.Event {
	s.kernel.Submit(kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(id)})
	s.pass++

	return s.kernel.Pass(s.pass)
}

// flowHero is the attacker the damage formula reads: a level-1 warrior whose
// equipment is zero, so the word is the row's own damage shifted to 1/64.
func flowHero() *entities.Player {
	return &entities.Player{
		Class: 0, Level: 1, BaseDex: 30, Dexterity: 30,
		IMinDam: 1, IMaxDam: 3,
		HitPoints: 96, MaxHP: 128,
	}
}
