package monsters

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
)

// MonsterAIID ordinals in declaration order (Source/tables/monstdat.h:22-64).
// The monstdat.tsv `ai` column spells them by name, so the loader maps the name
// onto the ordinal; Invalid is the "no id" sentinel.
const (
	AIZombie int8 = iota
	AIFat
	AISkeletonMelee
	AISkeletonRanged
	AIScavenger
	AIRhino
	AIGoatMelee
	AIGoatRanged
	AIFallen
	AIMagma
	AISkeletonKing
	AIBat
	AIGargoyle
	AIButcher
	AISuccubus
	AISneak
	AIStorm
	AIFireMan
	AIGharbad
	AIAcid
	AIAcidUnique
	AIGolem
	AIZhar
	AISnotspill
	AISnake
	AICounselor
	AIMega
	AIDiablo
	AILazarus
	AILazarusSuccubus
	AILachdanan
	AIWarlord
	AIFireBat
	AITorchant
	AIHorkDemon
	AILich
	AIArchLich
	AIPsychorb
	AINecromorb
	AIBoneDemon
	// AIInvalid is MonsterAIID::Invalid (monstdat.h:63).
	AIInvalid int8 = -1
)

var (
	// aiNames is the same table keyed by the monstdat.tsv spelling, in
	// declaration order so aiOrdinal needs no map (monstdat.h:22-64).
	aiNames = []string{
		"Zombie", "Fat", "SkeletonMelee", "SkeletonRanged", "Scavenger", "Rhino",
		"GoatMelee", "GoatRanged", "Fallen", "Magma", "SkeletonKing", "Bat",
		"Gargoyle", "Butcher", "Succubus", "Sneak", "Storm", "FireMan", "Gharbad",
		"Acid", "AcidUnique", "Golem", "Zhar", "Snotspill", "Snake", "Counselor",
		"Mega", "Diablo", "Lazarus", "LazarusSuccubus", "Lachdanan", "Warlord",
		"FireBat", "Torchant", "HorkDemon", "Lich", "ArchLich", "Psychorb",
		"Necromorb", "BoneDemon",
	}

	// monsterClasses maps the monstdat `monsterClass` column onto combat's triad
	// (Source/tables/monstdat.h:66-70).
	monsterClasses = map[string]combat.MonsterClass{
		"Undead": combat.Undead,
		"Demon":  combat.Demon,
		"Animal": combat.Animal,
	}
)

// TypeStats is one monstdat row's stat block: the fields InitMonster copies onto
// a monster plus the two the kill path reads (level and experience).
type TypeStats struct {
	// ID is the `_monster_id` key ("MT_RFALLSP").
	ID string
	// Name is the display name (`name`).
	Name string
	// Level is the monster level `level`; addExperience runs with
	// levelDelta = level - characterLevel (player.h:840-842).
	Level int
	// Exp is the `exp` award at Normal difficulty.
	Exp uint32
	// HPMin and HPMax bound the hit-point roll (hitPointsMinimum /
	// hitPointsMaximum, monster.cpp:207).
	HPMin, HPMax int
	// MinDamage, MaxDamage, MinDamageSpecial and MaxDamageSpecial are copied
	// verbatim (monster.cpp:233-236).
	MinDamage, MaxDamage               int
	MinDamageSpecial, MaxDamageSpecial int
	// ArmorClass feeds CalculateArmorPierce in the hit pipeline.
	ArmorClass int
	// MonsterClass is the undead/demon/animal class the weapon modifiers branch
	// on (combat.MonsterClass).
	MonsterClass combat.MonsterClass
	// Intelligence is copied verbatim (monster.cpp:216).
	Intelligence int
	// Frames is the Stand animation's frame count (`frames[6]` first entry):
	// PlaceGroup resets a minion's animation to it (monster.cpp:358-359).
	Frames int
	// AI is the MonsterAIID ordinal.
	AI int8
}

// TypeTable is the monster type lookup the placement command's type index and
// the id-keyed corpus lookups resolve through. Row order is the committed file's
// order, so an index is stable for a given corpus.
type TypeTable struct {
	stats []TypeStats
}

// monstdatColumnIndexes is the set of header names LoadTypeTable reads, resolved
// once per table.
type monstdatColumnIndexes struct {
	id, name, frames, level, hpMin, hpMax, ai, intelligence  int
	minDamage, maxDamage, minDamageSpecial, maxDamageSpecial int
	armorClass, monsterClass, exp                            int
}

// monstdatNumbers is one row's numeric columns, parsed together.
type monstdatNumbers struct {
	level, exp, hpMin, hpMax, intelligence int
	minDamage, maxDamage                   int
	minDamageSpecial, maxDamageSpecial     int
	armorClass                             int
}

// PlacementStats is the stat block PlaceGroup reads for this type. The
// hit-point block is the SMALLEST value InitMonster can leave (the minimum roll,
// single-player halved), because each placed monster's own hit points are rolled
// when its placement command settles; PlaceGroup uses the block only for a
// leader's minion doubling and for the Gargoyle/frames decision.
func (s TypeStats) PlacementStats() monsterspawn.Stats {
	hitPoints := max((s.HPMin<<fixedPointShift)/2, 1<<fixedPointShift)

	return monsterspawn.Stats{
		MaxHitPoints: hitPoints,
		HitPoints:    hitPoints,
		Intelligence: s.Intelligence,
		Frames:       s.Frames,
		Gargoyle:     s.AI == AIGargoyle,
	}
}

// NewTypeTable builds a table over stats, in the caller's order.
func NewTypeTable(stats []TypeStats) *TypeTable {
	return &TypeTable{stats: stats}
}

// At returns the type's stat block, ok=false for an index outside the table.
func (t *TypeTable) At(index int) (TypeStats, bool) {
	if t == nil || index < 0 || index >= len(t.stats) {
		return TypeStats{}, false
	}

	return t.stats[index], true
}

// IndexOf resolves a monster id ("MT_RFALLSP") to its type index.
func (t *TypeTable) IndexOf(id string) (int, bool) {
	if t == nil {
		return 0, false
	}

	for i := range t.stats {
		if t.stats[i].ID == id {
			return i, true
		}
	}

	return 0, false
}

// Len reports how many types the table holds.
func (t *TypeTable) Len() int {
	if t == nil {
		return 0
	}

	return len(t.stats)
}

// LoadTypeTable parses one monstdat table into the type table. Every column is
// resolved BY HEADER NAME (the row layout is the corpus's, not this package's),
// so a column reorder cannot silently move a stat.
func LoadTypeTable(t *enginetxtdata.Table) (*TypeTable, error) {
	columns, err := monstdatColumns(t)
	if err != nil {
		return nil, err
	}

	stats := make([]TypeStats, 0, len(t.Rows))

	for _, row := range t.Rows {
		entry, rowErr := parseMonstdatRow(row, columns)
		if rowErr != nil {
			return nil, rowErr
		}

		stats = append(stats, entry)
	}

	return NewTypeTable(stats), nil
}

// monstdatColumns resolves every column LoadTypeTable reads by header name.
func monstdatColumns(t *enginetxtdata.Table) (monstdatColumnIndexes, error) {
	var columns monstdatColumnIndexes

	for _, required := range []struct {
		name string
		into *int
	}{
		{"_monster_id", &columns.id},
		{"name", &columns.name},
		{"frames[6]", &columns.frames},
		{"level", &columns.level},
		{"hitPointsMinimum", &columns.hpMin},
		{"hitPointsMaximum", &columns.hpMax},
		{"ai", &columns.ai},
		{"intelligence", &columns.intelligence},
		{"minDamage", &columns.minDamage},
		{"maxDamage", &columns.maxDamage},
		{"minDamageSpecial", &columns.minDamageSpecial},
		{"maxDamageSpecial", &columns.maxDamageSpecial},
		{"armorClass", &columns.armorClass},
		{"monsterClass", &columns.monsterClass},
		{"exp", &columns.exp},
	} {
		index, err := t.Column(required.name)
		if err != nil {
			return columns, fmt.Errorf("monsters: monstdat %w", err)
		}

		*required.into = index
	}

	return columns, nil
}

// parseMonstdatRow maps one data row onto its stat block.
func parseMonstdatRow(row []string, columns monstdatColumnIndexes) (TypeStats, error) {
	id := row[columns.id]

	numbers, err := parseMonstdatNumbers(row, columns, id)
	if err != nil {
		return TypeStats{}, err
	}

	frames, err := parseMonstdatFrames(row[columns.frames], id)
	if err != nil {
		return TypeStats{}, err
	}

	ai, err := aiOrdinal(row[columns.ai])
	if err != nil {
		return TypeStats{}, fmt.Errorf("monsters: monstdat row %s: %w", id, err)
	}

	class, ok := monsterClasses[row[columns.monsterClass]]
	if !ok {
		return TypeStats{}, fmt.Errorf("monsters: monstdat row %s: unknown monsterClass %q",
			id, row[columns.monsterClass])
	}

	return TypeStats{
		ID: id, Name: row[columns.name], Level: numbers.level, Exp: uint32(numbers.exp),
		HPMin: numbers.hpMin, HPMax: numbers.hpMax,
		Intelligence:     numbers.intelligence,
		MinDamage:        numbers.minDamage,
		MaxDamage:        numbers.maxDamage,
		MinDamageSpecial: numbers.minDamageSpecial,
		MaxDamageSpecial: numbers.maxDamageSpecial,
		ArmorClass:       numbers.armorClass,
		MonsterClass:     class,
		Frames:           frames,
		AI:               ai,
	}, nil
}

// parseMonstdatNumbers reads the row's numeric columns by header index.
func parseMonstdatNumbers(row []string, columns monstdatColumnIndexes, id string) (monstdatNumbers, error) {
	var numbers monstdatNumbers

	for _, column := range []struct {
		index int
		name  string
		into  *int
	}{
		{columns.level, "level", &numbers.level},
		{columns.exp, "exp", &numbers.exp},
		{columns.hpMin, "hitPointsMinimum", &numbers.hpMin},
		{columns.hpMax, "hitPointsMaximum", &numbers.hpMax},
		{columns.intelligence, "intelligence", &numbers.intelligence},
		{columns.minDamage, "minDamage", &numbers.minDamage},
		{columns.maxDamage, "maxDamage", &numbers.maxDamage},
		{columns.minDamageSpecial, "minDamageSpecial", &numbers.minDamageSpecial},
		{columns.maxDamageSpecial, "maxDamageSpecial", &numbers.maxDamageSpecial},
		{columns.armorClass, "armorClass", &numbers.armorClass},
	} {
		value, err := parseMonstdatInt(row, column.index, id, column.name)
		if err != nil {
			return numbers, err
		}

		*column.into = value
	}

	return numbers, nil
}

// parseMonstdatInt reads one numeric column, naming the row and the column in
// the error so a broken fixture is diagnosable.
func parseMonstdatInt(row []string, index int, id, column string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(row[index]))
	if err != nil {
		return 0, fmt.Errorf("monsters: monstdat row %s %s %q: %w", id, column, row[index], err)
	}

	return value, nil
}

// parseMonstdatFrames reads the Stand frame count: the first entry of the
// `frames[6]` comma list (MonsterGraphic::Stand, monster.h animation data).
func parseMonstdatFrames(value, id string) (int, error) {
	frames := strings.Split(value, ",")

	frame, err := strconv.Atoi(strings.TrimSpace(frames[0]))
	if err != nil {
		return 0, fmt.Errorf("monsters: monstdat row %s frames[0] %q: %w", id, frames[0], err)
	}

	return frame, nil
}

// aiOrdinal maps the monstdat `ai` column spelling onto MonsterAIID.
func aiOrdinal(name string) (int8, error) {
	for ordinal, candidate := range aiNames {
		if candidate == name {
			return int8(ordinal), nil
		}
	}

	return AIInvalid, fmt.Errorf("unknown ai %q", name)
}
