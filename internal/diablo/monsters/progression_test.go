package monsters_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// experienceLadder is the committed Experience.tsv ladder (level 1 → 2000,
// level 2 → 4620, …); a missing fixture fails the test instead of skipping it.
var experienceLadder = filepath.Join(
	"..", "..", "..", "internal", "testdata", "gamedata", "experience", "Experience.tsv",
)

// progressionSim is one kernel wired with the WHOLE chain: placement, the
// production attack handler and the experience award, in registration order.
type progressionSim struct {
	state  *world.State
	reg    *gamemonsters.Registry
	hero   *entities.Player
	kernel *kernel.Kernel
	pass   uint32
}

// TestKillAwardsExperienceOnTheKillTick pins the chain law: one lethal attack
// settles the death AND the experience award in the SAME pass (upstream runs
// PlrHitMonst → M_StartKill → MonsterDeath → AddPlrMonstExper in one call stack,
// player.cpp:694 → monster.cpp:4006 → player.cpp:2458). A Fallen One at level
// delta 0 awards exactly its row's 46.
func TestKillAwardsExperienceOnTheKillTick(t *testing.T) {
	// given a warrior and one placed Fallen One
	sim := newProgressionSim(t, warriorHero(), []gamemonsters.Type{fallenOne()})
	id := placeOne(t, sim, 0, tile(20, 20))

	// when the lethal blow settles
	events := sim.attack(id)

	// then the pass carries the death and the award, in that order
	if len(events) != 2 {
		t.Fatalf("pass emitted %v, want the death and the award", events)
	}

	if events[0].Kind != kernel.KindMonsterDied {
		t.Fatalf("first event = %q, want %q", events[0].Kind, kernel.KindMonsterDied)
	}

	if events[1].Kind != kernel.KindExperienceGained || events[1].A != 46 || events[1].B != 46 {
		t.Fatalf("award event = %+v, want ExperienceGained{46, 46}", events[1])
	}

	// and the hero holds the experience at level 1
	if sim.hero.Experience != 46 || sim.hero.Level != 1 {
		t.Fatalf("hero = (%d xp, level %d), want (46, 1)", sim.hero.Experience, sim.hero.Level)
	}
}

// TestFortyFourFallenOnesDing pins the wave's worked oracle, hand-derived from
// the committed data: a level-1 warrior needs 2000 experience (Experience.tsv
// level 1) and a Fallen One awards 46 at level delta 0, so 43 kills leave 1978 at
// level 1 and the 44th kill lands 2024 and level 2.
func TestFortyFourFallenOnesDing(t *testing.T) {
	// given a warrior and forty-four placed Fallen Ones
	sim := newProgressionSim(t, warriorHero(), []gamemonsters.Type{fallenOne()})
	ids := placeMany(t, sim, 44)

	// when forty-three of them die
	for _, id := range ids[:43] {
		sim.attack(id)
	}

	// then the hero is one kill short of the threshold
	if sim.hero.Experience != 1978 || sim.hero.Level != 1 {
		t.Fatalf("after 43 kills hero = (%d xp, level %d), want (1978, 1)",
			sim.hero.Experience, sim.hero.Level)
	}

	// when the forty-fourth dies
	events := sim.attack(ids[43])

	// then the hero dings
	if sim.hero.Experience != 2024 || sim.hero.Level != 2 {
		t.Fatalf("after 44 kills hero = (%d xp, level %d), want (2024, 2)",
			sim.hero.Experience, sim.hero.Level)
	}

	// and the pass announced the level with its own event
	assertLevelUpEvent(t, events, 2)

	// and NextPlrLevel added the warrior's lvlLife to the hit points
	if sim.hero.MaxHP != 128+128 {
		t.Fatalf("MaxHP = %d after the level, want the starting 128 + lvlLife 128", sim.hero.MaxHP)
	}
}

// TestGolemKillAwardsNothing pins MonsterDeath's minion gate (monster.cpp:4005):
// a player-summoned golem dies but awards no experience.
func TestGolemKillAwardsNothing(t *testing.T) {
	// given a golem row (a player minion) placed as the only monster
	golem := fallenOne()
	golem.ID, golem.Experience = "MT_GOLEM", 200
	golem.Payload = monsters.Payload{AI: monsters.AIGolem}
	sim := newProgressionSim(t, warriorHero(), []gamemonsters.Type{golem})
	id := placeOne(t, sim, 0, tile(20, 20))

	// when it dies
	events := sim.attack(id)

	// then it announced the death and nothing else
	if len(events) != 1 || events[0].Kind != kernel.KindMonsterDied {
		t.Fatalf("pass emitted %v, want the death alone", events)
	}

	if sim.hero.Experience != 0 {
		t.Fatalf("hero experience = %d after a golem kill, want 0 (isPlayerMinion)", sim.hero.Experience)
	}
}

// warriorVitals is the warrior class row's level-up inputs: lvlLife 2 and lvlMana
// 1 as whole points (<< 6 raw) plus the four maxima CalcStatDiff reads.
func warriorVitals() monsters.ClassVitals {
	return monsters.ClassVitals{
		LvlLife: 128, LvlMana: 64,
		MaxStr: 250, MaxMag: 50, MaxDex: 60, MaxVit: 100,
	}
}

// newProgressionSim wires placement, attack and experience on one kernel, in that
// registration order, over the committed experience ladder.
func newProgressionSim(t *testing.T, hero *entities.Player, types []gamemonsters.Type) *progressionSim {
	t.Helper()

	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable(types), state, diabloOptions())
	state.SetMonsterView(reg)

	gate := world.NewGate(state, 0)
	gate.SetPlacementView(reg)
	k := kernel.New(gate, kernel.NewStreams(9, gamemonsters.StreamCombat, gamemonsters.StreamPlacement))

	gamemonsters.RegisterPlacement(k, reg, gamemonsters.StreamPlacement)
	gamemonsters.RegisterAttack(k, reg, hero, gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
		Rnd:    func(*kernel.Streams) kernel.Rnd { return lethalRnd() },
	})
	monsters.RegisterExperience(k, reg, hero, monsters.ProgressionConfig{
		Ladder: committedLadder(t), Vitals: warriorVitals(),
	})

	return &progressionSim{state: state, reg: reg, hero: hero, kernel: k}
}

// attack submits one plain-id attack for the monster and settles a fresh tick.
func (s *progressionSim) attack(id int) []kernel.Event {
	s.pass++
	s.kernel.Submit(kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(id)})

	return s.kernel.Pass(s.pass)
}

// placeOne places one monster of the table's type on a tile and reports its id.
func placeOne(t *testing.T, sim *progressionSim, typeIndex int, at world.Tile) int {
	t.Helper()

	id, ok := sim.reg.Add(typeIndex, at, 0, func(int) int { return 0 }, nil)
	if !ok {
		t.Fatalf("Add: no monster placed on %v", at)
	}

	return id
}

// placeMany places count monsters on one row of distinct tiles.
func placeMany(t *testing.T, sim *progressionSim, count int) []int {
	t.Helper()

	ids := make([]int, 0, count)
	for i := range count {
		ids = append(ids, placeOne(t, sim, 0, tile(16+i%80, 16+i/80)))
	}

	return ids
}

// assertLevelUpEvent pins the KindLevelUp event the level pass announced.
func assertLevelUpEvent(t *testing.T, events []kernel.Event, level int) {
	t.Helper()

	for _, event := range events {
		if event.Kind == kernel.KindLevelUp {
			if event.A != int32(level) {
				t.Fatalf("level-up event = %d, want %d", event.A, level)
			}

			return
		}
	}

	t.Fatalf("pass emitted %v, want a %q event for level %d", events, kernel.KindLevelUp, level)
}

// lethalRnd is a random source that lands a lethal blow on every attack: hit roll
// 0 (a hit), damage roll 2 of 1..3 (three whole damage ⇒ 192 raw) and a critical
// roll 50 that does not double at level 1.
func lethalRnd() kernel.Rnd {
	draw := 0

	return func(int) int {
		value := []int{0, 2, 50}[draw%3]
		draw++

		return value
	}
}

// committedLadder loads the committed Experience.tsv ladder.
func committedLadder(t *testing.T) txtdata.ExperienceThresholds {
	t.Helper()

	data, err := os.ReadFile(experienceLadder)
	if err != nil {
		t.Fatalf("read committed Experience.tsv: %v", err)
	}

	tbl, err := enginetxtdata.Parse(data)
	if err != nil {
		t.Fatalf("parse committed Experience.tsv: %v", err)
	}

	ladder, err := txtdata.LoadExperienceThresholds(tbl)
	if err != nil {
		t.Fatalf("txtdata.LoadExperienceThresholds: %v", err)
	}

	return ladder
}
