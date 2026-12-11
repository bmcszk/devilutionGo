package persist

import (
	"fmt"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// UniqueItemFlagSlots is the size of the saved unique-item flag array
// (loadsave.cpp:2868-2870).
const UniqueItemFlagSlots = 128

// SessionMonster is one live monster the export freezes: the registry id the game
// stream's ActiveMonsters block carries, the monster itself, and the row-derived
// values SaveMonster reads from the data tables instead of the record
// (loadsave.cpp:1583-1610).
type SessionMonster struct {
	// ID is the registry id (0-based, assigned in placement order).
	ID uint32
	// Monster is the live entity.
	Monster entities.Monster
	// Derived is monster.level/exp/toHit/toHitSpecial for the difficulty.
	Derived MonsterDerived
}

// SessionState is the live session a save freezes, as values this package can
// read: the hero image, the level identity, the monster set and the world grids.
// It is a plain struct so the builder stays pure and the caller owns the wiring.
type SessionState struct {
	// Mode selects the magic, the level counts and the record widths.
	Mode GameMode
	// Header is the game header the caller froze (level, level type, view).
	Header GameHeader
	// Hero is the hero the session froze, as the two records the archive carries:
	// the entity plus the words and the environment the block writes but the
	// entity cannot hold. Both images are composed from it here, so the hero
	// entry and the game stream's player block cannot disagree about the same
	// hero.
	Hero PlayerRecord
	// Player is SavePlayer's own image (SavePlayerSize bytes), which is what the
	// game stream carries a hero as (loadsave.cpp:2816). It is the block with the
	// item arrays in it, so an export that leaves it empty exports a hero pack
	// where the game expects a player — the fallback exists only for the compose
	// golden, and every session supplies it.
	//
	// A caller that supplies Hero leaves this empty and the builder composes it;
	// the two are alternatives, never both (a caller-supplied image is the
	// codec-level golden's, which builds around opaque bytes).
	Player []byte
	// LevelSeed is the seed the frozen level was generated from.
	LevelSeed uint32
	// LevelType is the session's dungeon type, written for every level entry.
	LevelType int32
	// HeroTile is where the hero stands; the builder marks dPlayer there.
	HeroTile world.Tile
	// KillCounts is MonsterKillCounts as the registry holds it.
	KillCounts []int32
	// Monsters is the live monster set, in registry order.
	Monsters []SessionMonster
	// Grid is the world grid the common-section grids and dMonster come from.
	Grid *world.Grid
	// DroppedItems is the floor item set the caller encoded from the live
	// registry. It is REQUIRED: a nil pointer is an error, never a synthesized
	// blank block, because a level with seventeen items on the floor and a block
	// of zero records compare as a difference nobody can attribute.
	DroppedItems *DroppedItems
	// UniqueItemFlag is the 128-slot unique-item flag array (loadsave.cpp:2868-2870).
	// REQUIRED for the same reason: the flags are live state.
	UniqueItemFlag []bool
	// PremiumCount and PremiumLevel are the village smith's stock counters as the
	// save carries them (loadsave.cpp:2918-2919, the reference census's 6/1). They
	// are REQUIRED values, not blanks: they are compared bytes.
	PremiumCount int32
	PremiumLevel int32
	// PremiumItems is the SmithPremium record set, one blank-or-live SaveItem image
	// per slot (loadsave.cpp:2920-2924). nil writes the fixed blank slots the
	// reference file carries; the stores feature owns generating a live stock.
	PremiumItems [][]byte
	// AutomapActive and AutoMapScaleX are the stream's last two words
	// (loadsave.cpp:2925-2926): the automap toggle the session had, then the zoom
	// word. They are LOADED state — a save carries them, so an import that drops
	// them exports the zero pair and compares unequal on exactly those two keys.
	AutomapActive bool
	AutoMapScaleX int32
	// Lights is the session's dLight/dPreLight pair (world.Lights): dLight is
	// written into BOTH dLight blocks — the common section's and the dungeon
	// tail's duplicate (loadsave.cpp:2869-2873, :2909-2913) — and dPreLight into
	// its own (:2914-2916). nil writes zeros.
	Lights *world.Lights
	// AutomapView is the session's explored map, row-outer [y*DMAXX+x], the order
	// the save writes it in (loadsave.cpp:2917-2919). nil writes zeros.
	AutomapView []uint8
	// Quests is the SaveQuest set the session holds, one per giNumberQuests
	// (loadsave.cpp:2805-2807). REQUIRED: the exporter used to synthesize sixteen
	// blank records, which is wrong in every field a shareware session fixes
	// (_qlevel, _qlvltype, _qslvl, _qmsg and the two var2 marks).
	Quests []QuestSave
}

// PlayerRecord is one hero as a save freezes it: the entity, the words the
// internals table does not carry, the mode the two records are encoded in and
// the level ladder the block's _pNextExper fallback reads. It is a plain value,
// so the builder stays pure and the caller owns the wiring.
type PlayerRecord struct {
	// Player is the hero entity the block's own fields come from.
	Player entities.Player
	// Words carries the words the block writes that the entity does not hold
	// (_pAFNum, the animation widths, _pBaseToBlk and the two environment words).
	Words PlayerBlockWords
	// Mode is the game mode the two records are encoded in (the item records'
	// index remap and the hero pack's widths are the mode's).
	Mode GameMode
	// Ladder is the level ladder's next-experience-threshold, used only when
	// Words carries no _pNextExper of its own (a freshly raised hero has none).
	// nil writes the level's own zero.
	Ladder func(level int) uint32
	// Pack is a pre-encoded 1266-byte hero entry image. It is the codec-level
	// golden's shape and it is set ONLY together with SessionState.Player: a
	// caller that supplies both is comparing opaque bytes on both sides.
	Pack []byte
}

// SaveRequestFromSession builds the composer's input from a live session — the
// producer SaveGameData has been missing (loadsave.cpp:2763-2935). It is pure: no
// clock, no file, no map iteration; two calls on the same state are byte-equal.
//
// Recorded deviations, each with its home:
//
//   - Only the session's own level seed and type are known, so every entry of the
//     per-level arrays carries them and the rest stay zero. Upstream keeps one seed
//     per generated level (loadsave.cpp:2824-2827); the level-generation wave is
//     where the per-level seeds appear.
//   - The dLight/dPreLight pair and the automap view are the session's own images
//     (SessionState.Lights and AutomapView): the feeder wires world.Lights into
//     the request, so both dLight blocks and the explored map are compared bytes
//     instead of zeros. A caller that supplies neither still writes zeros, which
//     is a save level's honest answer for a session with no light state.
//   - Monster walking displacements are written as a standing monster
//     (MonsterWalking zero) because the AI wave owns them; the record's own tile
//     and hit points are the live ones.
//   - Object and light blocks are empty: no object or light registry is wired yet.
func SaveRequestFromSession(session SessionState) (SaveGameDataRequest, error) {
	hero, player, err := session.heroImages()
	if err != nil {
		return SaveGameDataRequest{}, err
	}

	if len(session.Player) != 0 && len(session.Player) != SavePlayerSize {
		return SaveGameDataRequest{}, fmt.Errorf("persist: session player block is %d bytes, want %d: %w",
			len(session.Player), SavePlayerSize, ErrShortRecord)
	}

	if session.DroppedItems == nil {
		return SaveGameDataRequest{}, fmt.Errorf("persist: session carries no dropped items: %w", ErrShortRecord)
	}

	if len(session.UniqueItemFlag) != UniqueItemFlagSlots {
		return SaveGameDataRequest{}, fmt.Errorf("persist: session unique flags are %d slots, want %d: %w",
			len(session.UniqueItemFlag), UniqueItemFlagSlots, ErrShortRecord)
	}

	counts := LevelCountsFor(session.Mode)

	premium, err := premiumImages(session, counts.SmithPremium)
	if err != nil {
		return SaveGameDataRequest{}, err
	}

	if len(session.Quests) != counts.Quests {
		return SaveGameDataRequest{}, fmt.Errorf("persist: session quests are %d records, want %d: %w",
			len(session.Quests), counts.Quests, ErrShortRecord)
	}

	request := SaveGameDataRequest{
		Mode:           session.Mode,
		Header:         session.Header,
		Hero:           hero,
		Player:         player,
		LevelSeeds:     levelSeeds(counts.Levels, session.LevelSeed),
		LevelTypes:     levelTypes(counts.Levels, session.LevelType),
		Quests:         session.Quests,
		Portals:        make([]PortalRecord, MaxPortals),
		KillCounts:     session.KillCounts,
		UniqueItemFlag: session.UniqueItemFlag,
		DroppedItems:   *session.DroppedItems,
		PremiumCount:   session.PremiumCount,
		PremiumLevel:   session.PremiumLevel,
		PremiumItems:   premium,
		AutomapActive:  session.AutomapActive,
		AutoMapScaleX:  session.AutoMapScaleX,
	}

	addMonsters(&request, session.Monsters)
	fillSessionGrids(&request, session)

	// The header's counters describe the blocks below it, so the builder derives
	// them from what it actually wrote instead of trusting the caller
	// (loadsave.cpp:2790-2800).
	request.Header.ActiveMonsters = int32(len(request.ActiveMonsters))
	request.Header.ActiveItems = int32(session.DroppedItems.ActiveCount)

	return request, nil
}

// heroImages composes the two records the archive carries for this session's hero:
// the 1266-byte PlayerPack (the HERO ENTRY's record) and SavePlayer's own
// 21680-byte block (what the game stream carries, loadsave.cpp:2816). A session
// that supplies Player directly keeps that image — the compose golden's fixture
// builds around opaque bytes — and only the ones with a PlayerRecord are composed
// here, which is why the two can never disagree when both are available.
func (s SessionState) heroImages() (hero, player []byte, err error) {
	if s.Player != nil {
		if len(s.Player) != SavePlayerSize {
			return nil, nil, fmt.Errorf("persist: session player block is %d bytes, want %d: %w",
				len(s.Player), SavePlayerSize, ErrShortRecord)
		}

		if len(s.Hero.Pack) != PlayerPackSize {
			return nil, nil, fmt.Errorf("persist: session hero is %d bytes, want %d: %w",
				len(s.Hero.Pack), PlayerPackSize, ErrShortRecord)
		}

		return s.Hero.Pack, s.Player, nil
	}

	pack, block, err := s.Hero.compose()
	if err != nil {
		return nil, nil, err
	}

	return pack, block, nil
}

// compose builds the hero's two record images from the entity and the words.
func (r PlayerRecord) compose() (hero, player []byte, err error) {
	pack := PackPlayer(r.Player, r.Player.Level, packEnvFor(r.Mode))
	hero = pack.Encode()

	if len(hero) != PlayerPackSize {
		return nil, nil, fmt.Errorf("persist: composed hero pack is %d bytes, want %d: %w",
			len(hero), PlayerPackSize, ErrShortRecord)
	}

	env := PlayerBlockEnv{
		AnimWidth:      int(r.Words.AnimWidth),
		BaseToBlock:    int(r.Words.BaseToBlock),
		NextExperience: r.Words.NextExperience,
		Difficulty:     r.Words.Difficulty,
		Mode:           r.Mode,
	}

	if env.NextExperience == 0 && r.Ladder != nil {
		env.NextExperience = r.Ladder(int(r.Player.Level))
	}

	return hero, ComposePlayerBlockWithWords(r.Player, env, r.Words), nil
}

// MonsterRecordFromEntities projects a live monster onto its SaveMonster record
// (loadsave.cpp:1508-1620): every field the record carries, with the two
// displacement blocks left standing.
func MonsterRecordFromEntities(monster entities.Monster) MonsterRecord {
	return MonsterRecord{
		LevelType:        int32(monster.LevelType),
		Mode:             int32(monster.Mode),
		Goal:             monster.Goal,
		GoalVar1:         int32(monster.GoalVar1),
		GoalVar2:         int32(monster.GoalVar2),
		GoalVar3:         int32(monster.GoalVar3),
		PathCount:        monster.PathCount,
		TileX:            int32(monster.Position.Tile.X),
		TileY:            int32(monster.Position.Tile.Y),
		FutureX:          int32(monster.Position.Future.X),
		FutureY:          int32(monster.Position.Future.Y),
		OldX:             int32(monster.Position.Old.X),
		OldY:             int32(monster.Position.Old.Y),
		Direction:        int32(monster.Direction),
		Enemy:            int32(monster.Enemy),
		EnemyPosX:        uint8(monster.EnemyPosition.X),
		EnemyPosY:        uint8(monster.EnemyPosition.Y),
		TicksPerFrame:    int32(monster.AnimInfo.TicksPerFrame),
		TickCounter:      int32(monster.AnimInfo.TickCounterOfCurrentFrame),
		NumberOfFrames:   int32(monster.AnimInfo.NumberOfFrames),
		CurrentFrame:     int32(monster.AnimInfo.CurrentFrame),
		IsInvalid:        boolToWord(monster.IsInvalid),
		Var1:             int32(monster.Var1),
		Var2:             int32(monster.Var2),
		Var3:             int32(monster.Var3),
		TempX:            int32(monster.Position.Temp.X),
		TempY:            int32(monster.Position.Temp.Y),
		MaxHitPoints:     int32(monster.MaxHitPoints),
		HitPoints:        int32(monster.HitPoints),
		AI:               uint8(monster.AI),
		Intelligence:     monster.Intelligence,
		Flags:            monster.Flags,
		ActiveForTicks:   monster.ActiveForTicks,
		LastX:            int32(monster.Position.Last.X),
		LastY:            int32(monster.Position.Last.Y),
		RndItemSeed:      monster.RndItemSeed,
		AiSeed:           monster.AiSeed,
		UniqueType:       monster.UniqueType,
		UniqTrans:        monster.UniqTrans,
		CorpseID:         monster.CorpseID,
		WhoHit:           monster.WhoHit,
		MinDamage:        monster.MinDamage,
		MaxDamage:        monster.MaxDamage,
		MinDamageSpecial: monster.MinDamageSpecial,
		MaxDamageSpecial: monster.MaxDamageSpecial,
		ArmorClass:       monster.ArmorClass,
		Resistance:       monster.Resistance,
		TalkMsg:          int32(monster.TalkMsg),
		Leader:           monster.Leader,
		LeaderRelation:   monster.LeaderRelation,
		PackSize:         monster.PackSize,
		LightID:          monster.LightID,
	}
}

// WriteHeroDemoArchive is pfile_write_hero(writer, true) (pfile.cpp:527-540): the
// composed game stream and the codec-encoded hero entry into one legacy .sv
// archive, through the store that already writes that container. It is the one
// function a demo comparison's writeActual body needs.
func WriteHeroDemoArchive(path string, mode GameMode, request SaveGameDataRequest) error {
	stream, err := ComposeSaveGameData(request)
	if err != nil {
		return fmt.Errorf("persist: compose demo game stream: %w", err)
	}

	hero, err := demoHeroRecord(mode, request.Hero)
	if err != nil {
		return err
	}

	if err := (LegacySVStore{Path: path, Mode: mode}).WriteSave(HeroSave{Hero: hero, Game: stream}); err != nil {
		return fmt.Errorf("persist: write demo archive %s: %w", path, err)
	}

	return nil
}

// levelSeeds is the per-level seed array: the session's own seed first, zeroes
// after it (recorded deviation).
func levelSeeds(levels int, seed uint32) []uint32 {
	seeds := make([]uint32, levels)
	if levels > 0 {
		seeds[0] = seed
	}

	return seeds
}

// levelTypes is the per-level dungeon-type array, all entries the session's type
// (recorded deviation).
func levelTypes(levels int, levelType int32) []int32 {
	types := make([]int32, levels)
	for i := range types {
		types[i] = levelType
	}

	return types
}

// premiumImages is the walk tail's record set: the session's own images when it
// supplies them, else the fixed blank slots (loadsave.cpp:2920-2924).
//
// Recorded deviation, home: the stores feature — a session that states no stock
// writes blank records, and the reference census's premium 6/1 stock is the
// store's to generate. The counters themselves are the session's (SessionState),
// so a caller that knows them exports them.
func premiumImages(session SessionState, count int) ([][]byte, error) {
	if session.PremiumItems == nil {
		return blankItemImages(count, ItemSizeFor(session.Mode)), nil
	}

	if len(session.PremiumItems) != count {
		return nil, fmt.Errorf("persist: session premium items are %d records, want %d: %w",
			len(session.PremiumItems), count, ErrShortRecord)
	}

	return session.PremiumItems, nil
}

// blankItemImages builds count blank SaveItem records of size bytes: the premium
// tail's fixed slots (loadsave.cpp:2921-2924).
func blankItemImages(count, size int) [][]byte {
	items := make([][]byte, count)
	for i := range items {
		items[i] = make([]byte, size)
	}

	return items
}

// addMonsters fills the active id list and the per-monster SaveMonster images.
func addMonsters(request *SaveGameDataRequest, monsters []SessionMonster) {
	if len(monsters) == 0 {
		return
	}

	request.ActiveMonsters = make([]uint32, 0, len(monsters))
	request.MonsterRecords = make([][]byte, 0, len(monsters))

	for _, live := range monsters {
		record := MonsterRecordFromEntities(live.Monster)
		request.ActiveMonsters = append(request.ActiveMonsters, live.ID)
		request.MonsterRecords = append(request.MonsterRecords,
			record.Encode(live.Derived, MonsterWalking{}))
	}
}

// fillSessionGrids copies the world state into the request's fixed-size arrays:
// the common section (dFlags, dItem, and the dPlayer cell the hero stands on),
// the dungeon tail (dMonster, dObject), the light pair and the automap view. The
// request's own DFlags/DItem/DPlayer names are the save format's and stay; the
// world side is the generic grid.
func fillSessionGrids(request *SaveGameDataRequest, session SessionState) {
	fillOccupancyGrids(request, session.Grid, session.HeroTile)
	fillSessionLights(request, session.Lights)
	fillSessionAutomap(request, session.AutomapView)
}

// fillOccupancyGrids copies the per-tile occupants: dFlags, dItem, dMonster and
// dObject.
func fillOccupancyGrids(request *SaveGameDataRequest, grid *world.Grid, hero world.Tile) {
	if grid == nil {
		return
	}

	for y := range world.SizeY {
		for x := range world.SizeX {
			index := y*world.SizeX + x

			request.DFlags[index] = uint8(grid.Flags[y][x])
			request.DItem[index] = uint8(grid.Occupancy.Item[y][x])
			request.Dungeon.MonsterGrid[index] = grid.Occupancy.Monster[y][x]
			request.Dungeon.ObjectGrid[index] = int8(grid.Occupancy.Object[y][x])
		}
	}

	if world.InDungeonBounds(hero.X, hero.Y) {
		// dPlayer stores the player's id + 1 (player.cpp:1993-2000 occupyTile).
		request.DPlayer[hero.Y*world.SizeX+hero.X] = 1
	}
}

// fillSessionLights copies the session's light pair: dLight into the common
// section's grid (loadsave.cpp:2869-2873) — which the dungeon tail writes a
// second time from the same array (:2909-2913) — and dPreLight into its own
// (:2914-2916). A nil pair leaves the request's zeros.
func fillSessionLights(request *SaveGameDataRequest, lights *world.Lights) {
	if lights == nil {
		return
	}

	for y := range world.SizeY {
		for x := range world.SizeX {
			index := y*world.SizeX + x

			request.DLight[index] = lights.Current[x][y]
			request.Dungeon.PreLightGrid[index] = lights.Pre[x][y]
		}
	}
}

// fillSessionAutomap copies the explored map, row-outer, into the AutomapView
// block (loadsave.cpp:2917-2919).
func fillSessionAutomap(request *SaveGameDataRequest, automap []uint8) {
	copy(request.Dungeon.AutomapView[:], automap)
}

// boolToWord keeps the record's 32-bit flag image of a bool.
func boolToWord(set bool) uint32 {
	return boolField{set: set}.image()
}

// demoHeroRecord builds the archive's hero row from the encoded pack: the name and
// class decode out of the pack, so the row cannot disagree with it.
func demoHeroRecord(mode GameMode, pack []byte) (HeroRecord, error) {
	decoded, err := DecodePlayerPack(pack)
	if err != nil {
		return HeroRecord{}, fmt.Errorf("persist: decode demo hero pack: %w", err)
	}

	return HeroRecord{
		Slot:        0,
		Name:        strings.TrimRight(string(decoded.Name[:]), "\x00"),
		ClassID:     int(decoded.Class),
		Pack:        pack,
		Spawn:       mode.Spawn,
		Hellfire:    mode.Hellfire,
		Multiplayer: mode.Multiplayer,
	}, nil
}

// packEnvFor is the hero pack's environment for a mode: the widths and the item
// index remaps are the mode's (pack.cpp:33-88, loadsave.cpp:2204-2302).
//
// The two item-index remaps belong HERE, not to the caller: PackItem applies
// RemapItemIdxToDiablo when the build is not Hellfire and RemapItemIdxToSpawn when
// gbIsSpawn is set (pack.cpp:121-127), and UnPackItem applies the inverses in the
// opposite order (pack.cpp:296-303). Leaving them nil wrote the CURRENT table's row
// into a pack the reference wrote in the save's own ordering — the goal7 oracle's
// one-byte diagnosis (entry "hero", InvList[1].idx 143 against the reference's 123).
func packEnvFor(mode GameMode) PackEnv {
	return PackEnv{
		Hellfire:      mode.Hellfire,
		Spawn:         mode.Spawn,
		RemapToDiablo: RemapItemIdxToDiablo,
		RemapToSpawn:  RemapItemIdxToSpawn,
	}
}
