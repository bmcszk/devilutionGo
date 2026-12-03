package persist_test

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// TestItemSaveFromEntitiesRoundTripsThroughPackItem pins the projection against
// the hero-file record: the fields PackItem keeps survive the widening, so a
// floor item and a packed item agree about the same entity.
func TestItemSaveFromEntitiesRoundTripsThroughPackItem(t *testing.T) {
	// given one live item with every field PackItem carries set
	item := populatedItem()

	// when it is projected onto the save record and packed back
	save := persist.ItemSaveFromEntities(item)
	packed := persist.PackItem(item, persist.PackEnv{})
	unpacked, err := persist.UnpackItem(packed, persist.PackEnv{})
	if err != nil {
		t.Fatalf("UnpackItem: %v", err)
	}

	// then the seed, the create-info word and the identity survived both paths
	assertSameIdentity(t, save, unpacked, item)

	// and it encodes at the mode's own stride
	if got := len(save.Encode(persist.GameMode{})); got != persist.SaveItemSize(persist.GameMode{}) {
		t.Fatalf("encoded record = %d bytes, want %d", got, persist.SaveItemSize(persist.GameMode{}))
	}
}

// TestItemSaveFromEntitiesCopiesTheStatFields pins the field-by-field copy for
// the stat block a chest or a monster's drop rolls.
func TestItemSaveFromEntitiesCopiesTheStatFields(t *testing.T) {
	// given one item with the stat block set
	item := populatedItem()

	// when it is projected
	save := persist.ItemSaveFromEntities(item)

	// then every stat field matches (the widths differ, the values do not)
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"MinDam", int(save.MinDam), int(item.MinDam)},
		{"MaxDam", int(save.MaxDam), int(item.MaxDam)},
		{"AC", int(save.AC), int(item.AC)},
		{"Durability", int(save.Durability), item.Durability},
		{"MaxDur", int(save.MaxDur), item.MaxDur},
		{"Charges", int(save.Charges), item.Charges},
		{"MaxCharges", int(save.MaxCharges), item.MaxCharges},
		{"Value", int(save.Value), item.Value},
		{"Ivalue", int(save.IValue), item.Ivalue},
		{"PLDam", int(save.PLDam), int(item.PLDam)},
		{"PLToHit", int(save.PLToHit), int(item.PLToHit)},
		{"PLAC", int(save.PLAC), int(item.PLAC)},
		{"PLMana", int(save.PLMana), int(item.PLMana)},
		{"PLHP", int(save.PLHP), int(item.PLHP)},
		{"UniqueItem", int(save.UniqueItem), item.Uid},
		{"VAdd1", int(save.VAdd1), item.VAdd1},
		{"IDIdx", int(save.IDIdx), int(item.IDidx)},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}

	// and the names came across byte for byte
	if !bytes.Equal(save.Name[:], item.Name[:]) || !bytes.Equal(save.IName[:], item.IName[:]) {
		t.Fatal("the name buffers did not survive the projection")
	}
}

// populatedItem is one live item with every field the save record carries.
func populatedItem() entities.Item {
	item := entities.Item{
		Seed: 2010246970, CreateInfo: 1, Itype: 1, Curs: 64, Loc: 1, Class: 1,
		MinDam: 2, MaxDam: 6, AC: 0, MiscId: 0, Value: 200, Ivalue: 230,
		Durability: 23, MaxDur: 24, Charges: 0, MaxCharges: 0,
		PLDam: 3, PLToHit: 4, PLAC: 5, PLMana: 6, PLHP: 7,
		Uid: -1, VAdd1: 8, VMult1: 9, VAdd2: 10, VMult2: 11,
		IDidx: 1, Identified: true, StatFlag: true, Buff: 1,
	}
	copy(item.Name[:], "Short Sword")
	copy(item.IName[:], "Short Sword of the Bear")
	item.Position.X, item.Position.Y = 64, 47

	return item
}

// assertSameIdentity pins the three fields both item records carry.
func assertSameIdentity(t *testing.T, save persist.ItemSave, unpacked, item entities.Item) {
	t.Helper()

	if save.Seed != item.Seed || unpacked.Seed != item.Seed {
		t.Fatalf("seed = %d / %d, want the entity's %d", save.Seed, unpacked.Seed, item.Seed)
	}

	if int16(save.CreateInfo) != int16(item.CreateInfo) || unpacked.CreateInfo != item.CreateInfo {
		t.Fatalf("create-info = %#x / %#x, want the entity's %#x",
			save.CreateInfo, unpacked.CreateInfo, item.CreateInfo)
	}

	if save.Curs != int32(item.Curs) || save.MiscID != int32(item.MiscId) {
		t.Fatalf("curs/misc = (%d,%d), want (%d,%d)", save.Curs, save.MiscID, item.Curs, item.MiscId)
	}
}
