package integration_test

import (
	"fmt"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
)

const (
	monster88ProbeID        = 88
	monster88ProbeFrom      = 180
	monster88ProbeTo        = 220
	monster88ProbeHeroTileX = 90
	monster88ProbeHeroTileY = 48
	monster88ProbeThrough   = 203
	monster88ProbeArmedTick = 189
)

var monster88ProbeModeNames = map[uint8]string{
	0: "Stand",
	1: "MoveNorthwards",
	2: "MoveSouthwards",
	3: "MoveSideways",
	4: "MeleeAttack",
	5: "HitRecovery",
	6: "Death",
}

type monster88ProbeRow struct {
	tick    int
	tileX   int
	tileY   int
	futureX int
	futureY int
	mode    uint8
}

type monster88Probe struct {
	rows      []monster88ProbeRow
	armedTick int
}

func TestLiveBootMonster88FutureStaysTwoTilesFromTheHeroThrough203(t *testing.T) {
	// given the live-boot replay with the AI wired and monster 88's per-tick state recorded
	probe := replayMonster88Probe(t)

	// when the arming tick and the first tick the reported future enters the hero-adjacent zone are measured
	logMonster88Probe(t, probe)
	entry, entered := firstMonster88ZoneEntry(probe.rows)

	// then the hero armed on the reference's tick and monster 88 stayed two tiles away through tick 203
	if len(probe.rows) != 41 {
		t.Fatalf("monster 88 probe rows=%d, want 41", len(probe.rows))
	}
	if probe.armedTick != monster88ProbeArmedTick {
		t.Fatalf("hero ACTION_ATTACKMON armed at tick=%d, want the reference tick=%d",
			probe.armedTick, monster88ProbeArmedTick)
	}
	if entered && entry.tick <= monster88ProbeThrough {
		t.Fatalf(
			"monster 88 reported future enters the hero-adjacent zone at tick=%d tile={%d,%d} "+
				"future={%d,%d} mode=%s distance=%d, want Chebyshev distance 2 from {%d,%d} through tick=%d",
			entry.tick, entry.tileX, entry.tileY, entry.futureX, entry.futureY,
			monster88ProbeModeName(entry.mode), monster88ProbeDistance(entry),
			monster88ProbeHeroTileX, monster88ProbeHeroTileY, monster88ProbeThrough)
	}
}

func replayMonster88Probe(t *testing.T) monster88Probe {
	t.Helper()

	probe := monster88Probe{armedTick: -1}
	replayTheTapeWith(t, liveBootSource(t), tapeWiringLiveAI, monster88ProbeHooks(&probe), nil)

	return probe
}

func monster88ProbeHooks(probe *monster88Probe) tapeLaneHooks {
	return tapeLaneHooks{
		afterPlayers: func(k *kernel.Kernel, lane *tapeLane) {
			k.Register(kernel.KindProcessVision, probe.record(lane))
		},
	}
}

func (p *monster88Probe) record(lane *tapeLane) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		tick := int(c.Tick)
		p.recordArmed(lane, tick)
		if row, ok := monster88ProbeRowAt(lane, tick); ok {
			p.rows = append(p.rows, row)
		}
		return nil
	}
}

func (p *monster88Probe) recordArmed(lane *tapeLane, tick int) {
	if p.armedTick < 0 && lane.hero.DestAction == player.ActionAttackMon {
		p.armedTick = tick
	}
}

func monster88ProbeRowAt(lane *tapeLane, tick int) (monster88ProbeRow, bool) {
	if tick < monster88ProbeFrom || tick > monster88ProbeTo {
		return monster88ProbeRow{}, false
	}
	monster, ok := lane.registry.At(monster88ProbeID)
	if !ok {
		return monster88ProbeRow{}, false
	}

	return monster88ProbeRow{
		tick: tick, tileX: monster.Position.Tile.X, tileY: monster.Position.Tile.Y,
		futureX: monster.Position.Future.X, futureY: monster.Position.Future.Y,
		mode: monster.Mode,
	}, true
}

func firstMonster88ZoneEntry(rows []monster88ProbeRow) (monster88ProbeRow, bool) {
	for _, row := range rows {
		if monster88ProbeDistance(row) < 2 {
			return row, true
		}
	}

	return monster88ProbeRow{}, false
}

func monster88ProbeDistance(row monster88ProbeRow) int {
	return max(absInt(row.futureX-monster88ProbeHeroTileX), absInt(row.futureY-monster88ProbeHeroTileY))
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

func monster88ProbeModeName(mode uint8) string {
	if name, ok := monster88ProbeModeNames[mode]; ok {
		return name
	}

	return fmt.Sprintf("Mode%d", mode)
}

func logMonster88Probe(t *testing.T, probe monster88Probe) {
	t.Helper()

	t.Logf("hero ACTION_ATTACKMON armed tick=%d", probe.armedTick)
	for _, row := range probe.rows {
		t.Logf("monster 88 tick=%d tile={%d,%d} future={%d,%d} mode=%s distance=%d",
			row.tick, row.tileX, row.tileY, row.futureX, row.futureY,
			monster88ProbeModeName(row.mode), monster88ProbeDistance(row))
	}
}
