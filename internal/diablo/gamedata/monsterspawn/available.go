package monsterspawn

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
)

const (
	// Retail is a full game: always-available and retail monsters both spawn.
	Retail GameMode = iota
	// Shareware is gbIsSpawn set: retail monsters never spawn.
	Shareware
)

const (
	// AvailabilityNever never spawns (MonsterAvailability::Never).
	AvailabilityNever Availability = iota
	// AvailabilityAlways always spawns (MonsterAvailability::Always).
	AvailabilityAlways
	// AvailabilityRetail spawns only in retail builds (MonsterAvailability::Retail).
	AvailabilityRetail
)

// Monstdat column names this package reads. They are resolved BY HEADER NAME
// through MonsterData.Field, never by index: the committed TSV's column order is
// the corpus's layout and a reorder must not silently move the spawn gate.
const (
	columnAvailability = "availability"
	columnMinDunLvl    = "minDunLvl"
	columnMaxDunLvl    = "maxDunLvl"
)

// ErrColumnMissing is the sentinel a narrow table reports: the caller's corpus
// does not carry the column the gate reads. It is exported because the error is
// the caller's to fold into its own report.
var ErrColumnMissing = errors.New("monsterspawn: corpus lacks a gate column")

// availabilityNames maps the monstdat availability column spelling to its
// MonsterAvailability ordinal (tables/monstdat.h:92-96). It is the canonical
// spelling table: the monstdat reader and this gate both resolve through it, so
// the two cannot drift.
var availabilityNames = map[string]Availability{
	"Never":  AvailabilityNever,
	"Always": AvailabilityAlways,
	"Retail": AvailabilityRetail,
}

// GameMode selects the shareware gate of IsMonsterAvailable: upstream's
// gbIsSpawn (monster.cpp:3162-3163).
type GameMode uint8

// Availability is a monstdat row's spawn class (MonsterAvailability,
// tables/monstdat.h:92-96).
type Availability uint8

// SpawnRule is the monstdat gating triple IsMonsterAvailable reads
// (monster.cpp:3158-3167).
type SpawnRule struct {
	// Availability is the monster's spawn class.
	Availability Availability
	// MinDunLvl and MaxDunLvl bound the dungeons it spawns on, inclusive.
	MinDunLvl, MaxDunLvl int
}

// AvailabilityByName resolves one availability column spelling.
func AvailabilityByName(name string) (Availability, bool) {
	availability, ok := availabilityNames[name]

	return availability, ok
}

// IsMonsterAvailable is IsMonsterAvailable (monster.cpp:3158-3167): never-class
// monsters are out, shareware excludes retail-class monsters, and everything
// else is gated by the level band.
func IsMonsterAvailable(rule SpawnRule, mode GameMode, currLevel int) bool {
	if rule.Availability == AvailabilityNever {
		return false
	}

	if mode == Shareware && rule.Availability == AvailabilityRetail {
		return false
	}

	return currLevel >= rule.MinDunLvl && currLevel <= rule.MaxDunLvl
}

// ParseSpawnRule extracts the gate from one monstdat row: its availability class
// and its dungeon-level band, both read BY HEADER NAME so a column reorder cannot
// move the gate.
func ParseSpawnRule(monster monstdat.MonsterData) (SpawnRule, error) {
	raw, ok := monster.Field(columnAvailability)
	if !ok {
		return SpawnRule{}, fmt.Errorf("monsterspawn: %s: %w", monster.ID, ErrColumnMissing)
	}

	availability, ok := availabilityNames[raw]
	if !ok {
		return SpawnRule{}, fmt.Errorf("monsterspawn: %s: unknown availability %q", monster.ID, raw)
	}

	minDunLvl, err := columnInt(monster, columnMinDunLvl)
	if err != nil {
		return SpawnRule{}, err
	}

	maxDunLvl, err := columnInt(monster, columnMaxDunLvl)
	if err != nil {
		return SpawnRule{}, err
	}

	return SpawnRule{Availability: availability, MinDunLvl: minDunLvl, MaxDunLvl: maxDunLvl}, nil
}

// columnInt reads one integer monstdat column by header name.
func columnInt(monster monstdat.MonsterData, column string) (int, error) {
	raw, ok := monster.Field(column)
	if !ok {
		return 0, fmt.Errorf("monsterspawn: %s: %w", monster.ID, ErrColumnMissing)
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("monsterspawn: %s: %s %q: %w", monster.ID, column, raw, err)
	}

	return value, nil
}
