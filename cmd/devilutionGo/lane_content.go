package main

// The lane's CONTENT half: the committed monster and item corpus the boot reads
// once, the monster type table the placement verb places from, the loot session
// the death flow drives, and the hero entity the damage formula reads.
//
// Everything here is a read of committed data plus one assembly call: the
// mechanism lives in internal/game (ADR-022), the Diablo shapes in
// internal/diablo, and this file only decides which corpus goes where.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/quests"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/textdat"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	dmonsters "github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	disave "github.com/bmcszk/devilutionGo/internal/diablo/save"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// fixtureRootDepth bounds the upward walk to the repo's corpus root.
	fixtureRootDepth = 8
	// classFixtureDir is the committed per-class subtree under the corpus root:
	// the classdat fixtures live under assets/txtdata/upstream/classes/ (the
	// corpus layout internal/present/scene resolves for the window).
	classFixtureDir = "assets/txtdata/upstream/classes"
	// bootClass is the class the untagged boot raises (bootPackSource serves that
	// one class alone) and bootClassDir is its committed fixture directory.
	bootClass    = 0
	bootClassDir = "warrior"
)

// errNoCorpusRoot is the boot state in which the repository's corpus is not
// reachable from the working directory.
var errNoCorpusRoot = errors.New("lane content: no committed corpus root found")

// laneBaseMeleeToHit resolves a class's baseMeleeToHit — the one number the melee
// formula takes from the class (GetMeleeToHit's constant term, playerdat.cpp:203).
// The untagged boot raises the warrior alone and reads that class's row; the
// windowed boot installs the classdat reader (classdat_combat.go), the same
// indirection lanePackSource uses.
var laneBaseMeleeToHit = bootBaseMeleeToHit //nolint:gochecknoglobals // boot-time indirection, like lanePackSource

// laneContent is the lane's loaded content: the monster types the placement verb
// serves and the loot session a kill drives. Both are nil-safe values — a boot
// that cannot read the corpus gets empty ones and plays exactly as it did before
// the content wave (see bootLaneContent).
type laneContent struct {
	types *gamemonsters.TypeTable
	loot  *diabloitems.Session
	hero  *entities.Player
	// quests is the session's SaveQuest set, projected from the committed quest
	// corpus (the exporter's first required input).
	quests []persist.QuestSave
	// baseToHit is the class's baseMeleeToHit, the constant term of the melee
	// to-hit (playerdat.cpp:203).
	baseToHit int
}

// bootLaneContent reads the committed corpus and assembles the lane's content:
// the monstdat type table, the loot session over the floor registry and the
// kernel streams, and the hero entity the attack path reads.
//
// A corpus that cannot be read yields the content it did build and the error: the
// lane then serves no monster type and rolls no drop, which is the boot's recorded
// deviation (the retail asset pipeline is the level-generation wave's; the
// committed corpus is what the repository itself ships, the same source selhero.go
// reads its class data from).
func bootLaneContent(
	floor *gameitems.Registry, streams *kernel.Streams, pack world.StartingPack, level func() int,
) (laneContent, error) {
	content := laneContent{hero: heroFromPack(pack)}

	if toHit, err := laneBaseMeleeToHit(pack.Class); err == nil {
		content.baseToHit = toHit
	}

	types, err := loadMonsterTypes()
	if err != nil {
		return content, err
	}

	itemCorpus, err := diabloitems.LoadCorpus(readGamedata)
	if err != nil {
		return content, fmt.Errorf("lane content: load item corpus: %w", err)
	}

	questSet, err := loadQuestRecords()
	if err != nil {
		return content, err
	}

	content.types = types
	content.quests = questSet
	content.loot = diabloitems.NewSession(diabloitems.SessionConfig{
		Floor: floor, Streams: streams, Corpus: itemCorpus,
		// The lane is a retail single-player session; the shareware tape's
		// gbIsSpawn is the demo driver's (C1).
		Env:   diabloitems.DropEnv{},
		Level: level,
		Hero:  itemgen.HeroStats{MaxManaBase: pack.MaxManaBase, MaxHPBase: pack.MaxHPBase},
	})

	return content, nil
}

// loadMonsterTypes parses the committed monstdat table into the generic type
// table the placement verb serves (every column is resolved by header name).
func loadMonsterTypes() (*gamemonsters.TypeTable, error) {
	data, err := readGamedata("monstdat", diabloitems.CorpusFiles.Monsters)
	if err != nil {
		return nil, err
	}

	table, err := enginetxtdata.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse committed monstdat: %w", err)
	}

	types, err := dmonsters.LoadTypeTable(table)
	if err != nil {
		return nil, fmt.Errorf("load committed monstdat: %w", err)
	}

	return types, nil
}

// loadQuestRecords projects the session's SaveQuest set from the committed quest
// corpus: InitQuests' initial projection (quests.cpp:105-118), which is what a
// session that has not run the quest FSM carries.
//
// Recorded deviation, home: the quests FSM throw-away slice — a live session's
// quest state is the FSM's, and this projection is the initial one.
func loadQuestRecords() ([]persist.QuestSave, error) {
	questData, err := readGamedata("quests", "questdat.tsv")
	if err != nil {
		return nil, err
	}

	textData, err := readGamedata("textdat", "textdat.tsv")
	if err != nil {
		return nil, err
	}

	rows, err := quests.ParseQuestdat(questData)
	if err != nil {
		return nil, fmt.Errorf("parse committed questdat: %w", err)
	}

	msg, err := textdat.ParseTextdat(textData)
	if err != nil {
		return nil, fmt.Errorf("parse committed textdat: %w", err)
	}

	mode := persist.GameMode{}

	records, err := disave.QuestRecords(enums.SimFlags{}, rows, msg, persist.LevelCountsFor(mode).Quests)
	if err != nil {
		return nil, fmt.Errorf("project quest records: %w", err)
	}

	return persist.QuestSavesFromRecords(records), nil
}

// heroFromPack raises the hero entity the attack path reads from the pack the
// session raised: class, level 1 and the pack's stats and vitals.
//
// Recorded deviations, both the same home (C1, the loaded save): the hero's
// equipment words (_pI*) stay zero, so an unarmed hero deals no damage until the
// item loadout lands, and the live hero's level/experience come from the save
// rather than from the pack.
func heroFromPack(pack world.StartingPack) *entities.Player {
	return &entities.Player{
		Class: uint8(pack.Class), Level: 1,
		BaseStr: pack.BaseStr, BaseMag: pack.BaseMag, BaseDex: pack.BaseDex, BaseVit: pack.BaseVit,
		Strength: pack.BaseStr, Magic: pack.BaseMag, Dexterity: pack.BaseDex, Vitality: pack.BaseVit,
		HPBase: pack.HPBase, MaxHPBase: pack.MaxHPBase, HitPoints: pack.HPBase, MaxHP: pack.MaxHPBase,
		ManaBase: pack.ManaBase, MaxManaBase: pack.MaxManaBase, Mana: pack.ManaBase, MaxMana: pack.MaxManaBase,
	}
}

// readGamedata reads one committed gamedata fixture: dir is the table family
// ("monstdat", "items", "spells", "quests", "textdat") and name the file inside it.
func readGamedata(dir, name string) ([]byte, error) {
	root := fixtureRoot()
	if root == "" {
		return nil, errNoCorpusRoot
	}

	data, err := os.ReadFile(filepath.Join(root, "gamedata", dir, name))
	if err != nil {
		return nil, fmt.Errorf("lane content: read %s/%s: %w", dir, name, err)
	}

	return data, nil
}

// readClassFixture reads one committed per-class fixture: the classdat subtree
// the attributes rows live in.
func readClassFixture(classDir, name string) ([]byte, error) {
	root := fixtureRoot()
	if root == "" {
		return nil, errNoCorpusRoot
	}

	data, err := os.ReadFile(filepath.Join(root, classFixtureDir, classDir, name))
	if err != nil {
		return nil, fmt.Errorf("lane content: read %s/%s: %w", classDir, name, err)
	}

	return data, nil
}

// bootBaseMeleeToHit reads the one class the untagged boot raises.
func bootBaseMeleeToHit(class int) (int, error) {
	if class != bootClass {
		return 0, fmt.Errorf("boot has no combat data for class %d", class)
	}

	return readBaseMeleeToHit(bootClassDir)
}

// readBaseMeleeToHit reads a class's committed attributes row and returns its
// baseMeleeToHit.
func readBaseMeleeToHit(classDir string) (int, error) {
	data, err := readClassFixture(classDir, "attributes.tsv")
	if err != nil {
		return 0, err
	}

	table, err := enginetxtdata.Parse(data)
	if err != nil {
		return 0, fmt.Errorf("parse committed attributes for %s: %w", classDir, err)
	}

	_, combat, err := txtdata.LoadClassAttributes(table)
	if err != nil {
		return 0, fmt.Errorf("load committed attributes for %s: %w", classDir, err)
	}

	return combat.BaseMeleeToHit, nil
}

// fixtureRoot is the repo's committed corpus root, or "" when the working
// directory has no internal/testdata above it: the walk resolves the resolved boot
// from any directory (the same resolution internal/present/scene uses for the
// screen layer's own fixtures). It lives in the composition root because the sim
// trees must not touch the disk (ADR-017's purity gate).
func fixtureRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for range fixtureRootDepth {
		if _, statErr := os.Stat(filepath.Join(dir, "internal", "testdata", "gamedata")); statErr == nil {
			return filepath.Join(dir, "internal", "testdata")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}

	return ""
}
