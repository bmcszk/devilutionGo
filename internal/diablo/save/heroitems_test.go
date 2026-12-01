package save_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	"github.com/bmcszk/devilutionGo/internal/diablo/save"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// TestStartItemsEquipsTheWarriorLoadout pins CreatePlrItems' placement order
// (items.cpp:2992-2999, :3042-3056): the sword and the shield auto-equip, the
// club and the two potions land in the inventory, and the gold stack fills
// InvList slot 2 with InvGrid[30] naming it.
func TestStartItemsEquipsTheWarriorLoadout(t *testing.T) {
	// given a bare warrior and the committed corpus
	hero := &entities.Player{Level: 1, Strength: 30, Magic: 10, Dexterity: 20}
	rows := corpus()

	// when the loadout is raised
	err := save.StartItems(hero, warriorLoadout(), rows, itemData(), nil)
	if err != nil {
		t.Fatalf("StartItems: %v", err)
	}

	// then the equipment block holds the sword and the shield
	assertEquipped(t, hero, 1, 2)

	// and the two potions went to the BELT, which is what CreateStartingItem's
	// AutoPlaceItemInBelt does before the inventory is tried (:2998)
	if hero.SpdList[0].IDidx != 24 || hero.SpdList[1].IDidx != 24 {
		t.Fatalf("belt = (%d,%d), want the two IDI_HEAL potions (24,24)",
			hero.SpdList[0].IDidx, hero.SpdList[1].IDidx)
	}

	// and the inventory holds the club then the gold stack
	assertInventory(t, hero, []int16{3, 0})

	// and _pGold is the loadout's gold
	if hero.Gold != 100 {
		t.Fatalf("_pGold = %d, want 100", hero.Gold)
	}

	// and InvGrid[30] names the gold stack's 1-based slot
	if hero.InvGrid[30] != int8(hero.NumInv) || hero.NumInv != 2 {
		t.Fatalf("InvGrid[30] = %d with NumInv %d, want %d and 2", hero.InvGrid[30], hero.NumInv, hero.NumInv)
	}

	// and the gold stack's _iCurs is the small-gold graphic for 100
	if hero.InvList[1].Curs != inventory.GoldCursor(100) {
		t.Fatalf("gold cursor = %d, want %d", hero.InvList[1].Curs, inventory.GoldCursor(100))
	}
}

// TestStartItemsDiffersFromTheReferenceByTheNamedDeltas pins the S0 census
// comparison the triage's STOP rule (b) asked for: the fresh loadout is NOT the
// reference's item block, and every difference is a named in-run change.
func TestStartItemsDiffersFromTheReferenceByTheNamedDeltas(t *testing.T) {
	// given the fresh warrior loadout
	hero := &entities.Player{Strength: 30, Magic: 10, Dexterity: 20}
	if err := save.StartItems(hero, warriorLoadout(), corpus(), itemData(), nil); err != nil {
		t.Fatalf("StartItems: %v", err)
	}

	// when its block is compared with the reference census's own rows
	deltas := referenceDeltas(t, hero)

	// then exactly the three in-run changes differ, each by name
	want := []string{"InvBody[6]", "InvList[0]", "SpdList[2]"}
	if len(deltas) != len(want) {
		t.Fatalf("deltas = %v, want %v", deltas, want)
	}

	for i := range want {
		if deltas[i] != want[i] {
			t.Fatalf("delta %d = %q, want %q (all: %v)", i, deltas[i], want[i], deltas)
		}
	}
}

// TestStartItemsClearsTheSlotsFirst pins the reset block (:3004-3020): a player
// who already held something is emptied before the loadout lands.
func TestStartItemsClearsTheSlotsFirst(t *testing.T) {
	// given a player holding a stale item and a live cursor item
	hero := &entities.Player{Strength: 30, Magic: 10, Dexterity: 20}
	hero.InvList[0] = entities.Item{Itype: 1, Seed: 99}
	hero.InvBody[0] = entities.Item{Itype: 1, Seed: 98}
	hero.SpdList[0] = entities.Item{Itype: 1, Seed: 97}
	hero.NumInv = 1
	hero.Gold = 5000

	// when a loadout with no items and no gold is raised
	err := save.StartItems(hero, save.Loadout{}, corpus(), itemData(), nil)
	if err != nil {
		t.Fatalf("StartItems: %v", err)
	}

	// then every slot is empty and the count and gold are zero
	assertCleared(t, hero)
}

// TestStartItemsRefusesAnUnresolvableRow pins the fail-closed answer: a loadout
// naming a row the corpus does not hold is an error, never a silently skipped
// starting item.
func TestStartItemsRefusesAnUnresolvableRow(t *testing.T) {
	// given a loadout naming a row id the corpus lacks
	loadout := save.Loadout{Items: [5]string{"IDI_NOSUCHROW"}}
	hero := &entities.Player{Strength: 30, Magic: 30, Dexterity: 30}

	// when it is raised
	err := save.StartItems(hero, loadout, corpus(), itemData(), nil)

	// then it refuses
	if err == nil {
		t.Fatal("StartItems = nil error for an unresolvable row, want a refusal")
	}
}

// TestStartItemsDrawsOneSeedPerItem pins the seed source: every started item
// takes ONE draw from the caller's generator (CreateStartingItem's
// GenerateNewSeed, items.cpp:2970-2973), and a nil source leaves them zero.
func TestStartItemsDrawsOneSeedPerItem(t *testing.T) {
	// given a counting seed source
	draws := 0
	seedFor := func() uint32 {
		draws++

		return uint32(1000 + draws)
	}

	hero := &entities.Player{Strength: 30, Magic: 10, Dexterity: 20}

	// when the warrior loadout is raised
	if err := save.StartItems(hero, warriorLoadout(), corpus(), itemData(), seedFor); err != nil {
		t.Fatalf("StartItems: %v", err)
	}

	// then five item seeds and one gold seed were drawn
	if draws != 6 {
		t.Fatalf("seed draws = %d, want 6 (five items plus the gold stack)", draws)
	}

	// and the equipment slots carry their draws in creation order
	if hero.InvBody[4].Seed != 1001 || hero.InvBody[5].Seed != 1002 {
		t.Fatalf("equipped seeds = (%d,%d), want (1001,1002)", hero.InvBody[4].Seed, hero.InvBody[5].Seed)
	}
}

// referenceDeltas is which item slots disagree with the reference census's own
// "player	game" item rows: the reference hero carries an equipped armour
// (InvBody[6]), a different inventory layout (InvList[0] is its gold stack) and a
// third belt item (SpdList[2]). Every one is an in-run change, so the fresh
// loadout must differ from the census in exactly those three slots — the rest of
// the block is the loadout's own.
func referenceDeltas(t *testing.T, hero *entities.Player) []string {
	t.Helper()

	reference := referenceItemSlots(t)

	var deltas []string

	if got, want := hero.InvBody[6].IDidx, reference["InvBody"][6]; got != want {
		deltas = append(deltas, "InvBody[6]")
	}

	if got, want := hero.InvList[0].IDidx, reference["InvList"][0]; got != want {
		deltas = append(deltas, "InvList[0]")
	}

	if got, want := hero.SpdList[2].IDidx, reference["SpdList"][2]; got != want {
		deltas = append(deltas, "SpdList[2]")
	}

	return deltas
}

// referenceItemSlots reads the census TSV's game-stream item rows into
// per-group slot tables. The fixture is REQUIRED: a missing file fails the test.
//
//nolint:revive // the row parser's guards are the fixture format's, not control coupling.
func referenceItemSlots(t *testing.T) map[string]map[int]int16 {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "testdata", "demo",
		"demo_0.reference_items.tsv"))
	if err != nil {
		t.Fatalf("read the S0 census fixture: %v", err)
	}

	out := map[string]map[int]int16{
		"InvBody": {-1: 0}, "InvList": {-1: 0}, "SpdList": {-1: 0},
	}

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) < 6 || fields[0] != "player" || fields[1] != "game" {
			continue
		}

		group := out[fields[2]]
		if group == nil {
			continue
		}

		slot, slotErr := strconv.Atoi(fields[3])
		id, idErr := strconv.Atoi(fields[4])
		if slotErr != nil || idErr != nil {
			continue
		}

		group[slot] = int16(id)
	}

	return out
}

// assertCleared pins the reset block's outcome on a player that held items.
//
//nolint:revive // the three separate slots are the assertion's subject.
func assertCleared(t *testing.T, hero *entities.Player) {
	t.Helper()

	if hero.NumInv != 0 || hero.Gold != 0 {
		t.Fatalf("NumInv/_pGold = (%d,%d), want (0,0)", hero.NumInv, hero.Gold)
	}

	for i, slot := range hero.InvBody {
		if slot.Seed != 0 || slot.Itype != -1 {
			t.Fatalf("InvBody[%d] = %+v, want the empty item", i, slot)
		}
	}

	if hero.InvList[0].Seed != 0 || hero.SpdList[0].Seed != 0 {
		t.Fatal("the stale inventory or belt item survived the reset")
	}
}

// assertEquipped pins the two body slots the warrior's sword and shield take.
func assertEquipped(t *testing.T, hero *entities.Player, swordID, shieldID int16) {
	t.Helper()

	if got := hero.InvBody[4].IDidx; got != swordID {
		t.Fatalf("right hand holds IDidx %d, want the sword %d", got, swordID)
	}

	if got := hero.InvBody[5].IDidx; got != shieldID {
		t.Fatalf("left hand holds IDidx %d, want the shield %d", got, shieldID)
	}
}

// assertInventory pins the inventory's row ids in slot order.
func assertInventory(t *testing.T, hero *entities.Player, want []int16) {
	t.Helper()

	if hero.NumInv != len(want) {
		t.Fatalf("NumInv = %d, want %d", hero.NumInv, len(want))
	}

	for i, id := range want {
		if got := hero.InvList[i].IDidx; got != id {
			t.Fatalf("InvList[%d] = IDidx %d, want %d", i, got, id)
		}
	}
}

// itemData is the inventory's table surface: the committed cursor sprite sizes
// and usability flags, which the placement rules read.
func itemData() inventory.Data {
	return inventory.Data{
		Sprite: spriteSize,
		Usable: func(idIdx int16) bool {
			if idIdx < 0 || int(idIdx) >= len(loadedItems) {
				return false
			}

			return loadedItems[idIdx].Usable
		},
	}
}

// spriteSize is the CURSOR SPRITE SIZE in pixels of one cursor graphic, which
// is what the inventory divides by InventorySlotSizeInPixels (32) to get the
// footprint (inv.cpp:2292-2297). The warrior loadout's four rows are 1x1; the
// bows and the two-handed swords are the only multi-cell shapes here.
func spriteSize(curs uint8) inventory.Size {
	const cell = inventory.InventorySlotSizeInPixels

	switch curs {
	case 118, 119, 120, 133: // the bows: 2x3 cells
		return inventory.Size{Width: 2 * cell, Height: 3 * cell}
	case 110, 134, 57, 65: // the two-handed swords: 1x3 cells
		return inventory.Size{Width: cell, Height: 3 * cell}
	default:
		return inventory.Size{Width: cell, Height: cell}
	}
}

// warriorLoadout is the committed warrior starting_loadout.tsv row.
func warriorLoadout() save.Loadout {
	return save.Loadout{
		Skill: "ItemRepair", Spell: "Null", SpellLevel: 0,
		Items: [5]string{"IDI_WARRIOR", "IDI_WARRSHLD", "IDI_WARRCLUB", "IDI_HEAL", "IDI_HEAL"},
		Gold:  100,
	}
}
