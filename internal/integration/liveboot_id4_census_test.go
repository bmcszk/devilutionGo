package integration_test

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	diabloinventory "github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	dmonsters "github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

const (
	id4CensusMonsterID        = 4
	id4CensusMonsterSeed      = 1893935951
	id4CensusDormantHP        = 128
	id4CensusMinHit           = 15
	id4CensusFixedShift       = 6
	id4CensusVariantEnv       = "DG_ID4_CENSUS_VARIANT"
	id4CensusVariantOn        = "hero-target"
	objSarcOtype         int8 = 48
	objL5SarcOtype       int8 = 108
)

const (
	id4CensusBaseline id4CensusMode = iota
	id4CensusHeroTargetVariant
)

type id4CensusMode int

type id4Snapshot struct {
	tick           uint32
	found          bool
	seed           uint32
	tile           world.Tile
	future         world.Tile
	activeForTicks uint8
	mode           uint8
	hp             int
	alive          bool
}

type id4OperateRecord struct {
	tick  uint32
	id    int
	otype int8
	tile  world.Tile
	var1  int
	var2  int
}

type id4ArmingRecord struct {
	tick     uint32
	objectID int
	otype    int8
	cursor   world.Tile
	hero     world.Tile
}

type id4SpawnRecord struct {
	tick  uint32
	ope   id4OperateRecord
	item  int
	itype int8
	value int
	tile  world.Tile
}

type id4SpawnIdentity struct {
	tick        uint32
	objectID    int
	otype       int8
	operateTile world.Tile
	var1        int
	var2        int
	item        int
	itype       int8
	value       int
	tile        world.Tile
}

type id4CensusRun struct {
	mode     id4CensusMode
	run      tapeRun
	recorder *id4CensusRecorder
}

type id4CensusRecorder struct {
	registry     *gamemonsters.Registry
	objects      *objects.Registry
	floor        *items.Registry
	hero         *entities.Player
	currentTick  int
	actionBefore int8
	paramBefore  int
	snapshots    []id4Snapshot
	operates     []id4OperateRecord
	armings      []id4ArmingRecord
	spawns       []id4SpawnRecord
}

type id4OperateRecorder struct {
	inner player.OperateView
	rec   *id4CensusRecorder
}

type id4HeroTargetView struct {
	hero *entities.Player
}

func TestLiveBootID4DormancyCensus(t *testing.T) {
	// given the live-boot replay over the baseline lane, or the hero-target variant with the switch on
	mode := id4CensusModeFromEnv()
	census := replayID4Census(t, mode)

	// when the replay completes
	logID4Census(t, census)

	// then monster id 4 stayed dormant on every tick, and the guard names any trajectory that wakes it
	assertID4Dormant(t, census)
	assertID4BaselineSpawnIdentity(t, census)
}

func replayID4Census(t *testing.T, mode id4CensusMode) id4CensusRun {
	t.Helper()

	src, rec := newID4CensusLane(t, mode)
	raw := readTapeFixture(t)
	geometry := tapeGeometry(t, raw)
	src.lane.tracker = game.NewCursorTracker(geometry, src.lane.probe, src.lane.state.Hero())

	replay := game.NewDemoReplay(src.kernel)
	src.lane.queueFrame = replay.QueueCommand
	replay.
		WithHydrate(tapeHydrate{}).
		WithPerTickVerbs(src.lane.perTickVerbs).
		WithClickRouter(src.lane.clickRouter()).
		WithPointer(src.lane.pointerSink()).
		WithFrameHook(src.lane.cursorFrame())

	hash, err := replay.ReplayUpstream(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	return id4CensusRun{
		mode:     mode,
		run:      tapeRun{lane: src.lane, kernel: src.kernel, stats: replay.Stats(), hash: hash},
		recorder: rec,
	}
}

func newID4CensusLane(t *testing.T, mode id4CensusMode) (*tapeSession, *id4CensusRecorder) {
	t.Helper()

	source := liveBootSource(t)
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}
	loaded = attachLoadReplay(t, loaded, source)

	state := world.NewState()
	floor := items.NewRegistry(state)
	aiWorld := coreai.StateWorld{State: state, Sight: coreai.NewSight(state), Heroes: id4Heroes(mode, loaded.Hero)}
	registry, streams := tapeRegistry(
		t, state, floor, loaded.Hero, tapeWiringLiveAI, tapeLevelTypes(t, source, loaded), aiWorld)
	state.SetMonsterView(registry)
	k := tapeKernel(state, registry, streams)
	registerTapeLane(k, registry, aiWorld, tapeWiringLiveAI)

	visions := light.NewVisionList()
	lights := light.NewLightList()
	objectRegistry := objects.NewRegistry(state)
	lane := &tapeLane{
		state: state, registry: registry, floor: floor, hero: loaded.Hero,
		view:    &session.Session{State: state, Monsters: registry, Floor: floor, Objects: objectRegistry, Hero: loaded.Hero},
		visions: visions, lights: lights, kernel: k, streams: streams,
		probe: cursor.NewStateProbe(state, registry).WithItems(floor).WithObjects(objectRegistry),
	}
	lane.view.Vision = vision.NewSessionVision(visions)
	rec := &id4CensusRecorder{
		registry: registry, objects: objectRegistry, floor: floor, hero: loaded.Hero, currentTick: -1,
	}
	lane.player = newID4CensusPlayer(t, lane, loaded, aiWorld, visions, rec)
	if !lane.player.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused the committed class row")
	}
	registerID4CensusHandlers(t, k, lane, rec)
	session.RegisterHydrate(k, lane.view, fixedSpanSource{loaded: loaded})
	vision.Register(k, state, visions, lights)

	return &tapeSession{lane: lane, kernel: k}, rec
}

func newID4CensusPlayer(
	t *testing.T, lane *tapeLane, loaded session.Loaded, aiWorld coreai.StateWorld,
	visions *light.VisionList, rec *id4CensusRecorder,
) *player.Session {
	t.Helper()
	objectRegistry := rec.objects
	operator := inputbridge.NewObjectOperator(inputbridge.ObjectOperateConfig{
		Objects: objectRegistry, State: lane.state, Floor: lane.floor, Streams: lane.streams, Monsters: lane.registry,
		AIWorld: aiWorld, Corpus: loadParityCorpus(t), Env: diabloitems.DropEnv{Spawn: true},
		Level: func() int { return referenceDungeonLevel },
		Hero:  itemgen.HeroStats{MaxManaBase: loaded.Hero.MaxManaBase, MaxHPBase: loaded.Hero.MaxHPBase},
	})

	return player.New(lane.state, loaded.Hero, player.Options{
		Anims:        warriorAnimSource{class: int(loaded.Hero.Class)},
		Targets:      tapeTargets{registry: lane.registry},
		BlowOutcome:  tapeBlowOutcome(lane.registry, loaded.Hero),
		DamageWeapon: tapeDamageWeapon(loaded.Hero),
		Pickup:       tapePickup{floor: lane.floor, state: lane.state, hero: loaded.Hero, streams: lane.streams},
		AutoPickup:   tapeAutoGold(t, lane.floor, lane.state, loaded.Hero, lane.streams).Collect,
		MoveVision:   func(tile world.Tile) { vision.ChangeXY(visions, tile) },
		Operate:      id4OperateRecorder{inner: operator, rec: rec},
	})
}

func registerID4CensusHandlers(t *testing.T, k *kernel.Kernel, lane *tapeLane, rec *id4CensusRecorder) {
	t.Helper()

	k.Register(kernel.KindProcessPlayers, rec.notePlayerPass)
	k.Register(kernel.KindMouseObject, rec.beforeMouseObject)
	player.RegisterClicks(k, lane.player)
	k.Register(kernel.KindMouseObject, rec.afterMouseObject)
	player.RegisterPlayers(k, lane.player)
	k.Register(kernel.KindProcessMonsters, rec.snapshotMonster)
	items.Register(k, lane.floor)
	dmonsters.RegisterExperienceOn(k, kernel.KindProcessPlayers, lane.registry, lane.hero, dmonsters.ProgressionConfig{
		Ladder: chainLadder(t), Vitals: chainVitals(), Flags: enums.SimFlags{Spawn: true},
	})
}

func id4CensusModeFromEnv() id4CensusMode {
	if os.Getenv(id4CensusVariantEnv) == id4CensusVariantOn {
		return id4CensusHeroTargetVariant
	}

	return id4CensusBaseline
}

func id4Heroes(mode id4CensusMode, hero *entities.Player) coreai.HeroView {
	if mode != id4CensusHeroTargetVariant {
		return nil
	}

	return id4HeroTargetView{hero: hero}
}

func logID4Census(t *testing.T, census id4CensusRun) {
	t.Helper()

	logID4Summary(t, census)
	logID4Dormancy(t, census)
	logID4Operates(t, census)
	logID4Armings(t, census)
	logID4Spawns(t, census)
}

func logID4Dormancy(t *testing.T, census id4CensusRun) {
	t.Helper()
	snaps := census.recorder.snapshots
	if len(snaps) == 0 {
		t.Log("ID4_CENSUS id4: snapshots=0")
		return
	}
	final := snaps[len(snaps)-1]
	t.Logf("ID4_CENSUS id4: snapshots=%d first=%s final=%s",
		len(snaps), formatID4Snapshot(snaps[0]), formatID4Snapshot(final))
}

func logID4Summary(t *testing.T, census id4CensusRun) {
	t.Helper()
	hero := *census.run.lane.hero
	end := hero.Position.Tile
	t.Logf("ID4_CENSUS summary: hash=%#x passes=%d gameTicks=%d kills=%d exp=%d level=%d gold=%d end={%d,%d}",
		census.run.hash, census.run.stats.Ticks, census.run.stats.Records.GameTicks,
		oracleEventsOfKind(census.run.kernel, kernel.KindMonsterDied),
		hero.Experience, hero.Level, hero.Gold, end.X, end.Y)
	t.Logf("ID4_CENSUS survivors: %s", id4SurvivorSummary(t, census.run))
}

func id4SurvivorSummary(t *testing.T, run tapeRun) string {
	t.Helper()
	bootLoaded, bootOK := liveBootSource(t).Loaded()
	refLoaded, refOK := referenceSource(t).Loaded()
	if !bootOK || !refOK {
		t.Fatal("the production import could not decode a save")
	}
	refBySeed := monsterSeedIndex(t, "reference", refLoaded.Monsters.Monsters)
	bootBySeed := monsterSeedIndex(t, "boot", bootLoaded.Monsters.Monsters)
	live := liveSurvivorStates(t, run)
	census := matchLiveSurvivors(
		live, bootLoaded.Monsters.Monsters, refLoaded.Monsters.Monsters, bootBySeed, refBySeed,
	)
	totalMoved, survivorMoved := movedEvents(run.kernel.Trace(), census.survivorIDs)
	liveSeeds := make(map[uint32]bool, len(live))
	for _, survivor := range live {
		liveSeeds[survivor.seed] = true
	}
	overkilled := make([]uint32, 0)
	for seed := range refBySeed {
		if !liveSeeds[seed] {
			overkilled = append(overkilled, seed)
		}
	}
	slices.Sort(overkilled)
	return fmt.Sprintf("matched=%d/%d mode=%d hp=%d refTile=%d bootTile=%d moves=%d/%d overkilled=%v",
		census.matched, len(refBySeed), census.modeEqual, census.hpEqual, census.refTileEqual,
		census.bootTileEqual, len(survivorMoved), totalMoved, overkilled)
}

func logID4Operates(t *testing.T, census id4CensusRun) {
	t.Helper()

	t.Logf("ID4_CENSUS operates count=%d", len(census.recorder.operates))
	for _, oper := range census.recorder.operates {
		t.Logf("ID4_CENSUS operate: tick=%d id=%d otype=%d tile={%d,%d} Var1=%d Var2=%d",
			oper.tick, oper.id, oper.otype, oper.tile.X, oper.tile.Y, oper.var1, oper.var2)
	}
}

func logID4Armings(t *testing.T, census id4CensusRun) {
	t.Helper()

	t.Logf("ID4_CENSUS sarcophagus armings count=%d", len(census.recorder.armings))
	for _, arming := range census.recorder.armings {
		t.Logf("ID4_CENSUS arming: press tick=%d object=%d otype=%d cursor={%d,%d} hero={%d,%d}",
			arming.tick, arming.objectID, arming.otype,
			arming.cursor.X, arming.cursor.Y, arming.hero.X, arming.hero.Y)
	}
}

func logID4Spawns(t *testing.T, census id4CensusRun) {
	t.Helper()

	t.Logf("ID4_CENSUS object-spawns count=%d", len(census.recorder.spawns))
	for _, spawn := range census.recorder.spawns {
		t.Logf("ID4_CENSUS object-spawn: tick=%d operate-id=%d otype=%d operate-tile={%d,%d} "+
			"Var1=%d Var2=%d item=%d itype=%d value=%d tile={%d,%d}",
			spawn.tick, spawn.ope.id, spawn.ope.otype, spawn.ope.tile.X, spawn.ope.tile.Y,
			spawn.ope.var1, spawn.ope.var2, spawn.item, spawn.itype, spawn.value, spawn.tile.X, spawn.tile.Y)
	}
}

func assertID4Dormant(t *testing.T, census id4CensusRun) {
	t.Helper()
	snaps := census.recorder.snapshots
	if len(snaps) != tapePinGameTicks {
		t.Fatalf("id4 census snapshots = %d, want one per replay tick (%d)", len(snaps), tapePinGameTicks)
	}
	for i, snap := range snaps {
		if int(snap.tick) != i {
			t.Fatalf("id4 census snapshot %d carries tick %d: the census must measure every tick in order", i, snap.tick)
		}
	}
	if first, broken := firstID4BrokenSnapshot(snaps); broken {
		t.Fatalf("id4 dormancy broken: id4 activation tick=%d (%s); arming press ticks=%s; operates=%s",
			first.tick, formatID4Snapshot(first), formatID4Armings(census.recorder.armings),
			formatID4Operates(census.recorder.operates))
	}
}

func firstID4BrokenSnapshot(snaps []id4Snapshot) (id4Snapshot, bool) {
	for _, snap := range snaps {
		if !id4SnapshotDormant(snap) {
			return snap, true
		}
	}

	return id4Snapshot{}, false
}

func id4SnapshotDormant(snap id4Snapshot) bool {
	return snap.found && snap.seed == id4CensusMonsterSeed && snap.tile == (world.Tile{}) &&
		snap.future == (world.Tile{}) && snap.activeForTicks == 0 && snap.mode == coreai.ModeStand &&
		snap.hp == id4CensusDormantHP && snap.alive
}

func formatID4Snapshot(snap id4Snapshot) string {
	return fmt.Sprintf("found=%v seed=%d tile={%d,%d} future={%d,%d} activeForTicks=%d mode=%d hp=%d alive=%v",
		snap.found, snap.seed, snap.tile.X, snap.tile.Y, snap.future.X, snap.future.Y,
		snap.activeForTicks, snap.mode, snap.hp, snap.alive)
}

func formatID4Armings(armings []id4ArmingRecord) string {
	if len(armings) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(armings))
	for _, arming := range armings {
		parts = append(parts, fmt.Sprintf("press=%d object=%d otype=%d cursor={%d,%d} hero={%d,%d}",
			arming.tick, arming.objectID, arming.otype, arming.cursor.X, arming.cursor.Y, arming.hero.X, arming.hero.Y))
	}

	return strings.Join(parts, "; ")
}

func formatID4Operates(operates []id4OperateRecord) string {
	if len(operates) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(operates))
	for _, oper := range operates {
		parts = append(parts, fmt.Sprintf("tick=%d id=%d otype=%d tile={%d,%d} Var1=%d Var2=%d",
			oper.tick, oper.id, oper.otype, oper.tile.X, oper.tile.Y, oper.var1, oper.var2))
	}

	return strings.Join(parts, "; ")
}

func (r *id4CensusRecorder) notePlayerPass(c kernel.Command, _ *kernel.Streams) []kernel.Event {
	r.currentTick = int(c.Tick)
	return nil
}

func (r *id4CensusRecorder) beforeMouseObject(_ kernel.Command, _ *kernel.Streams) []kernel.Event {
	r.actionBefore = r.hero.DestAction
	r.paramBefore = r.hero.DestParam1
	return nil
}

func (r *id4CensusRecorder) afterMouseObject(c kernel.Command, _ *kernel.Streams) []kernel.Event {
	if r.hero.DestAction != player.ActionOperate {
		return nil
	}
	id := r.hero.DestParam1
	obj, ok := r.objects.At(id)
	if !ok || (obj.Otype != objSarcOtype && obj.Otype != objL5SarcOtype) {
		return nil
	}
	cursorTile := world.Tile{
		X: int(uint32(c.C) & 0xFFFF),
		Y: int((uint32(c.C) >> 16) & 0xFFFF),
	}
	r.armings = append(r.armings, id4ArmingRecord{
		tick: c.Tick, objectID: id, otype: obj.Otype, cursor: cursorTile,
		hero: world.Tile{X: r.hero.Position.Tile.X, Y: r.hero.Position.Tile.Y},
	})
	return nil
}

func (r *id4CensusRecorder) snapshotMonster(c kernel.Command, _ *kernel.Streams) []kernel.Event {
	snap := id4Snapshot{tick: c.Tick}
	if monster, ok := r.registry.At(id4CensusMonsterID); ok {
		snap.found = true
		snap.seed = monster.RndItemSeed
		snap.tile = world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}
		snap.future = world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}
		snap.activeForTicks = monster.ActiveForTicks
		snap.mode = monster.Mode
		snap.hp = monster.HitPoints
		snap.alive = r.registry.Alive(id4CensusMonsterID)
	}
	r.snapshots = append(r.snapshots, snap)
	return nil
}

func (r *id4CensusRecorder) activeItemSet() map[int]bool {
	set := make(map[int]bool, r.floor.Count())
	for _, index := range r.floor.ActiveIndexes()[:r.floor.Count()] {
		set[index] = true
	}
	return set
}

func (r *id4CensusRecorder) recordOperate(id int) id4OperateRecord {
	record := id4OperateRecord{tick: uint32(r.currentTick), id: id}
	if obj, ok := r.objects.At(id); ok {
		record.otype = obj.Otype
		record.tile = world.Tile{X: obj.Position.X, Y: obj.Position.Y}
		record.var1 = obj.Var1
		record.var2 = obj.Var2
	}
	r.operates = append(r.operates, record)
	return record
}

func (r *id4CensusRecorder) recordSpawns(before map[int]bool, oper id4OperateRecord) {
	for _, index := range r.floor.ActiveIndexes()[:r.floor.Count()] {
		if before[index] {
			continue
		}
		item, ok := r.floor.At(index)
		if !ok {
			continue
		}
		r.spawns = append(r.spawns, id4SpawnRecord{
			tick: uint32(r.currentTick), ope: oper, item: index, itype: item.Itype,
			value: item.Value, tile: world.Tile{X: item.Position.X, Y: item.Position.Y},
		})
	}
}

func (o id4OperateRecorder) FindObject(tile world.Tile) (int, bool) {
	return o.inner.FindObject(tile)
}

func (o id4OperateRecorder) ObjectPosition(id int) (world.Tile, bool) {
	return o.inner.ObjectPosition(id)
}

func (o id4OperateRecorder) ObjectSolid(id int) bool {
	return o.inner.ObjectSolid(id)
}

func (o id4OperateRecorder) ObjectDoor(id int) bool {
	return o.inner.ObjectDoor(id)
}

func (o id4OperateRecorder) ObjectBreakable(id int) bool {
	return o.inner.ObjectBreakable(id)
}

func (o id4OperateRecorder) AdjacentToObject(hero world.Tile, id int) bool {
	return o.inner.AdjacentToObject(hero, id)
}

func (o id4OperateRecorder) OperateObject(id int, streams *kernel.Streams) []kernel.Event {
	before := o.rec.activeItemSet()
	oper := o.rec.recordOperate(id)
	events := o.inner.OperateObject(id, streams)
	o.rec.recordSpawns(before, oper)
	return events
}

func (v id4HeroTargetView) Hero() (coreai.HeroTarget, bool) {
	h := v.hero
	return coreai.HeroTarget{
		Tile:       coreai.Point{X: h.Position.Tile.X, Y: h.Position.Tile.Y},
		Armour:     h.IBonusAC + h.IAC + h.Dexterity/5,
		Level:      int(h.Level),
		MinHit:     id4CensusMinHit,
		GetHit:     h.IGetHit,
		Invincible: h.Invincible,
		Dead:       h.HitPoints>>id4CensusFixedShift <= 0,
	}, true
}

func (id4HeroTargetView) DamageHero(int) {}

func assertID4BaselineSpawnIdentity(t *testing.T, census id4CensusRun) {
	t.Helper()
	target := world.Tile{X: 47, Y: 74}
	var found []id4SpawnRecord
	for _, spawn := range census.recorder.spawns {
		if spawn.tile == target {
			found = append(found, spawn)
		}
	}
	if len(found) != 1 {
		t.Fatalf("object-spawns at {%d,%d} = %d, want the measured 1 gold spawn", target.X, target.Y, len(found))
	}
	got := id4SpawnIdentityOf(found[0])
	want := id4SpawnIdentity{
		tick: 3355, objectID: 124, otype: objSarcOtype, operateTile: world.Tile{X: 48, Y: 75},
		var1: 2, var2: 0, item: 20, itype: int8(diabloinventory.ItemTypeGold), value: 6, tile: target,
	}
	if got != want {
		t.Fatalf("t3355 object-spawn identity = %+v, want %+v", got, want)
	}
	t.Logf("ID4_CENSUS t3355-object-spawn-identity: tick=%d object=%d otype=%d operate-tile={%d,%d} "+
		"Var1=%d Var2=%d item=%d gold-value=%d tile={%d,%d}",
		got.tick, got.objectID, got.otype, got.operateTile.X, got.operateTile.Y,
		got.var1, got.var2, got.item, got.value, got.tile.X, got.tile.Y)
}

func id4SpawnIdentityOf(spawn id4SpawnRecord) id4SpawnIdentity {
	return id4SpawnIdentity{
		tick: spawn.tick, objectID: spawn.ope.id, otype: spawn.ope.otype, operateTile: spawn.ope.tile,
		var1: spawn.ope.var1, var2: spawn.ope.var2, item: spawn.item, itype: spawn.itype,
		value: spawn.value, tile: spawn.tile,
	}
}
