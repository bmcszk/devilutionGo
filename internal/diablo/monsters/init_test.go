package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// hitPointCase is one row of the hit-point table: the scripted roll, the variant
// under test and the 1/64 value that variant must leave.
type hitPointCase struct {
	name       string
	roll       int
	init       initFunc
	wantFixed  int
	wantRolled int
}

// countingRnd is a scripted random source: it answers with the next scripted
// value, records the bounds it was asked for, and counts the draws.
type countingRnd struct {
	values []int
	bounds []int
}

// rnd returns the scripted source as the package's Rnd type.
func (c *countingRnd) rnd() kernel.Rnd {
	return func(bound int) int {
		c.bounds = append(c.bounds, bound)

		value := c.values[len(c.bounds)-1]
		if value >= bound {
			return bound - 1
		}

		return value
	}
}

// TestInitMonsterHalvesHitPointsInSinglePlayer pins monster.cpp:207-211 with
// hand-derived literals: maxHitPoints is the rolled hit point shifted to the
// 1/64 fixed-point scale (Fixed26_6::fromInt), and single player halves it with
// a floor of 1 hit point.
func TestInitMonsterHalvesHitPointsInSinglePlayer(t *testing.T) {
	// given the single-player and multiplayer variants over the same row, and a
	// table whose 1/64 values are hand-derived from monster.cpp:207-211
	tests := []hitPointCase{
		{name: "single-player rolls 1 of 4", roll: 0, init: singlePlayerInit, wantFixed: 64, wantRolled: 1},
		{name: "single-player rolls 2 of 4", roll: 1, init: singlePlayerInit, wantFixed: 64, wantRolled: 2},
		{name: "single-player rolls 3 of 4", roll: 2, init: singlePlayerInit, wantFixed: 96, wantRolled: 3},
		{name: "single-player rolls 4 of 4", roll: 3, init: singlePlayerInit, wantFixed: 128, wantRolled: 4},
		{name: "multiplayer rolls 1 of 4", roll: 0, init: multiPlayerInit, wantFixed: 64, wantRolled: 1},
		{name: "multiplayer rolls 3 of 4", roll: 2, init: multiPlayerInit, wantFixed: 192, wantRolled: 3},
	}

	// when each row's roll runs through its variant
	for _, test := range tests {
		// then the variant leaves the row's hand-derived 1/64 hit points
		t.Run(test.name, func(t *testing.T) { assertHitPoints(t, test) })
	}
}

// TestInitMonsterConsumesTheInitMonsterDraws pins the draw count and each bound
// of a placement, in upstream order (monster.cpp:203-204, :207): the tick
// counter inside the current frame, the current frame, then the hit-point roll.
//
// The literals are hand-derived from the Fallen One row: rate[Stand] 3 gives
// GenerateRnd(2) and frames[Stand] 11 gives GenerateRnd(10); the hit-point span
// hpMax-hpMin+1 is 4. The two seed advances that follow (:227-228) are generator
// WORDS, not bounded draws, so they do not appear on this tape.
func TestInitMonsterConsumesTheInitMonsterDraws(t *testing.T) {
	// given
	rnd := &countingRnd{values: []int{0, 0, 0}}
	monster := newMonster()

	// when
	singlePlayerInit(&monster, fallenOne(), 0, tile(20, 20), rnd.rnd())

	// then
	want := []int{2, 10, 4}
	if len(rnd.bounds) != len(want) {
		t.Fatalf("InitMonster drew %d values %v, want %v", len(rnd.bounds), rnd.bounds, want)
	}

	for i, bound := range want {
		if rnd.bounds[i] != bound {
			t.Fatalf("draw %d bound = %d, want %d (all: %v)", i, rnd.bounds[i], bound, rnd.bounds)
		}
	}
}

// TestInitMonsterPortsTheStatFields pins the stat block monster.cpp:195-278
// leaves on the monster: the position trio, the mode, the data fields and the
// sentinels (NoLeader, NO_LIGHT, UniqueMonsterType::None).
func TestInitMonsterPortsTheStatFields(t *testing.T) {
	// given a Fallen One placed facing north-east on a tile
	rnd := &countingRnd{values: []int{0, 0, 0}}
	monster := newMonster()

	// when
	singlePlayerInit(&monster, fallenOne(), 5, tile(21, 22), rnd.rnd())

	// then the block carries every field the data and the kill path read
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"direction", int(monster.Direction), 5},
		{"tile x", monster.Position.Tile.X, 21},
		{"tile y", monster.Position.Tile.Y, 22},
		{"future x", monster.Position.Future.X, 21},
		{"future y", monster.Position.Future.Y, 22},
		{"old x", monster.Position.Old.X, 21},
		{"old y", monster.Position.Old.Y, 22},
		{"mode", int(monster.Mode), 0},
		{"ai", int(monster.AI), int(monsters.AIFallen)},
		{"intelligence", int(monster.Intelligence), 0},
		{"min damage", int(monster.MinDamage), 1},
		{"max damage", int(monster.MaxDamage), 3},
		{"armor class", int(monster.ArmorClass), 0},
		{"who hit", int(monster.WhoHit), 0},
		{"leader", int(monster.Leader), 0xFF},
		{"light id", int(monster.LightID), -1},
		{"unique type", int(monster.UniqueType), 255},
		{"goal", int(monster.Goal), 1},
		{"path count", int(monster.PathCount), 0},
		{"enemy", int(monster.Enemy), 0},
		{"active for ticks", int(monster.ActiveForTicks), 0},
		{"talk msg", int(monster.TalkMsg), -1},
		{"goal var 1", int(monster.GoalVar1), 0},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("InitMonster left %s = %d, want %d", check.name, check.got, check.want)
		}
	}

	if monster.IsInvalid {
		t.Fatal("InitMonster left IsInvalid = true, want false on a fresh monster")
	}
}

// assertHitPoints runs one table row: the scripted roll through the variant, then
// the hit-point pin.
func assertHitPoints(t *testing.T, test hitPointCase) {
	t.Helper()

	// given a Fallen One and a scripted hit-point roll
	rnd := &countingRnd{values: []int{0, 0, test.roll}}
	monster := newMonster()

	// when the variant initialises it
	test.init(&monster, fallenOne(), 0, tile(20, 20), rnd.rnd())

	// then the rolled whole hit points landed on the 1/64 scale
	if monster.MaxHitPoints != test.wantFixed {
		t.Fatalf("MaxHitPoints = %d, want %d (rolled %d whole)", monster.MaxHitPoints,
			test.wantFixed, test.wantRolled)
	}

	if monster.HitPoints != test.wantFixed {
		t.Fatalf("HitPoints = %d, want the full %d", monster.HitPoints, test.wantFixed)
	}
}
