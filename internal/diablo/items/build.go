package items

import (
	"errors"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// errNoDroppedItem is the plan that reports no drop.
var errNoDroppedItem = errors.New("plan reports no dropped item")

// Build projects one generator plan onto the engine's Item entity: the 1:1
// field write of GetItemAttrs (items.cpp:2331-2392) plus the GetItemBonus /
// GetUniqueItem results the plan carries (through SetupPlan), the item's own
// seed and create-info word (items.cpp:3270-3283), and SetupItem's animation
// reset (:3189-3193, which the engine's animation layer owns — no field here).
//
// Every field cites the line that writes it. The entity's fixed10_6 and int16
// widths are the entity's own port decisions (entities.Item); the save writer
// widens at write time.
func Build(items []itemdat.ItemData, plan itemgen.MonsterItem, seed uint32) (entities.Item, error) {
	if !plan.Dropped || plan.Plan.ItemIndex == itemgen.ItemNone || plan.Plan.NoDrop {
		return entities.Item{}, errNoDroppedItem
	}

	if plan.Plan.ItemIndex < 0 || plan.Plan.ItemIndex >= len(items) {
		return entities.Item{}, fmt.Errorf("item index %d outside %d rows: %w",
			plan.Plan.ItemIndex, len(items), errNoDroppedItem)
	}

	row := items[plan.Plan.ItemIndex]

	return buildImage(row, plan.Setup, plan.Plan.ItemIndex, seed)
}

// buildImage is the field block GetItemAttrs writes from the base row
// (items.cpp:3131-3158), with the plan's own results over it.
//
//nolint:funlen // the field block mirrors GetItemAttrs one-to-one.
func buildImage(row itemdat.ItemData, setup itemgen.SetupPlan, index int, seed uint32) (entities.Item, error) {
	it, err := ordinal(itemTypeOrdinals, row.ItemType)
	if err != nil {
		return entities.Item{}, fmt.Errorf("itemType %q: %w", row.ItemType, err)
	}

	loc, err := ordinal(equipTypeOrdinals, row.EquipType)
	if err != nil {
		return entities.Item{}, fmt.Errorf("equipType %q: %w", row.EquipType, err)
	}

	class, err := ordinal(classOrdinals, row.Class)
	if err != nil {
		return entities.Item{}, fmt.Errorf("class %q: %w", row.Class, err)
	}

	miscID := row.MiscID
	if setup.MiscID != "" {
		miscID = setup.MiscID
	}
	misc, err := ordinal(miscIDOrdinals, miscID)
	if err != nil {
		return entities.Item{}, fmt.Errorf("miscId %q: %w", miscID, err)
	}

	cursor, err := cursorOrdinal(row.CursorGraphic)
	if err != nil {
		return entities.Item{}, err
	}

	image := entities.Item{
		// _itype: items.cpp:3134.
		Itype: it,
		// _iCurs: :3135, then the unique graphic override (:1464-1465) the plan
		// carries in Cursor.
		Curs: itemCurs(cursor, setup),
		// _iName / _iIName: :3136-3137, then the affix or unique name.
		Name:  fixedName(row.Name),
		IName: fixedName(setupName(row, setup)),
		// _iLoc: :3138.
		Loc: loc,
		// _iClass: :3139.
		Class: class,
		// _iMinDam / _iMaxDam: :3140-3141.
		MinDam: uint8(row.MinDamage),
		MaxDam: uint8(row.MaxDamage),
		AC:     itemAC(row, setup),
		// _iMiscId: :3144.
		MiscId: misc,
		// _iSpell: :3145, then the staff walk's assignment (:1240-1242).
		Spell: int32(setup.Spell),
		// _iMagical / _ivalue / _iIvalue: :3146-3148, then the plan's quality
		// and its staff share or re-price (:1271-1275, :1226-1227).
		Magical: qualityNormal,
		Value:   setupValue(row, setup),
		Ivalue:  setup.Ivalue,
		// _iDurability / _iMaxDur: :3149-3150, then ItemRndDur's jitter
		// (:1475-1478) on the durability word only.
		Durability: setupDurability(row, setup),
		MaxDur:     row.Durability,
		// _iMinStr / _iMinMag / _iMinDex: :3151-3153, the staff's raised magic
		// requirement over the row's own.
		MinStr: int8(row.MinStrength),
		MinMag: uint8(max(row.MinMagic, setup.MinMagic)),
		MinDex: int8(row.MinDexterity),
		// _iPrePower / _iSufPower: :3157-3158 (IPL_INVALID = -1), then the affix
		// identities.
		PrePower: prePower(setup),
		SufPower: sufPower(setup),
		// _iSeed and _iCreateInfo: SetupAllItems' first writes
		// (items.cpp:3270-3283).
		Seed:       seed,
		CreateInfo: uint16(setup.CreateInfo),
		// dwBuff: :3155-3156 for Hellfire plus the plan's uid-offset stamp.
		Buff: uint32(setup.Buff),
		// IDidx: :3154 — InitializeItem and GetItemAttrs both assign the
		// enum value they were handed, which for a starting item is the
		// row's own index in the corpus.
		IDidx: int16(index),
		// _iCharges / _iMaxCharges: :2950-2954 for staffs, then the staff
		// walk's roll.
		Charges:    setup.Charges,
		MaxCharges: setup.Charges,
	}

	applyQuality(&image, setup.Quality)
	applyPowers(&image, setup)
	applyDropAnimation(&image)

	return image, nil
}

// itemAC returns the plan roll or the row floor.
func itemAC(row itemdat.ItemData, setup itemgen.SetupPlan) int16 {
	if setup.ACSet {
		return int16(setup.AC)
	}

	return int16(row.MinArmor)
}

// itemCurs applies the plan cursor overrides to the row cursor.
func itemCurs(base uint8, setup itemgen.SetupPlan) uint8 {
	if setup.GoldCursor != 0 {
		return uint8(setup.GoldCursor)
	}
	if setup.Cursor != "" {
		if curs, err := cursorOrdinal(setup.Cursor); err == nil {
			return curs
		}
	}

	return base
}

// applyDropAnimation starts a dropped item unselectable on frame zero.
func applyDropAnimation(image *entities.Item) {
	frames := dropFrames(image.Curs)
	image.AnimFlag = true
	image.SelectionRegion = 0
	image.AnimInfo.SetNewAnimation(frames, 1, animation.NewAnimationOptions{
		Flags:                       animation.FlagProcessAnimationPending,
		DistributeFramesBeforeFrame: frames,
	})
}

// applyQuality stamps the plan's quality onto _iMagical.
func applyQuality(image *entities.Item, quality int) {
	switch quality {
	case itemgen.QualityMagic:
		image.Magical = qualityMagic
	case itemgen.QualityUnique:
		image.Magical = qualityUnique
	default:
		image.Magical = qualityNormal
	}
}

// applyPowers writes the rolled modifier words onto the item: the _iPL* block
// SaveItemPower produced (items.cpp:701-928) and the unique identity
// (:1454-1475).
func applyPowers(image *entities.Item, setup itemgen.SetupPlan) {
	for _, power := range setup.Powers {
		image.PLToHit = clampInt16(int(image.PLToHit) + power.ToHit)
		image.PLMana = clampInt16(int(image.PLMana) + power.PlayerMana)
		image.PLHP = clampInt16(int(image.PLHP) + power.PlayerHP)
	}

	if setup.UID >= 0 {
		image.Uid = setup.UID
	}
}

// prePower is _iPrePower: the prefix affix's identity, IPL_INVALID (-1) without
// one (items.cpp:3157).
func prePower(setup itemgen.SetupPlan) int8 {
	if setup.Prefix == nil {
		return -1
	}

	return affixPower(setup.Prefix)
}

// sufPower is _iSufPower: the suffix affix's identity (items.cpp:3158).
func sufPower(setup itemgen.SetupPlan) int8 {
	if setup.Suffix == nil {
		return -1
	}

	return affixPower(setup.Suffix)
}

// affixPower is the item_effect_type ordinal of an affix power name; the
// committed tables carry IPL_* spellings and the entity keeps the byte.
func affixPower(affix *itemgen.Affix) int8 {
	return itemEffectOrdinal(affix.Power)
}

// setupName is GetItemAttrs' base name with the plan's affix or unique name
// over it (:3136-3137 then :1464-1465, :1226).
func setupName(row itemdat.ItemData, setup itemgen.SetupPlan) string {
	if setup.Name != "" {
		return setup.Name
	}

	return row.Name
}

// setupValue is _ivalue: the base value, the staff share the plan added, or the
// CalcItemValue result once an affix landed (:1271-1275, :1226-1227).
func setupValue(row itemdat.ItemData, setup itemgen.SetupPlan) int {
	if setup.Value != 0 {
		return setup.Value
	}

	return row.Value
}

// setupDurability is _iDurability: the row's durability jittered by ItemRndDur,
// or the row's own value when the plan did not roll one (:1475-1478).
func setupDurability(row itemdat.ItemData, setup itemgen.SetupPlan) int {
	if setup.Durability != 0 {
		return setup.Durability
	}

	return row.Durability
}

// fixedName copies a name into the fixed buffer SaveItem writes as 64 bytes
// (items.h:35). CopyUtf8 truncates a longer name, and so does this.
func fixedName(name string) [entities.ItemNameLength]byte {
	var out [entities.ItemNameLength]byte
	copy(out[:], name)

	return out
}

// clampInt16 keeps an accumulated bonus inside the int16 field's range.
func clampInt16(value int) int16 {
	if value > 32767 {
		return 32767
	}

	if value < -32768 {
		return -32768
	}

	return int16(value)
}
