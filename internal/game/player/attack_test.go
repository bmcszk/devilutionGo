package player_test

// Slice 2b: the blow is NOT instant. The click arms ACTION_ATTACKMON in its own
// pass, and the damage lands on the animation's ACTION FRAME
// (`currentFrame == _pAFNum-1`, player.cpp:792), the hero standing on the last
// frame (player.cpp:851).
//
// Hand-derived from the committed class row (SwordShieldFrames 16,
// SwordShieldActionFrame 9):
//
//   - the swing's frames are 0..15, so the blow's frame is _pAFNum-1 = 8;
//   - StartAttack's dungeon skip is 0 and ProcessAnimationPending advances one
//     frame in the click's own tick, so the frame at the start of tick N is N;
//   - hence the blow lands on the tick numbered 8 — the swing's NINTH tick — and
//     the hero stands on the tick numbered 15 (frames 0..15 = 16 frames).

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/bits"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const itemSpecialEffectFixturePath = "../../testdata/gamedata/items/itemdat_special_effects.txt"

type itemSpecialEffectBinding struct {
	constName   string
	fixtureName string
}

type itemSpecialEffectPort struct {
	name     string
	source   string
	bindings []itemSpecialEffectBinding
}

// TestAttackIsNotInstant pins the destination semantics end to end: the click
// arms the destination and rolls nothing, the blow lands on the action frame, and
// the hero stands on the last frame.
//
//nolint:revive,cyclop // the tick x phase matrix is the AC; splitting it would hide which cell failed
func TestAttackIsNotInstant(t *testing.T) {
	// given a hero standing next to a live monster
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 1, Y: hero.Y})

	// when the attack click's tick and the ticks after it run
	click := attackClick()
	events := h.step(&click)

	// then the destination was armed and consumed in the click's own pass: the
	// swing started (PM_ATTACK) and upstream's PM_STAND tail cleared the
	// destination (player.cpp:1304-1306), so the swing cannot re-fire itself
	if got := h.hero.DestAction; got != player.ActionNone {
		t.Fatalf("destAction = %d after the click's pass, want ACTION_NONE %d", got, player.ActionNone)
	}

	if h.blows != 0 {
		t.Fatalf("blows = %d in the click's pass, want 0: the blow waits for the action frame", h.blows)
	}

	if got := h.hero.Mode; got != entities.ModeAttack {
		t.Fatalf("mode = %d after the click's pass, want PM_ATTACK", got)
	}

	// the click's own tick already advanced the animation one frame:
	// ProcessAnimationPending means processAnimation runs in the tick the
	// animation starts (animationinfo.cpp:203-216), so frame 0 was shown and
	// frame 1 is current
	if got := h.hero.AnimInfo.CurrentFrame; got != 1 {
		t.Fatalf("currentFrame = %d after the click's pass, want 1 (the pending tick's advance)", got)
	}

	// and the trace recorded the stance change
	if indexOfKind(events, kernel.KindPlayerModeChanged) < 0 {
		t.Fatalf("click tick events = %v, want a PlayerModeChanged to PM_ATTACK", events)
	}

	// when the swing plays out. The stance is read off the TRACE, not off the
	// end of the tick: the hero stands on its last frame and the stand's own
	// PM_STAND tail already cleared the destination, so this click swings ONCE
	// (a repeat is the input layer re-sending ATTACKID on a held button, i.e. a
	// second click — never a re-armed destination).
	hitTick := -1
	standTick := -1
	diedTick := -1

	for tick := uint32(1); tick <= 20; tick++ {
		events := h.step(nil)

		if hitTick < 0 && h.blows > 0 {
			hitTick = int(tick)
		}

		if standTick < 0 && hasModeChange(events, entities.ModeStand) {
			standTick = int(tick)
		}

		if indexOfKind(events, kernel.KindMonsterDied) >= 0 && diedTick < 0 {
			diedTick = int(tick)
		}
	}

	// then no roll for the eight ticks before the action frame, the blow on the
	// action frame, and the stand on the last frame
	if hitTick != 8 {
		t.Fatalf("the blow landed on tick %d, want tick 8 (currentFrame == _pAFNum-1 == 8)", hitTick)
	}

	if diedTick != 8 {
		t.Fatalf("KindMonsterDied on tick %d, want tick 8", diedTick)
	}

	if standTick != 15 {
		t.Fatalf("the hero stood on tick %d, want tick 15 (currentFrame == numberOfFrames-1 == 15)", standTick)
	}
}

// TestRangeThreeClickWalksThenAttacks pins the walk-then-attack shape: the click
// paths to the monster (endspace=false, so the approach stops one tile short),
// the hero walks the steps, and only then starts the swing whose blow lands on
// its own action frame (player.cpp:1116-1135).
//
//nolint:revive // the walk-then-swing matrix is the AC; splitting it would hide which cell failed
func TestRangeThreeClickWalksThenAttacks(t *testing.T) {
	// given a monster three tiles from the hero
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 3, Y: hero.Y})

	// when
	click := attackClick()
	events := h.step(&click)

	// then the click path holds two steps (three tiles, one dropped)
	if indexOfKind(events, kernel.KindPlayerPathed) < 0 {
		t.Fatalf("click events = %v, want the path it armed", events)
	}

	if got := h.hero.Mode; got != entities.ModeWalk {
		t.Fatalf("mode = %d after a ranged click, want PM_WALK: the hero walks first", got)
	}

	if h.blows != 0 {
		t.Fatal("the ranged click rolled a blow in its own pass")
	}

	// and the hero closes the distance before striking
	hitTick := -1
	walkedTiles := 0

	for tick := uint32(1); tick <= 40; tick++ {
		events := h.step(nil)
		walkedTiles += countKind(events, kernel.KindPlayerStep)

		if hitTick < 0 && h.blows > 0 {
			hitTick = int(tick)
		}
	}

	// two steps complete on ticks 9 and 17 (the walk table), the swing starts in
	// the second step's own tick, and its action frame follows eight ticks later
	if walkedTiles != 2 {
		t.Fatalf("PlayerStep events = %d, want the 2 steps the approach dropped one from", walkedTiles)
	}

	if hitTick != 25 {
		t.Fatalf("the blow landed on tick %d, want tick 25 (17 for the second step + 8 to the action frame)", hitTick)
	}
}

// TestCanChangeActionChainsOnlyFromTheActionFrame pins the ported guard
// (player.h:761-774) and the distribution it governs: a second attack before
// _pAFNum is refused, and from _pAFNum on the chained animation carries the
// previous attack's skipped frames (animationinfo.cpp:94-101), which the
// rendering frame proves — the cold swing renders frame 0, the chained one
// renders frame 10.
func TestCanChangeActionChainsOnlyFromTheActionFrame(t *testing.T) {
	// given a hero mid-swing on its first frame
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.s.StartAttackNow(player.DirSouthEast)
	cold := h.hero.AnimInfo.FrameToUseForRendering(&animation.ProgressSink{})

	// when the guard is consulted on that frame and the swing plays out to the
	// action frame
	refused := h.s.CanChangeAction()
	for h.hero.AnimInfo.CurrentFrame < h.hero.AFNum {
		h.step(nil)
	}

	// then it refused before _pAFNum, opens from _pAFNum on, and a chained start
	// carries the previous swing's skipped frames (animationinfo.cpp:94-101)
	if refused {
		t.Fatal("CanChangeAction on the swing's first frame = true, want false before _pAFNum")
	}

	if !h.s.CanChangeAction() {
		t.Fatalf("CanChangeAction at currentFrame %d = false, want true from _pAFNum",
			h.hero.AnimInfo.CurrentFrame)
	}

	chainedFrame := h.hero.AnimInfo.CurrentFrame
	h.s.StartAttackNow(player.DirSouthEast)

	chained := h.hero.AnimInfo.FrameToUseForRendering(&animation.ProgressSink{})

	// and the two rendering frames are the hand-derived pair: a cold swing shows
	// frame 0 and a swing chained at frame 9 shows frame 10 (16 - (16-9-1))
	if cold != 0 {
		t.Fatalf("the cold swing's rendering frame = %d, want 0", cold)
	}

	if chainedFrame != 9 {
		t.Fatalf("the chain started at frame %d, want _pAFNum 9", chainedFrame)
	}

	if chained != 10 {
		t.Fatalf("the chained swing's rendering frame = %d, want 10", chained)
	}
}

// TestAttackClickOnACorpseArmsNothing pins the content guard: a click on a
// monster with no life changes nothing, so no destination is armed and no event
// is raised (ADR-018 law 2).
func TestAttackClickOnACorpseArmsNothing(t *testing.T) {
	// given a hero with no monster under the click
	h := newHarness(t, world.Tile{X: 10, Y: 10})

	// when
	events := h.s.AttackMonster(0)

	// then
	if len(events) != 0 {
		t.Fatalf("a click on no monster emitted %v, want nothing", events)
	}

	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE", h.hero.DestAction)
	}
}

// TestOneClickSwingsOnce pins upstream's PM_STAND tail (player.cpp:1304-1306):
// after the standing branch's switch — hit or not — CheckNewPath runs
// FixPlayerLocation(player, player._pdir) and clears the destination. So ONE
// click swings exactly ONCE; a repeat is the input layer re-sending ATTACKID on
// a held button, which is a second click, not a re-armed destination.
//
//nolint:revive // the one-click x swing matrix is the AC; splitting it would hide which cell failed
func TestOneClickSwingsOnce(t *testing.T) {
	// given a hero standing next to a live monster
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 1, Y: hero.Y})

	// when ONE click's pass starts the swing and the swing plays out with no
	// further click
	events := h.step(ptr(attackClick()))

	if !hasModeChange(events, entities.ModeAttack) {
		t.Fatalf("click events = %v, want the swing's PM_ATTACK", events)
	}

	stances := countAttackStance(events)

	for range uint32(40) {
		stances += countAttackStance(h.step(nil))
	}

	// then exactly one blow landed and one swing was ever started — the PM_STAND
	// tail cleared the destination in the click's own pass
	if h.blows != 1 {
		t.Fatalf("blows after one click = %d, want exactly 1: an armed destination re-fires every swing", h.blows)
	}

	if stances != 1 {
		t.Fatalf("swing stances after one click = %d, want exactly 1", stances)
	}

	if h.hero.Mode != entities.ModeStand || h.hero.DestAction != player.ActionNone {
		t.Fatalf("after the swing mode = %d destAction = %d, want standing and ACTION_NONE",
			h.hero.Mode, h.hero.DestAction)
	}

	// and a SECOND click chains: the destination is armed again and the next
	// swing starts in that click's pass
	second := h.step(ptr(attackClick()))
	if !hasModeChange(second, entities.ModeAttack) {
		t.Fatalf("the second click's events = %v, want a fresh PM_ATTACK", second)
	}

	for range uint32(20) {
		h.step(nil)
	}

	if h.blows != 2 {
		t.Fatalf("blows after two clicks = %d, want 2: a click is one swing", h.blows)
	}
}

// TestLandedBlowCallsDamageWeaponOnce pins the landed-blow wear seam.
func TestLandedBlowCallsDamageWeaponOnce(t *testing.T) {
	// given a hero next to a live monster and a seam that reports a landed blow
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 1, Y: hero.Y})

	blows, wears := 0, 0
	h.s.BlowOutcome = func(*kernel.Streams, int) ([]kernel.Event, bool) {
		blows++
		return []kernel.Event{{Kind: kernel.KindMonsterDied}}, true
	}
	h.s.DamageWeapon = func(*kernel.Streams) bool {
		wears++
		return false
	}

	// when one attack click and its swing play out
	h.step(ptr(attackClick()))
	for range uint32(20) {
		h.step(nil)
	}

	// then the landed blow consulted the wear seam exactly once
	if blows != 1 {
		t.Fatalf("blow resolver calls = %d, want 1", blows)
	}

	if wears != 1 {
		t.Fatalf("DamageWeapon calls = %d, want 1", wears)
	}
}

// TestMissedBlowSkipsDamageWeapon pins the hit guard: a miss consumes no wear draw.
func TestMissedBlowSkipsDamageWeapon(t *testing.T) {
	// given a hero next to a live monster and a seam that reports a miss
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 1, Y: hero.Y})

	blows, wears := 0, 0
	h.s.BlowOutcome = func(*kernel.Streams, int) ([]kernel.Event, bool) {
		blows++
		return nil, false
	}
	h.s.DamageWeapon = func(*kernel.Streams) bool {
		wears++
		return false
	}

	// when one attack click and its swing play out
	h.step(ptr(attackClick()))
	for range uint32(20) {
		h.step(nil)
	}

	// then the miss never reached the wear seam
	if blows != 1 {
		t.Fatalf("blow resolver calls = %d, want 1", blows)
	}

	if wears != 0 {
		t.Fatalf("DamageWeapon calls = %d, want 0 on a miss", wears)
	}
}

// TestBrokenWeaponEndsSwingImmediately pins DamageWeapon's early stand.
func TestBrokenWeaponEndsSwingImmediately(t *testing.T) {
	// given a hero next to a monster and a wear seam that reports a broken weapon
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeMonster(0, world.Tile{X: hero.X + 1, Y: hero.Y})

	h.s.BlowOutcome = func(*kernel.Streams, int) ([]kernel.Event, bool) { return nil, true }
	h.s.DamageWeapon = func(*kernel.Streams) bool { return true }

	// when the click's swing plays out
	h.step(ptr(attackClick()))
	standTick := -1

	for tick := uint32(1); tick <= 20; tick++ {
		events := h.step(nil)
		if standTick < 0 && hasModeChange(events, entities.ModeStand) {
			standTick = int(tick)
		}
	}

	// then the hero stands on the action frame instead of the last frame
	if standTick != 8 {
		t.Fatalf("the hero stood on tick %d, want tick 8 (the action frame)", standTick)
	}

	if h.hero.Mode != entities.ModeStand {
		t.Fatalf("mode = %d, want PM_STAND", h.hero.Mode)
	}

	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE", h.hero.DestAction)
	}
}

// TestBlowFindsAnInFlightMonster pins FindMonsterAtPosition's abs dMonster lookup.
func TestBlowFindsAnInFlightMonster(t *testing.T) {
	// given an in-flight monster on the faced tile
	h := newHarness(t, world.Tile{X: 10, Y: 10})
	target := world.Tile{X: 11, Y: 10}
	h.placeMonster(0, target)
	h.state.OccupyMonsterCellMoving(0, target)
	h.s.AttackMonster(0)
	h.step(nil)
	// when the swing plays out
	for range 20 {
		h.step(nil)
		if h.blows > 0 {
			break
		}
	}
	// then the blow resolved on it
	if h.blows != 1 {
		t.Fatalf("blows = %d, want 1 on the in-flight monster", h.blows)
	}
}

// TestItemSpecialEffectBitsMatchTheUpstreamTable pins every port site to the upstream enum rows.
func TestItemSpecialEffectBitsMatchTheUpstreamTable(t *testing.T) {
	// given the committed upstream enum table and the four production port sites
	fixture := loadItemSpecialEffectFixture(t)
	ports := itemSpecialEffectPorts()

	// when every site's constants are compared with the fixture rows
	drifts := compareItemSpecialEffectPorts(ports, fixture)

	// then no site has drifted from the upstream bit table
	if len(drifts) != 0 {
		t.Fatalf("ItemSpecialEffect table drifts from the upstream fixture:\n%s", strings.Join(drifts, "\n"))
	}
}

// countAttackStance counts the tick's announcements of a transition INTO
// PM_ATTACK (the swing's only stance event).
func countAttackStance(events []kernel.Event) int {
	count := 0

	for _, event := range events {
		if event.Kind == kernel.KindPlayerModeChanged && event.A == int32(entities.ModeAttack) {
			count++
		}
	}

	return count
}

// hasModeChange reports whether the tick announced a transition into mode.
func hasModeChange(events []kernel.Event, mode entities.Mode) bool {
	for _, event := range events {
		if event.Kind == kernel.KindPlayerModeChanged && event.A == int32(mode) {
			return true
		}
	}

	return false
}

func itemSpecialEffectPorts() []itemSpecialEffectPort {
	return []itemSpecialEffectPort{
		{
			name: "player attack.go", source: "attack.go",
			bindings: []itemSpecialEffectBinding{
				{"itemQuickAttack", "QuickAttack"},
				{"itemFastAttack", "FastAttack"},
				{"itemFasterAttack", "FasterAttack"},
				{"itemFastestAttack", "FastestAttack"},
				{"itemFastHitRecovery", "FastHitRecovery"},
				{"itemFasterHitRecovery", "FasterHitRecovery"},
				{"itemFastestHitRecovery", "FastestHitRecovery"},
				{"itemFastBlock", "FastBlock"},
			},
		},
		{
			name: "itemgen mods.go", source: "../../../internal/diablo/gamedata/itemgen/mods.go",
			bindings: []itemSpecialEffectBinding{
				{"FlagFireArrows", "FireArrows"},
				{"FlagFireDamage", "FireDamage"},
				{"FlagLightningDamage", "LightningDamage"},
				{"FlagMultipleArrows", "MultipleArrows"},
				{"FlagKnockback", "Knockback"},
				{"FlagStealMana3", "StealMana3"},
				{"FlagStealMana5", "StealMana5"},
				{"FlagStealLife3", "StealLife3"},
				{"FlagStealLife5", "StealLife5"},
				{"FlagQuickAttack", "QuickAttack"},
				{"FlagFastAttack", "FastAttack"},
				{"FlagFasterAttack", "FasterAttack"},
				{"FlagFastestAttack", "FastestAttack"},
				{"FlagFastHitRecovery", "FastHitRecovery"},
				{"FlagFasterHitRecovery", "FasterHitRecovery"},
				{"FlagFastestHitRecovery", "FastestHitRecovery"},
				{"FlagFastBlock", "FastBlock"},
				{"FlagLightningArrows", "LightningArrows"},
				{"FlagThorns", "Thorns"},
				{"FlagNoMana", "NoMana"},
				{"FlagHalfTrapDamage", "HalfTrapDamage"},
				{"FlagTripleDemonDamage", "TripleDemonDamage"},
				{"FlagZeroResistance", "ZeroResistance"},
			},
		},
		{
			name: "missiles add.go", source: "../../../internal/diablo/missiles/add.go",
			bindings: []itemSpecialEffectBinding{
				{"ItemSpecialEffectRandomArrowVelocity", "RandomArrowVelocity"},
				{"ItemSpecialEffectQuickAttack", "QuickAttack"},
				{"ItemSpecialEffectFastAttack", "FastAttack"},
				{"ItemSpecialEffectFasterAttack", "FasterAttack"},
				{"ItemSpecialEffectFastestAttack", "FastestAttack"},
			},
		},
		{
			name: "monsters levelup.go", source: "../../../internal/diablo/monsters/levelup.go",
			bindings: []itemSpecialEffectBinding{{"noManaEffect", "NoMana"}},
		},
	}
}

func compareItemSpecialEffectPorts(ports []itemSpecialEffectPort, fixture map[string]uint32) []string {
	drifts := make([]string, 0, len(ports))

	for _, port := range ports {
		drifts = append(drifts, compareItemSpecialEffectPort(port, fixture)...)
	}

	return drifts
}

func compareItemSpecialEffectPort(port itemSpecialEffectPort, fixture map[string]uint32) []string {
	consts := parseSourceConstants(port.source)

	drifts := make([]string, 0, len(port.bindings))

	for _, binding := range port.bindings {
		if drift := compareItemSpecialEffectBinding(port, binding, consts, fixture); drift != "" {
			drifts = append(drifts, drift)
		}
	}

	return drifts
}

func compareItemSpecialEffectBinding(
	port itemSpecialEffectPort, binding itemSpecialEffectBinding,
	consts, fixture map[string]uint32,
) string {
	want, ok := fixture[binding.fixtureName]
	if !ok {
		return fmt.Sprintf("%s: fixture row %s is missing", port.name, binding.fixtureName)
	}

	got, ok := consts[binding.constName]
	if !ok {
		return fmt.Sprintf("%s: %s is missing, want %s = %s",
			port.name, binding.constName, binding.fixtureName, formatItemSpecialEffectBit(want))
	}

	if got != want {
		return fmt.Sprintf("%s: %s = %s, want %s = %s",
			port.name, binding.constName, formatItemSpecialEffectBit(got),
			binding.fixtureName, formatItemSpecialEffectBit(want))
	}

	return ""
}

func loadItemSpecialEffectFixture(t *testing.T) map[string]uint32 {
	t.Helper()

	body, err := os.ReadFile(itemSpecialEffectFixturePath)
	if err != nil {
		t.Fatalf("read the ItemSpecialEffect fixture: %v", err)
	}

	return parseItemSpecialEffectFixture(t, string(body))
}

func parseItemSpecialEffectFixture(t *testing.T, body string) map[string]uint32 {
	t.Helper()

	table := map[string]uint32{}
	for _, line := range strings.Split(body, "\n") {
		if name, value, ok := parseItemSpecialEffectRow(strings.TrimSpace(line)); ok {
			table[name] = value
		}
	}

	if len(table) == 0 {
		t.Fatal("the ItemSpecialEffect fixture parsed no rows")
	}

	return table
}

func parseItemSpecialEffectRow(line string) (string, uint32, bool) {
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
		return "", 0, false
	}

	name, expr, ok := strings.Cut(line, "=")
	if !ok {
		return "", 0, false
	}

	name = strings.TrimSpace(name)
	if strings.ContainsAny(name, " \t{}(),;") {
		return "", 0, false
	}

	value, ok := parseItemSpecialEffectValue(expr)

	return name, value, ok
}

func parseItemSpecialEffectValue(expr string) (uint32, bool) {
	expr = strings.ReplaceAll(strings.TrimSpace(expr), " ", "")
	expr = strings.ReplaceAll(strings.TrimSuffix(expr, ","), "U", "")

	if expr == "0" {
		return 0, true
	}

	shiftText, ok := strings.CutPrefix(expr, "1<<")
	if !ok {
		return 0, false
	}

	shift, err := strconv.ParseUint(shiftText, 10, 32)
	if err != nil {
		return 0, false
	}

	return uint32(1) << uint(shift), true
}

func parseSourceConstants(path string) map[string]uint32 {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}

	consts := map[string]uint32{}
	for _, decl := range file.Decls {
		collectConstDecl(consts, decl)
	}

	return consts
}

func collectConstDecl(consts map[string]uint32, decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.CONST {
		return
	}

	for _, spec := range gen.Specs {
		collectConstSpec(consts, spec)
	}
}

func collectConstSpec(consts map[string]uint32, spec ast.Spec) {
	valueSpec, ok := spec.(*ast.ValueSpec)
	if !ok {
		return
	}

	for i, name := range valueSpec.Names {
		if i >= len(valueSpec.Values) {
			continue
		}

		if value, ok := constantBitValue(valueSpec.Values[i]); ok {
			consts[name.Name] = value
		}
	}
}

func constantBitValue(expr ast.Expr) (uint32, bool) {
	switch node := expr.(type) {
	case *ast.BasicLit:
		return basicLitValue(node)
	case *ast.ParenExpr:
		return constantBitValue(node.X)
	case *ast.CallExpr:
		return callConstantValue(node)
	case *ast.BinaryExpr:
		return binaryConstantValue(node)
	default:
		return 0, false
	}
}

func basicLitValue(node *ast.BasicLit) (uint32, bool) {
	if node.Kind != token.INT {
		return 0, false
	}

	value, err := strconv.ParseUint(node.Value, 0, 32)
	if err != nil {
		return 0, false
	}

	return uint32(value), true
}

func callConstantValue(node *ast.CallExpr) (uint32, bool) {
	if len(node.Args) != 1 {
		return 0, false
	}

	return constantBitValue(node.Args[0])
}

func binaryConstantValue(node *ast.BinaryExpr) (uint32, bool) {
	if node.Op != token.SHL {
		return 0, false
	}

	left, ok := constantBitValue(node.X)
	if !ok {
		return 0, false
	}

	right, ok := constantBitValue(node.Y)
	if !ok {
		return 0, false
	}

	return left << right, true
}

func formatItemSpecialEffectBit(value uint32) string {
	if value == 0 {
		return "0"
	}

	if value&(value-1) == 0 {
		return "1<<" + strconv.Itoa(bits.TrailingZeros32(value))
	}

	return fmt.Sprintf("%#x", value)
}
