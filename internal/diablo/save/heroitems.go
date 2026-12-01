// Package save is Diablo's save-record projection layer: the values the
// exporter writes that are neither live simulation state nor a codec detail.
//
// What lives here:
//
//   - heroitems.go: CreatePlrItems as DATA — the loadout a class starts with,
//     projected onto a player's inventory slots (items.cpp:3002-3050);
//   - quests.go: the SaveQuest records as a constant under shareware.
//
// What does NOT live here: the encoder itself (internal/persist owns the byte
// order) and the live simulation (internal/game owns it). This package is the
// translation between the two — and it must not import internal/persist, which
// imports THIS package for the codec.
package save

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	"github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// Loadout is one class's starting loadout (playerdat.hpp:130-145): the skill and
// the spell it starts with, the five itemdat rows it is raised holding and the
// gold it starts with. It is the committed `starting_loadout.tsv` row.
type Loadout struct {
	// Skill and Spell are the class's starting skill and spell names;
	// "Null" means none.
	Skill      string
	Spell      string
	SpellLevel int
	// Items are the five itemdat row ids, in the corpus's own order.
	Items [5]string
	// Gold is the starting gold.
	Gold int
}

// StartItemsError reports a loadout row the corpus cannot resolve.
type StartItemsError struct {
	// Row is the itemdat row id the loadout named.
	Row string
}

// starter is one CreatePlrItems run: the player, the corpus and the one seeded
// item factory.
type starter struct {
	hero    *entities.Player
	rows    []itemdat.ItemData
	seedFor func() uint32
	inv     inventory.Inv
}

// Error implements error.
func (e *StartItemsError) Error() string {
	return fmt.Sprintf("starting loadout names itemdat row %q, which the corpus does not hold", e.Row)
}

// StartItems raises one class's starting pack into a player: the port of
// CreatePlrItems (items.cpp:3002-3050) for the fields the hero's item block
// carries.
//
// The order is upstream's and it matters:
//
//  1. every equipment, inventory and belt slot is cleared and _pNumInv zeroed
//     (:3004-3020);
//  2. each loadout row is turned into an item and offered to AutoEquip, then
//     the belt, then the inventory (:3042-3045, CreateStartingItem :2992-2999);
//  3. the gold stack goes into InvList[_pNumInv], _pNumInv advances and
//     InvGrid[30] holds the 1-based slot (:3048-3056);
//  4. CalcPlrItemVals derives the player's item words (:3058).
//
// Recorded deviations, each with its home:
//
//   - the seed CreateStartingItem mints with GenerateNewSeed (:2970-2973) is NOT
//     drawn here: the caller supplies seedFor so the draw comes from the
//     session's own generator (the RNG stream decision's, C3). A nil seedFor
//     leaves every seed zero.
//   - the item rows go through internal/diablo/items.Build, so the entity's enum
//     words and the plan's affix results have one home.
//   - CalcPlrItemVals is NOT ported yet: the ten _pI* words stay zero. Home: the
//     stats slice.
func StartItems(
	hero *entities.Player, loadout Loadout, rows []itemdat.ItemData, data inventory.Data, seedFor func() uint32,
) error {
	clearSlots(hero)
	hero.NumInv = 0
	hero.Gold = 0

	chain := starter{hero: hero, rows: rows, seedFor: seedFor, inv: inventory.New(hero, data)}

	for _, rowID := range loadout.Items {
		if rowID == "" || rowID == "IDI_NONE" {
			continue
		}

		if err := chain.start(rowID); err != nil {
			return err
		}
	}

	chain.startGold(loadout.Gold)

	return nil
}

// clearSlots is CreatePlrItems' reset block (:3004-3020) for the four item
// arrays: every slot takes Item::clear's empty item, whose _itype is
// ItemType::None (-1). The Go zero value is NOT empty — its _itype is 0, the
// Misc row — so seeding the slots explicitly is what makes IsEmpty answer true.
func clearSlots(hero *entities.Player) {
	empty := inventory.EmptyItem()

	for i := range hero.InvBody {
		hero.InvBody[i] = empty
	}

	for i := range hero.InvList {
		hero.InvList[i] = empty
	}

	for i := range hero.SpdList {
		hero.SpdList[i] = empty
	}

	hero.InvGrid = [entities.InventoryGridCells]int8{}
	hero.HoldItem = empty
}

// start builds one loadout row into an item and places it the way
// CreateStartingItem does (:2992-2999): auto-equip, then belt, then inventory.
func (s starter) start(rowID string) error {
	index, ok := rowIndex(s.rows, rowID)
	if !ok {
		return &StartItemsError{Row: rowID}
	}

	var seed uint32
	if s.seedFor != nil {
		seed = s.seedFor()
	}

	item, err := items.Build(s.rows, startingPlan(s.rows, index), seed)
	if err != nil {
		return fmt.Errorf("starting item %q: %w", rowID, err)
	}

	item.StatFlag = s.inv.CanUse(item)
	s.place(item)

	return nil
}

// place is the AutoEquip || AutoPlaceItemInBelt || AutoPlaceItemInInventory
// chain (:2998). The _iStatFlag it reads is set by the caller from
// updateRequiredStatsCacheForPlayer (:4834-4849, whose only non-trivial branch
// is the spell book's magic requirement — a book is never a starting item).
func (s starter) place(item entities.Item) {
	if s.inv.AutoEquip(item) || s.inv.PlaceInBelt(item) {
		return
	}

	s.inv.Place(item)
}

// startGold is the gold block (:3048-3056): the stack lands in the next
// inventory slot, the count advances, InvGrid[30] names it and _pGold carries
// the stack's value.
func (s starter) startGold(gold int) {
	if gold <= 0 {
		return
	}

	stack := inventory.EmptyItem()
	stack.Itype = int8(inventory.ItemTypeGold)
	stack.Ivalue = gold
	stack.Curs = inventory.GoldCursor(gold)
	stack.Seed = s.nextSeed()

	s.hero.InvList[s.hero.NumInv] = stack
	s.hero.NumInv++
	s.hero.InvGrid[30] = int8(s.hero.NumInv)
	s.hero.Gold = gold
}

// nextSeed is the seed draw the gold stack takes (GenerateNewSeed).
func (s starter) nextSeed() uint32 {
	if s.seedFor == nil {
		return 0
	}

	return s.seedFor()
}

// rowIndex resolves an itemdat row id to its corpus index.
func rowIndex(rows []itemdat.ItemData, id string) (int, bool) {
	for i := range rows {
		if rows[i].ID == id {
			return i, true
		}
	}

	return 0, false
}
