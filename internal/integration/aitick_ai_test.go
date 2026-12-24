package integration_test

import (
	"encoding/binary"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// TestLiveBootMonsterTypesResolveTheLevelSlots pins that the live lane resolves a
// saved monster's LevelType as upstream's LevelMonsterTypes slot, not a global
// monstdat row: the boot save's level table is the seeded GetLevelMTypes result.
func TestLiveBootMonsterTypesResolveTheLevelSlots(t *testing.T) {
	// given the live lane built from the PRE-demo boot save
	loaded, ok := liveBootSource(t).Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	src := newTapeLaneFrom(t, liveBootSource(t), tapeWiringLiveAI)
	lane := src.lane
	src.kernel.Submit(kernel.Command{Tick: 0, Kind: kernel.KindHydrateSession})
	src.kernel.Pass(0)

	// and the measured GetLevelMTypes slot->row ids of that save's level
	want := map[int]string{
		0: "MT_GOLEM", 1: "MT_RFALLSP", 2: "MT_WSKELAX", 3: "MT_NZOMBIE",
		4: "MT_RFALLSD", 5: "MT_WSKELSD", 6: "MT_NSCAV",
	}

	// when every slot present in the save is resolved through the lane's registry
	seen := map[int]bool{}
	for id := range loaded.Monsters.Monsters {
		slot := int(loaded.Monsters.Monsters[id].LevelType)
		if seen[slot] {
			continue
		}
		seen[slot] = true
		assertLevelSlotType(t, lane, id, slot, want)
	}
	// then every slot resolves its level type row
	if len(seen) != len(want) {
		t.Fatalf("boot save carries slots %v, want the measured %d slots", seen, len(want))
	}
}

// TestTapeRenderFramesDoNotDriveGameLogic pins upstream's timedemo loop: a
// Rendering record runs ProcessInput only (diablo.cpp:925-941), so the session
// advances once per GameTick record (4853), not once per recorded frame (14560).
func TestTapeRenderFramesDoNotDriveGameLogic(t *testing.T) {
	// given the committed tape
	raw := readTapeFixture(t)
	if len(raw) == 0 {
		t.Fatal("empty tape")
	}

	// when the live replay plays it
	run := replayTheLiveTape(t)

	// then the kernel drove one pass per GameTick and no pass per render frame
	if run.stats.Records.Renders == 0 {
		t.Fatal("the tape carries no render frames: the cadence claim is vacuous")
	}
	if run.stats.Ticks != run.stats.Records.GameTicks {
		t.Fatalf("kernel passes = %d, want one per GameTick record (%d)",
			run.stats.Ticks, run.stats.Records.GameTicks)
	}
	if got := run.commandsOf(kernel.KindProcessPlayers); got != run.stats.Records.GameTicks {
		t.Fatalf("hero passes submitted = %d, want one per GameTick (%d)", got, run.stats.Records.GameTicks)
	}
	if got := run.commandsOf(kernel.KindProcessMonsters); got != run.stats.Records.GameTicks {
		t.Fatalf("monster passes submitted = %d, want one per GameTick (%d)", got, run.stats.Records.GameTicks)
	}
}

// TestLiveBootLoaderAppliesTheMonsterLoadFixes pins LoadMonster's two rewrites at
// the production decode boundary (loadsave.cpp:689, :763-766): the frame counter
// is stored +1 and restored -1, and the saved leader byte 0 is NoLeader.
func TestLiveBootLoaderAppliesTheMonsterLoadFixes(t *testing.T) {
	// given the boot save's raw monster records and the loaded session
	source := liveBootSource(t)
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}
	records := source.Span().MonsterRecords

	// when the production decode loads the records
	decoded := loaded.Monsters.Monsters

	// then LoadMonster's fixes hold for every stored record
	for i, record := range records {
		rawTick := int(int32(binary.LittleEndian.Uint32(record[92:96])))
		got := decoded[i]
		if int(got.AnimInfo.TickCounterOfCurrentFrame) != rawTick-1 {
			t.Fatalf("monster %d tickCounter = %d, want stored %d - 1",
				i, got.AnimInfo.TickCounterOfCurrentFrame, rawTick)
		}
		if got.Leader != 255 {
			t.Fatalf("monster %d leader = %d, want NoLeader 255", i, got.Leader)
		}
	}
}

func assertLevelSlotType(t *testing.T, lane *tapeLane, id, slot int, want map[int]string) {
	t.Helper()
	spec, ok := lane.registry.Type(id)
	if !ok {
		t.Fatalf("slot %d (monster %d) resolves no type row", slot, id)
	}
	if spec.ID != want[slot] {
		t.Fatalf("slot %d resolves %q, want the level type row %q", slot, spec.ID, want[slot])
	}
}
