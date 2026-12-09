package world

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// StepReach is the furthest tile one grid STEP may act on: the stick-push verb
// walks one tile per decision (WalkInDir, plrctrls.cpp:1725-1747). A mouse click
// is a DESTINATION and is no longer measured by reach — it is judged by whether
// a path reaches it (RuleNoPath), which is the hero-destination-actions slice's
// change; RuleOutOfRange keeps only its tick-rate-unrelated tile rows.
const StepReach = 1

// Gate rules, in decision order: the first failing rule names the rejection.
const (
	RuleAccepted GateRule = ""
	// RuleSameLevel is judged first: a same-level reload is dropped before any
	// tile or cooldown rule sees the command (levelRule).
	RuleSameLevel    GateRule = "same-level"
	RuleBlockedSpawn GateRule = "blocked-spawn"
	// RuleNoHero drops a save in a session that raised no hero: there is
	// nothing to freeze, so the pass could not change anything (heroRule).
	RuleNoHero GateRule = "no-hero"
	// RuleNoPath drops a click no path reaches: the hero cannot stand on or
	// beside anything the search cannot get to, so the pass could change nothing
	// (ADR-018 law 6). It replaces RuleOutOfRange for the click rows, whose reach
	// is the path's own length (MakePlrPath, player.cpp:3114-3130).
	RuleNoPath GateRule = "no-path"
	// RuleOutOfRange keeps the one-step reach a STICK push is held to
	// (StepReach): a push walks exactly one tile (WalkInDir, plrctrls.cpp:1725).
	RuleOutOfRange GateRule = "out-of-range"
	RuleDeadTarget GateRule = "dead-target"
	RuleCooldown   GateRule = "cooldown"
	// RuleTickRateRange drops a tick-rate change outside the upstream-accepted
	// 20..50 ticks/s window (engine.TickRateMin/Max, config.go:10-11; the
	// bounds gamemenu.cpp:276-277 enforces).
	RuleTickRateRange GateRule = "tick-rate-range"
	// RuleNoStep drops a stick decision that names no step: a gentle push only
	// re-faces upstream and this slice carries no facing, so the pass could not
	// change anything (stickRule).
	RuleNoStep GateRule = "no-step"
	// RuleMonsterBudget drops a placement past the level's monster budget
	// (AddMonster's ActiveMonsterCount < MaxMonsters guard, monster.cpp:3783-3790).
	RuleMonsterBudget GateRule = "monster-budget"
	// RuleTileOccupied drops a placement on a tile the level cannot host
	// (CanPlaceMonster, monster.cpp:282-290).
	RuleTileOccupied GateRule = "tile-occupied"
	// RuleAlreadyLoaded drops a hydrate into a session that already booted: a
	// session hydrated from a save cannot be hydrated again, and a session that
	// raised a hero from a class pack is the OTHER boot path — the two are
	// exclusive (ADR-018 law 6; the load is not a re-roll).
	RuleAlreadyLoaded GateRule = "already-loaded"
)

// View is the read-only state the gate and the input mapping consult. The grid
// slice implements it; tests script their own view so each rule is provable
// without a level.
type View interface {
	// Range is the chebyshev distance from the player to tile.
	Range(tile Tile) int
	// TargetAt reports the target on a tile: ok=false means the tile is
	// empty, alive=false means a dead body lies there.
	TargetAt(tile Tile) (alive, ok bool)
}

// LevelView is the read-only level state the descend rule consults: the level
// the session is already on. A nil LevelView makes the gate judge no descend.
type LevelView interface {
	// Level reports the level number and dungeon_type the session is on, and
	// ok=false while the session has not loaded a dungeon at all.
	Level() (level, levelType int, ok bool)
}

// SpawnView is the read-only tile state the create rule consults.
type SpawnView interface {
	// SpawnAllowed reports whether a hero may be raised on tile.
	SpawnAllowed(tile Tile) bool
}

// HeroView is the read-only hero state the save rule consults.
type HeroView interface {
	// HeroRaised reports whether the session has raised a hero yet.
	HeroRaised() bool
}

// HydrateView is the read-only boot state the hydrate rule consults: whether the
// session already came from a save, and whether it raised a hero from a class
// pack — the two boot paths are exclusive.
type HydrateView interface {
	// Hydrated reports whether a decoded save already replaced the session.
	Hydrated() bool
}

// PathView is the read-only path state a click is judged by: whether a walk path
// reaches a tile. It is a consumer-defined seam — the world slice answers it over
// the same FindPath the destination machine runs — so a test can script a refusal
// without a level. A gate with no PathView judges no path.
type PathView interface {
	// PathExists reports whether the hero can walk to tile.
	PathExists(tile Tile) bool
}

// PlacementView is the read-only state the placement rules consult. It is a
// consumer-defined seam: the diablo layer's monster registry fills it, so this
// layer judges a placement without holding the monster table (ADR-008).
type PlacementView interface {
	// MonsterBudget reports how many monsters the level holds and how many it
	// may hold (totalmonsters).
	MonsterBudget() (active, total int)
	// CanPlaceMonster reports whether the tile can host a monster
	// (monster.cpp:282-290).
	CanPlaceMonster(tile Tile) bool
}

// SessionView is the session state the gate judges beyond the player's own
// position: the level it is on, where a hero may be raised, and whether it
// raised one.
type SessionView interface {
	LevelView
	SpawnView
	HeroView
}

// GateRule names why a command was dropped. The empty rule means accepted.
type GateRule string

// Gate drops commands that cannot change anything, before dispatch (ADR-018
// law 6). It decides over one command and the state view alone: it writes no
// game state, reads no clock, and its only memory is the tick it last accepted
// per kind, which the command's own tick advances.
type Gate struct {
	view     View
	level    LevelView
	spawn    SpawnView
	hero     HeroView
	place    PlacementView
	hydrate  HydrateView
	path     PathView
	cooldown uint32
	last     map[kernel.Kind]uint32
}

// NewGate builds the gate over view; cooldown is the minimum number of ticks
// between two accepted commands of the same kind, 0 for none.
func NewGate(view View, cooldown uint32) *Gate {
	return &Gate{view: view, cooldown: cooldown, last: make(map[kernel.Kind]uint32)}
}

// NewSessionGate builds the gate over view and the session state, so a descend
// onto the level the session already holds, a create on a tile no hero may
// stand on and a save of a session with no hero are all dropped before dispatch.
func NewSessionGate(view View, session SessionView, cooldown uint32) *Gate {
	gate := NewGate(view, cooldown)
	gate.level = session
	gate.spawn = session
	gate.hero = session

	return gate
}

// SetHydrateView wires the boot state the second-hydrate rule reads. It is set
// after the gate exists for the same reason SetPlacementView is: the session
// state is built on top of the gate's world slice. A gate with no view judges no
// hydrate.
func (g *Gate) SetHydrateView(view HydrateView) { g.hydrate = view }

// SetPathView wires the path view a click is judged by. It is set after the gate
// exists for the same reason SetPlacementView is: the world slice that answers it
// is built on top of the gate's view.
func (g *Gate) SetPathView(view PathView) { g.path = view }

// SetPlacementView wires the monster placement view. It is set after the gate
// exists because the registry that fills it is built on top of the same world
// slice; a gate with no view judges no placement.
func (g *Gate) SetPlacementView(view PlacementView) { g.place = view }

// Allow implements kernel.Gate: a command with a rejection rule is dropped.
func (g *Gate) Allow(c kernel.Command) bool { return g.Reject(c) == RuleAccepted }

// Reject reports the rule that drops c, or RuleAccepted when the command may be
// dispatched. An accepted command records its tick, so the cooldown rule sees
// every command that passed the gate.
func (g *Gate) Reject(c kernel.Command) GateRule {
	for _, rule := range []func(kernel.Command) GateRule{
		g.levelRule, g.spawnRule, g.heroRule, g.hydrateRule, g.stickRule, g.tileRule, g.placeRule,
		g.tickRateRule,
	} {
		if rejected := rule(c); rejected != RuleAccepted {
			return rejected
		}
	}

	g.last[c.Kind] = c.Tick

	return RuleAccepted
}

// tileRule applies the reach, target and cooldown rules to the commands that
// carry a tile; any other kind passes untouched.
func (g *Gate) tileRule(c kernel.Command) GateRule {
	tile, gameplay := gameplayTile(c)
	if !gameplay {
		return RuleAccepted
	}

	return g.rejection(c, tile)
}

// rejection applies the three rules in order: path, target, cooldown.
func (g *Gate) rejection(c kernel.Command, tile Tile) GateRule {
	if reaches := g.reachRule(c, tile); reaches != RuleAccepted {
		return reaches
	}

	if c.Kind == kernel.KindPlayerAttack {
		if alive, ok := g.view.TargetAt(tile); !ok || !alive {
			return RuleDeadTarget
		}
	}

	return g.cooldownRule(c)
}

// reachRule judges a command's reach: a click is a DESTINATION and passes when a
// walk path reaches its tile (RuleNoPath), a stick push keeps the one-tile reach
// it walks (StepReach, RuleOutOfRange). A gate with no PathView judges no click:
// a gate that owns no path search must not invent one.
func (g *Gate) reachRule(c kernel.Command, tile Tile) GateRule {
	if c.Kind == kernel.KindStickPush {
		if g.view.Range(tile) > StepReach {
			return RuleOutOfRange
		}

		return RuleAccepted
	}

	if g.path == nil || g.path.PathExists(tile) {
		return RuleAccepted
	}

	return RuleNoPath
}

// cooldownRule drops a command that arrives before the previous one of its kind
// has cooled down.
func (g *Gate) cooldownRule(c kernel.Command) GateRule {
	if g.cooldown == 0 {
		return RuleAccepted
	}

	if last, seen := g.last[c.Kind]; seen && c.Tick < last+g.cooldown {
		return RuleCooldown
	}

	return RuleAccepted
}

// levelRule drops a descend onto the level the session already holds: reloading
// the same dungeon tears down and rebuilds every grid for no change (ADR-018
// law 6). A session that has not loaded a dungeon has nothing to reload, so the
// first descend always passes.
func (g *Gate) levelRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindDescend || g.level == nil {
		return RuleAccepted
	}

	level, levelType, loaded := g.level.Level()
	if loaded && level == int(c.A) && levelType == int(c.B) {
		return RuleSameLevel
	}

	return RuleAccepted
}

// spawnRule drops a create the map cannot host: a hero raised inside a wall or
// outside the dungeon cannot stand there, so the pass would change nothing
// (ADR-018 law 6). A gate with no SpawnView judges no create.
func (g *Gate) spawnRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindCreatePack || g.spawn == nil {
		return RuleAccepted
	}

	if g.spawn.SpawnAllowed(Tile{X: int(c.B), Y: int(c.C)}) {
		return RuleAccepted
	}

	return RuleBlockedSpawn
}

// heroRule drops a save a session cannot fill: with no hero raised there is
// nothing to freeze, so the pass would change nothing (ADR-018 law 6). The load
// verb is not judged: a load is how a session with no hero gets one back. A gate
// with no HeroView judges no save.
func (g *Gate) heroRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindSaveSlot || g.hero == nil || g.hero.HeroRaised() {
		return RuleAccepted
	}

	return RuleNoHero
}

// hydrateRule drops a hydrate a session cannot take: a session that already
// hydrated from a save, and a session that raised a hero from a class pack — the
// two boot paths are exclusive, so the second one could only overwrite state
// nobody asked to lose (ADR-018 law 6). A gate with no HydrateView judges no
// hydrate.
func (g *Gate) hydrateRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindHydrateSession || g.hydrate == nil {
		return RuleAccepted
	}

	if g.hydrate.Hydrated() {
		return RuleAlreadyLoaded
	}

	if g.hero != nil && g.hero.HeroRaised() {
		return RuleAlreadyLoaded
	}

	return RuleAccepted
}

// placeRule drops a monster placement the level cannot host: past the monster
// budget or on a tile CanPlaceMonster refuses, the pass could change nothing
// (ADR-018 law 6). A gate with no PlacementView judges no placement.
func (g *Gate) placeRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindPlaceMonster || g.place == nil {
		return RuleAccepted
	}

	if active, total := g.place.MonsterBudget(); active >= total {
		return RuleMonsterBudget
	}

	if !g.place.CanPlaceMonster(Tile{X: int(c.B), Y: int(c.C)}) {
		return RuleTileOccupied
	}

	return RuleAccepted
}

// stickRule drops a stick decision that names no step: upstream walks on a firm
// push alone, and a gentle push's only effect is the facing this slice does not
// carry yet — either way the pass could not change anything (ADR-018 law 6).
func (*Gate) stickRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindStickPush {
		return RuleAccepted
	}

	if _, ok := stickFacing(c); !ok {
		return RuleNoStep
	}

	return RuleAccepted
}

// tickRateRule drops a SetTickRate outside the upstream range: a rate outside
// 20..50 would either freeze the clock or divide by zero in
// gnTickDelay = 1000 / nTickRate (X:gamemenu.cpp:277; ADR-018 law 6).
func (*Gate) tickRateRule(c kernel.Command) GateRule {
	if c.Kind != kernel.KindSetTickRate {
		return RuleAccepted
	}

	rate := int(c.A)
	if rate < engine.TickRateMin || rate > engine.TickRateMax {
		return RuleTickRateRange
	}

	return RuleAccepted
}

// gameplayTile decodes the tile payload of the commands the gate judges; any
// other kind passes untouched. The mouse walk row carries the same x/y words a
// PlayerMove does (command.go:81-83), so the reach and cooldown rules own it the
// same way.
func gameplayTile(c kernel.Command) (Tile, bool) {
	if c.Kind != kernel.KindPlayerMove && c.Kind != kernel.KindMouseWalk && c.Kind != kernel.KindPlayerAttack {
		return Tile{}, false
	}

	return Tile{X: int(c.A), Y: int(c.B)}, true
}
