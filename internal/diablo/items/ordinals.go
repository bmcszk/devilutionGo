package items

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
)

// cursorDefault is ICURS_DEFAULT (tables/itemdat.h:286): uint8 -1, the "keep
// the base graphic" sentinel.
const cursorDefault uint8 = 0xFF

// errUnknownEnum is an itemdat cell the ordinal tables do not name. The
// committed corpus makes it impossible (every cell is checked by the data-audit
// gate); it is an error rather than a silent zero so a future table row cannot
// shift a field into the wrong enum slot.
var errUnknownEnum = errors.New("itemdat cell names no upstream ordinal")

// The enum tables the itemdat corpus spells by name. Every value is the upstream
// ordinal, so an entity carries the number the C++ struct carries and the save
// writer needs no lookup of its own.
//
// Sources: item_class and item_equip_type (tables/itemdat.h:89-108),
// item_misc_id (:433-490), ItemType (:290-306), item_quality (items.h:43-47),
// item_cursor_graphic (:112-250), item_effect_type (:519-601).
//
//nolint:misspell // IPL_LIGHTRES is upstream's spelling (tables/itemdat.h:529).
var (
	// classOrdinals is itemdat's `class` column.
	classOrdinals = map[string]uint8{
		"None": 0, "Weapon": 1, "Armor": 2, "Misc": 3, "Gold": 4, "Quest": 5,
	}
	// equipTypeOrdinals is itemdat's `equipType` column.
	equipTypeOrdinals = map[string]int8{
		"None": 0, "One-handed": 1, "Two-handed": 2, "Armor": 3, "Helm": 4,
		"Ring": 5, "Amulet": 6, "Unequippable": 7, "Belt": 8,
	}
	// itemTypeOrdinals is itemdat's `itemType` column.
	itemTypeOrdinals = map[string]int8{
		"Misc": 0, "Sword": 1, "Axe": 2, "Bow": 3, "Mace": 4, "Shield": 5,
		"LightArmor": 6, "Helm": 7, "MediumArmor": 8, "HeavyArmor": 9,
		"Staff": 10, "Gold": 11, "Ring": 12, "Amulet": 13,
	}
	// miscIDOrdinals is itemdat's `miscId` column.
	miscIDOrdinals = map[string]int8{
		"NONE": 0, "FULLHEAL": 2, "HEAL": 3, "MANA": 6, "FULLMANA": 7,
		"ELIXSTR": 10, "ELIXMAG": 11, "ELIXDEX": 12, "ELIXVIT": 13,
		"REJUV": 18, "FULLREJUV": 19, "SCROLL": 21, "SCROLLT": 22,
		"STAFF": 23, "BOOK": 24, "RING": 25, "AMULET": 26, "UNIQUE": 27,
		"OILOF": 29, "OILACC": 30, "OILMAST": 31, "OILSHARP": 32,
		"OILDEATH": 33, "OILSKILL": 34, "OILBSMTH": 35, "OILFORT": 36,
		"OILPERM": 37, "OILHARD": 38, "OILIMP": 39, "MAPOFDOOM": 41,
		"EAR": 42, "SPECELIX": 43, "RUNEF": 46, "RUNEL": 47, "GR_RUNEL": 48,
		"GR_RUNEF": 49, "RUNES": 50, "AURIC": 52, "NOTE": 53, "ARENAPOT": 54,
	}
	// itemEffectOrdinals is itemdat's IPL_* spelling of item_effect_type. The
	// entity keeps _iPrePower/_iSufPower as this byte and the save writes it
	// unchanged, so the table is a pass-through and nothing more.
	itemEffectOrdinals = map[string]int8{
		"TOHIT": 0, "TOHIT_CURSE": 1, "DAMP": 2, "DAMP_CURSE": 3, "TOHIT_DAMP": 4,
		"TOHIT_DAMP_CURSE": 5, "ACP": 6, "ACP_CURSE": 7, "FIRERES": 8, "LIGHTRES": 9,
		"MAGICRES": 10, "ALLRES": 11, "SPLLVLADD": 14, "CHARGES": 15, "FIREDAM": 16,
		"LIGHTDAM": 17, "STR": 19, "STR_CURSE": 20, "MAG": 21, "MAG_CURSE": 22,
		"DEX": 23, "DEX_CURSE": 24, "VIT": 25, "VIT_CURSE": 26, "ATTRIBS": 27,
		"ATTRIBS_CURSE": 28, "GETHIT_CURSE": 29, "GETHIT": 30, "LIFE": 31, "LIFE_CURSE": 32,
		"MANA": 33, "MANA_CURSE": 34, "DUR": 35, "DUR_CURSE": 36, "INDESTRUCTIBLE": 37,
		"LIGHT": 38, "LIGHT_CURSE": 39, "MULT_ARROWS": 41, "FIRE_ARROWS": 42, "LIGHT_ARROWS": 43,
		"THORNS": 45, "NOMANA": 46, "FIREBALL": 50, "ABSHALFTRAP": 52, "KNOCKBACK": 53,
		"STEALMANA": 55, "STEALLIFE": 56, "TARGAC": 57, "FASTATTACK": 58, "FASTRECOVER": 59,
		"FASTBLOCK": 60, "DAMMOD": 61, "RNDARROWVEL": 62, "SETDAM": 63, "SETDUR": 64,
		"NOMINSTR": 65, "SPELL": 66, "ONEHAND": 68, "3XDAMVDEM": 69, "ALLRESZERO": 70,
		"DRAINLIFE": 72, "RNDSTEALLIFE": 73, "SETAC": 75, "ADDACLIFE": 76, "ADDMANAAC": 77,
		"AC_CURSE": 79, "FIRERES_CURSE": 80, "LIGHTRES_CURSE": 81, "MAGICRES_CURSE": 82, "DEVASTATION": 84,
		"DECAY": 85, "PERIL": 86, "JESTERS": 87, "CRYSTALLINE": 88, "DOPPELGANGER": 89,
		"ACDEMON": 90, "ACUNDEAD": 91, "MANATOLIFE": 92, "LIFETOMANA": 93,
	}
	// cursorOrdinals is itemdat's `cursorGraphic` column over
	// item_cursor_graphic (tables/itemdat.h:112-250).
	cursorOrdinals = map[string]uint8{
		"POTION_OF_FULL_MANA": 0, "SCROLL_OF": 1, "GOLD_SMALL": 4,
		"GOLD_MEDIUM": 5, "GOLD_LARGE": 6, "THE_BLEEDER": 8, "BRAMBLE": 9,
		"RING_OF_TRUTH": 10, "RING_OF_REGHA": 11, "RING": 12,
		"RING_OF_ENGAGEMENT": 13, "CONSTRICTING_RING": 14,
		"SPECTRAL_ELIXIR": 15, "ARENA_POTION": 16, "GOLDEN_ELIXIR": 17,
		"EMPYREAN_BAND": 18, "EAR_SORCERER": 19, "EAR_WARRIOR": 20,
		"EAR_ROGUE": 21, "BLOOD_STONE": 25, "OIL": 30,
		"ELIXIR_OF_VITALITY": 31, "POTION_OF_HEALING": 32,
		"POTION_OF_FULL_REJUVENATION": 33, "ELIXIR_OF_MAGIC": 34,
		"POTION_OF_FULL_HEALING": 35, "ELIXIR_OF_DEXTERITY": 36,
		"POTION_OF_REJUVENATION": 37, "ELIXIR_OF_STRENGTH": 38,
		"POTION_OF_MANA": 39, "BRAIN": 40, "OPTIC_AMULET": 44, "AMULET": 45,
		"WIZARDSPIKE": 50, "DAGGER": 51, "BLACK_RAZOR": 53,
		"GONNAGALS_DIRK": 54, "BLADE": 56, "BASTARD_SWORD": 57,
		"THE_EXECUTIONERS_BLADE": 58, "MACE": 59, "LONG_SWORD": 60,
		"BROAD_SWORD": 61, "FALCHION": 62, "MORNING_STAR": 63,
		"SHORT_SWORD": 64, "CLAYMORE": 65, "CLUB": 66, "SABRE": 67,
		"GRYPHONS_CLAW": 68, "SPIKED_CLUB": 70, "SCIMITAR": 72,
		"FULL_HELM": 75, "MAGIC_ROCK": 76, "HELM_OF_SPIRITS": 77,
		"THE_UNDEAD_CROWN": 78, "ROYAL_CIRCLET": 79, "FOOLS_CREST": 80,
		"HARLEQUIN_CREST": 81, "HELM": 82, "BUCKLER": 83, "VEIL_OF_STEEL": 85,
		"BOOK_GREY": 86, "BOOK_RED": 87, "BOOK_BLUE": 88,
		"BLACK_MUSHROOM": 89, "SKULL_CAP": 90, "CAP": 91,
		"TORN_FLESH_OF_SOULS": 92, "THINKING_CAP": 93, "CROWN": 95,
		"MAP_OF_THE_STARS": 96, "FUNGAL_TOME": 97, "GREAT_HELM": 98,
		"OVERLORDS_HELM": 99, "BATTLE_AXE": 101, "HUNTERS_BOW": 102,
		"FIELD_PLATE": 103, "STONECLEAVER": 104, "SMALL_SHIELD": 105,
		"CLEAVER": 106, "STUDDED_LEATHER_ARMOR": 107, "DEADLY_HUNTER": 108,
		"SHORT_STAFF": 109, "TWO_HANDED_SWORD": 110, "CHAIN_MAIL": 111,
		"SMALL_AXE": 112, "KITE_SHIELD": 113, "SCALE_MAIL": 114,
		"WAR_STAFF": 124, "TAVERN_SIGN": 126, "HARD_LEATHER_ARMOR": 127,
		"RAGS": 128, "QUILTED_ARMOR": 129, "FLAIL": 131,
		"TOWER_SHIELD": 132, "COMPOSITE_BOW": 133, "GREAT_SWORD": 134,
		"LEATHER_ARMOR": 135, "SPLINT_MAIL": 136, "ROBE": 137,
		"THE_RAINBOW_CLOAK": 138, "ANVIL_OF_FURY": 140, "BROAD_AXE": 141,
		"LARGE_AXE": 142, "GREAT_AXE": 143, "AXE": 144,
		"BLACKOAK_SHIELD": 146, "LARGE_SHIELD": 147, "GOTHIC_SHIELD": 148,
		"CLOAK": 149, "CAPE": 150, "FULL_PLATE_MAIL": 151,
		"GOTHIC_PLATE": 152, "BREAST_PLATE": 153, "RING_MAIL": 154,
		"STAFF_OF_LAZARUS": 155, "ARKAINES_VALOR": 157, "THE_NEEDLER": 158,
		"NAJS_LIGHT_PLATE": 159, "THE_GRIZZLY": 160, "FLAMBEAU": 209,
		"GNAT_STING": 210, "BLITZEN": 219, "DEMON_PLATE_ARMOR": 225,
		"BOVINE": 226, "SHORT_BOW": 118, "LONG_BATTLE_BOW": 119,
		"LONG_WAR_BOW": 120, "WAR_HAMMER": 121, "MAUL": 122,
		"LONG_STAFF": 123, "SHORT_WAR_BOW": 165, "COMPOSITE_STAFF": 166,
		"SHORT_BATTLE_BOW": 167, "AURIC_AMULET": 180, "RUNE_BOMB": 187,
		"THEODORE": 188, "TORN_NOTE_1": 189, "TORN_NOTE_2": 190,
		"TORN_NOTE_3": 191, "RECONSTRUCTED_NOTE": 192, "RUNE_OF_FIRE": 193,
		"GREATER_RUNE_OF_FIRE": 194, "RUNE_OF_LIGHTNING": 195,
		"GREATER_RUNE_OF_LIGHTNING": 196, "RUNE_OF_STONE": 197,
		"GREY_SUIT": 198, "BROWN_SUIT": 199,
	}
	// qualityNormal/Magic/Unique are item_quality (items.h:43-47): the values
	// itemgen's Quality words carry, in the entity's uint8 _iMagical width.
	qualityNormal = uint8(itemgen.QualityNormal)
	qualityMagic  = uint8(itemgen.QualityMagic)
	qualityUnique = uint8(itemgen.QualityUnique)
)

// cursorOrdinal resolves a cursorGraphic cell to item_cursor_graphic
// (tables/itemdat.h:112-250). An EMPTY cell is ICURS_DEFAULT (-1), which is the
// "keep the base graphic" sentinel the corpus's ear and unused rows carry.
func cursorOrdinal(name string) (uint8, error) {
	if name == "" {
		return cursorDefault, nil
	}

	value, ok := cursorOrdinals[strings.TrimPrefix(name, "ICURS_")]
	if !ok {
		return 0, fmt.Errorf("cursorGraphic %q: %w", name, errUnknownEnum)
	}

	return value, nil
}

// ordinal resolves a corpus cell through one of the name tables.
func ordinal[T int8 | uint8](table map[string]T, cell string) (T, error) {
	value, ok := table[cell]
	if !ok {
		return 0, fmt.Errorf("%q: %w", cell, errUnknownEnum)
	}

	return value, nil
}

// itemEffectOrdinal resolves an IPL_* power name to its ordinal, IPL_INVALID
// (-1) for a name the enum does not carry.
func itemEffectOrdinal(power string) int8 {
	if value, ok := itemEffectOrdinals[strings.TrimPrefix(power, "IPL_")]; ok {
		return value
	}

	return -1
}
