//nolint:revive,cyclop,nestif,funlen // 1:1 port of the upstream load consumer chain
package levels

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/objdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

const (
	replayMaxDunX     = MAXDUNX
	replayMaxDunY     = MAXDUNY
	replayMaxObjects  = 127
	replayMaxMonsters = 200
	flagVisible       = 0x02
	flagPopulated     = 0x08
	flagLit           = 0x40
)

var skeletonTypeSet = map[string]bool{
	"MT_WSKELAX": true, "MT_TSKELAX": true, "MT_RSKELAX": true, "MT_XSKELAX": true,
	"MT_WSKELBW": true, "MT_TSKELBW": true, "MT_RSKELBW": true, "MT_XSKELBW": true,
	"MT_WSKELSD": true, "MT_TSKELSD": true, "MT_RSKELSD": true, "MT_XSKELSD": true,
}

var goatTypeSet = map[string]bool{
	"MT_NGOATMC": true, "MT_BGOATMC": true, "MT_RGOATMC": true, "MT_GGOATMC": true,
	"MT_NGOATBW": true, "MT_BGOATBW": true, "MT_RGOATBW": true, "MT_GGOATBW": true,
}

var (
	barrelDX = [8]int{-1, 0, 1, -1, 1, -1, 0, 1}
	barrelDY = [8]int{-1, -1, -1, 0, 0, 1, 1, 1}
)

// LoadReplayTables holds the committed tables the load consumers read.
type LoadReplayTables struct {
	Monsters []monstdat.MonsterData
	Objects  []objdat.ObjectData
	Items    []itemdat.ItemData
	Uniques  []itemdat.UniqueItemData
	Prefixes []itemgen.Affix
	Suffixes []itemgen.Affix
	Spells   []txtdata.SpellData
}

// LoadReplayRequest is the decoded save's load-consumer input.
type LoadReplayRequest struct {
	Level, LevelType int
	Seed             uint32
	Layout           *world.LevelLayout
	Tables           LoadReplayTables
	Spawn            bool
	Multiplayer      bool
	Hellfire         bool
}

// LoadReplayMonster is one generated monster record.
type LoadReplayMonster struct {
	TypeIndex, X, Y, Direction, MaxHitPoints int
	RndItemSeed, AiSeed                      uint32
}

// LoadReplayItem is one generated dropped item record.
type LoadReplayItem struct {
	Seed       uint32
	IDidx      int
	X, Y       int
	CreateInfo int
}

// LoadReplayTheme is one selected theme room.
type LoadReplayTheme struct {
	TTVal, TType int
}

// LoadReplayResult is the replay's generated state, for parity tests.
type LoadReplayResult struct {
	Themes   []LoadReplayTheme
	Monsters []LoadReplayMonster
	Items    []LoadReplayItem
	EndState uint32
	Skipped  []string
}

type replayMonsterInfo struct {
	index                int
	id                   string
	availability         string
	minDunLvl, maxDunLvl int
	image                int
	frames               [6]int
	rate                 [6]int
	hpMin, hpMax         int
	ai                   string
	isSkel, isGoat       bool
}

type replayLevelType struct {
	rowIndex int
	flags    int
}

type replayObject struct {
	index   int
	otype   string
	x, y    int
	solid   bool
	trap    bool
	anim    bool
	delay   int
	animLen int
}

type replayThemeState struct {
	themes     []LoadReplayTheme
	themex     int
	themey     int
	themeVar1  int
	armorFlag  bool
	weaponFlag bool
	bFountain  bool
	mFountain  bool
	pFountain  bool
	tFountain  bool
	cauldron   bool
	treasure   bool
}

type loadWorld struct {
	req      LoadReplayRequest
	streams  *kernel.Streams
	rnd      func(int) int
	next     kernel.Next
	rnd32    func(int32) int32
	piece    [replayMaxDunX][replayMaxDunY]int
	trans    [replayMaxDunX][replayMaxDunY]int8
	sol      []byte
	flags    [replayMaxDunX][replayMaxDunY]uint8
	player   [replayMaxDunX][replayMaxDunY]int8
	monster  [replayMaxDunX][replayMaxDunY]int32
	items    [replayMaxDunX][replayMaxDunY]int
	object   [replayMaxDunX][replayMaxDunY]int8
	monInfos []replayMonsterInfo
	objInfos []objdat.ObjectData
	objIndex map[string]int
	monTypes []replayLevelType
	trigs    []Point
	themes   replayThemeState
	objects  []replayObject
	mList    []LoadReplayMonster
	iList    []LoadReplayItem
	transVal int
}

// ReplayLoad replays upstream's ENTRY_LOAD consumer chain against the vanilla stream.
func ReplayLoad(req LoadReplayRequest, streams *kernel.Streams) (LoadReplayResult, error) {
	if req.Layout == nil {
		return LoadReplayResult{}, fmt.Errorf("loadreplay: nil level layout")
	}
	if req.LevelType != int(Cathedral) {
		return LoadReplayResult{}, fmt.Errorf("loadreplay: level type %d unsupported (owner: level-generation wave)",
			req.LevelType)
	}
	if req.Level != 1 {
		return LoadReplayResult{}, fmt.Errorf("loadreplay: level %d unsupported (owner: level-generation wave)", req.Level)
	}
	if !req.Spawn || req.Multiplayer || req.Hellfire {
		return LoadReplayResult{}, fmt.Errorf("loadreplay: game mode unsupported (owner: quest/multiplayer waves)")
	}

	d, err := newLoadWorld(req, streams)
	if err != nil {
		return LoadReplayResult{}, err
	}

	d.selectTriggers()
	d.freeUpstairs()
	d.reseed(req.Seed)
	if err := d.getLevelMTypes(); err != nil {
		return LoadReplayResult{}, err
	}
	d.initThemes()
	d.reseed(req.Seed)
	d.holdThemeRooms()
	if err := d.initGolems(); err != nil {
		return LoadReplayResult{}, err
	}
	if err := d.initObjects(); err != nil {
		return LoadReplayResult{}, err
	}
	if err := d.initMonsters(); err != nil {
		return LoadReplayResult{}, err
	}
	if err := d.initItems(); err != nil {
		return LoadReplayResult{}, err
	}
	if err := d.createThemeRooms(); err != nil {
		return LoadReplayResult{}, err
	}

	state, _ := streams.State(kernel.VanillaStream)

	return LoadReplayResult{
		Themes:   append([]LoadReplayTheme(nil), d.themes.themes...),
		Monsters: append([]LoadReplayMonster(nil), d.mList...),
		Items:    append([]LoadReplayItem(nil), d.iList...),
		EndState: state,
	}, nil
}

// LevelMonsterTypeRows returns the level's slot -> monstdat row mapping that
// GetLevelMTypes draws from the dungeon seed (monster.cpp:434).
func LevelMonsterTypeRows(req LoadReplayRequest, streams *kernel.Streams) ([]int, error) {
	d, err := newLoadWorld(req, streams)
	if err != nil {
		return nil, err
	}
	d.reseed(req.Seed)
	if err := d.getLevelMTypes(); err != nil {
		return nil, err
	}
	rows := make([]int, len(d.monTypes))
	for i := range d.monTypes {
		rows[i] = d.monTypes[i].rowIndex
	}
	return rows, nil
}

func newLoadWorld(req LoadReplayRequest, streams *kernel.Streams) (*loadWorld, error) {
	d := &loadWorld{req: req, streams: streams}
	d.rnd = kernel.StreamRnd(streams, kernel.VanillaStream)
	d.next = kernel.StreamNext(streams, kernel.VanillaStream)
	d.rnd32 = func(v int32) int32 {
		if v <= 0 {
			return 0
		}
		return int32(d.rnd(int(v)))
	}

	d.loadLayout(req.Layout)
	if err := d.loadMonsterTable(req.Tables.Monsters); err != nil {
		return nil, err
	}
	d.objInfos = req.Tables.Objects
	d.objIndex = make(map[string]int, len(req.Tables.Objects))
	for i, o := range req.Tables.Objects {
		d.objIndex[o.ID] = i
	}
	d.themes = replayThemeState{
		armorFlag: true, weaponFlag: true, bFountain: true, mFountain: true,
		pFountain: true, tFountain: true, cauldron: true, treasure: true,
	}

	return d, nil
}

func (d *loadWorld) loadLayout(layout *world.LevelLayout) {
	for x := range replayMaxDunX {
		for y := range replayMaxDunY {
			idx := x*world.SizeY + y
			if idx < len(layout.Piece) {
				d.piece[x][y] = layout.Piece[idx]
			}
			if idx < len(layout.Trans) {
				d.trans[x][y] = layout.Trans[idx]
				if int(layout.Trans[idx]) > d.transVal {
					d.transVal = int(layout.Trans[idx])
				}
			}
		}
	}
	d.sol = append([]byte(nil), layout.SOL...)
}

func (d *loadWorld) loadMonsterTable(rows []monstdat.MonsterData) error {
	info := make([]replayMonsterInfo, 0, len(rows))
	for i := range rows {
		row := rows[i]
		m, err := parseMonsterInfo(i, row)
		if err != nil {
			return err
		}
		info = append(info, m)
	}
	d.monInfos = info
	return nil
}

func parseMonsterInfo(index int, row monstdat.MonsterData) (replayMonsterInfo, error) {
	m := replayMonsterInfo{index: index, id: row.ID}
	field := func(name string) (string, error) {
		v, ok := row.Field(name)
		if !ok {
			return "", fmt.Errorf("loadreplay: monstdat %s lacks %s", row.ID, name)
		}
		return strings.TrimSpace(v), nil
	}
	intField := func(name string) (int, error) {
		v, err := field(name)
		if err != nil {
			return 0, err
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("loadreplay: monstdat %s %s %q: %w", row.ID, name, v, err)
		}
		return n, nil
	}
	var err error
	if m.availability, err = field("availability"); err != nil {
		return m, err
	}
	if m.minDunLvl, err = intField("minDunLvl"); err != nil {
		return m, err
	}
	if m.maxDunLvl, err = intField("maxDunLvl"); err != nil {
		return m, err
	}
	if m.image, err = intField("image"); err != nil {
		return m, err
	}
	if m.hpMin, err = intField("hitPointsMinimum"); err != nil {
		return m, err
	}
	if m.hpMax, err = intField("hitPointsMaximum"); err != nil {
		return m, err
	}
	if m.ai, err = field("ai"); err != nil {
		return m, err
	}
	frames, err := intArrayField(row, "frames[6]")
	if err != nil {
		return m, err
	}
	copy(m.frames[:], frames)
	rates, err := intArrayField(row, "rate[6]")
	if err != nil {
		return m, err
	}
	copy(m.rate[:], rates)
	m.isSkel = skeletonTypeSet[row.ID]
	m.isGoat = goatTypeSet[row.ID]
	return m, nil
}

func intArrayField(row monstdat.MonsterData, name string) ([]int, error) {
	raw, ok := row.Field(name)
	if !ok {
		return nil, fmt.Errorf("loadreplay: monstdat %s lacks %s", row.ID, name)
	}
	parts := strings.Split(strings.TrimSpace(raw), ",")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("loadreplay: monstdat %s %s %q: %w", row.ID, name, part, err)
		}
		out = append(out, n)
	}
	return out, nil
}

func (d *loadWorld) draw(bound int) int {
	if bound <= 0 {
		return 0
	}
	return d.rnd(bound)
}

func (d *loadWorld) nextAdvance() uint32 {
	return uint32(d.next.AdvanceRndSeed())
}

func (d *loadWorld) reseed(seed uint32) {
	d.streams.Reseed(kernel.VanillaStream, seed)
}

func (d *loadWorld) discard(count int) {
	for range count {
		d.next()
	}
}

func (d *loadWorld) flipCoin(frequency int) bool {
	return d.draw(frequency) == 0
}

func inReplayBounds(x, y int) bool {
	return x >= 0 && x < replayMaxDunX && y >= 0 && y < replayMaxDunY
}

func (d *loadWorld) solidAt(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	return d.tileHasAny(x, y, 0x01)
}

func (d *loadWorld) notSolidAt(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	return !d.tileHasAny(x, y, 0x01)
}

func (d *loadWorld) trapAt(x, y int) bool {
	return d.tileHasAny(x, y, 0x80)
}

func (d *loadWorld) blockLightAt(x, y int) bool {
	return d.tileHasAny(x, y, 0x02)
}

func (d *loadWorld) tileHasAny(x, y int, prop byte) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	piece := d.piece[x][y]
	if piece < 0 || piece >= len(d.sol) {
		return false
	}
	return d.sol[piece]&prop != 0
}

func (d *loadWorld) setPopulated(x, y int) {
	if inReplayBounds(x, y) {
		d.flags[x][y] |= flagPopulated
	}
}

func (d *loadWorld) containsSetPiece(x, y int) bool {
	return inReplayBounds(x, y) && d.flags[x][y]&flagPopulated != 0
}

func (d *loadWorld) visibleAt(x, y int) bool {
	return inReplayBounds(x, y) && d.flags[x][y]&flagVisible != 0
}

func (d *loadWorld) transAt(x, y int) int8 {
	if !inReplayBounds(x, y) {
		return 0
	}
	return d.trans[x][y]
}

func (d *loadWorld) selectTriggers() {
	d.trigs = d.trigs[:0]
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			switch d.piece[x][y] {
			case 128, 114:
				d.trigs = append(d.trigs, Point{X: x, Y: y})
			}
		}
	}
}

func (d *loadWorld) freeUpstairs() {
	for _, t := range d.trigs {
		for yy := -2; yy <= 2; yy++ {
			for xx := -2; xx <= 2; xx++ {
				d.setPopulated(t.X+xx, t.Y+yy)
			}
		}
	}
}

func (d *loadWorld) monsterAvailable(m replayMonsterInfo) bool {
	if m.availability == "Never" {
		return false
	}
	if d.req.Spawn && m.availability == "Retail" {
		return false
	}
	return d.req.Level >= m.minDunLvl && d.req.Level <= m.maxDunLvl
}

func (d *loadWorld) getLevelMTypes() error {
	golem := -1
	for i, m := range d.monInfos {
		if m.id == "MT_GOLEM" {
			golem = i
			break
		}
	}
	if golem < 0 {
		return fmt.Errorf("loadreplay: monstdat lacks MT_GOLEM")
	}
	d.addMonsterType(golem, monsterspawn.PlaceSpecial)

	typelist := make([]int, 0, len(d.monInfos))
	for i, m := range d.monInfos {
		if d.monsterAvailable(m) {
			typelist = append(typelist, i)
		}
	}
	monstimgtot := d.monInfos[golem].image
	nt := len(typelist)
	for nt > 0 && len(d.monTypes) < 24 && monstimgtot < 4000 {
		for i := 0; i < nt; {
			if d.monInfos[typelist[i]].image > 4000-monstimgtot {
				typelist[i] = typelist[nt-1]
				nt--
				continue
			}
			i++
		}
		if nt != 0 {
			i := clampIndex(d.draw(nt), nt)
			row := typelist[i]
			d.addMonsterType(row, monsterspawn.PlaceScatter)
			monstimgtot += d.monInfos[row].image
			typelist[i] = typelist[nt-1]
			nt--
		}
	}
	return nil
}

func (d *loadWorld) addMonsterType(rowIndex, flags int) {
	for i, lt := range d.monTypes {
		if lt.rowIndex == rowIndex {
			d.monTypes[i].flags |= flags
			return
		}
	}
	d.monTypes = append(d.monTypes, replayLevelType{rowIndex: rowIndex, flags: flags})
}

func clampIndex(v, n int) int {
	if n <= 0 {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v >= n {
		return n - 1
	}
	return v
}

func (d *loadWorld) scatterTypes() []int {
	out := make([]int, 0, len(d.monTypes))
	for i, t := range d.monTypes {
		if t.flags&monsterspawn.PlaceScatter != 0 {
			out = append(out, i)
		}
	}
	return out
}

func (d *loadWorld) typeInfo(typeIndex int) (replayMonsterInfo, error) {
	if typeIndex < 0 || typeIndex >= len(d.monTypes) {
		return replayMonsterInfo{}, fmt.Errorf("loadreplay: monster type index %d out of range", typeIndex)
	}
	return d.monInfos[d.monTypes[typeIndex].rowIndex], nil
}

func (d *loadWorld) canPlaceMonster(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	if d.monster[x][y] != 0 || d.player[x][y] != 0 {
		return false
	}
	if d.visibleAt(x, y) || d.containsSetPiece(x, y) {
		return false
	}
	return !d.tileOccupied(x, y)
}

func (d *loadWorld) tileOccupied(x, y int) bool {
	if !inReplayBounds(x, y) {
		return true
	}
	if d.solidAt(x, y) {
		return true
	}
	if d.monster[x][y] != 0 || d.player[x][y] != 0 {
		return true
	}
	return d.objectAt(x, y, true) != nil
}

func (d *loadWorld) initGolems() error {
	for range 4 {
		if _, err := d.addMonster(1, 0, 0, 0, false); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) getRandomSkeletonType() (int, bool) {
	idx := d.skeletonTypeIndices()
	if len(idx) == 0 {
		return 0, false
	}
	return idx[clampIndex(d.draw(len(idx)), len(idx))], true
}

func (d *loadWorld) skeletonTypeIndices() []int {
	var out []int
	for i, t := range d.monTypes {
		if d.monInfos[t.rowIndex].isSkel {
			out = append(out, i)
		}
	}
	return out
}

func (d *loadWorld) preSpawnSkeleton() (int, error) {
	typeIndex, ok := d.getRandomSkeletonType()
	if !ok {
		return 0, nil
	}
	id, err := d.addMonster(0, 0, 0, typeIndex, false)
	if err != nil {
		return 0, err
	}
	if id >= 0 {
		d.mStartStand(id, 0)
	}
	return id, nil
}

func (d *loadWorld) mStartStand(_, _ int) {}

func (d *loadWorld) addMonster(x, y, dir, typeIndex int, inMap bool) (int, error) {
	if len(d.mList) >= replayMaxMonsters {
		return -1, nil
	}
	id := len(d.mList)
	if inMap {
		d.monster[x][y] = int32(id + 1)
	}
	d.mList = append(d.mList, LoadReplayMonster{TypeIndex: typeIndex, X: x, Y: y})
	if err := d.initMonster(id, dir, typeIndex, x, y); err != nil {
		return -1, err
	}
	return id, nil
}

func (d *loadWorld) initMonster(id, dir, typeIndex, x, y int) error {
	m, ok := d.at(id)
	if !ok {
		return fmt.Errorf("loadreplay: monster id %d missing", id)
	}
	info, err := d.typeInfo(typeIndex)
	if err != nil {
		return err
	}
	*m = LoadReplayMonster{TypeIndex: typeIndex, X: x, Y: y, Direction: dir}
	tickBound, frameBound := 0, 0
	if info.frames[0] != 0 {
		tickBound = info.rate[0] - 1
		frameBound = info.frames[0] - 1
	} else {
		tickBound = -1
		frameBound = -1
	}
	_ = d.draw(tickBound)
	_ = d.draw(frameBound)
	rolled := max(d.draw(info.hpMax-info.hpMin+1), 0) + info.hpMin
	maxHP := rolled * 64
	if !d.req.Multiplayer {
		maxHP = max(maxHP/2, 64)
	}
	m.MaxHitPoints = maxHP
	m.RndItemSeed = d.nextAdvance()
	m.AiSeed = d.nextAdvance()
	return nil
}

func (d *loadWorld) at(id int) (*LoadReplayMonster, bool) {
	if id < 0 || id >= len(d.mList) {
		return nil, false
	}
	return &d.mList[id], true
}

func (d *loadWorld) placeMonster(id, typeIndex, x, y int) error {
	for len(d.mList) <= id {
		d.mList = append(d.mList, LoadReplayMonster{})
	}
	d.monster[x][y] = int32(id + 1)
	dir := d.draw(8)
	return d.initMonster(id, dir, typeIndex, x, y)
}

func (d *loadWorld) initMonsters() error {
	for _, t := range d.trigs {
		for s := -2; s < 2; s++ {
			for tt := -2; tt < 2; tt++ {
				px, py := t.X+s, t.Y+tt
				light.DoVision(light.Point{X: px, Y: py}, 15, light.VisionCallbacks{
					MarkVisible: func(p light.Point) {
						if inReplayBounds(p.X, p.Y) {
							d.flags[p.X][p.Y] |= flagVisible
						}
					},
					MarkTransparent: func(light.Point) {},
					PassesLight: func(p light.Point) bool {
						return !d.blockLightAt(p.X, p.Y)
					},
					InBounds: func(p light.Point) bool { return inReplayBounds(p.X, p.Y) },
				})
			}
		}
	}

	if err := d.scatterMonsters(); err != nil {
		return err
	}

	for _, t := range d.trigs {
		for s := -2; s < 2; s++ {
			for tt := -2; tt < 2; tt++ {
				d.doUnVision(t.X+s, t.Y+tt, 15)
			}
		}
	}
	return nil
}

func (d *loadWorld) scatterMonsters() error {
	na := 0
	for s := 16; s < 96; s++ {
		for t := 16; t < 96; t++ {
			if !d.solidAt(s, t) {
				na++
			}
		}
	}
	numplacemonsters := na / 30
	if len(d.mList)+numplacemonsters > replayMaxMonsters-10 {
		numplacemonsters = replayMaxMonsters - 10 - len(d.mList)
	}
	totalmonsters := len(d.mList) + numplacemonsters
	scatter := d.scatterTypes()
	if len(scatter) == 0 {
		return nil
	}
	for len(d.mList) < totalmonsters {
		typeIndex := scatter[clampIndex(d.draw(len(scatter)), len(scatter))]
		num := 1
		if d.req.Level != 1 {
			if d.flipCoin(2) {
				num = 1
			} else if d.req.Level == 2 {
				num = d.draw(2) + 2
			} else {
				num = d.draw(3) + 3
			}
		}
		if err := d.placeGroup(typeIndex, num, totalmonsters); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) placeGroup(typeIndex, num, totalmonsters int) error {
	placed := 0
	active := len(d.mList)
	for range 10 {
		for placed != 0 {
			active--
			last := d.mList[len(d.mList)-1]
			d.monster[last.X][last.Y] = 0
			d.mList = d.mList[:len(d.mList)-1]
			placed--
		}
		var xp, yp int
		for {
			xp = d.draw(80) + 16
			yp = d.draw(80) + 16
			if d.canPlaceMonster(xp, yp) {
				break
			}
		}
		x1, y1 := xp, yp
		if num+active > totalmonsters {
			num = totalmonsters - active
		}
		j, try2 := 0, 0
		for j < num && try2 < 100 {
			if !d.canPlaceMonster(xp, yp) || d.transAt(xp, yp) != d.transAt(x1, y1) {
				try2++
			} else {
				if err := d.placeMonster(active, typeIndex, xp, yp); err != nil {
					return err
				}
				active++
				placed++
				j++
			}
			dx1, _ := directionDelta(d.draw(8))
			xp += dx1
			dx2, _ := directionDelta(d.draw(8))
			yp += dx2
		}
		if placed >= num {
			break
		}
	}
	return nil
}

func directionDelta(dir int) (int, int) {
	switch dir {
	case 0:
		return 1, 1
	case 1:
		return 0, 1
	case 2:
		return -1, 1
	case 3:
		return -1, 0
	case 4:
		return -1, -1
	case 5:
		return 0, -1
	case 6:
		return 1, -1
	case 7:
		return 1, 0
	default:
		return 0, 0
	}
}

func (d *loadWorld) doUnVision(x, y, radius int) {
	r := radius + 2
	for xx := x - r; xx <= x+r; xx++ {
		for yy := y - r; yy <= y+r; yy++ {
			if inReplayBounds(xx, yy) {
				d.flags[xx][yy] &^= flagVisible | flagLit
			}
		}
	}
}

func (d *loadWorld) initObjects() error {
	if d.req.Level == 16 {
		return fmt.Errorf("loadreplay: level 16 Diablo objects unsupported (owner: hell quest wave)")
	}
	d.discard(1)
	if err := d.initRndLocBigObj(10, 15, "OBJ_SARC"); err != nil {
		return err
	}
	if err := d.addL1Objs(); err != nil {
		return err
	}
	if err := d.initRndBarrels(); err != nil {
		return err
	}
	if err := d.initRndLocObj(5, 10, "OBJ_CHEST1"); err != nil {
		return err
	}
	if err := d.initRndLocObj(3, 6, "OBJ_CHEST2"); err != nil {
		return err
	}
	if err := d.initRndLocObj(1, 5, "OBJ_CHEST3"); err != nil {
		return err
	}
	return d.addObjTraps()
}

func (d *loadWorld) initRndLocBigObj(minN, maxN int, obj string) error {
	num := d.draw(maxN-minN) + minN
	for range num {
		for {
			xp := d.draw(80) + 16
			yp := d.draw(80) + 16
			if d.areaOK(xp-1, yp-2, 3, 4) {
				if err := d.spawnObject(obj, xp, yp); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}

func (d *loadWorld) initRndLocObj(minN, maxN int, obj string) error {
	num := d.draw(maxN-minN) + minN
	for range num {
		for {
			xp := d.draw(80) + 16
			yp := d.draw(80) + 16
			if d.areaOK(xp-1, yp-1, 3, 3) {
				if err := d.spawnObject(obj, xp, yp); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}

func (d *loadWorld) addL1Objs() error {
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			switch d.piece[x][y] {
			case 269:
				if err := d.spawnObject("OBJ_L1LIGHT", x, y); err != nil {
					return err
				}
			case 43, 50, 213:
				if err := d.spawnObject("OBJ_L1LDOOR", x, y); err != nil {
					return err
				}
			case 45, 55:
				if err := d.spawnObject("OBJ_L1RDOOR", x, y); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (d *loadWorld) initRndBarrels() error {
	num := d.draw(5) + 3
	for range num {
		var xp, yp int
		for {
			xp = d.draw(80) + 16
			yp = d.draw(80) + 16
			if d.rndLocOk(xp, yp) {
				break
			}
		}
		o := "OBJ_BARREL"
		if d.flipCoin(4) {
			o = "OBJ_BARRELEX"
		}
		if err := d.spawnObject(o, xp, yp); err != nil {
			return err
		}
		if err := d.barrelGroup(&xp, &yp); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) barrelGroup(xp, yp *int) error {
	found := true
	p := 0
	c := 1
	for d.flipCoin(p) && found {
		t := 0
		found = false
		for t < 3 {
			dir := d.draw(8)
			*xp += barrelDX[clampIndex(dir, 8)]
			*yp += barrelDY[clampIndex(dir, 8)]
			found = d.rndLocOk(*xp, *yp)
			t++
			if found {
				break
			}
		}
		if found {
			o := "OBJ_BARREL"
			if d.flipCoin(5) {
				o = "OBJ_BARRELEX"
			}
			if err := d.spawnObject(o, *xp, *yp); err != nil {
				return err
			}
			c++
		}
		p = c / 2
	}
	return nil
}

func (d *loadWorld) addObjTraps() error {
	rndv := 0
	switch {
	case d.req.Level == 1:
		rndv = 10
	case d.req.Level >= 7:
		rndv = 25
	case d.req.Level >= 5:
		rndv = 20
	default:
		rndv = 15
	}
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			trigger := d.objectAt(x, y, false)
			if trigger == nil || d.draw(100) >= rndv {
				continue
			}
			if !trigger.trap {
				continue
			}
			var trap *replayObject
			if d.flipCoin(2) {
				xp := x - 1
				for d.notSolidAt(xp, y) {
					xp--
				}
				if !d.canPlaceWallTrap(xp, y) || x-xp <= 1 {
					continue
				}
				obj, err := d.addObject("OBJ_TRAPL", xp, y)
				if err != nil {
					return err
				}
				trap = obj
			} else {
				yp := y - 1
				for d.notSolidAt(x, yp) {
					yp--
				}
				if !d.canPlaceWallTrap(x, yp) || y-yp <= 1 {
					continue
				}
				obj, err := d.addObject("OBJ_TRAPR", x, yp)
				if err != nil {
					return err
				}
				trap = obj
			}
			if trap != nil {
				trigger.trap = true
			}
		}
	}
	return nil
}

func (d *loadWorld) canPlaceWallTrap(x, y int) bool {
	if !inReplayBounds(x, y) || d.object[x][y] != 0 {
		return false
	}
	if d.containsSetPiece(x, y) {
		return false
	}
	return d.trapAt(x, y)
}

func (d *loadWorld) areaOK(x, y, w, h int) bool {
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			if !d.rndLocOk(xx, yy) {
				return false
			}
		}
	}
	return true
}

func (d *loadWorld) rndLocOk(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	if d.monster[x][y] != 0 || d.player[x][y] != 0 {
		return false
	}
	if d.objectAt(x, y, true) != nil {
		return false
	}
	if d.containsSetPiece(x, y) {
		return false
	}
	if d.solidAt(x, y) {
		return false
	}
	if d.req.LevelType == int(Cathedral) || d.req.LevelType == int(Crypt) {
		p := d.piece[x][y]
		return p <= 125 || p >= 143
	}
	return true
}

func (d *loadWorld) objectAt(x, y int, considerLarge bool) *replayObject {
	if !inReplayBounds(x, y) {
		return nil
	}
	cell := int(d.object[x][y])
	if cell > 0 || (considerLarge && cell != 0) {
		idx := cell
		if idx < 0 {
			idx = -idx
		}
		idx--
		if idx >= 0 && idx < len(d.objects) {
			return &d.objects[idx]
		}
	}
	return nil
}

func (d *loadWorld) isObjectAt(x, y int) bool {
	return d.objectAt(x, y, true) != nil
}

func (d *loadWorld) isItemBlockingObjectAt(x, y int) bool {
	obj := d.objectAt(x, y, true)
	return obj != nil && obj.solid
}

func (d *loadWorld) spawnObject(otype string, x, y int) error {
	_, err := d.addObject(otype, x, y)
	return err
}

func (d *loadWorld) addObject(otype string, x, y int) (*replayObject, error) {
	idx, ok := d.objIndex[otype]
	if !ok {
		return nil, fmt.Errorf("loadreplay: unknown object %s", otype)
	}
	if len(d.objects) >= replayMaxObjects {
		return nil, nil
	}
	row := d.objInfos[idx]
	oi := len(d.objects)
	d.objects = append(d.objects, replayObject{
		index: oi, otype: otype, x: x, y: y, solid: row.Solid, trap: objectHasFlag(row, "Trap"),
		anim: row.Animated, delay: row.AnimDelay, animLen: row.AnimLen,
	})
	d.object[x][y] = int8(oi + 1)
	obj := &d.objects[oi]
	if obj.anim {
		_ = d.draw(obj.delay)
		_ = d.draw(obj.animLen - 1)
	}
	if err := d.objectHelper(obj, x, y); err != nil {
		return nil, err
	}
	return obj, nil
}

func objectHasFlag(row objdat.ObjectData, flag string) bool {
	for _, f := range row.Flags {
		if f == flag {
			return true
		}
	}
	return false
}

func (d *loadWorld) objectHelper(obj *replayObject, x, y int) error {
	switch obj.otype {
	case "OBJ_L1LDOOR", "OBJ_L5LDOOR":
		return d.doorHelper(obj, x, y, true)
	case "OBJ_L1RDOOR", "OBJ_L5RDOOR":
		return d.doorHelper(obj, x, y, false)
	case "OBJ_L2LDOOR", "OBJ_L2RDOOR", "OBJ_L3LDOOR", "OBJ_L3RDOOR":
		return fmt.Errorf("loadreplay: %s door unsupported (owner: level-generation wave)", obj.otype)
	case "OBJ_CHEST1", "OBJ_CHEST2", "OBJ_CHEST3":
		return d.addChest(obj)
	case "OBJ_TCHEST1", "OBJ_TCHEST2", "OBJ_TCHEST3":
		if err := d.addChest(obj); err != nil {
			return err
		}
		_ = d.draw(3)
	case "OBJ_SARC", "OBJ_L5SARC":
		return d.addSarcophagus(obj, x, y)
	case "OBJ_BARREL", "OBJ_BARRELEX":
		return d.addBarrel(obj)
	case "OBJ_SHRINEL", "OBJ_SHRINER":
		return d.addShrine(obj)
	case "OBJ_BOOKCASEL", "OBJ_BOOKCASER":
		_ = d.nextAdvance()
	case "OBJ_SKELBOOK", "OBJ_BOOKSTAND", "OBJ_BLOODFTN", "OBJ_GOATSHRINE",
		"OBJ_CAULDRON", "OBJ_TEARFTN", "OBJ_SLAINHERO", "OBJ_BCROSS", "OBJ_TBCROSS":
		_ = d.nextAdvance()
	case "OBJ_DECAP":
		_ = d.nextAdvance()
		_ = d.draw(8)
	case "OBJ_TNUDEM2":
		_ = d.nextAdvance()
		_ = d.draw(4)
	case "OBJ_PURIFYINGFTN", "OBJ_MURKYFTN":
		idneg := int8(-oiPlusOne(obj))
		d.object[x][y-1] = idneg
		d.object[x-1][y] = idneg
		d.object[x-1][y-1] = idneg
		_ = d.nextAdvance()
	case "OBJ_TRAPL", "OBJ_TRAPR":
		_ = d.draw((d.req.Level / 3) + 1)
	case "OBJ_POD", "OBJ_PODEX", "OBJ_URN", "OBJ_URNEX":
		return d.addBarrel(obj)
	case "OBJ_FLAMEHOLE", "OBJ_FLAMELVR", "OBJ_WATER", "OBJ_WARARMOR",
		"OBJ_WARWEAP", "OBJ_ARMORSTAND", "OBJ_WEAPONRACK", "OBJ_WEAPONRACKN":
		return fmt.Errorf("loadreplay: object %s unsupported (owner: level-generation wave)", obj.otype)
	}
	return nil
}

func oiPlusOne(obj *replayObject) int { return obj.index + 1 }

func (d *loadWorld) doorHelper(_ *replayObject, x, y int, left bool) error {
	var v1, v2 int
	if left {
		v1 = d.pieceAt(x, y) + 1
		v2 = d.pieceAt(x, y-1) + 1
	} else {
		v1 = d.pieceAt(x, y) + 1
		v2 = d.pieceAt(x-1, y) + 1
	}
	d.setPiece(x, y, v1-1)
	if left {
		ox, oy := x, y-1
		if v2 == 50 && d.pieceAt(ox, oy) == 395 {
			d.setPiece(ox, oy, 411)
		} else {
			d.setPiece(ox, oy, v2-1)
		}
	} else {
		ox, oy := x-1, y
		if v2 == 50 && d.pieceAt(ox, oy) == 395 {
			d.setPiece(ox, oy, 410)
		} else {
			d.setPiece(ox, oy, v2-1)
		}
	}
	return nil
}

func (d *loadWorld) pieceAt(x, y int) int {
	if !inReplayBounds(x, y) {
		return 0
	}
	return d.piece[x][y]
}

func (d *loadWorld) setPiece(x, y, p int) {
	if inReplayBounds(x, y) {
		d.piece[x][y] = p
	}
}

func (d *loadWorld) addChest(obj *replayObject) error {
	_ = d.flipCoin(2)
	_ = d.nextAdvance()
	bound := 0
	switch obj.otype {
	case "OBJ_CHEST1", "OBJ_TCHEST1":
		bound = 2
	case "OBJ_CHEST2", "OBJ_TCHEST2":
		bound = 3
	case "OBJ_CHEST3", "OBJ_TCHEST3":
		bound = 4
	}
	_ = d.draw(bound)
	_ = d.draw(8)
	return nil
}

func (d *loadWorld) addSarcophagus(obj *replayObject, x, y int) error {
	d.object[x][y-1] = int8(-(obj.index + 1))
	v := d.draw(10)
	_ = d.nextAdvance()
	if v >= 8 {
		if _, err := d.preSpawnSkeleton(); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) addBarrel(obj *replayObject) error {
	_ = d.nextAdvance()
	v2 := 0
	if obj.otype != "OBJ_BARRELEX" && obj.otype != "OBJ_PODEX" && obj.otype != "OBJ_URNEX" {
		v2 = d.draw(10)
	}
	_ = d.draw(3)
	if v2 >= 8 {
		if _, err := d.preSpawnSkeleton(); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) addShrine(_ *replayObject) error {
	_ = d.nextAdvance()
	slist := [26]bool{}
	for i := range 26 {
		avail := "Any"
		if i < len(objdat.ShrineAvailability) {
			avail = string(objdat.ShrineAvailability[i])
		}
		isAvail := avail != "Multi"
		if d.req.Multiplayer {
			isAvail = avail != "Single"
		}
		enchanted := i == 7
		correctType := d.req.LevelType == int(Cathedral) || d.req.LevelType == int(Catacombs)
		slist[i] = isAvail && (!enchanted || correctType)
	}
	for {
		selected := clampIndex(d.draw(26), 26)
		if slist[selected] {
			break
		}
	}
	_ = d.flipCoin(2)
	return nil
}
