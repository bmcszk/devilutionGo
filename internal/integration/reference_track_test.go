package integration_test

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
)

const referenceTrackPath = "../../internal/testdata/demo/demo_0.reference_track.tsv"

var portModeNames = map[entities.Mode]string{
	entities.ModeStand:       "Stand",
	entities.ModeWalk:        "Walk",
	entities.ModeAttack:      "Attack",
	entities.ModeHitRecovery: "HitRecovery",
	entities.ModeBlock:       "Block",
	entities.ModeSpell:       "Spell",
	entities.ModeCast:        "Cast",
	entities.ModeDeath:       "Death",
	entities.ModeDead:        "Dead",
}

var referenceTrackFirstHeroDivergence = heroTrackDivergence{
	port: trackRow{
		tick: 203,
		hero: heroState{
			tileX: 90, tileY: 48, futureX: 90, futureY: 48,
			mode: "Attack", action: "ACTION_NONE", p1: 88,
		},
		cursor: cursorTrack{x: 92, y: 47, object: -1},
	},
	reference: trackRow{
		tick: 203,
		hero: heroState{
			tileX: 90, tileY: 48, futureX: 91, futureY: 48,
			mode: "Walk", action: "ACTION_ATTACKMON", p1: 88,
		},
		cursor: cursorTrack{x: 92, y: 47, object: -1},
	},
}

var referenceTrackFirstCursorDivergence = heroTrackDivergence{
	port: trackRow{
		tick:   0,
		hero:   heroState{tileX: 77, tileY: 46, futureX: 77, futureY: 46, mode: "Stand", action: "ACTION_NONE"},
		cursor: cursorTrack{x: 79, y: 48, object: -1},
	},
	reference: trackRow{
		tick:   0,
		hero:   heroState{tileX: 77, tileY: 46, futureX: 77, futureY: 46, mode: "Stand", action: "ACTION_NONE"},
		cursor: cursorTrack{x: 66, y: 47, object: -1},
	},
}

type heroState struct {
	tileX, tileY     int
	futureX, futureY int
	mode             string
	action           string
	p1, p2, p3, p4   int
}

type cursorTrack struct {
	x, y   int
	object int
}

type trackRow struct {
	tick   int
	hero   heroState
	cursor cursorTrack
}

type heroTrackDivergence struct {
	port, reference trackRow
}

type referenceTrack struct {
	rows      []trackRow
	modeMap   map[string]string
	actionMap map[string]string
}

type heroTrackRecorder struct {
	lane *tapeLane
	rows []trackRow
}

func TestLiveBootReferenceTrackLeavesTheReferenceAtTheMeasuredTick(t *testing.T) {
	// given the committed reference track manifest and the port replay's own track
	manifest := loadReferenceTrack(t)
	track := replayHeroTrack(t)

	// when both tracks are walked tick by tick by canonical name
	firstHero, heroDiverged := firstReferenceHeroDivergence(track, manifest)
	firstCursor, cursorDiverged := firstReferenceCursorDivergence(track, manifest)
	if !heroDiverged {
		t.Fatal("the port hero track matches the reference on every tick: the measured divergence vanished")
	}
	if !cursorDiverged {
		t.Fatal("the port cursor track matches the reference on every tick: the measured divergence vanished")
	}

	// then the first divergences are the committed ticks and rows
	assertFirstHeroDivergence(t, firstHero)
	assertFirstCursorDivergence(t, firstCursor)
}

func assertFirstHeroDivergence(t *testing.T, first heroTrackDivergence) {
	t.Helper()

	want := referenceTrackFirstHeroDivergence
	if first.port.tick != want.port.tick || first.port.hero != want.port.hero ||
		first.reference.tick != want.reference.tick || first.reference.hero != want.reference.hero {
		t.Fatalf("first hero divergence tick=%d port=[%s] reference=[%s], want committed tick=%d port=[%s] reference=[%s]",
			first.port.tick, first.port.hero, first.reference.hero,
			want.port.tick, want.port.hero, want.reference.hero)
	}
}

func assertFirstCursorDivergence(t *testing.T, first heroTrackDivergence) {
	t.Helper()

	want := referenceTrackFirstCursorDivergence
	if first.port.tick != want.port.tick || first.port.cursor != want.port.cursor ||
		first.reference.tick != want.reference.tick || first.reference.cursor != want.reference.cursor {
		t.Fatalf("first cursor divergence tick=%d port=[%s] reference=[%s], want committed tick=%d port=[%s] reference=[%s]",
			first.port.tick, first.port.cursor, first.reference.cursor,
			want.port.tick, want.port.cursor, want.reference.cursor)
	}
}

func replayHeroTrack(t *testing.T) []trackRow {
	t.Helper()

	rec := &heroTrackRecorder{}
	run := replayTheTapeWith(t, liveBootSource(t), tapeWiringLiveAI, heroTrackHooks(rec), nil)
	if rec.lane != run.lane {
		t.Fatal("the recorder bound a different lane than the replay ran on")
	}

	return rec.rows
}

func heroTrackHooks(rec *heroTrackRecorder) tapeLaneHooks {
	return tapeLaneHooks{
		beforeClicks: func(_ *kernel.Kernel, lane *tapeLane) { rec.lane = lane },
		afterPlayers: func(k *kernel.Kernel, _ *tapeLane) {
			k.Register(kernel.KindProcessVision, rec.record)
		},
	}
}

func (r *heroTrackRecorder) record(c kernel.Command, _ *kernel.Streams) []kernel.Event {
	hero := r.lane.hero
	cursorState := r.lane.tracker.Cursor()
	r.rows = append(r.rows, trackRow{
		tick: int(c.Tick),
		hero: heroState{
			tileX: hero.Position.Tile.X, tileY: hero.Position.Tile.Y,
			futureX: hero.Position.Future.X, futureY: hero.Position.Future.Y,
			mode:   portModeName(hero.Mode),
			action: portActionName(hero.DestAction),
			p1:     hero.DestParam1, p2: hero.DestParam2, p3: hero.DestParam3, p4: hero.DestParam4,
		},
		cursor: cursorTrack{x: cursorState.Tile.X, y: cursorState.Tile.Y, object: cursorState.Object},
	})

	return nil
}

func portModeName(mode entities.Mode) string {
	if name, ok := portModeNames[mode]; ok {
		return name
	}

	return "Unknown" + strconv.Itoa(int(mode))
}

func portActionName(action int8) string {
	switch action {
	case player.ActionNone:
		return "ACTION_NONE"
	case player.ActionOperate:
		return "ACTION_OPERATE"
	case player.ActionPickupItem:
		return "ACTION_PICKUPITEM"
	case player.ActionPickupAItem:
		return "ACTION_PICKUPAITEM"
	case player.ActionAttackMon:
		return "ACTION_ATTACKMON"
	default:
		return "ACTION_VALUE_" + strconv.Itoa(int(action))
	}
}

func loadReferenceTrack(t *testing.T) referenceTrack {
	t.Helper()

	body, err := os.ReadFile(referenceTrackPath)
	if err != nil {
		t.Fatalf("read the reference track manifest: %v", err)
	}

	return parseReferenceTrack(t, string(body))
}

func parseReferenceTrack(t *testing.T, body string) referenceTrack {
	t.Helper()

	track := referenceTrack{modeMap: map[string]string{}, actionMap: map[string]string{}}
	sawHeader := false
	for _, line := range strings.Split(body, "\n") {
		switch {
		case line == "":
		case strings.HasPrefix(line, "#"):
			loadReferenceTrackMeta(&track, strings.TrimSpace(strings.TrimPrefix(line, "#")))
		case !sawHeader:
			sawHeader = true
		default:
			track.rows = append(track.rows, parseHeroTrackRow(t, line))
		}
	}
	if !sawHeader {
		t.Fatal("the reference track manifest carries no column header")
	}
	if len(track.rows) == 0 {
		t.Fatal("the reference track manifest carries no rows")
	}

	return track
}

func loadReferenceTrackMeta(track *referenceTrack, line string) {
	fields := strings.Split(line, "\t")
	if len(fields) != 3 {
		return
	}
	switch fields[0] {
	case "mode_map":
		track.modeMap[fields[1]] = fields[2]
	case "action_map":
		track.actionMap[fields[1]] = fields[2]
	default:
	}
}

func parseHeroTrackRow(t *testing.T, line string) trackRow {
	t.Helper()

	fields := strings.Split(line, "\t")
	if len(fields) != 14 {
		t.Fatalf("reference track row %q carries %d columns, want 14", line, len(fields))
	}

	return trackRow{
		tick: atoiColumn(t, fields[0]),
		hero: heroState{
			tileX: atoiColumn(t, fields[1]), tileY: atoiColumn(t, fields[2]),
			futureX: atoiColumn(t, fields[3]), futureY: atoiColumn(t, fields[4]),
			mode: fields[5], action: fields[6],
			p1: atoiColumn(t, fields[7]), p2: atoiColumn(t, fields[8]),
			p3: atoiColumn(t, fields[9]), p4: atoiColumn(t, fields[10]),
		},
		cursor: cursorTrack{
			x: atoiColumn(t, fields[11]), y: atoiColumn(t, fields[12]),
			object: atoiColumn(t, fields[13]),
		},
	}
}

func atoiColumn(t *testing.T, field string) int {
	t.Helper()

	n, err := strconv.Atoi(field)
	if err != nil {
		t.Fatalf("reference track column %q is not an integer: %v", field, err)
	}

	return n
}

func firstReferenceHeroDivergence(track []trackRow, manifest referenceTrack) (heroTrackDivergence, bool) {
	for i, row := range track {
		reference := referenceRowAt(manifest, i)
		if row.tick != i || reference.tick != i || row.hero != reference.hero {
			return heroTrackDivergence{port: row, reference: reference}, true
		}
	}

	return heroTrackDivergence{}, false
}

func firstReferenceCursorDivergence(track []trackRow, manifest referenceTrack) (heroTrackDivergence, bool) {
	for i, row := range track {
		reference := referenceRowAt(manifest, i)
		if row.cursor != reference.cursor {
			return heroTrackDivergence{port: row, reference: reference}, true
		}
	}

	return heroTrackDivergence{}, false
}

func referenceRowAt(manifest referenceTrack, tick int) trackRow {
	if tick >= len(manifest.rows) {
		return trackRow{tick: tick}
	}

	return normaliseReferenceRow(manifest.rows[tick], manifest)
}

func normaliseReferenceRow(row trackRow, manifest referenceTrack) trackRow {
	if mapped, ok := manifest.modeMap[row.hero.mode]; ok {
		row.hero.mode = mapped
	}
	if mapped, ok := manifest.actionMap[row.hero.action]; ok {
		row.hero.action = mapped
	}

	return row
}

func (r heroState) String() string {
	return fmt.Sprintf("tile={%d,%d} future={%d,%d} mode=%s action=%s params=%d,%d,%d,%d",
		r.tileX, r.tileY, r.futureX, r.futureY, r.mode, r.action, r.p1, r.p2, r.p3, r.p4)
}

func (c cursorTrack) String() string {
	return fmt.Sprintf("cursor={%d,%d} object=%d", c.x, c.y, c.object)
}

func (r trackRow) String() string {
	return fmt.Sprintf("tick=%d %s %s", r.tick, r.hero, r.cursor)
}
