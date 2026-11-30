package monsters

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// MonsterAIID ordinals are the ONE Diablo table: gamedata/monstdat owns the
// ordinals and the AiProc behavior registry, and this package aliases them so a
// caller can name a behaviour without importing two tables that must agree
// (goal4 audit L6 collapsed the duplicate).

// AIInvalid is MonsterAIID::Invalid (monstdat.h:63).
const AIInvalid int8 = int8(monstdat.AIInvalid)

// The AI ordinals this package names are aliases of the one canonical table: the
// diablo pack reads them off a type's Payload, and the parapet is that there is
// exactly one place the ordinals are declared.
const (
	// AIGargoyle is MonsterAIID::Gargoyle (monstdat.h:34): the one AI that keeps
	// its animation on placement (monster.cpp:357-362).
	AIGargoyle = int8(monstdat.AIGargoyle)
	// AIGolem is MonsterAIID::Golem (monstdat.h:43): a player-summoned minion.
	AIGolem = int8(monstdat.AIGolem)
	// AIFallen is MonsterAIID::Fallen (monstdat.h:31).
	AIFallen = int8(monstdat.AIFallen)
)

// monsterClasses maps the monstdat `monsterClass` column onto combat's triad
// (Source/tables/monstdat.h:66-70).
var monsterClasses = map[string]combat.MonsterClass{
	"Undead": combat.Undead,
	"Demon":  combat.Demon,
	"Animal": combat.Animal,
}

// TypeTable is Diablo's monstdat type table: the generic monster types the
// mechanism resolves through, built from the committed corpus by header name.
// Row order is the committed file's order, so an index is stable for a given
// corpus.
type TypeTable struct {
	types *monsters.TypeSet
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

// NewTypeTable builds a table over already-emitted types, in the caller's order.
func NewTypeTable(types []monsters.Type) *TypeTable {
	return &TypeTable{types: monsters.NewTypeSet(types)}
}

// At returns the type's stat block, ok=false for an index outside the table.
func (t *TypeTable) At(index int) (monsters.Type, bool) {
	if t == nil {
		return monsters.Type{}, false
	}

	return t.types.At(index)
}

// IndexOf resolves a monster id ("MT_RFALLSP") to its type index.
func (t *TypeTable) IndexOf(id string) (int, bool) {
	if t == nil {
		return 0, false
	}

	return t.types.IndexOf(id)
}

// Len reports how many types the table holds.
func (t *TypeTable) Len() int {
	if t == nil {
		return 0
	}

	return t.types.Len()
}

// LoadTypeTable parses one monstdat table into the type table. Every column is
// resolved BY HEADER NAME (the row layout is the corpus's, not this package's),
// so a column reorder cannot silently move a stat.
func LoadTypeTable(t *enginetxtdata.Table) (*TypeTable, error) {
	columns, err := monstdatColumns(t)
	if err != nil {
		return nil, err
	}

	types := make([]monsters.Type, 0, len(t.Rows))

	for _, row := range t.Rows {
		entry, rowErr := parseMonstdatRow(row, columns)
		if rowErr != nil {
			return nil, rowErr
		}

		types = append(types, entry)
	}

	return NewTypeTable(types), nil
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

// parseMonstdatRow maps one data row onto its generic type plus Diablo's payload:
// the AI ordinal and the undead/demon/animal class travel in Payload, which the
// generic mechanism passes through untouched.
func parseMonstdatRow(row []string, columns monstdatColumnIndexes) (monsters.Type, error) {
	id := row[columns.id]

	numbers, err := parseMonstdatNumbers(row, columns, id)
	if err != nil {
		return monsters.Type{}, err
	}

	frames, err := parseMonstdatFrames(row[columns.frames], id)
	if err != nil {
		return monsters.Type{}, err
	}

	ai, err := aiOrdinal(row[columns.ai])
	if err != nil {
		return monsters.Type{}, fmt.Errorf("monsters: monstdat row %s: %w", id, err)
	}

	class, ok := monsterClasses[row[columns.monsterClass]]
	if !ok {
		return monsters.Type{}, fmt.Errorf("monsters: monstdat row %s: unknown monsterClass %q",
			id, row[columns.monsterClass])
	}

	return monsters.Type{
		ID: id, Name: row[columns.name], Behaviour: row[columns.ai],
		Level: numbers.level, Experience: uint32(numbers.exp),
		MinHP: numbers.hpMin, MaxHP: numbers.hpMax,
		MinDamage:        numbers.minDamage,
		MaxDamage:        numbers.maxDamage,
		MinDamageSpecial: numbers.minDamageSpecial,
		MaxDamageSpecial: numbers.maxDamageSpecial,
		Armour:           numbers.armorClass,
		Intelligence:     numbers.intelligence,
		Frames:           frames,
		Payload:          Payload{AI: ai, Class: class},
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

// aiOrdinal maps the monstdat `ai` column spelling onto MonsterAIID through the
// canonical Diablo table: a spelling the behaviour registry does not know is an
// error, so a renamed row cannot silently fall back to ordinal 0.
func aiOrdinal(name string) (int8, error) {
	id, ok := monstdat.AIOrdinal(name)
	if !ok {
		return AIInvalid, fmt.Errorf("unknown ai %q", name)
	}

	return int8(id), nil
}
