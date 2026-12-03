package save

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
)

// startingPlan is the generator plan a started item carries. CreateStartingItem
// does NOT roll: it calls InitializeItem and then GenerateNewSeed
// (items.cpp:2992-2997), and InitializeItem is GetItemAttrs' base copy WITHOUT
// the armor roll (:2931-2968 sets _iAC to iMinAC directly). The plan below is
// that path expressed as the generator's own plan shape, so Build has one input.
func startingPlan(rows []itemdat.ItemData, index int) itemgen.MonsterItem {
	row := rows[index]

	return itemgen.MonsterItem{
		Dropped: true,
		Plan:    itemgen.DropPlan{ItemIndex: index, UniqueIndex: itemgen.UniqueNone, OnlyGood: true},
		Setup: itemgen.SetupPlan{
			// _iCreateInfo is left zero: InitializeItem writes none
			// (items.cpp:2931-2968 never touches it), and neither
			// CF_PREGEN nor CF_ONLYGOOD is stamped on a starting item.
			CreateInfo: 0,
			Quality:    itemgen.QualityNormal,
			// _ivalue and _iIvalue are the row's value (:2960-2961).
			Value:  row.Value,
			Ivalue: row.Value,
			// _iDurability and _iMaxDur are the row's durability, unrolled
			// (:2955-2956) — ItemRndDur only runs on a spawned drop.
			Durability: row.Durability,
			// _iPrePower / _iSufPower are IPL_INVALID (:2962-2963); Build
			// writes both from the plan's absent affixes.
		},
	}
}
