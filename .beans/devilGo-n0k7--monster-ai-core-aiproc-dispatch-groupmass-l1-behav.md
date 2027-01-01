---
# devilGo-n0k7
title: Monster AI core (AiProc dispatch, GroupMass, L1 behaviours) — upstream parity
status: completed
type: task
priority: normal
created_at: 2026-11-30T17:01:00Z
updated_at: 2027-01-01T14:45:31Z
parent: devilGo-nxxo
---

# Monster AI core (AiProc dispatch, GroupMass, the L1 monster behaviours) — upstream parity

## Goal
The last big machinery piece for the timedemo oracle (uc44 box 5): monsters must ACT. Port upstream monster AI as generic mechanism (ADR-022 home: internal/game/monsters) over injected data/policies: the AiProc dispatch (monster.cpp AiProc -> per-mode behaviours), GroupMass group cohesion, mode transitions (stand->attack->hit->dead), and the L1-roster behaviours the WarriorLevel1to2 tape exercises (skeleton, fallen + their group/flee logic, zombie, gargoyle IF present on L1). Diablo supplies the per-monster AI constants as data (the monstdat Ai/AiProc column + ai tables).

## Research
Upstream pin e1ad0c2b6: monster.cpp AiProc + the mode state machine, GroupMass (group.cpp?), M_FallenFear (fallen flee — goal3 deferred it here), M_Talker/M_GoalReduce etc. as needed by L1 kinds only. The goal4 audit ruled the generic home; the y1mv combat handler feeds kills; h2zj's registry holds the monsters. Kernel law: AI runs in the ordered pass, consumes kernel RNG, events out (mode changes in the trace hash).

## Acceptance criteria
- [x] TDD: REDs first for the dispatch + one full behaviour walk (hand-derived from upstream code reading, committed expectations, no C++ probe).
- [x] AiProc dispatch ports the mode machine for the L1 roster; modes are trace-hash-visible events.
- [x] GroupMass + fallen flee (M_FallenFear) as generic policies over injected data; the audit's deferred item closes here.
- [x] Deterministic: same seed + same tape => same AI trajectory (TraceHash twice + fresh kernel).
- [x] L1-kind coverage table: which monstdat Ai kinds the WarriorLevel1to2 tape can meet, each with a behaviour test; non-L1 kinds deferred with named homes.
- [x] Sim purity (no os/clock/rendering); the audit gates (trace hashes + capstone unchanged).

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/ponytail/SKILL.md
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-11-29 after the #97 drill: uc44 box 5 needs AI (no bean existed). ADR-022 home. Blocked-by: nothing (the mechanism it needs is merged).

## Acceptance criteria (goal5 triage 2026-11-29 — replaces prior ACs; VERBATIM)


- [x] TDD first: PoW carries the RED run for every RED listed in slices A-C (compile RED for the new surfaces
      always paired with a behavioural RED).
- [x] **Premise correction recorded in the bean:** "GroupMass" does not exist upstream; the group law is
      `GroupUnity` (monster.cpp:1700) + `FollowTheLeader` (:1678) + `DirOK`'s leash (:4372-4376), each ported
      and each pinned by a test (REDs B3, B6).
- [x] **L1 coverage table asserted from the corpus, not literals:** under spawn (`IsMonsterAvailable(spawn=true,
      row)`) and `currlevel == 1`, the eligible set is exactly {NZOMBIE, RFALLSP, WSKELAX, RFALLSD, NSCAV,
      WSKELSD, FIEND} by id set (roster_test.go); the census TSV from slice 0 names which of them the tape
      KILLED, and every killed behaviour has a strategy test. Gargoyles are confirmed absent (`Retail`, band ≥ 5).
- [x] The type table reads `frames[6]`, `rate[6]`, `animFrameNum`, `selectionRegion`, `minDunLvl`/`maxDunLvl`,
      `availability` BY HEADER NAME; the column-index parse in `monsterspawn/available.go` is retired.
- [x] The per-tick driver runs INSIDE the kernel pass as the `KindProcessMonsters` command: monsters in id
      order, the `[decide → stance → group]` loop re-enters until a mode holds, `processAnimation` runs once per
      monster per tick after the loop (monster.cpp:4329-4339) — pinned by RED B5.
- [x] `UpdateModeStance` ports all 16 arms; the L1-reachable arms (Stand, Move×3, MeleeAttack, HitRecovery,
      Death, SpecialStand, Delay) are tested; the ranged/charge/fade arms are present with a cite and a test
      proving they are unreachable for the L1 four.
- [x] `WalkInDirection`/`MonsterWalk` flip the occupancy cell negative in flight and positive on arrival, move
      `tile` by `(var1,var2)` on the last animation frame and emit `KindMonsterMoved{A:id, B/C packed}`; the
      animation is driven through the committed `engine/animation.Info` with the row's `frames`/`rate` (RED B2).
- [x] `RandomWalk` consumes EXACTLY two `FlipCoin()` rolls in a fixed order and `DirOK` consumes none (RED B1);
      every `GenerateRnd` in the four behaviours is drawn in the upstream order (REDs C1-C4 each name the roll
      count).
- [x] `UpdateEnemy` prefers the same transparency region over a nearer target in another region (RED B4); the
      region comes from an injected `RegionAt` the Diablo composition root fills from `levels.Dungeon.Trans` — the
      `TransAt → 0` stubs (place.go:58, monsteroccupancy.go:71-73) are deleted.
- [x] `M_FallenFear` runs inside the death flow after the kill count: every live Fallen in the 9×9 rectangle
      around the death tile gets `goal Retreat`, `goalVar1 = max(8-level, 2)`, `goalVar2 = direction` (RED C3);
      the goal3 deferral of `M_FallenFear` is closed in the diablo/monsters doc.go ledger.
- [x] `FallenAi`'s rally (RED C4), `ScavengerAi`'s heal/eat (RED C5), `SkeletonAi`'s roll order and `AiDelay`
      lengths (RED C1), `ZombieAi`'s visibility gate (RED C2) are each a scripted-tape test with hand-derived
      literals.
- [x] A monster in MeleeAttack damages the HERO with the upstream roll (`hper + 2Δlevel + 30 - ac`, min 15;
      `rnd((max-min)<<6+1) + (min<<6)`; floor 1) and emits `KindMonsterAttacked{A:id, B:dam}`; the hero's
      `HitPoints` drop (RED C6). `IsHardHit`'s `(dam>>6) >= level+3` drives the hero→monster HitRecovery
      transition on a non-lethal player hit (the existing attack handler now calls `StartMonsterGotHit` on a hard
      hit — the goal3 "M_StartHit animation is deferred" note is retired for the mode word).
- [x] Deterministic: same seed + same place commands + N ticks of `KindProcessMonsters` ⇒ same `TraceHash`,
      twice and on a fresh kernel; a mutation probe removing the `KindMonsterMoved` emission changes the hash.
- [x] Behaviour-neutrality of the landed oracles: `TestPlacePackTraceHashIsDeterministic`, `TestFortyFourFallen
      OnesDing`, `TestLevelUpChain*` pass with NO literal edits (they do not register the AI step).
- [x] Sim-pure (no os/clock/render under `internal/game` or `internal/diablo`; gate output in PoW); import law
      `game ↛ diablo` holds (`go list` guard empty).
- [x] Deviations recorded in the bean + package docs, each with its home: `IsTileVisible` reports every tile lit
      until the vision wiring lands (C4); the hero's block/hit animation states ride C2; RNG is the kernel
      stream, not the global LCG (C3); `BatAi` and the ranged stances are deferred; slot reuse stays append-only
      (the registry's existing deviation, now observable and still recorded).
- [ ] **STAYS OPEN after this wave (named):** `BatAi`; `AiPlanPath`/`SEARCH`; unique placement; the C1-C4
      blockers above.


## Triage
PROMOTE-BOTH by the goal5 combined triage (task-g5-triage-brainer, 2026-11-29): one wave feat/monster-ai-and-cursor with devilGo-mhw0; premise corrections recorded above; full spec .hermes/lane/goal5/triage.md.



## Proof of Work (goal5 wave, parent-verified 2026-11-29)

- Slices A-C landed (2c38780 data by header name + Spawn AnimInfo binding; de33e14 the generic AI kernel: KindProcessMonsters ordered driver, UpdateModeStance 16 arms, Walk occupancy flip + KindMonsterMoved, RandomWalk two FlipCoin in upstream order, DirOK leash, UpdateEnemy same-region-over-nearer with injected RegionAt and the TransAt->0 stubs DELETED, GroupUnity + FollowTheLeader — the audit's no-GroupMass correction recorded in the bean; eeb3411 the four L1 behaviours + M_FallenFear (9x9, goal Retreat, the goal3 deferral closed) + monster melee damage with the upstream roll + IsHardHit -> StartMonsterGotHit).
- THE CENSUS (slice 0, committed): the reference save decoded through the project's own reader -> demo_0.reference_census.tsv; the eligible L1 set asserted FROM THE CORPUS (six ids; gargoyles absent); the tape kills MT_GZOMBIE — a level-2 row the roster assumption missed, recorded.
- THE REVIEW CAUGHT REAL DEFECTS: round 1 REQUEST-CHANGES — production Rnd was NIL (Register dropped the streams), Content.OnHit + OnDeathArea unwired, a duplicate verb decision core, the walk lane test refusing wrong cells, three false doc claims; round 2 (fix commits 60eaa8a..f8fcfd6) fixed all eight defect groups with RED-when-reverted proofs; re-review **APPROVE** ("the RED outputs are logically forced by the code each revert would restore — I traced each one").
- Determinism: same seed => same TraceHash twice + fresh kernel; the KindMonsterMoved-removal mutation CHANGES the hash. Goal3 oracles untouched (44-kills literals, trace hash, capstone).
- Stays open: BatAi, AiPlanPath/SEARCH, unique placement.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
