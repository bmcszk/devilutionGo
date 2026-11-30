package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestMonsterHitsTheHeroWithTheUpstreamRoll pins RED C6 — the AC that makes
// "monsters that ACT" real: the hero takes damage rolled by the upstream formula.
//
// The roll surface, hand-derived from monster.cpp:1185-1220 at the row's values
// (Skeleton at level 1, damage 1..2 in the 1/64 scale):
//
//	hper  = GenerateRnd(100)                       ONE draw, bound 100
//	hit   = toHit + 2*(1 - 1) + 30 - armour        then floored at 15
//	dam   = RandomIntBetween(1<<6, 2<<6)          ONE draw, bound (2-1)<<6 + 1 = 65
//
// With toHit 60 and armour 0: hit = 60 + 30 = 90, so hper 89 hits and 90 misses.
// The damage draw 64 answers 1<<6 + 64 = 128, i.e. exactly 2 whole points.
func TestMonsterHitsTheHeroWithTheUpstreamRoll(t *testing.T) {
	// given a Skeleton in contact with a hero of level 1, armour 0, toHit 60
	h := newHarness(t, []int{89, 64}, attackRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	hero := h.scriptedHero(world.Tile{X: 41, Y: 40})

	// when the blow resolves
	events := coreai.AttackEnemy(h.state, monster)

	// then the hero took the hand-derived damage word and the event announced it
	if hero.Dead {
		t.Fatal("the hero was dead before the blow")
	}

	if h.world.damage != 128 {
		t.Fatalf("hero damage = %d, want 128 (one draw of 65 answering 64, i.e. 2 whole points)", h.world.damage)
	}

	if len(events) != 1 || events[0].Kind != kernel.KindMonsterAttacked {
		t.Fatalf("events = %v, want one MonsterAttacked", events)
	}

	if events[0].B != 128 {
		t.Fatalf("event damage word = %d, want 128", events[0].B)
	}

	// and the roll bounds are the formula's: 100 for the hit, 65 for the damage
	if len(h.tape.bounds) != 2 || h.tape.bounds[0] != 100 || h.tape.bounds[1] != 65 {
		t.Fatalf("draw bounds = %v, want [100 65]", h.tape.bounds)
	}
}

// TestMonsterMissesAboveTheHitChance pins the refusal: an hper AT the hit chance
// misses, and a miss spends only the hit roll.
func TestMonsterMissesAboveTheHitChance(t *testing.T) {
	// given the same pair, with hper exactly at the hit chance
	h := newHarness(t, []int{90}, attackRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.scriptedHero(world.Tile{X: 41, Y: 40})

	// when
	events := coreai.AttackEnemy(h.state, monster)

	// then nothing landed and only the hit roll was spent
	if len(events) != 0 {
		t.Fatalf("events = %v, want none on a miss", events)
	}

	if h.world.damage != 0 {
		t.Fatalf("hero damage = %d, want 0", h.world.damage)
	}

	if h.tape.draws() != 1 {
		t.Fatalf("draws = %d, want the one hit roll", h.tape.draws())
	}
}

// TestMonsterCannotReachBeyondOneTile pins the reach gate (monster.cpp:1182-1183):
// a monster two tiles from the hero does not even roll.
func TestMonsterCannotReachBeyondOneTile(t *testing.T) {
	// given
	h := newHarness(t, nil, attackRow())
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.scriptedHero(world.Tile{X: 43, Y: 40})

	// when
	events := coreai.AttackEnemy(h.state, monster)

	// then
	if len(events) != 0 || h.tape.draws() != 0 {
		t.Fatalf("events = %v, draws = %v; want none and no draw out of reach", events, h.tape.bounds)
	}
}

// attackRow is the attack test's row: level 1, toHit 60, damage 1..2.
func attackRow() gamemonstersRow {
	row := rowBase(ai.BehaviourSkeletonMelee, 0)
	row.Level = 1
	row.ToHit = 60
	row.MinDamage = 1
	row.MaxDamage = 2

	return row
}

// scriptedHero wires a level-1 hero with armour 0 into the harness and returns a
// pointer to it, so a test can assert the damage it took.
func (h *harness) scriptedHero(tile world.Tile) *coreai.HeroTarget {
	h.world.hero = coreai.HeroTarget{
		Tile:   coreai.Point{X: tile.X, Y: tile.Y},
		Armour: 0, Level: 1, MinHit: 15,
	}
	h.world.heroSet = true

	return &h.world.hero
}
