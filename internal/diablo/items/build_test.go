package items_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// TestBuildProjectsTheBaseRowOneToOne pins GetItemAttrs' field block
// (items.cpp:3131-3158) for one plan: every field the entity carries comes from
// the row or from SetupAllItems' own writes, and nothing is invented.
func TestBuildProjectsTheBaseRowOneToOne(t *testing.T) {
	// given a sword row and a plan that setup left at its base values
	rows := []itemdat.ItemData{swordRow()}
	plan := itemgen.MonsterItem{
		Dropped: true,
		Plan:    itemgen.DropPlan{ItemIndex: 0, Level: 1},
		Setup: itemgen.SetupPlan{
			CreateInfo: 1 | itemgen.CreateInfoUper1, Quality: itemgen.QualityNormal,
			Value: 200, Ivalue: 200, Durability: 23,
		},
	}

	// when the plan is projected onto the entity
	item, err := items.Build(rows, plan, 2010246970)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// then the row's identity and stats landed, with the plan's own words
	assertSwordImage(t, item)
}

// TestBuildUnknownEnumIsAnError pins the ordinal tables' fail-closed answer: a
// corpus cell that names no upstream ordinal is an error, never a silent zero
// that would put the field in the wrong enum slot.
func TestBuildUnknownEnumIsAnError(t *testing.T) {
	// given a row whose itemType cell names nothing upstream
	row := swordRow()
	row.ItemType = "Lasergun"
	plan := itemgen.MonsterItem{
		Dropped: true, Plan: itemgen.DropPlan{ItemIndex: 0, Level: 1},
		Setup: itemgen.SetupPlan{CreateInfo: 1},
	}

	// when the plan is projected
	_, err := items.Build([]itemdat.ItemData{row}, plan, 0)

	// then the projection refuses instead of guessing
	if err == nil {
		t.Fatal("Build = nil error for an unknown itemType, want a refusal")
	}
}

// TestBuildRefusesAPlanWithoutADrop pins the empty-plan refusal: a decision that
// dropped nothing has no image to project.
func TestBuildRefusesAPlanWithoutADrop(t *testing.T) {
	// given a plan that reports no drop
	plan := itemgen.MonsterItem{Dropped: false, Plan: itemgen.DropPlan{ItemIndex: -1}}

	// when it is projected
	_, err := items.Build([]itemdat.ItemData{swordRow()}, plan, 0)

	// then the projection refuses
	if err == nil {
		t.Fatal("Build = nil error for a plan without a drop, want a refusal")
	}
}

// TestBuildRefusesAnIndexPastThePool pins the bounds guard: the plan must name a
// row the pool holds.
func TestBuildRefusesAnIndexPastThePool(t *testing.T) {
	// given a plan naming row 3 of a one-row pool
	plan := itemgen.MonsterItem{
		Dropped: true, Plan: itemgen.DropPlan{ItemIndex: 3, Level: 1},
		Setup: itemgen.SetupPlan{CreateInfo: 1},
	}

	// when it is projected
	_, err := items.Build([]itemdat.ItemData{swordRow()}, plan, 0)

	// then the projection refuses
	if err == nil {
		t.Fatal("Build = nil error for an out-of-range index, want a refusal")
	}
}

// TestBuildLeavesTheRawFieldsForTheSaveWriter pins the split between the entity
// image and the SaveItem remap: Build writes the ORDINALS the entity carries
// (Itype, Curs, Loc, MiscId) and the save writer maps IDidx to the _iMappingId
// column, so the two halves never both claim the same field.
func TestBuildLeavesTheRawFieldsForTheSaveWriter(t *testing.T) {
	// given the buckler row and a plan at its base values
	rows := []itemdat.ItemData{shieldRow()}
	plan := itemgen.MonsterItem{
		Dropped: true, Plan: itemgen.DropPlan{ItemIndex: 0, Level: 1},
		Setup: itemgen.SetupPlan{CreateInfo: 1, Value: 30, Ivalue: 30, Durability: 15},
	}

	// when it is projected
	item, err := items.Build(rows, plan, 431895297)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// then the shield's identity landed as the ordinals the entity holds
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"Itype (Shield)", int(item.Itype), 5},
		{"Curs (BUCKLER)", int(item.Curs), 83},
		{"Loc (Armor)", int(item.Loc), 3},
		{"Class (Armor)", int(item.Class), 2},
		{"AC (row iMinAC)", int(item.AC), 3},
		{"Durability", item.Durability, 15},
		{"MaxDur", item.MaxDur, 16},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

// assertSwordImage pins every field the projection writes for the sword case.
// TestBuildStartsTheDropAnimation pins a fresh drop's starting animation.
func TestBuildStartsTheDropAnimation(t *testing.T) {
	// given a gold plan over the gold row
	rows := []itemdat.ItemData{
		{
			ID:            "IDI_GOLD",
			Name:          "Gold",
			Class:         "Gold",
			EquipType:     "Unequippable",
			ItemType:      "Gold",
			MiscID:        "NONE",
			Spell:         "Null",
			CursorGraphic: "GOLD_SMALL",
			Value:         0,
		},
	}
	plan := itemgen.MonsterItem{
		Dropped: true, Plan: itemgen.DropPlan{ItemIndex: 0, Level: 1},
		Setup: itemgen.SetupPlan{CreateInfo: 1, Value: 7, Ivalue: 0, ACSet: true, AC: 0, GoldCursor: 4},
	}

	// when it is projected
	item, err := items.Build(rows, plan, 12345)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// then the drop animation starts at frame 0 on the gold row's 10 frames
	if !item.AnimFlag || item.AnimInfo.CurrentFrame != 0 || item.AnimInfo.NumberOfFrames != 10 ||
		item.AnimInfo.TicksPerFrame != 1 {
		t.Fatalf("anim = flag %v frame %d/%d ticks %d, want animating 0/10 at 1",
			item.AnimFlag, item.AnimInfo.CurrentFrame, item.AnimInfo.NumberOfFrames, item.AnimInfo.TicksPerFrame)
	}
	if item.SelectionRegion != 0 {
		t.Fatalf("selectionRegion = %d, want None while dropping", item.SelectionRegion)
	}
	if item.Value != 7 || item.Ivalue != 0 {
		t.Fatalf("value/ivalue = %d/%d, want gold _ivalue 7 and base _iIvalue 0", item.Value, item.Ivalue)
	}
}

func assertSwordImage(t *testing.T, item entities.Item) {
	t.Helper()

	checks := []struct {
		name string
		got  int
		want int
	}{
		{"Itype (Sword)", int(item.Itype), 1},
		{"Curs (SHORT_SWORD)", int(item.Curs), 64},
		{"Loc (One-handed)", int(item.Loc), 1},
		{"Class (Weapon)", int(item.Class), 1},
		{"MinDam", int(item.MinDam), 2},
		{"MaxDam", int(item.MaxDam), 6},
		{"AC", int(item.AC), 0},
		{"MiscId (NONE)", int(item.MiscId), 0},
		{"Magical (normal)", int(item.Magical), 0},
		{"Value", item.Value, 200},
		{"Ivalue", item.Ivalue, 200},
		{"Durability", item.Durability, 23},
		{"MaxDur", item.MaxDur, 24},
		{"MinStr", int(item.MinStr), 0},
		{"PrePower (IPL_INVALID)", int(item.PrePower), -1},
		{"SufPower (IPL_INVALID)", int(item.SufPower), -1},
		{"IDidx", int(item.IDidx), 0},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}

	if item.Seed != 2010246970 {
		t.Fatalf("Seed = %d, want the plan's own seed 2010246970", item.Seed)
	}

	if item.CreateInfo != 1|itemgen.CreateInfoUper1 {
		t.Fatalf("CreateInfo = %#x, want %#x", item.CreateInfo, 1|itemgen.CreateInfoUper1)
	}

	if got := cString(item.Name[:]); got != "Short Sword" {
		t.Fatalf("Name = %q, want %q", got, "Short Sword")
	}

	if got := cString(item.IName[:]); got != "Short Sword" {
		t.Fatalf("IName = %q, want %q", got, "Short Sword")
	}
}

// cString trims a fixed 64-byte name buffer at its first NUL.
func cString(name []byte) string {
	for i, b := range name {
		if b == 0 {
			return string(name[:i])
		}
	}

	return string(name)
}

// swordRow is the committed short-sword row shape: a one-handed weapon with the
// warrior's starting damage band (itemdat.tsv row IDI_WARRIOR).
func swordRow() itemdat.ItemData {
	return itemdat.ItemData{
		ID: "IDI_WARRIOR", Class: "Weapon", EquipType: "One-handed",
		CursorGraphic: "SHORT_SWORD", ItemType: "Sword", MiscID: "NONE",
		Name: "Short Sword", ShortName: "Sword", Durability: 24,
		MinDamage: 2, MaxDamage: 6, Value: 200,
	}
}

// shieldRow is the buckler row shape (IDI_WARRSHLD).
func shieldRow() itemdat.ItemData {
	return itemdat.ItemData{
		ID: "IDI_WARRSHLD", Class: "Armor", EquipType: "Armor",
		CursorGraphic: "BUCKLER", ItemType: "Shield", MiscID: "NONE",
		Name: "Buckler", ShortName: "Buckler", Durability: 16,
		MinArmor: 3, MaxArmor: 3, Value: 30,
	}
}
