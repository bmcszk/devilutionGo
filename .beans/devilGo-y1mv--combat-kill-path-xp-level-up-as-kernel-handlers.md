---
# devilGo-y1mv
title: Combat kill path + XP level-up as kernel handlers
status: completed
type: task
priority: normal
created_at: 2026-11-29T16:25:05Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-h2zj
---

# Combat kill path + XP level-up as kernel handlers

## Goal
Slices B+C of the goal3 level-up-chain wave: a PRODUCTION KindMouseAttack handler (today zero exist - grep proof in the triage) feeding the LANDED combat.PlrHitMonstCore 1:1 pipeline; a lethal blow emits KindMonsterDied in the SAME pass; the kill path awards XP in upstream order (SplitMonsterExperience over whoHit -> experience.AddExperience -> NextPlrLevel, monster.cpp:4006 -> player.cpp:2407 -> :2363) with KindExperienceGained + KindLevelUp events carrying the amounts so the trace hash covers them.

## Research
- combat.PlrHitMonstCore (internal/diablo/combat/combat.go:82) is the full 1:1 roll pipeline - its package doc names the missing piece as Entity wiring, which the goal3 wave supplies.
- Roll order: hit roll -> (on hit) damage roll -> critical roll only for a CriticalStrike class; isPossibleToHit false consumes NO roll (player.cpp:534 precedes :542); a miss consumes exactly the hit roll, emits nothing, changes nothing.
- WhoHit tagged on a hit (Monster::tag, monster.cpp:4981-4983); SplitMonsterExperience splits over whoHit.
- NextPlrLevel pins from committed attributes.tsv: level +1, StatPts +5, MaxHP += lvlLife, HitPoints == MaxHP, MaxMana += lvlMana, mana filled; CalcPlrInv deferral recorded.
- THE WORKED ORACLE (hand-derived from committed data): 44 Fallen-One kills take a level-1 warrior to 2024 XP, level 2 (43x46 = 1978 < 2000 <= 44x46 = 2024; Experience.tsv level 1 -> 2000; MT_RFALLSP exp 46 at levelDelta 0). Kill #43 leaves 1978/level 1.
- A golem (player minion) kill awards nothing (monster.cpp:4005).
- Deferred with homes: item-effect flags, loot, death audio/anim, CheckQuestKill wiring, M_FallenFear (nxxo epic owns them).

## Acceptance criteria
- [x] KindMouseAttack has a PRODUCTION handler; the staged test's test-owned attackHandler is deleted or reduced to a thin call of the production registration (no second attack implementation survives).
- [x] Hit/damage come from the landed combat.PlrHitMonstCore fed with Ref derived from entities.Player + the monster row; a scripted stream proves a MISS consumes exactly the hit roll, emits nothing and changes nothing; a hit subtracts exactly the pipeline's word.
- [x] Roll order: hit roll -> (on hit) damage roll -> critical roll only for a CriticalStrike class; isPossibleToHit false consumes NO roll (player.cpp:534 precedes :542).
- [x] A lethal blow emits KindMonsterDied{id, x, y} in the SAME pass; a second attack on the dead id emits nothing and consumes no roll.
- [x] A miss or a non-lethal hit emits no KindMonsterDied (law 2); WhoHit is tagged on a hit (Monster::tag, monster.cpp:4981-4983).
- [x] The kill path awards XP on the kill tick: SplitMonsterExperience over whoHit -> experience.AddExperience -> NextPlrLevel, in that order; KindExperienceGained (and KindLevelUp per level) carry the amounts so the trace hash covers them.
- [x] NextPlrLevel pins for warrior/rogue/sorcerer from the committed attributes.tsv: level +1, StatPts +5, MaxHP += lvlLife, HitPoints == MaxHP, MaxMana += lvlMana, mana filled; CalcPlrInv deferral recorded.
- [x] The worked number: 44 Fallen-One kills take a level-1 warrior to 2024 XP, level 2; kill #43 leaves 1978/level 1. Literal, hand-derived from Experience.tsv and the row.
- [x] A golem (player minion) kill awards nothing (monster.cpp:4005).

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Goal3 combined triage 2026-11-28 (task-g3-triage-brainer): slices B+C as this new child bean under nxxo; blocked-by devilGo-h2zj (the attack handler resolves ids against h2zj's registry). Full spec: .hermes/lane/goal3/triage.md.



## Proof of Work (goal3 wave, parent-verified 2026-11-28)

- Slices B+C landed (f60de62 combat, e49c8ca experience): the PRODUCTION KindMouseAttack handler feeds the landed combat.PlrHitMonstCore with entities-derived Ref; roll order per upstream (isPossibleToHit false consumes NO roll); lethal -> KindMonsterDied SAME pass (TestLethalBlowKillsOnTheSameTick); miss/non-lethal emit nothing; WhoHit tagging; kill-tick XP in upstream order (SplitMonsterExperience -> AddExperience -> NextPlrLevel) with KindExperienceGained/KindLevelUp in the trace hash; NextPlrLevel pins from attributes.tsv (level+1, StatPts+5, MaxHP+=lvlLife, HitPoints==MaxHP); THE WORKED ORACLE as a literal test: 44 Fallen-One kills = 2024 XP = level 2, kill 43 = 1978/level 1; golem kill awards nothing.
- The staged test's test-owned attackHandler reduced to a thin production call (no second implementation survives).
- The wave log's honest self-catch: mutation probe 2 (miss-treated-as-hit) PASSED on first run = regression-blind pin - caught and fixed before GREEN; parent verified the final probe fails under its mutation.
- Review **APPROVE**; N1 recorded (support_test warriorHero cites baseDex 30 - the ROGUE value; the warrior row is 20; nothing asserts it - non-blocking, fold into the next lane's fixture sweep).


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
