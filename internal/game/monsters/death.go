package monsters

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// killMonster is MonsterDeath's order (monster.cpp:4003-4040), minus the parts
// that are content's: the death state, the kill count, the stream re-anchor and
// the loot hook, then the content's area reaction.
//
// The order is the parity surface and every step has its upstream line:
//
//	the content's death state (mode/goal)      :4008-4037 (MonsterDeath's tail)
//	MonsterKillCounts[type]++                  :4006
//	hitPoints = 0                              :4007
//	SetRndSeed(monster.rndItemSeed)            :4013  ← THE RESEED LAW
//	SpawnLoot(monster, sendmsg)                :4015
//	CheckQuestKill(monster, sendmsg)           :4036
//	M_FallenFear(monster.position.tile)        :4037
//
// The experience award is the NEXT handler in the same command's chain
// (progression.go); upstream awards it BEFORE the kill count (:4005 vs :4006),
// and neither number feeds the other, so the two stay in their own handlers.
//
// The reseed is the reason a kill is not merely "maybe an item": it re-anchors
// the ONE vanilla LCG every later roll draws from, so the drop roll and the whole
// post-kill AI trajectory are a function of the dying monster's seed. The kernel
// expresses that with Streams.Reseed on the vanilla stream, and because every
// vanilla handler draws from that same stream (ADR-015's amendment) the re-anchor
// reaches the AI, the combat rolls and the next placement alike.
func killMonster(
	reg *Registry, id int, monster *entities.Monster, stream string, damage int64,
) []kernel.Event {
	tile := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}

	monsterDeathState(reg, id, monster)
	reg.countKill(id, int(monster.LevelType))
	reseedForLoot(reg, monster, stream)
	events := lootDeath(reg, id, tile, stream)
	questKill(reg, id)

	if onDeathArea := reg.opts.Content.OnDeathArea; onDeathArea != nil {
		onDeathArea(reg, tile)
	}

	return append(events, kernel.Event{
		Kind: kernel.KindMonsterDied,
		A:    int32(id), B: int32(tile.X), C: int32(tile.Y),
		Stream: stream, Roll: uint32(damage),
	})
}

// reseedForLoot is SetRndSeed(monster.rndItemSeed) (monster.cpp:4013): the
// vanilla stream — the one generator every consumer reads — is re-anchored to the
// seed InitMonster minted for this monster (monster.cpp:227). A registry with no
// stream seam reseeds nothing, which is why the seed is a REQUIRED part of the
// placement rather than a nicety.
func reseedForLoot(reg *Registry, monster *entities.Monster, stream string) {
	if reseed := reg.opts.Reseed; reseed != nil {
		reseed(stream, monster.RndItemSeed)
	}
}

// lootDeath is SpawnLoot (monster.cpp:911-944) through the content's Loot seam:
// it runs AFTER the reseed, on the re-anchored stream, so the drop's rolls are
// a function of the monster's seed. A nil hook drops nothing and announces
// nothing. The events a placement raises are RETURNED to the kill flow, which
// carries them on the same pass: a drop the trace cannot see is a drop a replay
// cannot reproduce (ADR-018 law 5).
func lootDeath(reg *Registry, id int, tile world.Tile, stream string) []kernel.Event {
	if loot := reg.opts.Content.Loot; loot != nil {
		return loot(reg, id, tile, stream)
	}

	return nil
}

// questKill is CheckQuestKill (quests.cpp:229-243): the quest FSM's chance to
// react to the kill. It sits between the loot and the area reaction upstream
// (:4036 before :4037). A nil hook is inert, which is the shareware answer: the
// FSM returns on its first line when gbIsSpawn (quests.cpp:229-230).
func questKill(reg *Registry, id int) {
	if kill := reg.opts.Content.QuestKill; kill != nil {
		kill(reg, id)
	}
}

// monsterDeathState is the state half of a kill: the hit points drop to zero, the
// position resets to where the monster stood, and the content's death hook writes
// whatever state its own monster kinds need (Diablo: the death animation and the
// cleared goal, unless the monster is petrified).
//
// The tile keeps its occupancy so the corpse stays findable.
func monsterDeathState(reg *Registry, id int, monster *entities.Monster) {
	monster.HitPoints = 0

	if onDeath := reg.opts.Content.OnDeath; onDeath != nil {
		onDeath(monster)
	}

	if startDeath := reg.opts.Content.StartDeath; startDeath != nil {
		startDeath(reg, id, monster)
	}

	from := world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y}
	future := world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}
	old := world.Tile{X: monster.Position.Old.X, Y: monster.Position.Old.Y}
	reg.ReleaseMonster(id, from)
	reg.ReleaseMonster(id, future)

	monster.Position.Tile = monster.Position.Old
	monster.Position.Future = monster.Position.Old
	reg.OccupyAt(id, old)
}
