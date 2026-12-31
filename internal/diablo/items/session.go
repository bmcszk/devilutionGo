// The live loot session: the generic floor registry plus this game's drop
// decision, assembled once and driven by the monster mechanism's death flow.
//
// It is the one place the kill path, the floor registry and the exporter meet,
// so the composition root wires THIS and the parity pin drives the same value —
// a drop the lane can place is a drop the pin can export.

package items

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// SessionConfig is the live loot session's inputs: the floor it writes, the
// stream it draws from, the corpus it rolls against and the game state the
// decision reads.
type SessionConfig struct {
	// Floor is the session's floor-item registry (internal/game/items).
	Floor *gameitems.Registry
	// Streams is the kernel's RNG bookkeeping: the vanilla stream the death flow
	// re-anchors and the drop draws from (kernel.Streams.Reseed/Draw).
	Streams *kernel.Streams
	// Corpus is the committed item/monster data.
	Corpus Corpus
	// Env is the game mode the treasure decode branches on.
	Env DropEnv
	// Level is ItemsGetCurrlevel(): the level the session is on, read at each
	// kill because a session descends (items.cpp:2371-2387).
	Level func() int
	// Hero is the stat slice the mana/life powers scale.
	Hero itemgen.HeroStats
	// UidOffset is the CF_UIDOFFSET stamp a forced unique needs.
	UidOffset int
}

// Session is the live floor-item half of the game: the registry the death flow
// writes and the exporter reads, plus the decision and its unique bookkeeping.
type Session struct {
	cfg     SessionConfig
	dropped map[int]bool
	// err is the first drop the decision could not complete, kept so a caller
	// can report it: the death hook cannot return an error (kernel.Handler), so
	// the failure is recorded here instead of vanishing.
	err error
}

// NewSession builds the live loot session: an empty unique-flag set over the
// injected config. A config with no Floor writes nothing; one with no Streams
// draws nothing (kernel.StreamRnd/StreamNext answer zero for an unknown stream).
//
// The drop's own seed bookkeeping is upstream's: SpawnItem mints the item's seed
// with AdvanceRndSeed off the RE-ANCHORED generator and SetupAllItems re-seeds it
// (items.cpp:3473, :3272), which this session models through the one stream.
func NewSession(cfg SessionConfig) *Session {
	return &Session{cfg: cfg, dropped: make(map[int]bool)}
}

// Floor is the registry the lane's exporter reads.
func (s *Session) Floor() *gameitems.Registry { return s.cfg.Floor }

// Err reports the first drop decision that failed, nil while every kill's drop
// completed. A failed decision places nothing (ADR-018 law 2).
func (s *Session) Err() error { return s.err }

// Uniques is the unique-item flag set UniqueItemFlags carries
// (loadsave.cpp:2868-2870): one entry per unique id a kill has dropped.
func (s *Session) Uniques() map[int]bool {
	flags := make(map[int]bool, len(s.dropped))
	for id, set := range s.dropped {
		if set {
			flags[id] = true
		}
	}

	return flags
}

// Reseed re-anchors the vanilla stream — monsters.Options.Reseed
// (SetRndSeed(monster.rndItemSeed), monster.cpp:4013). Every vanilla handler draws
// from that one generator, so the re-anchor reaches the drop and every later roll;
// a name the book does not serve re-anchors nothing.
func (s *Session) Reseed(stream string, seed uint32) {
	if s.cfg.Streams == nil {
		return
	}

	s.cfg.Streams.Reseed(stream, seed)
}

// Loot resolves one kill's drop in upstream draw order.
func (s *Session) Loot(
	reg *monsters.Registry, id int, tile world.Tile, stream string,
) []kernel.Event {
	monster, ok := reg.At(id)
	if !ok || s.cfg.Floor == nil {
		return nil
	}
	entry, ok := s.monsterEntry(reg, id)
	if !ok {
		return nil
	}

	next := kernel.StreamNext(s.cfg.Streams, stream)
	rnd := kernel.StreamRnd(s.cfg.Streams, stream)
	plan, ok := s.planDrop(entry, next, rnd)
	if !ok {
		return nil
	}
	index, placed, ok := s.placeDrop(tile, rnd)
	if !ok {
		return nil
	}
	seed := uint32(next.AdvanceRndSeed())
	s.Reseed(stream, seed)
	item, itemPlan, ok := s.buildDrop(entry, plan, seed, rnd, next)
	if !ok {
		s.cfg.Floor.Delete(index)

		return nil
	}
	s.recordUnique(itemPlan)
	s.cfg.Floor.Put(index, item, placed)

	return []kernel.Event{gameitems.DropEvent(index, placed, monster.RndItemSeed)}
}

// planDrop runs SpawnItem's decision rolls on the re-anchored stream.
func (s *Session) planDrop(entry Monster, next kernel.Next, rnd kernel.Rnd) (itemgen.DropPlan, bool) {
	plan, err := itemgen.PlanDrop(s.cfg.Corpus.Pool.Items, monsterDrop(entry), s.dropper(0, next).dropEnv(),
		itemgen.BrainQuest{}, func(bound int32) int32 { return int32(rnd(int(bound))) })
	if err != nil {
		s.fail(0, entry, err)
		return itemgen.DropPlan{}, false
	}
	if plan.ItemIndex == itemgen.ItemNone && plan.UniqueIndex == itemgen.UniqueNone {
		return itemgen.DropPlan{}, false
	}
	return plan, true
}

// placeDrop allocates the floor slot and draws the placement tile.
func (s *Session) placeDrop(tile world.Tile, rnd kernel.Rnd) (int, world.Tile, bool) {
	if s.cfg.Floor.Full() {
		return 0, world.Tile{}, false
	}
	index, ok := s.cfg.Floor.Allocate()
	if !ok {
		return 0, world.Tile{}, false
	}
	placed, ok := gameitems.Place(s.cfg.Floor, rnd, index, tile)
	if !ok {
		s.cfg.Floor.Delete(index)
		return 0, world.Tile{}, false
	}
	return index, placed, true
}

// buildDrop runs the item setup on the item-seed stream and projects the entity.
func (s *Session) buildDrop(
	entry Monster, plan itemgen.DropPlan, seed uint32, rnd kernel.Rnd, next kernel.Next,
) (entities.Item, itemgen.MonsterItem, bool) {
	dropper := s.dropper(seed, next)
	rnd32 := func(bound int32) int32 { return int32(rnd(int(bound))) }
	itemPlan, err := itemgen.SpawnPlannedItem(dropper.deps(rnd32, seed), plan, seed)
	if err != nil {
		s.fail(0, entry, err)
		return entities.Item{}, itemgen.MonsterItem{}, false
	}
	item, err := dropper.Project(itemPlan, entry, seed)
	if err != nil {
		s.fail(0, entry, err)
		return entities.Item{}, itemgen.MonsterItem{}, false
	}
	if !itemPlan.Dropped {
		return entities.Item{}, itemgen.MonsterItem{}, false
	}
	return item, itemPlan, true
}

// monsterEntry resolves the dying monster's monstdat slice through its type row:
// the type id the pack placed it from keys the corpus.
func (s *Session) monsterEntry(reg *monsters.Registry, id int) (Monster, bool) {
	spec, ok := reg.Type(id)
	if !ok {
		return Monster{}, false
	}

	entry, known := s.cfg.Corpus.Monsters[spec.ID]
	if !known {
		return Monster{}, false
	}

	return entry, true
}

// dropper is the content decision configured for one kill: the corpus, the mode,
// the live level and the RNG adapters the generator needs. The seed is drawn
// once by the caller, so the item's image and the record agree on it.
func (s *Session) dropper(seed uint32, next kernel.Next) Dropper {
	return Dropper{
		Pool: s.cfg.Corpus.Pool, Env: s.cfg.Env, Level: s.level(), Hero: s.cfg.Hero,
		Build: func(plan itemgen.MonsterItem, _ Monster, itemSeed uint32) (entities.Item, error) {
			return Build(s.cfg.Corpus.Pool.Items, plan, itemSeed)
		},
		NextSeed:  func() uint32 { return seed },
		Discard:   func(count int) { discard(next, count) },
		Dropped:   s.dropped,
		UidOffset: s.cfg.UidOffset,
	}
}

// level is ItemsGetCurrlevel(): the live level, zero when the config names none
// or the session has loaded no dungeon (town).
func (s *Session) level() int {
	if s.cfg.Level == nil {
		return 0
	}

	return s.cfg.Level()
}

// recordUnique marks the unique a decision dropped, so the next kill cannot roll
// it again (UniqueItemFlags, items.cpp:3328-3336).
func (s *Session) recordUnique(plan itemgen.MonsterItem) {
	if plan.Unique.Skipped || plan.Unique.UID == itemgen.UniqueNone {
		return
	}

	s.dropped[plan.Unique.UID] = true
}

// fail records the first drop that did not complete.
func (s *Session) fail(id int, entry Monster, err error) {
	if s.err == nil {
		s.err = fmt.Errorf("items: drop for monster %d (treasure %#x): %w", id, entry.Treasure, err)
	}
}

// discard is DiscardRandomValues: n raw words off the same stream
// (engine/random.cpp:110-118), which the generator spends to keep a walk's draw
// count true without keeping its values.
func discard(next kernel.Next, count int) {
	for range count {
		next()
	}
}
