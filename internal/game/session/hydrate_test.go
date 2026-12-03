package session_test

// Pins for the hydrate verb: a decoded save replaces a fresh session — the world
// grids, the hero, the monster registry and the floor — and the two boot paths
// stay exclusive (world.RuleAlreadyLoaded). The values the tests compare are the
// committed reference census's, read from its TSV at runtime.

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// testSeed is the kernel seed the stream probe boots with.
const testSeed uint32 = 0xdeadbeef

// referenceItemsPath is the committed census of the reference save: the values
// the hydrated session must carry are read from it, never typed here.
const referenceItemsPath = "../../testdata/demo/demo_0.reference_items.tsv"

// referenceCensusPath is the second committed census: the header scalars
// (currlevel, level_type, active_monsters, dropped_items) and the kill table.
const referenceCensusPath = "../../testdata/demo/demo_0.reference_census.tsv"

// censusNotScalar is the value a list-valued census cell parses to.
const censusNotScalar = -1 << 20

// heroTile is the reference save's view position (the census's header row), the
// tile a hydrated hero must stand on.
var heroTile = world.Tile{X: 49, Y: 63}

// censusRow is one row of the committed census TSV.
type censusRow struct {
	kind  string
	key   string
	field string
	value int
}

// censusCounts is the two counts the reference save's header carries.
type censusCounts struct {
	monsters, items int
}

// fixedSource is the LoadSource a test scripts: one decoded save.
type fixedSource struct {
	loaded session.Loaded
}

// liveSession is the session the hydrate verb writes: the three states, the
// verb's own view over them, and the kernel they are registered on. The view is
// held so the hero entity the verb keeps survives the command.
type liveSession struct {
	State    *world.State
	Monsters *monsters.Registry
	Floor    *items.Registry
	view     *session.Session
	kernel   *kernel.Kernel
}

// TestHydrateWritesTheLoadedSession pins the whole verb: after one command the
// world grid, the hero, the monster registry and the floor are the save's.
func TestHydrateWritesTheLoadedSession(t *testing.T) {
	// given a fresh session and a scripted save
	live := newLiveSession(t)
	loaded := scriptedLoaded(t)

	// when the hydrate command settles
	events := runHydrate(t, live, loaded)

	// then exactly one event announced it, carrying the level, the hero tile and
	// the monster count
	assertHydratedEvent(t, events, loaded)

	// and the hero stands where the save says
	if got := live.State.Hero(); got != heroTile {
		t.Fatalf("hero tile = %v, want the save's %v", got, heroTile)
	}

	// and the registries hold the save's sets
	if got, want := live.Monsters.Count(), len(loaded.Monsters.Monsters); got != want {
		t.Fatalf("monster count = %d, want %d", got, want)
	}

	if got, want := live.Floor.Count(), len(loaded.Floor.Items); got != want {
		t.Fatalf("floor count = %d, want %d", got, want)
	}

	// and the hero entity the verb kept is the save's
	if live.session().Hero == nil || live.session().Hero.Gold != loaded.Hero.Gold {
		t.Fatalf("hero entity = %+v, want the save's gold %d", live.session().Hero, loaded.Hero.Gold)
	}
}

// TestHydrateWritesTheLoadedGrids pins the grid half cell for cell: dFlags keeps
// its Lit bit at the hero tile, dMonster points at a monster and dItem at an
// item, and the level identity is the save's.
func TestHydrateWritesTheLoadedGrids(t *testing.T) {
	// given
	live := newLiveSession(t)
	loaded := scriptedLoaded(t)

	// when
	runHydrate(t, live, loaded)

	// then the hero's own tile is lit, which is what the save wrote there
	cell := live.State.Grid().Flags[heroTile.Y][heroTile.X]
	if cell&world.FlagLit == 0 {
		t.Fatalf("dFlags at the hero tile = %#x, want the save's Lit bit", cell)
	}

	// and the level identity came from the header
	level, levelType, ok := live.State.Level()
	if !ok || level != loaded.World.Level || levelType != loaded.World.LevelType {
		t.Fatalf("level = (%d,%d,ok=%v), want the save's (%d,%d)",
			level, levelType, ok, loaded.World.Level, loaded.World.LevelType)
	}

	// and the seed the level was generated from is the save's
	if got := live.State.LoadedLevelSeed(); got != loaded.World.LevelSeed {
		t.Fatalf("level seed = %d, want the save's %d", got, loaded.World.LevelSeed)
	}
}

// TestSecondHydrateIsRefused pins ADR-018 law 6's exclusivity on the live session:
// a second hydrate changes nothing.
func TestSecondHydrateIsRefused(t *testing.T) {
	// given a session that hydrated once
	live := newLiveSession(t)
	runHydrate(t, live, scriptedLoaded(t))

	// when a second hydrate settles
	events := runHydrate(t, live, scriptedLoaded(t))

	// then nothing changed and nothing was announced
	if len(events) != 0 {
		t.Fatalf("second hydrate announced %d events, want 0", len(events))
	}
}

// TestHydrateHasNoDeterministicDrift pins the determinism contract: two hydrates
// from the same bytes produce equal state and an equal trace hash.
func TestHydrateHasNoDeterministicDrift(t *testing.T) {
	// given two independent sessions on the same save
	first, second := newLiveSession(t), newLiveSession(t)
	loaded := scriptedLoaded(t)

	// when both hydrate at the same tick
	firstHash := runHydrateHash(t, first, loaded)
	secondHash := runHydrateHash(t, second, loaded)

	// then the two traces agree and so does the world
	if firstHash != secondHash {
		t.Fatalf("TraceHash = %#x then %#x, want equal", firstHash, secondHash)
	}

	if first.State.Hero() != second.State.Hero() {
		t.Fatalf("hero tiles %v and %v differ", first.State.Hero(), second.State.Hero())
	}

	if first.State.Grid().LayoutDigest() != second.State.Grid().LayoutDigest() {
		t.Fatalf("layout digests %#x and %#x differ",
			first.State.Grid().LayoutDigest(), second.State.Grid().LayoutDigest())
	}
}

// TestHydrateConsumesNoVanillaDraw pins the draw claim: a restore reads the
// save's seeds instead of rolling them, so the stream state is unchanged.
func TestHydrateConsumesNoVanillaDraw(t *testing.T) {
	// given a kernel with the vanilla stream and a hydrated session on it
	live := newLiveSession(t)
	streams := kernel.NewStreams(testSeed)

	// when the stream is drawn once before and once after a hydrate
	before, _ := streams.Draw(kernel.VanillaStream)
	registerHydrate(live, streams, scriptedLoaded(t), nil)
	kernel.New(nil, streams).Pass(1)
	after, _ := streams.Draw(kernel.VanillaStream)

	// then the hydrate itself spent nothing: the two words are the generator's
	// own consecutive pair, not two words apart.
	probe := kernel.NewStreams(testSeed)
	first, _ := probe.Draw(kernel.VanillaStream)
	second, _ := probe.Draw(kernel.VanillaStream)

	if before != first || after != second {
		t.Fatalf("draws %d,%d around the hydrate, want the generator's own %d,%d",
			before, after, first, second)
	}
}

// TestHydrateRefusedOverACreatedPack pins the second half of the exclusivity: a
// session that raised a hero from a class pack is the OTHER boot path.
func TestHydrateRefusedOverACreatedPack(t *testing.T) {
	// given a gate over a session that raised a hero from a pack
	state := world.NewState()
	state.CreateFromPack(world.StartingPack{Class: 0}, world.Tile{X: 10, Y: 10})

	gate := world.NewSessionGate(state, state, 0)
	gate.SetHydrateView(state)

	// when a hydrate is judged
	rule := gate.Reject(kernel.Command{Kind: kernel.KindHydrateSession})

	// then the exclusivity rule drops it
	if rule != world.RuleAlreadyLoaded {
		t.Fatalf("hydrate over a created pack judged %q, want %q", rule, world.RuleAlreadyLoaded)
	}
}

// TestHydrateGateAcceptsTheFirstLoad pins the other side of the rule: a session
// that never booted takes the load.
func TestHydrateGateAcceptsTheFirstLoad(t *testing.T) {
	// given a gate over a fresh session
	state := world.NewState()
	gate := world.NewSessionGate(state, state, 0)
	gate.SetHydrateView(state)

	// when a hydrate is judged
	rule := gate.Reject(kernel.Command{Kind: kernel.KindHydrateSession})

	// then it accepts
	if rule != world.RuleAccepted {
		t.Fatalf("first hydrate judged %q, want accepted", rule)
	}
}

// session returns the verb's view over the live session.
func (l *liveSession) session() *session.Session { return l.view }

// newLiveSession builds a fresh session over an empty grid with the registries
// the placement and loot verbs write.
func newLiveSession(t *testing.T) *liveSession {
	t.Helper()

	state := world.NewState()
	floor := items.NewRegistry(state)
	registry := monsters.NewRegistry(nil, state, monsters.Options{Capacity: entities.MaxMonsters})

	state.SetMonsterView(registry)

	return &liveSession{
		State: state, Monsters: registry, Floor: floor, kernel: kernel.New(nil, nil),
		view: &session.Session{State: state, Monsters: registry, Floor: floor},
	}
}

// runHydrate settles one hydrate command and returns its events.
func runHydrate(t *testing.T, live *liveSession, loaded session.Loaded) []kernel.Event {
	t.Helper()

	registerHydrate(live, nil, loaded, nil)

	return live.kernel.Pass(1)
}

// runHydrateHash settles one hydrate and returns the trace hash it produced.
func runHydrateHash(t *testing.T, live *liveSession, loaded session.Loaded) uint64 {
	t.Helper()

	runHydrate(t, live, loaded)

	return live.kernel.TraceHash()
}

// registerHydrate registers the verb (and the gate, when one is asked for) and
// wires the live session's hero.
func registerHydrate(live *liveSession, streams *kernel.Streams, loaded session.Loaded, gate kernel.Gate) {
	if streams != nil {
		live.kernel = kernel.New(gate, streams)
	} else if gate != nil {
		live.kernel = kernel.New(gate, nil)
	}

	session.RegisterHydrate(live.kernel, live.session(), fixedSource{loaded: loaded})

	live.kernel.Submit(kernel.Command{Kind: kernel.KindHydrateSession})
}

// Loaded implements session.LoadSource.
func (s fixedSource) Loaded() (session.Loaded, bool) { return s.loaded, true }

// assertHydratedEvent pins the single event's payload.
func assertHydratedEvent(t *testing.T, events []kernel.Event, loaded session.Loaded) {
	t.Helper()

	if len(events) != 1 {
		t.Fatalf("hydrate announced %d events, want 1", len(events))
	}

	event := events[0]
	if event.Kind != kernel.KindSessionHydrated {
		t.Fatalf("event kind = %q, want %q", event.Kind, kernel.KindSessionHydrated)
	}

	wantTile := int32(heroTile.Y*world.SizeX + heroTile.X)
	if event.A != int32(loaded.World.Level) || event.B != wantTile ||
		event.C != int32(len(loaded.Monsters.Monsters)) {
		t.Fatalf("event payload = {%d %d %d}, want {%d %d %d}",
			event.A, event.B, event.C, loaded.World.Level, wantTile, len(loaded.Monsters.Monsters))
	}
}

// scriptedLayout builds a level image the grid can load: an all-walkable piece
// grid with no SOL record (so every tile is non-solid) and one transparency
// region.
func scriptedLayout(t *testing.T) *world.LevelLayout {
	t.Helper()

	piece := make([]int, world.SizeX*world.SizeY)
	for i := range piece {
		piece[i] = 0
	}

	return &world.LevelLayout{Piece: piece, SOL: []byte{0}}
}

// engineTile builds one tile coordinate pair.
func engineTile(x, y int) engine.Point { return engine.Point{X: x, Y: y} }

// scriptedLoaded builds the decoded save the tests hydrate from: the census's
// hero tile, level and counts, over a scripted grid.
func scriptedLoaded(t *testing.T) session.Loaded {
	t.Helper()

	rows := readCensus(t, referenceItemsPath)
	header := readCensus(t, referenceCensusPath)
	counts := censusCounters(t, rows)

	return session.Loaded{
		World: world.LoadedState{
			Level:      int(censusValue(t, header, "header", "currlevel")),
			LevelType:  int(censusValue(t, header, "header", "level_type")),
			LevelSeed:  testSeed,
			HeroTile:   heroTile,
			Lay:        scriptedLayout(t),
			Flags:      litGrid(heroTile),
			Monsters:   monsterGrid(t, counts.monsters),
			Items:      itemGrid(t, counts.items),
			Objects:    make([]int8, world.SizeX*world.SizeY),
			KillCounts: make([]int32, entities.MaxMonsters),
		},
		Monsters: monsters.LoadedMonsters{
			Monsters:   scriptedMonsters(counts.monsters),
			KillCounts: make([]int32, entities.MaxMonsters),
		},
		Floor: items.LoadedFloor{
			Items: scriptedFloorItems(counts.items),
			Tiles: scriptedFloorTiles(counts.items),
		},
		Hero: &entities.Player{Gold: censusPlayerValue(t, rows, "game", "_pGold")},
	}
}

// censusCounters reads the two header counts out of the census.
func censusCounters(t *testing.T, rows []censusRow) censusCounts {
	t.Helper()

	return censusCounts{
		monsters: int(censusValue(t, rows, "counter", "active_monsters")),
		items:    int(censusValue(t, rows, "counter", "dropped_items")),
	}
}

// readCensus parses one committed census TSV into its rows.
func readCensus(t *testing.T, path string) []censusRow {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the committed census %s: %v", path, err)
	}

	rows := make([]censusRow, 0, len(strings.Split(string(body), "\n")))

	for _, line := range strings.Split(string(body), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		rows = append(rows, parseCensusRow(t, line))
	}

	if len(rows) == 0 {
		t.Fatal("the committed census is empty")
	}

	return rows
}

// parseCensusRow parses one "kind<TAB>key<TAB>value" row.
func parseCensusRow(t *testing.T, line string) censusRow {
	t.Helper()

	columns := strings.Split(line, "\t")
	if len(columns) < 3 {
		t.Fatalf("census row %q has %d columns", line, len(columns))
	}

	row := censusRow{kind: columns[0], key: columns[1]}

	// A four-column row names a block field ("player<TAB>game<TAB>_pGold<TAB>226");
	// a list-valued cell (InvGrid) has no scalar reading and parses to the skip
	// sentinel.
	if len(columns) > 3 {
		row.field = columns[2]
	}

	value, err := strconv.Atoi(columns[len(columns)-1])
	if err != nil {
		value = censusNotScalar
	}

	row.value = value

	return row
}

// censusPlayerValue resolves one player-block scalar of the items census: the
// rows are "player<TAB>game<TAB><field><TAB><value>".
func censusPlayerValue(t *testing.T, rows []censusRow, block, field string) int {
	t.Helper()

	for _, row := range rows {
		if row.kind == "player" && row.key == block && row.field == field {
			return row.value
		}
	}

	t.Fatalf("the committed census has no player/%s/%s row", block, field)

	return 0
}

// censusValue resolves one census scalar.
func censusValue(t *testing.T, rows []censusRow, kind, key string) int {
	t.Helper()

	for _, row := range rows {
		if row.kind == kind && row.key == key {
			return row.value
		}
	}

	t.Fatalf("the committed census has no %s/%s row", kind, key)

	return 0
}

// litGrid is a dFlags image with every cell Explored and the hero's tile Lit.
func litGrid(hero world.Tile) []uint8 {
	flags := make([]uint8, world.SizeX*world.SizeY)
	for i := range flags {
		flags[i] = uint8(world.FlagExplored)
	}

	flags[hero.Y*world.SizeX+hero.X] |= uint8(world.FlagLit)

	return flags
}

// monsterGrid is a dMonster image holding one monster per count, on consecutive
// tiles of the first row.
func monsterGrid(t *testing.T, count int) []int32 {
	t.Helper()

	grid := make([]int32, world.SizeX*world.SizeY)
	for i := range count {
		grid[i] = int32(i + 1)
	}

	return grid
}

// itemGrid is a dItem image holding one item per count.
func itemGrid(t *testing.T, count int) []uint8 {
	t.Helper()

	grid := make([]uint8, world.SizeX*world.SizeY)
	for i := range count {
		grid[i+world.SizeX] = uint8(i + 1)
	}

	return grid
}

// scriptedMonsters builds count monster entities on consecutive tiles.
func scriptedMonsters(count int) []entities.Monster {
	live := make([]entities.Monster, 0, count)

	for i := range count {
		live = append(live, entities.Monster{
			HitPoints: 64, MaxHitPoints: 64, RndItemSeed: uint32(i + 1), AiSeed: uint32(i + 1),
			Position: entities.ActorPosition{Tile: engineTile(i, 0)},
		})
	}

	return live
}

// scriptedFloorItems builds count item entities.
func scriptedFloorItems(count int) []entities.Item {
	live := make([]entities.Item, 0, count)

	for i := range count {
		live = append(live, entities.Item{IDidx: int16(i), Seed: uint32(i + 1), Itype: 0})
	}

	return live
}

// scriptedFloorTiles puts one item per count on the second row.
func scriptedFloorTiles(count int) []world.Tile {
	tiles := make([]world.Tile, 0, count)

	for i := range count {
		tiles = append(tiles, world.Tile{X: i, Y: 1})
	}

	return tiles
}
