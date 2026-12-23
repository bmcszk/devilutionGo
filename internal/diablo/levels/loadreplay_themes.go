//nolint:revive,cyclop,nestif,funlen // 1:1 port of the upstream load consumer chain
package levels

import (
	"fmt"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
)

var skeletonSpawnDirs = [8]int{4, 5, 6, 3, 7, 2, 1, 0}

type replayItemState struct {
	createInfo int
	magical    int
}

func (d *loadWorld) initThemes() {
	for i := 0; len(d.themes.themes) < 50; i++ {
		if i <= d.transVal && d.checkThemeRoom(int8(i)) {
			idx := len(d.themes.themes)
			d.themes.themes = append(d.themes.themes, LoadReplayTheme{TTVal: i})
			good := []int{11, 1, 3, 5}
			ttype := good[clampIndex(d.draw(len(good)), len(good))]
			for !d.specialThemeFit(idx, ttype) {
				ttype = clampIndex(d.draw(17), 17)
			}
			d.themes.themes[idx].TType = ttype
		}
		if i > d.transVal {
			break
		}
	}
}

func (d *loadWorld) holdThemeRooms() {
	for _, th := range d.themes.themes {
		for y := range replayMaxDunY {
			for x := range replayMaxDunX {
				if d.trans[x][y] == int8(th.TTVal) {
					d.flags[x][y] |= flagPopulated
				}
			}
		}
	}
}

func (d *loadWorld) checkThemeRoom(tv int8) bool {
	for _, t := range d.trigs {
		if d.trans[t.X][t.Y] == tv {
			return false
		}
	}
	tarea := 0
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] != tv {
				continue
			}
			if d.containsSetPiece(x, y) {
				return false
			}
			tarea++
		}
	}
	if d.req.LevelType == int(Cathedral) && (tarea < 9 || tarea > 100) {
		return false
	}
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.transAt(x, y) != tv || d.solidAt(x, y) {
				continue
			}
			if d.transAt(x-1, y) != tv && d.notSolidAt(x-1, y) {
				return false
			}
			if d.transAt(x+1, y) != tv && d.notSolidAt(x+1, y) {
				return false
			}
			if d.transAt(x, y-1) != tv && d.notSolidAt(x, y-1) {
				return false
			}
			if d.transAt(x, y+1) != tv && d.notSolidAt(x, y+1) {
				return false
			}
		}
	}
	return true
}

func (d *loadWorld) checkThemeReqs(t int) bool {
	switch t {
	case 1, 3, 5:
		return d.req.LevelType != int(Caves) && d.req.LevelType != int(Hell)
	case 10, 16:
		return d.req.LevelType != int(Cathedral)
	case 12:
		return d.req.LevelType == int(Hell) && d.themes.cauldron
	case 7:
		return d.themes.bFountain
	case 9:
		return d.themes.pFountain
	case 13:
		return d.themes.mFountain
	case 14:
		return d.themes.tFountain
	case 4:
		return d.themes.treasure
	default:
		return true
	}
}

func (d *loadWorld) specialThemeFit(i, t int) bool {
	rv := d.checkThemeReqs(t)
	switch t {
	case 1, 5:
		if rv {
			rv = d.tfitShrine(i)
		}
	case 3:
		if rv {
			rv = d.tfitSkelRoom(i)
		}
	case 7:
		if rv {
			rv = d.tfitObj5(i)
		}
		if rv {
			d.themes.bFountain = false
		}
	case 9:
		if rv {
			rv = d.tfitObj5(i)
		}
		if rv {
			d.themes.pFountain = false
		}
	case 13:
		if rv {
			rv = d.tfitObj5(i)
		}
		if rv {
			d.themes.mFountain = false
		}
	case 14:
		if rv {
			rv = d.tfitObj5(i)
		}
		if rv {
			d.themes.tFountain = false
		}
	case 12:
		if rv {
			rv = d.tfitObj5(i)
		}
		if rv {
			d.themes.cauldron = false
		}
	case 11:
		if rv {
			rv = d.tfitGoatShrine(i)
		}
	case 6, 8, 10, 15, 16:
		if rv {
			rv = d.tfitObj3(int8(d.themes.themes[i].TTVal))
		}
	case 4:
		if rv {
			d.themes.treasure = false
		}
	}
	return rv
}

func (d *loadWorld) tfitShrine(i int) bool {
	found := 0
	for y := 0; y < replayMaxDunY && found == 0; y++ {
		for x := 0; x < replayMaxDunX && found == 0; x++ {
			if d.trans[x][y] != int8(d.themes.themes[i].TTVal) {
				continue
			}
			if d.trapAt(x, y-1) && d.notSolidAt(x-1, y) && d.notSolidAt(x+1, y) &&
				d.transAt(x-1, y) == int8(d.themes.themes[i].TTVal) &&
				d.transAt(x+1, y) == int8(d.themes.themes[i].TTVal) &&
				!d.isObjectAt(x-1, y-1) && !d.isObjectAt(x+1, y-1) {
				found = 1
			}
			if found == 0 && d.trapAt(x-1, y) && d.notSolidAt(x, y-1) && d.notSolidAt(x, y+1) &&
				d.transAt(x, y-1) == int8(d.themes.themes[i].TTVal) &&
				d.transAt(x, y+1) == int8(d.themes.themes[i].TTVal) &&
				!d.isObjectAt(x-1, y-1) && !d.isObjectAt(x-1, y+1) {
				found = 2
			}
			if found != 0 {
				d.themes.themex = x
				d.themes.themey = y
				d.themes.themeVar1 = found
			}
		}
	}
	return found != 0
}

func (d *loadWorld) tfitSkelRoom(i int) bool {
	if d.req.LevelType != int(Cathedral) && d.req.LevelType != int(Catacombs) {
		return false
	}
	for idx, t := range d.monTypes {
		if d.monInfos[t.rowIndex].isSkel {
			d.themes.themeVar1 = idx
			return d.tfitObj5(i)
		}
	}
	return false
}

func (d *loadWorld) tfitGoatShrine(i int) bool {
	for idx, t := range d.monTypes {
		if d.monInfos[t.rowIndex].isGoat {
			d.themes.themeVar1 = idx
			return d.tfitObj5(i)
		}
	}
	return false
}

func (d *loadWorld) tfitObj5(i int) bool {
	target := d.draw(5)
	if target < 0 {
		d.themes.themex = 0
		d.themes.themey = 0
		return true
	}
	ttval := int8(d.themes.themes[i].TTVal)
	found := 0
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] == ttval && d.notSolidAt(x, y) && d.checkThemeObj5(x, y, ttval) {
				d.themes.themex = x
				d.themes.themey = y
				found++
				if found > target {
					return true
				}
			}
		}
	}
	return found > 0
}

func (d *loadWorld) checkThemeObj5(ox, oy int, region int8) bool {
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			x, y := ox+dx, oy+dy
			if d.solidAt(x, y) {
				return false
			}
			if d.transAt(x, y) != region {
				return false
			}
		}
	}
	return true
}

func (d *loadWorld) tfitObj3(region int8) bool {
	for y := 1; y < replayMaxDunY-1; y++ {
		for x := 1; x < replayMaxDunX-1; x++ {
			if d.checkThemeObj3(x, y, region, 4) {
				d.themes.themex = x
				d.themes.themey = y
				return true
			}
		}
	}
	return false
}

func (d *loadWorld) checkThemeObj3(ox, oy int, region int8, frequency int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			x, y := ox+dx, oy+dy
			if !inReplayBounds(x, y) {
				return false
			}
			if d.solidAt(x, y) {
				return false
			}
			if d.transAt(x, y) != region {
				return false
			}
			if d.isObjectAt(x, y) {
				return false
			}
			if frequency > 0 && d.flipCoin(frequency) {
				return false
			}
		}
	}
	return true
}

func (d *loadWorld) createThemeRooms() error {
	for i := range d.themes.themes {
		d.themes.themex = 0
		d.themes.themey = 0
		var err error
		switch d.themes.themes[i].TType {
		case 0:
			err = d.themeBarrel(i)
		case 1:
			err = d.themeShrine(i)
		case 2:
			err = d.themeMonstPit(i)
		case 3:
			err = d.themeSkelRoom(i)
		case 4:
			err = d.themeTreasure(i)
		case 5:
			err = d.themeLibrary(i)
		case 6:
			err = d.themeTorture(i)
		case 7:
			err = d.themeBloodFountain(i)
		case 8:
			err = d.themeDecap(i)
		case 9:
			err = d.themePurifyingFountain(i)
		case 11:
			err = d.themeGoatShrine(i)
		case 13:
			err = d.themeMurkyFountain(i)
		case 14:
			err = d.themeTearFountain(i)
		case 15:
			err = d.themeBrnCross(i)
		default:
			err = fmt.Errorf("loadreplay: theme %d unsupported (owner: level-generation wave)",
				d.themes.themes[i].TType)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) placeThemeMonsts(t, freq int) error {
	scatter := d.scatterTypes()
	if len(scatter) == 0 {
		return nil
	}
	mtype := scatter[clampIndex(d.draw(len(scatter)), len(scatter))]
	ttval := int8(d.themes.themes[t].TTVal)
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] == ttval && d.notSolidAt(x, y) && d.items[x][y] == 0 && !d.isObjectAt(x, y) {
				if d.flipCoin(freq) {
					dir := clampIndex(d.draw(8), 8)
					if _, err := d.addMonster(x, y, dir, mtype, true); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func (d *loadWorld) themeBarrel(t int) error {
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] == int8(d.themes.themes[t].TTVal) && d.notSolidAt(x, y) {
				if d.flipCoin(2) {
					o := "OBJ_BARRELEX"
					if d.flipCoin(2) {
						o = "OBJ_BARREL"
					}
					if _, err := d.addObject(o, x, y); err != nil {
						return err
					}
				}
			}
		}
	}
	return d.placeThemeMonsts(t, 5)
}

func (d *loadWorld) themeShrine(t int) error {
	d.tfitShrine(t)
	objects := []struct {
		name string
		x, y int
	}{}
	if d.themes.themeVar1 == 1 {
		objects = append(objects,
			struct {
				name string
				x, y int
			}{"OBJ_CANDLE2", d.themes.themex - 1, d.themes.themey},
			struct {
				name string
				x, y int
			}{"OBJ_SHRINER", d.themes.themex, d.themes.themey},
			struct {
				name string
				x, y int
			}{"OBJ_CANDLE2", d.themes.themex + 1, d.themes.themey})
	} else {
		objects = append(objects,
			struct {
				name string
				x, y int
			}{"OBJ_CANDLE2", d.themes.themex, d.themes.themey - 1},
			struct {
				name string
				x, y int
			}{"OBJ_SHRINEL", d.themes.themex, d.themes.themey},
			struct {
				name string
				x, y int
			}{"OBJ_CANDLE2", d.themes.themex, d.themes.themey + 1})
	}
	for _, o := range objects {
		if _, err := d.addObject(o.name, o.x, o.y); err != nil {
			return err
		}
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeMonstPit(t int) error {
	r := d.draw(100) + 1
	ixp, iyp := 0, 0
	for r > 0 {
		if d.trans[ixp][iyp] == int8(d.themes.themes[t].TTVal) && d.notSolidAt(ixp, iyp) {
			r--
		}
		if r <= 0 {
			break
		}
		ixp++
		if ixp == replayMaxDunX {
			ixp = 0
			iyp++
			if iyp == replayMaxDunY {
				iyp = 0
			}
		}
	}
	if err := d.createRndItem(ixp, iyp, true, true); err != nil {
		return err
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeSkelRoom(t int) error {
	d.tfitSkelRoom(t)
	xp, yp := d.themes.themex, d.themes.themey
	if _, err := d.addObject("OBJ_SKFIRE", xp, yp); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERL", xp-1, yp-1); err != nil {
		return err
	}
	if err := d.preSpawnAndActivate(xp, yp-1); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERR", xp+1, yp-1); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERM", xp-1, yp); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERM", xp+1, yp); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERR", xp-1, yp+1); err != nil {
		return err
	}
	if err := d.preSpawnAndActivate(xp, yp+1); err != nil {
		return err
	}
	if err := d.spawnObjectOrSkeleton("OBJ_BANNERL", xp+1, yp+1); err != nil {
		return err
	}
	if !d.isObjectAt(xp, yp-3) {
		if _, err := d.addObject("OBJ_SKELBOOK", xp, yp-2); err != nil {
			return err
		}
	}
	if !d.isObjectAt(xp, yp+3) {
		if _, err := d.addObject("OBJ_SKELBOOK", xp, yp+2); err != nil {
			return err
		}
	}
	return nil
}

func (d *loadWorld) preSpawnAndActivate(x, y int) error {
	id, err := d.preSpawnSkeleton()
	if err != nil {
		return err
	}
	if id >= 0 {
		d.activateSkeleton(id, x, y)
	}
	return nil
}

func (d *loadWorld) spawnObjectOrSkeleton(obj string, x, y int) error {
	if d.flipCoin(6) {
		_, err := d.addObject(obj, x, y)
		return err
	}
	id, err := d.preSpawnSkeleton()
	if err != nil {
		return err
	}
	if id >= 0 {
		d.activateSkeleton(id, x, y)
	}
	return nil
}

func (d *loadWorld) activateSkeleton(id, x, y int) {
	if d.tileAvailable(x, y) {
		d.activateSpawn(id, x, y, 1)
		return
	}
	var ok [8]bool
	count := 0
	for i, dir := range skeletonSpawnDirs {
		dx, dy := directionDelta(dir)
		if d.tileAvailable(x+dx, y+dy) {
			ok[i] = true
			count++
		}
	}
	if count == 0 {
		return
	}
	choice := d.draw(15) % count
	if choice < 0 {
		choice += count
	}
	for i, dir := range skeletonSpawnDirs {
		if !ok[i] || choice > 0 {
			if ok[i] {
				choice--
			}
			continue
		}
		dx, dy := directionDelta(dir)
		d.activateSpawn(id, x+dx, y+dy, (dir+4)%8)
		return
	}
}

func (d *loadWorld) tileAvailable(x, y int) bool {
	if !inReplayBounds(x, y) || d.player[x][y] != 0 || d.monster[x][y] != 0 {
		return false
	}
	if obj := d.objectAt(x, y, true); obj != nil && obj.solid {
		return false
	}
	return d.notSolidAt(x, y)
}

func (d *loadWorld) activateSpawn(id, x, y, dir int) {
	d.monster[x][y] = int32(id + 1)
	if m, ok := d.at(id); ok {
		m.X, m.Y, m.Direction = x, y, dir
	}
}

func (d *loadWorld) themeTreasure(t int) error {
	d.discard(1)
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] != int8(d.themes.themes[t].TTVal) || !d.notSolidAt(x, y) {
				continue
			}
			rv := d.draw(4)
			if d.flipCoin(4) {
				if err := d.createGoldItem(x, y); err != nil {
					return err
				}
			}
			if rv == 0 {
				if err := d.createRndItem(x, y, false, true); err != nil {
					return err
				}
			}
		}
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeLibrary(t int) error {
	d.tfitShrine(t)
	var objs [3][2]int
	var names [3]string
	if d.themes.themeVar1 == 1 {
		names = [3]string{"OBJ_BOOKCANDLE", "OBJ_BOOKCASER", "OBJ_BOOKCANDLE"}
		objs = [3][2]int{
			{d.themes.themex - 1, d.themes.themey},
			{d.themes.themex, d.themes.themey},
			{d.themes.themex + 1, d.themes.themey},
		}
	} else {
		names = [3]string{"OBJ_BOOKCANDLE", "OBJ_BOOKCASEL", "OBJ_BOOKCANDLE"}
		objs = [3][2]int{
			{d.themes.themex, d.themes.themey - 1},
			{d.themes.themex, d.themes.themey},
			{d.themes.themex, d.themes.themey + 1},
		}
	}
	for i := range 3 {
		if _, err := d.addObject(names[i], objs[i][0], objs[i][1]); err != nil {
			return err
		}
	}
	for y := 1; y < replayMaxDunY-1; y++ {
		for x := 1; x < replayMaxDunX-1; x++ {
			if d.checkThemeObj3(x, y, int8(d.themes.themes[t].TTVal), 0) &&
				d.monster[x][y] == 0 && d.flipCoin(1) {
				if _, err := d.addObject("OBJ_BOOKSTAND", x, y); err != nil {
					return err
				}
				_ = d.flipCoin(2)
			}
		}
	}
	return d.placeThemeMonsts(t, 5)
}

func (d *loadWorld) themeTorture(t int) error {
	for y := 1; y < replayMaxDunY-1; y++ {
		for x := 1; x < replayMaxDunX-1; x++ {
			if d.trans[x][y] == int8(d.themes.themes[t].TTVal) && d.notSolidAt(x, y) &&
				d.checkThemeObj3(x, y, int8(d.themes.themes[t].TTVal), 0) && d.flipCoin(6) {
				if _, err := d.addObject("OBJ_TNUDEM2", x, y); err != nil {
					return err
				}
			}
		}
	}
	return d.placeThemeMonsts(t, 8)
}

func (d *loadWorld) themeDecap(t int) error {
	for y := 1; y < replayMaxDunY-1; y++ {
		for x := 1; x < replayMaxDunX-1; x++ {
			if d.trans[x][y] == int8(d.themes.themes[t].TTVal) && d.notSolidAt(x, y) &&
				d.checkThemeObj3(x, y, int8(d.themes.themes[t].TTVal), 0) && d.flipCoin(6) {
				if _, err := d.addObject("OBJ_DECAP", x, y); err != nil {
					return err
				}
			}
		}
	}
	return d.placeThemeMonsts(t, 8)
}

func (d *loadWorld) themeBloodFountain(t int) error {
	d.tfitObj5(t)
	if _, err := d.addObject("OBJ_BLOODFTN", d.themes.themex, d.themes.themey); err != nil {
		return err
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themePurifyingFountain(t int) error {
	d.tfitObj5(t)
	if _, err := d.addObject("OBJ_PURIFYINGFTN", d.themes.themex, d.themes.themey); err != nil {
		return err
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeMurkyFountain(t int) error {
	d.tfitObj5(t)
	if _, err := d.addObject("OBJ_MURKYFTN", d.themes.themex, d.themes.themey); err != nil {
		return err
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeTearFountain(t int) error {
	d.tfitObj5(t)
	if _, err := d.addObject("OBJ_TEARFTN", d.themes.themex, d.themes.themey); err != nil {
		return err
	}
	return d.placeThemeMonsts(t, 6)
}

func (d *loadWorld) themeBrnCross(t int) error {
	region := int8(d.themes.themes[t].TTVal)
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			if d.trans[x][y] == region && d.notSolidAt(x, y) &&
				d.checkThemeObj3(x, y, region, 0) && d.flipCoin(5) {
				if _, err := d.addObject("OBJ_TBCROSS", x, y); err != nil {
					return err
				}
			}
		}
	}
	return d.placeThemeMonsts(t, 8)
}

func (d *loadWorld) themeGoatShrine(t int) error {
	if !d.tfitGoatShrine(t) {
		return fmt.Errorf("loadreplay: goat shrine fit failed for theme %d", t)
	}
	if _, err := d.addObject("OBJ_GOATSHRINE", d.themes.themex, d.themes.themey); err != nil {
		return err
	}
	for yy := d.themes.themey - 1; yy <= d.themes.themey+1; yy++ {
		for xx := d.themes.themex - 1; xx <= d.themes.themex+1; xx++ {
			if d.transAt(xx, yy) == int8(d.themes.themes[t].TTVal) && d.notSolidAt(xx, yy) &&
				(xx != d.themes.themex || yy != d.themes.themey) {
				if _, err := d.addMonster(xx, yy, 1, d.themes.themeVar1, true); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (d *loadWorld) initItems() error {
	for y := range replayMaxDunY {
		for x := range replayMaxDunX {
			d.items[x][y] = 0
		}
	}
	d.iList = d.iList[:0]
	d.discard(1)
	if d.req.Level > 0 && d.req.Level < 16 {
		return d.addInitItems()
	}
	return nil
}

func (d *loadWorld) addInitItems() error {
	curlv := d.itemLevel()
	num := d.draw(3) + 3
	for range num {
		if len(d.iList) >= replayMaxObjects-10 {
			break
		}
		ii := len(d.iList)
		d.iList = append(d.iList, LoadReplayItem{IDidx: 25})
		x, y := 0, 0
		for {
			x = d.draw(80) + 16
			y = d.draw(80) + 16
			if d.itemPlace(x, y) {
				break
			}
		}
		d.iList[ii].X, d.iList[ii].Y = x, y
		d.items[x][y] = ii + 1
		seed := d.nextAdvance()
		d.iList[ii].Seed = seed
		d.reseed(seed)
		pick := d.draw(2)
		idx := []int{25, 24}[clampIndex(pick, 2)]
		row := d.req.Tables.Items[idx]
		if _, err := itemgen.GetItemAttrs(row, itemgen.DifficultyNormal, curlv, false, d.itemRnd); err != nil {
			return fmt.Errorf("potion attrs: %w", err)
		}
		d.iList[ii].IDidx = idx
		d.iList[ii].CreateInfo = curlv | itemgen.CreateInfoPregen
	}
	return nil
}

func (d *loadWorld) itemLevel() int {
	return d.req.Level
}

func (d *loadWorld) itemPlace(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	if d.monster[x][y] != 0 || d.player[x][y] != 0 || d.items[x][y] != 0 {
		return false
	}
	if d.isObjectAt(x, y) || d.containsSetPiece(x, y) || d.solidAt(x, y) {
		return false
	}
	return true
}

func (d *loadWorld) itemSpaceOk(x, y int) bool {
	if !inReplayBounds(x, y) {
		return false
	}
	if d.solidAt(x, y) || d.items[x][y] != 0 || d.monster[x][y] != 0 || d.player[x][y] != 0 {
		return false
	}
	return !d.isItemBlockingObjectAt(x, y)
}

func (d *loadWorld) getSuperItemSpace(x, y, index int) {
	if d.getItemSpace(x, y, index) {
		return
	}
	for k := 2; k < 50; k++ {
		for j := -k; j <= k; j++ {
			for i := -k; i <= k; i++ {
				px, py := x+i, y+j
				if !d.itemSpaceOk(px, py) {
					continue
				}
				d.iList[index].X, d.iList[index].Y = px, py
				d.items[px][py] = index + 1
				return
			}
		}
	}
}

func (d *loadWorld) getItemSpace(x, y, index int) bool {
	var hold [3][3]bool
	savail := false
	for j := range 3 {
		for i := range 3 {
			hold[i][j] = d.itemSpaceOk(x+i-1, y+j-1)
			savail = savail || hold[i][j]
		}
	}
	rs := d.draw(15) + 1
	if !savail {
		return false
	}
	xx, yy := 0, 0
	for rs > 0 {
		if hold[xx][yy] {
			rs--
		}
		if rs > 0 {
			xx++
			if xx == 3 {
				xx = 0
				yy++
				if yy == 3 {
					yy = 0
				}
			}
		}
	}
	px, py := x-1+xx, y-1+yy
	d.iList[index].X, d.iList[index].Y = px, py
	d.items[px][py] = index + 1
	return true
}

func (d *loadWorld) createRndItem(x, y int, onlygood, delta bool) error {
	env := itemgen.DropEnv{Spawn: d.req.Spawn}
	var idx int
	if onlygood {
		idx = d.rndUniqueItem(env)
	} else {
		idx = d.rndAllItems(env)
	}
	if idx == itemgen.ItemNone {
		return nil
	}
	return d.setupBaseItem(x, y, idx, onlygood, delta)
}

func (d *loadWorld) rndAllItems(env itemgen.DropEnv) int {
	if d.draw(100) > 25 {
		return 0
	}
	return d.pickItemPool(env, func(item itemdat.ItemData) bool {
		return d.itemLevel()*2 >= item.MinMonsterLevel
	})
}

func (d *loadWorld) rndUniqueItem(env itemgen.DropEnv) int {
	level := d.itemLevel() * 2
	return d.pickItemPool(env, func(item itemdat.ItemData) bool {
		if item.ItemType == "Misc" && item.MiscID == "BOOK" {
			return true
		}
		if level < item.MinMonsterLevel {
			return false
		}
		return item.ItemType != "Gold" && item.ItemType != "Misc"
	})
}

func (d *loadWorld) pickItemPool(env itemgen.DropEnv, ok func(itemdat.ItemData) bool) int {
	var pool []int
	for i := range d.req.Tables.Items {
		item := d.req.Tables.Items[i]
		if !itemgen.IsItemAvailable(d.req.Tables.Items, i, env) || item.DropRate == 0 {
			continue
		}
		if !env.Multiplayer && (strings.EqualFold(item.Spell, "Resurrect") ||
			strings.EqualFold(item.Spell, "HealOther")) {
			continue
		}
		if !ok(item) {
			continue
		}
		pool = append(pool, i)
	}
	if len(pool) == 0 {
		return itemgen.ItemNone
	}
	target := max(d.draw(len(pool)), 0)
	return pool[min(target, len(pool)-1)]
}

func (d *loadWorld) createGoldItem(x, y int) error {
	return d.setupBaseItem(x, y, 0, false, true)
}

func (d *loadWorld) setupBaseItem(x, y, idx int, onlygood, delta bool) error {
	if len(d.iList) >= replayMaxObjects-10 {
		return nil
	}
	ii := len(d.iList)
	d.iList = append(
		d.iList,
		LoadReplayItem{IDidx: idx, X: x, Y: y, CreateInfo: 0x8000 | 2 | 0x100 | flagOnlyGood(onlygood)},
	)
	d.getSuperItemSpace(x, y, ii)
	seed := d.nextAdvance()
	st, err := d.setupAllItems(idx, seed, d.itemLevel()*2, 1, onlygood, delta)
	if err != nil {
		return err
	}
	if st.createInfo&itemgen.CreateInfoUnique != 0 && d.req.Tables.Items[idx].MiscID != "UNIQUE" {
		return fmt.Errorf("loadreplay: TryRandomUniqueItem unique retry unsupported (owner: unique-drop wave)")
	}
	d.iList[ii].Seed = seed
	d.iList[ii].CreateInfo = st.createInfo
	return nil
}

func flagOnlyGood(onlygood bool) int {
	if onlygood {
		return itemgen.CreateInfoOnlyGood
	}
	return 0
}

func (d *loadWorld) setupAllItems(idx int, seed uint32, lvl, uper int, onlygood, pregen bool) (replayItemState, error) {
	if idx < 0 || idx >= len(d.req.Tables.Items) {
		return replayItemState{}, fmt.Errorf("loadreplay: item index %d out of range", idx)
	}
	row := d.req.Tables.Items[idx]
	items := d.req.Tables.Items
	uniques := d.req.Tables.Uniques
	prefixes := d.req.Tables.Prefixes
	suffixes := d.req.Tables.Suffixes
	spells := d.req.Tables.Spells
	env := itemgen.SpellEnv{Hellfire: d.req.Hellfire, Spawn: d.req.Spawn, Multiplayer: d.req.Multiplayer}
	dropEnv := itemgen.DropEnv{Hellfire: d.req.Hellfire, Spawn: d.req.Spawn, Multiplayer: d.req.Multiplayer}
	_ = items
	rnd := d.itemRnd
	discard := func(n int) { d.discard(n) }
	d.reseed(seed)
	if _, err := itemgen.GetItemAttrs(
		row,
		itemgen.DifficultyNormal,
		d.itemLevel(),
		d.req.LevelType == int(Hell),
		rnd,
	); err != nil {
		return replayItemState{}, fmt.Errorf("item attrs %d: %w", idx, err)
	}
	if row.MiscID == "BOOK" {
		_ = d.draw(len(spells))
	}
	createInfo := lvl
	if pregen {
		createInfo |= itemgen.CreateInfoPregen
	}
	if onlygood {
		createInfo |= itemgen.CreateInfoOnlyGood
	}
	switch uper {
	case 15:
		createInfo |= itemgen.CreateInfoUper15
	case 1:
		createInfo |= itemgen.CreateInfoUper1
	}
	magical := itemgen.QualityNormal
	if row.MiscID != "UNIQUE" {
		iblvl := itemgen.GetItemBLevel(lvl, row.MiscID, onlygood, uper == 15, rnd)
		if iblvl != -1 {
			valid := itemgen.ValidUniques(uniques, uniqueKeyFor(row), iblvl)
			uid, err := itemgen.CheckUnique(valid, uper, 0, rnd, discard)
			if err != nil {
				return replayItemState{}, fmt.Errorf("unique check: %w", err)
			}
			if uid == itemgen.UniqueNone {
				m, err := d.applyItemBonus(row, iblvl, onlygood, env, dropEnv, prefixes, suffixes, spells)
				if err != nil {
					return replayItemState{}, err
				}
				magical = m
			} else {
				applied, err := itemgen.ApplyUniqueItem(uniques[uid], uid, row.MiscID, createInfo, itemgen.HeroStats{}, rnd)
				if err != nil {
					return replayItemState{}, fmt.Errorf("unique item: %w", err)
				}
				createInfo = applied.CreateInfo
				magical = itemgen.QualityUnique
			}
		}
		if magical != itemgen.QualityUnique {
			_ = itemgen.ItemRndDur(row.Durability, row.Durability, rnd)
		}
	} else if row.EquipType != "Unequippable" {
		if int(seed) > 109 || int(seed) >= len(uniques) ||
			uniqueKeyFor(uniques[int(seed)]) != uniqueKeyFor(row) {
			return replayItemState{createInfo: createInfo, magical: magical}, nil
		}
		applied, err := itemgen.ApplyUniqueItem(
			uniques[int(seed)],
			int(seed),
			row.MiscID,
			createInfo,
			itemgen.HeroStats{},
			rnd,
		)
		if err != nil {
			return replayItemState{}, fmt.Errorf("unique misc: %w", err)
		}
		createInfo = applied.CreateInfo
		magical = itemgen.QualityUnique
	}
	return replayItemState{createInfo: createInfo, magical: magical}, nil
}

func uniqueKeyFor(v any) string {
	switch x := v.(type) {
	case itemdat.ItemData:
		if x.UniqueBaseItem != "" {
			return x.UniqueBaseItem
		}
		return x.ID
	case itemdat.UniqueItemData:
		return x.UniqueBaseItem
	default:
		return ""
	}
}

func (d *loadWorld) applyItemBonus(
	row itemdat.ItemData, iblvl int, onlygood bool, env itemgen.SpellEnv, dropEnv itemgen.DropEnv,
	prefixes, suffixes []itemgen.Affix, spells []txtdata.SpellData,
) (int, error) {
	_ = dropEnv
	types, ok := itemgen.AffixTypeForItemType(row.ItemType)
	if !ok {
		return itemgen.QualityNormal, nil
	}
	rnd := d.itemRnd
	req := itemgen.ItemPowerRequest{
		BaseName: row.Name, BaseValue: row.Value,
		MinLevel: min(iblvl/2, 25), MaxLevel: iblvl,
		Types: types, OnlyGood: onlygood,
	}
	if types == itemgen.AffixStaff {
		roll, err := itemgen.GetStaffSpell(spells, iblvl, env, rnd)
		if err != nil {
			return 0, fmt.Errorf("staff spell: %w", err)
		}
		if roll.AffixFallback {
			power, err := itemgen.GetItemPower(prefixes, suffixes, req, rnd)
			if err != nil {
				return 0, fmt.Errorf("staff affix power: %w", err)
			}
			if power.Magic {
				return itemgen.QualityMagic, nil
			}
			return itemgen.QualityNormal, nil
		}
		affix, err := itemgen.GetStaffPower(prefixes, iblvl, onlygood, itemgen.HeroStats{}, rnd)
		if err != nil {
			return 0, fmt.Errorf("staff power: %w", err)
		}
		if affix.HasPrefix {
			return itemgen.QualityMagic, nil
		}
		return itemgen.QualityNormal, nil
	}
	power, err := itemgen.GetItemPower(prefixes, suffixes, req, rnd)
	if err != nil {
		return 0, fmt.Errorf("item power: %w", err)
	}
	if power.Magic {
		return itemgen.QualityMagic, nil
	}
	return itemgen.QualityNormal, nil
}

func (d *loadWorld) itemRnd(v int32) int32 {
	if v <= 0 {
		return 0
	}
	return int32(d.rnd(int(v)))
}
