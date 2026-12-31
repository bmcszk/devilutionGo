// Package kernel holds the deterministic simulation kernel: typed commands in,
// one ordered pass per tick, typed events out (ADR-015, ADR-018).
//
// The laws this package owns:
//
//	Law 1: everything that changes the game sends a Command carrying its tick.
//	Law 2: every real state change emits an Event; no change, no event.
//	Law 3: one ordered pass per tick, handlers run in registration order.
//	Law 6: the Gate drops commands that cannot change anything, before dispatch.
//
// The kernel never reads a clock, never starts a goroutine, and never lets map
// iteration decide an order: handler chains are slices in registration order
// and RNG streams are kept in sorted name order.
package kernel

// Kinds. Commands are domain + verb; the events they raise are past tense.
const (
	KindPlayerMove    Kind = "PlayerMove"
	KindPlayerAttack  Kind = "PlayerAttack"
	KindMouseMotion   Kind = "MouseMotion"
	KindMouseButton   Kind = "MouseButton"
	KindMouseWheel    Kind = "MouseWheel"
	KindKey           Kind = "Key"
	KindQuit          Kind = "Quit"
	KindMonsterDied   Kind = "MonsterDied"
	KindPlayerMoved   Kind = "PlayerMoved"
	KindPlayerStruck  Kind = "PlayerStruck"
	KindPointerMoved  Kind = "PointerMoved"
	KindGameQuit      Kind = "GameQuit"
	KindTickProcessed Kind = "TickProcessed"
	// KindDebugJumpLevel is the debug warp cheat (warp.cpp:18-30); its A word
	// carries the dungeon level.
	KindDebugJumpLevel Kind = "DebugJumpLevel"

	// Input bridge, stick family — the fork stick decision cores' outputs
	// (controller_motion.{h,cpp}, plrctrls.cpp Movement).
	// KindStickPush carries one classified left-stick decision: A is the
	// StickPush severity (controls.Push* ordinals), B and C the resolved
	// AxisDirectionX/Y sectors (controls.Axis* ordinals).
	KindStickPush Kind = "StickPush"

	// Input bridge, action family — the PerformPrimaryAction dispatch rows
	// (plrctrls.cpp:2309-2353). The kinds name the row the decision took; the
	// gate owns the refusals, the handlers own the effects.
	// KindPrimaryActionPress: the bare world press (the Interact fallthrough,
	// plrctrls.cpp:2345).
	KindPrimaryActionPress Kind = "PrimaryActionPress"
	// KindSpellSelect: the speed-book selection press assigns the spell to the
	// slot (plrctrls.cpp:2311-2314 SetSpell).
	KindSpellSelect Kind = "SpellSelect"
	// KindIconCursorAct: an item-targeting cursor acted on its target
	// (plrctrls.cpp:2318-2322 TryIconCurs + NewCursor(CURSOR_HAND)); A carries
	// the pcurs ordinal acted on.
	KindIconCursorAct Kind = "IconCursorAct"
	// KindInventoryLift: lift the inventory item under the pointer
	// (plrctrls.cpp:2323-2324 LiftInventoryItem); A carries the resolved
	// controls.PanelRegion.
	KindInventoryLift Kind = "InventoryLift"
	// KindStashLift: lift the stash item under the pointer
	// (plrctrls.cpp:2325-2326 LiftStashItem).
	KindStashLift Kind = "StashLift"
	// KindStatAllocate: the char-panel stat allocation press
	// (plrctrls.cpp:2340-2344 CheckChrBtns/ReleaseChrBtns).
	KindStatAllocate Kind = "StatAllocate"
	// KindStoreAct: one visual-store action; A is the verb
	// (inputbridge StoreAct* values), B the pcursstorebtn ordinal for the
	// button verb (plrctrls.cpp:2328-2336, :2350-2352).
	KindStoreAct Kind = "StoreAct"
	// KindHourglassNoop: the hourglass-cursor press — upstream returns without
	// firing an action and without resetting the cursor (plrctrls.cpp:2319-2320);
	// a handler-free kind that keeps the refusal in the log.
	KindHourglassNoop Kind = "HourglassNoop"
	// KindInventorySwallow: the inventory-open click that falls through the
	// invflag block's branches — upstream returns having fired nothing
	// (plrctrls.cpp:2337); a handler-free kind like KindHourglassNoop.
	KindInventorySwallow Kind = "InventorySwallow"

	// Input bridge, mouse-path family — the LeftMouseCmd rows (diablo.cpp
	// 247-319 @ fork ca91d778f, devilGo-c6wt s2). The target tile travels in
	// the mouse-path command payload words; the kind names the verb row.
	// KindMouseWalk: the walk fallthrough (diablo.cpp:261-263 town,
	// :317-319 dungeon); A=x, B=y of cursPosition.
	KindMouseWalk Kind = "MouseWalk"
	// KindMouseTalk: the town towner talk (diablo.cpp:258-259 CMD_TALKXY);
	// A is pcursmonst.
	KindMouseTalk Kind = "MouseTalk"
	// KindMousePickup: the item pickup (diablo.cpp:255-256 CMD_GOTOGETITEM /
	// CMD_GOTOAGETITEM); A is pcursitem, B the near flag (invflag).
	KindMousePickup Kind = "MousePickup"
	// KindMouseObject: the object operate/disarm (diablo.cpp:273-275
	// CMD_DISARMXY / CMD_OPOBJXY); A the object id, B the disarm flag.
	KindMouseObject Kind = "MouseObject"
	// KindMouseAttack: the dungeon attack family (diablo.cpp:277-316); A the
	// ranged flag (weapon truth: RATTACK* over SATTACK*/ATTACK*), B the verb
	// word (0 = plain id attack, 1 = tile attack, 2 = talk — the
	// CanTalkToMonst ATTACKID, reachable under a ranged weapon per
	// diablo.cpp:283-284), C the id target (monster id; a player id shares
	// the word per ADR-015 integer payload — the handler disambiguates by
	// the target registry).
	KindMouseAttack Kind = "MouseAttack"

	// Session verbs — the transitions the level and the floor own, as opposed
	// to the input rows above. They carry no tile: the verb acts on where the
	// player already stands.
	// KindDescend loads a dungeon level (LoadGameLevel, diablo.cpp:3142-3200);
	// A carries the level number, B the dungeon_type the caller expects.
	KindDescend Kind = "Descend"
	// KindLoot takes the item lying on the player's tile (PickItem,
	// inv.cpp:1694-1702); no payload — the tile is the player's own.
	KindLoot Kind = "Loot"
	// KindItemDropped announces one floor item the kill path placed
	// (SpawnItem -> GetSuperItemSpace, items.cpp:3422-3481). A is the Items
	// index, B and C the tile it landed on packed as Y*SizeX+X, and Roll the
	// seed the loot stream was re-anchored to — the dying monster's
	// rndItemSeed (monster.cpp:4013-4015), which is what makes the drop's own
	// rolls reproducible.
	KindItemDropped Kind = "ItemDropped"
	// KindItemPickedUp announces one floor item a pickup took (CleanupItems,
	// inv.cpp:1053-1057). A is the Items index. The HANDLER is owed to the
	// hero destination-actions slice (ACTION_PICKUP at the action frame); the
	// kind lands here now so the trace vocabulary is complete before the first
	// pickup can happen (ADR-018 law 5).
	KindItemPickedUp Kind = "ItemPickedUp"
	// KindDescended announces the level load: A the level number, B the
	// dungeon_type that landed, C the tile the player arrived on, packed as
	// Y*SizeX+X (the packing the MonsterDied payload already uses).
	KindDescended Kind = "Descended"
	// KindLooted announces the pickup: A the Items index taken off the floor,
	// B and C the tile it was lying on (CleanupItems, inv.cpp:1053-1057).
	KindLooted Kind = "Looted"
	// KindPlaceMonster places one monster of the session's level: A is the
	// monster type index the diablo layer's type table resolves, B and C the
	// tile it stands on. The placement writes the grid occupancy and runs
	// InitMonster (PlaceMonster, monster.cpp:292-306).
	KindPlaceMonster Kind = "PlaceMonster"
	// KindMonsterPlaced announces the placed monster: A is the id the registry
	// assigned, B the type index the command carried, C the tile packed as
	// Y*SizeX+X (the packing KindDescended already uses).
	KindMonsterPlaced Kind = "MonsterPlaced"
	// KindExperienceGained announces one experience award: A is the amount the
	// award added, B the hero's new total (AddPlrMonstExper -> _addExperience,
	// player.cpp:2446-2460, :2407-2445).
	KindExperienceGained Kind = "ExperienceGained"
	// KindLevelUp announces one character level gained: A is the new level
	// (NextPlrLevel, player.cpp:2363-2404).
	KindLevelUp Kind = "LevelUp"
	// KindCreatePack raises the session's hero from its class's starting pack
	// (CreatePlayer, player.cpp:2283-2330); A is the class ordinal, B and C the
	// spawn tile the hero is raised on.
	KindCreatePack Kind = "CreatePack"
	// KindCreatedPack announces the raised hero: A the class ordinal the pack
	// belongs to, B and C the tile the hero now stands on.
	KindCreatedPack Kind = "CreatedPack"
	// KindSaveSlot writes the session into a save slot: the same archive
	// SaveGame writes (loadsave.cpp:2936-2941 SaveGame -> pfile_write_hero,
	// pfile.cpp:527-539: the game trailer first, then the packed hero). A is
	// the slot and B the level seed the session regenerates from.
	KindSaveSlot Kind = "SaveSlot"
	// KindLoadSlot reads a save slot back into the session: the archive read
	// LoadGame performs (loadsave.cpp:2473-2542: the game trailer, then
	// LoadGameLevel with the saved level seed). A is the slot and B the level
	// seed the restored level regenerates from.
	KindLoadSlot Kind = "LoadSlot"
	// KindSavedSlot announces the written slot: A is the slot, B the level the
	// block froze, C the level seed it froze with.
	KindSavedSlot Kind = "SavedSlot"
	// KindSetTickRate sets the game tick rate: A is the ticks-per-second rate
	// 20..50 (engine.TickRateMin/Max). The Speed slider submits it
	// (X:gamemenu.cpp:264-278 GamemenuSpeed); the rate change is event-sourced
	// so a replay reproduces the same tick-to-input alignment (ADR-018 law 4).
	KindSetTickRate Kind = "SetTickRate"
	// KindTickRateSet announces the applied rate: A is the new ticks-per-second
	// rate (X:gamemenu.cpp:264-278 GamemenuSpeed -> gnTickDelay = 1000 /
	// nTickRate).
	KindTickRateSet Kind = "TickRateSet"
	// KindLoadedSlot announces the restored slot: A is the slot, B the level
	// the session now holds, C the dungeon_type and the hero tile packed as
	// levelType<<16 | Y*SizeX+X (the tile packing Descended already uses).
	KindLoadedSlot Kind = "LoadedSlot"
	// KindHydrateSession replaces the session with the state a decoded save
	// carries — the `gbLoadGame = true` boot (timedemo_test.cpp:69-76 ->
	// diablo.cpp:2712-2715, WM_DIABLOADGAME). It is a command with no payload
	// because it acts on the whole session, not on one tile: the handler writes
	// the loaded grids, the hero, the monster registry, the floor and the level
	// identity from the source the caller registered.
	//
	// It is the SECOND boot path, exclusive with KindCreatePack: the gate refuses
	// it in a session that already hydrated or that raised a hero from a pack
	// (world.RuleAlreadyLoaded).
	KindHydrateSession Kind = "HydrateSession"
	// KindSessionHydrated announces the hydrated session: A is the level the save
	// carries, B the hero tile packed as Y*SizeX+X (the packing Descended uses)
	// and C the monster count the registry now holds — the loaded sibling of
	// KindCreatedPack.
	KindSessionHydrated Kind = "SessionHydrated"

	// KindProcessVision runs the lighting subsystem's one ordered per-tick pass:
	// ProcessLightList THEN ProcessVisionList, in diablo.cpp:1544-1545's order,
	// so the light cones are drawn before the reveal reads the grid. It is a
	// command with no payload because it acts on the whole session's light and
	// vision pools, not on one tile.
	KindProcessVision Kind = "ProcessVision"
	// KindVisionProcessed announces one reveal: A is the tile the pass revealed
	// around, packed as Y*SizeX+X, and B the radius it used. It is emitted once
	// per pass in which the lists were dirty, and not at all otherwise
	// (ADR-018 law 2): UpdateVision/UpdateLighting were both false).
	KindVisionProcessed Kind = "VisionProcessed"

	// KindProcessPlayers runs the hero's one ordered per-tick pass
	// (ProcessPlayers, player.cpp:2973-3061): the armed destination steps the
	// walk path once, fires the action frame it names, and advances the
	// animation. It is a command with no payload because it acts on the whole
	// hero, not on one tile; the verbs it runs are part of the trace like every
	// other handler's (ADR-018 laws 1 and 3).
	//
	// It is submitted by the tick driver BEFORE the pass, in the ProcessInput
	// position (diablo.cpp:1526-1531), so the click a tick's input phase queued
	// is dispatched before the pass that reads the destination it armed.
	KindProcessPlayers Kind = "ProcessPlayers"
	// KindPlayerPathed announces a click turned into a walk path (MakePlrPath,
	// player.cpp:3114-3130): A is the number of steps the path holds, B and C
	// the target tile packed as Y*SizeX+X.
	KindPlayerPathed Kind = "PlayerPathed"
	// KindPlayerStep announces one completed walk step — the animation frame the
	// hero's TILE moves on (DoWalk's `position.tile = position.temp`,
	// player.cpp:417-422): A is the direction the step walked, B and C the tile
	// it arrived on, packed as Y*SizeX+X.
	KindPlayerStep Kind = "PlayerStep"
	// KindPlayerModeChanged announces one hero stance transition (Player::_pmode,
	// player.h:110-122): A is the mode word. The mode gates every action frame,
	// so the trace records it.
	KindPlayerModeChanged Kind = "PlayerModeChanged"

	// KindProcessItems runs the floor items' drop-animation pass.
	KindProcessItems Kind = "ProcessItems"
	// KindProcessMonsters runs the monster AI's one ordered per-tick pass
	// (ProcessMonsters, monster.cpp:4266-4349). It is a command with no
	// payload because it acts on the whole registry, not on one monster; the
	// AI driver runs INSIDE the pass so its per-monster order and its rolls
	// are part of the trace like any other handler (ADR-018 laws 1 and 3).
	KindProcessMonsters Kind = "ProcessMonsters"
	// KindMonsterMoved announces one monster's arrival on a new tile
	// (MonsterWalk's `monster.position.tile += (var1, var2)`,
	// monster.cpp:1099-1104); A is the monster id, B and C the tile packed as
	// Y*SizeX+X (the packing MonsterDied already uses).
	KindMonsterMoved Kind = "MonsterMoved"
	// KindMonsterModeChanged announces one monster's stance transition
	// (Monster.mode, monster.h:77-99); A is the monster id and B the new mode
	// word. The mode gates every behaviour, so the trace records it.
	KindMonsterModeChanged Kind = "MonsterModeChanged"
	// KindMonsterAttacked announces a monster's blow landing on the hero
	// (MonsterAttackPlayer, monster.cpp:1176-1262); A is the attacking
	// monster's id and B the damage word the hero took, in the game's own
	// hit-point scale.
	KindMonsterAttacked Kind = "MonsterAttacked"
)

// Kind identifies a command or an event type by domain name. The literal
// string is part of the trace hash contract, so renaming a kind changes hashes
// (ADR-018 law 5: names live in one package).
//
// An event payload that carries a tile packs it as Y*SizeX+X (and a restored
// slot as levelType<<16 | Y*SizeX+X). That packing is a kernel contract, not a
// convenience: a second ARPG supplies its own world.SizeX/SizeY and reads the
// same words back.
type Kind string

// Command is one intent applied to the simulation. The payload is integer-only
// per ADR-015: no float64 enters a per-tick path.
type Command struct {
	// Tick is the tick the command belongs to (ADR-018 law 1); dispatch stamps
	// events from the pass tick, so this value documents intent only.
	Tick uint32
	// Kind names the command.
	Kind Kind
	// A, B and C are integer payload words, interpreted per Kind.
	A, B, C int32
	// Down is the pressed state for input commands.
	Down bool
}

// Event is one applied state change: the unit presentation reads and the tick
// log records (ADR-018 laws 2 and 4).
type Event struct {
	// Tick is the tick whose pass emitted the event.
	Tick uint32
	// Kind names the event.
	Kind Kind
	// A, B and C mirror the originating command payload words.
	A, B, C int32
	// Stream is the RNG stream the emitting handler drew from, empty when it
	// drew nothing.
	Stream string
	// Roll is the value drawn from Stream, when one was drawn.
	Roll uint32
}

// Gate decides whether a command may be dispatched. A dropped command emits no
// event (ADR-018 law 6).
type Gate interface {
	Allow(Command) bool
}

// TickRecord is one finished pass: its dispatched commands (the replay
// input), the events it emitted and the events' checksum — the row the tick
// log stores and replays (ADR-018 law 4). persist.TickRecord mirrors this
// shape at the store boundary.
type TickRecord struct {
	// Tick is the pass tick.
	Tick uint32
	// Commands are the commands dispatched in that pass, in submission order.
	Commands []Command
	// Events are the events the pass emitted, in trace order.
	Events []Event
	// Checksum is TraceHash over this tick's events.
	Checksum uint64
}

// Handler applies one command and returns the events it caused. An empty result
// is the honest answer for a command that changed nothing.
type Handler func(Command, *Streams) []Event
