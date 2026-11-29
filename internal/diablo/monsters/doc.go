// Package monsters wires the live monster layer onto the deterministic kernel:
// the type table read from the committed monstdat corpus, InitMonster's stat
// port, the registry of active monsters, the placement verb, the production
// attack handler and the experience/level-up chain.
//
// Layer placement: this package is the diablo layer's home for monster state
// (ADR-008), because it owns entities.Monster and may import internal/game's
// kernel and world. The grid occupancy it writes stays in internal/game/world,
// and the world learns monster liveness through the injected MonsterView seam.
//
// Recorded deviations from monster.cpp, each with its home:
//
//   - InitMonster's animation draws: upstream rolls
//     animInfo.tickCounterOfCurrentFrame = GenerateRnd(ticksPerFrame - 1) and
//     animInfo.currentFrame = GenerateRnd(numberOfFrames - 1) before the hit
//     point roll (monster.cpp:203-204), and advances the global seed twice for
//     the item-drop and AI seeds (monster.cpp:230-231 AdvanceRndSeed). This port
//     draws the hit-point roll first and leaves both animation fields and the two
//     seeds zero, because the animation tables and the shared global seed are not
//     wired. Home: the animation wave and the item-drop wave. None of the four
//     draws changes hit points, death or the experience award.
//   - Difficulty scaling: only Normal is ported (monster.cpp:257-278 scales hit
//     points and damage for Nightmare and Hell). Home: the difficulty bean; the
//     demo tape and this wave's oracle both run Normal.
//   - Ability flags and resistances from the monstdat row stay zero on the
//     monster: the columns carry enum-name lists (SEARCH, CAN_OPEN_DOOR,
//     IMMUNE_MAGIC, …) whose bit layout lands with the AI and spell waves.
//   - Pack leaders (PlaceGroup's `leader` argument): the scatter's leader-minion
//     transform (doubled hit points, inherited intelligence, leash bookkeeping)
//     needs a placed leader monster, which lands with unique/pack-leader
//     placement. PlacePack places unled groups, which is every group this wave's
//     oracle spawns.
//   - Unique-monster placement (PlaceUniqueMonst/PlaceUniqueMonsters) stays open
//     on the placement bean: it is gated on quest and level-type state.
package monsters
