---
# devilGo-h2zj
title: Monster pack placement — sim wiring (PlaceMonster verb, dMonster occupancy, unique placement)
status: in-progress
type: task
priority: normal
created_at: 2026-11-28T14:32:05Z
updated_at: 2026-11-29T17:54:12Z
parent: devilGo-97mn
---

# Monster pack placement — sim wiring (PlaceMonster verb, dMonster occupancy)

## Goal
Wire the EXISTING pieces into a live monster layer: entities.Monster is the live type (no second struct); a Registry in internal/diablo/monsters holds the active list (MaxMonsters=200, monster.h:38) with AddMonster's budget refusal pinned (monster.cpp:3783-3790); InitMonster ports monster.cpp:195-278 stat fields; KindPlaceMonster is a kernel command settled in the ordered pass (KindMonsterPlaced event); packs spawn from the landed pure monsterspawn.PlaceGroup. Claimed anchor of the goal3 wave (triage: .hermes/lane/goal3/triage.md).

## Research
- CORRECTION (goal3 triage): the Monster-entity bean is COMPLETED - entities.Monster landed at internal/diablo/entities/monster.go, Player at player.go; this bean WIRES existing structs (entity structs + containers + animation system, archived completed).
- Layer decision (binding): monster occupancy in internal/game/world (generic tiles, NO entities import per ADR-008); registry + verbs + combat + XP handlers in NEW internal/diablo/monsters (diablo layer owns entities/combat/experience, may import game/kernel + game/world).
- InitMonster: single-player maxHitPoints = max(maxhp/2, 1) halving (:210-211) pinned with hand-derived literals; HP roll count exactly ONE rnd(hpMax-hpMin+1); stats read from committed monstdat BY HEADER NAME (Fallen One MT_RFALLSP = level 1, exp 46, hp 1..4, AC 0, class Animal).
- posOkPlayer gains the live-monster branch (player.cpp:3089-3109); the hardcoded-false stub at state.go:100 goes away; State.TargetAt reports (true,true) alive, (false,true) dead, (false,false) empty.
- Same seed + same place commands => same TraceHash, twice and on a fresh kernel. Sim-pure (no os/clock/rendering under internal/game or internal/diablo).
- STAYS OPEN after this wave: unique-monster placement (PlaceUniqueMonst(s), quest state); deferred InitMonster draws + Normal-only difficulty recorded as deviations with homes.

## Acceptance criteria
- [ ] TDD first: PoW carries the RED run for each of RED-1..5 in slice A (compile RED for new surfaces accepted ONLY alongside the listed behavioural REDs).
- [ ] entities.Monster is the live monster type; the Registry holds the active list with MaxMonsters = 200 (monster.h:38) and AddMonster's budget refusal (monster.cpp:3783-3790) pinned by a test.
- [ ] InitMonster ports monster.cpp:195-278 for the stat fields; the single-player maxHitPoints = max(maxhp/2, 1) halving (:210-211) pinned by a table test with hand-derived literals; the HP roll count is exactly ONE rnd(hpMax-hpMin+1).
- [ ] Monster stats come from the committed monstdat row, read BY HEADER NAME; Fallen One (MT_RFALLSP) resolves to level 1, exp 46, hp 1..4, AC 0, class Animal.
- [ ] world.Grid.DMonster exists; a placed monster occupies its tiles and State.TargetAt reports (alive=true, ok=true) for it, (false, true) once dead, (false, false) on an empty tile (the hardcoded-false stub at state.go:100 is gone).
- [ ] KindPlaceMonster is a kernel command settled in the ordered pass with a gate rule for the monster budget and for an occupied tile; a dropped place emits no event (law 6).
- [ ] Packs spawn from the landed pure monsterspawn.PlaceGroup through KindPlaceMonster commands: a test places a pack on the committed L1 layout and asserts one KindMonsterPlaced per returned tile, in placement order, in one pass.
- [ ] posOkPlayer gains the live-monster branch (player.cpp:3089-3109); D1's monster half is marked retired in the milestone body.
- [ ] Same seed + same place commands => same TraceHash, twice and on a fresh kernel.
- [ ] Sim-pure: no os, no clock, no rendering import under internal/game or internal/diablo (gate output in PoW).
- [ ] 1:1 fidelity: the package doc records the deferred InitMonster draws and Normal-only difficulty as deviations with their homes.
- [ ] STAYS OPEN after this wave: unique-monster placement (PlaceUniqueMonst(s)), gated on quest state.

## Libraries
stdlib only (entities/combat/experience are internal).

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Goal3 combined triage 2026-11-28 (task-g3-triage-brainer): PROMOTE-COMBINED - the level-up chain wave; this bean = slice A. Findings appended; the full wave spec is .hermes/lane/goal3/triage.md.


Claimed 2026-11-28: in-progress as the goal3 level-up-chain wave anchor (triage task-g3-triage-brainer).



## Findings 2026-11-29 (goal4 audit)
The dMonster field name in this bean's title and AC 5 is ruled a Diablo-vocabulary leak in the GENERIC layer (goal4 audit L1): W1 (ARPG seam W1 bean) renames it Occupancy.Monster - the AC's BEHAVIOUR stands, only the identifier changes. The registry home is ruled GENERIC (internal/game/monsters, W2); unique placement (the open half) is blocked-by W2/W3 so it lands in the generic home, not diablo/monsters. ADR-022 rules the seam: mechanism generic in game, content + overrides in diablo.
