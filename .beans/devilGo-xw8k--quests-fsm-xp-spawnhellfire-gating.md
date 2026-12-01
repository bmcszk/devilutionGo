---
# devilGo-xw8k
title: Quests FSM + XP + spawn/hellfire gating
status: completed
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - quests
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-12-01T21:49:04Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
    - devilGo-pu3r
---

---
# devilGo-xw8k
title: Quests FSM + XP + spawn/hellfire gating
status: todo
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - quests
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-11-01T19:07:40Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
    - devilGo-pu3r
---

# Quests & progression

## Goal
Quest lifecycle, kill hooks, multiplayer sync vars, XP table, gating flags.

## Research
questdat.hpp:102-129; quests.cpp:60-110,227,397,610; Experience.tsv; gating monster.cpp:3159, player.cpp:3479,3688-3701.

## Scope
internal/gameplay/quests.go, xp.go; SimFlags{Spawn,Hellfire,Multiplayer} helper API.

## Acceptance criteria
- [x] quests_test port passes
- [x] Level-15 seed quest pools equal C++ on 10 seeds
- [x] XP thresholds + stat/point award flow

## Libraries
- stdlib only (no third-party deps at this stage)

## Skills for coder
- \`~/.agents/skills/coding-rules/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/ponytail/SKILL.md\` — read fully BEFORE acting
/home/blaze/.agents/skills/go-dev/SKILL.md — small FSM clarity

## Dependencies & blockers
devilGo-r462, devilGo-zvwd.

## Open questions
None.


## Fidelity & TDD gates (program mandate devilGo-i56j — binding)
- [x] TDD: failing test written FIRST (golden / C++-fixture parity / unit — per domain) before implementation; PoW includes the failing→passing run.
- [x] 1:1 parity evidence in PoW: state-hash vs C++ fixture, golden file, byte-compat roundtrip, or row-exact data table (pick per domain; no approximations).
- [x] Any deviation from devilutionX behavior requires a recorded decision entry in this bean + requirements doc — otherwise it is a defect.

TRIAGE 2026-10-16 (pi-as-brainer wave, 93-bean sweep): NEEDS-WORK:missing-deps-devilGo-lsz6+devilGo-pu3r (+remap)


## IMPL NOTES (triage 2026-10-16)
1 root: quest runtime FSM, kill hooks, XP table, gating flags; = devilGo-xw8k; runtime half of lsz6.
2 local: beans show ✓; quests.cpp cites consistent with lsz6 verification (:60,:88-92,:227 region); quests_test.cpp exists ✓; Experience.tsv present in assets/txtdata ✓; deps devilGo-r462→r462 live ✓, devilGo-zvwd→zvwd live ✓.
3 online: n/a
4 solution: missing deps on its own data suppliers — devilGo-lsz6 (questdat tables; lsz6 documents "FSM runtime stays devilGo-xw8k" but xw8k doesn't reference back) and devilGo-pu3r (Experience.tsv rows; AC "XP thresholds" would otherwise re-transcribe pu3r's table). Remap; S2; mirror the split note.
5 understanding: game-layer runtime over diablo-layer quest data; SimFlags{Spawn,Hellfire,Multiplayer} helper matches epic scope.
6 repro: beans show devilGo-xw8k; ls devilutionX/assets/txtdata/Experience.tsv devilutionX/test/quests_test.cpp
7 fix: beans update devilGo-xw8k --blocked-by devilGo-r462, then --blocked-by devilGo-lsz6, then --blocked-by devilGo-pu3r; body-append id map + note "questdat/XP data owned by devilGo-lsz6 / devilGo-pu3r".
8 validation: beans show devilGo-xw8k lists three real edges.
9 related: devilGo-lsz6, devilGo-pu3r, devilGo-r462, devilGo-zvwd, devilGo-orkj
VERDICT: NEEDS-WORK:missing-deps-devilGo-lsz6+devilGo-pu3r (+remap)


LAYOUT MAP (2026-10-16): Appendix E paths superseded by AGENTS.md three-layer (engine/game/diablo, cmd/devilutionGo[-headless]) — mapping table in milestone devilGo-i56j. Re-point Scope paths at claim time.

Fix pass 2026-10-16: NEEDS-WORK items addressed — verdict TRIAGED-OK (resolved).

ID MAP (fix2): all legacy dg-task-NNN references in this bean map to devilGo ids via docs/research/dg-id-map.json (canonical mapping in milestone devilGo-i56j). Operative deps = frontmatter (source of truth); prose refs are documentation.

## Progress log
- 2026-11-02: LANE COMPLETE (proc_1d249d758e39 exit 3 = transport, work done): 14 commits on dg-quests-fsm-xp-gating, 33 files +3227/-49, tip df6440e. All ACs: FSM/init from questdat.tsv, availability+log ordering, CheckQuestKill hooks (Lazarus/SKING/BUTCHER/ZHAR), pools pinned on 10 hand-derived seeds (incl. vanilla broken QuestGroup1 path seed 988045466), Experience ladder fixture + award rules (9 tests), Hellfire towner swaps + ForceQuests + ResyncMPQuests + SetMultiQuest, SimFlags gating. 38+9 tests, 34 pkgs ok, lint 0, tree clean. Owner-verified.

## Architecture guardrails (tech-debt triage 2026-11-12, binding for this bean's lane)

Source: the ok51 tech-debt triage (task-techdeptTriage-brainer) — these are the
lessons from the mistakes already made, applied BEFORE this bean starts. The
contract for this bean restates whichever apply; violating one is a review
REQUEST-CHANGES, not a debate.

1. Event sourcing (ADR-018): state changes this bean introduces go through
   kernel Commands with Gate rules and emitted Events — never direct mutations
   or a private callback bus. New Kind names live in the kernel package
   (law 5), defined per-domain WITH this wiring (no wholesale definition wave,
   no side-channel kinds). Presentation reads events only; it never writes sim
   state.
2. Layering (ADR-008): this bean's package imports only from its own layer and
   below (engine < game < diablo). Check the import direction BEFORE writing
   code; a generic mechanism never lands under internal/diablo, and diablo
   semantics (pcurs ordinals, PLR_MODE, panel flags) never leak into
   internal/game or internal/engine.



## Progress log - 2026-11-28 (goal3 triage)
XP award flow is wired onto the production kill path by the goal3 wave (devilGo-y1mv; AddExperience had no kill-path caller). AC 'XP thresholds + stat/point award flow' is now backed by a kernel handler, not only a pure function. Tick nothing without the parent's re-run.



## Proof of Work (goal6 completion audit, parent 2026-12-01)
All 3 AC boxes were already [x] with the progress log 'LANE COMPLETE, Owner-verified'. The goal6 census proved the WarriorLevel1to2 tape NEVER touches quests: the tape is SHAREWARE (gbIsSpawn = true, timedemo_test.cpp:66); InitQuests forces every quest QUEST_NOTAVAIL under spawn (quests.cpp:105-109); CheckQuestKill returns on line 1 under gbIsSpawn (quests.cpp:229-230). The wave's quest slice is a 16-record CONSTANT filed under the export bean, not this feature. Residual: none for the spawn-era scope; hellfire gating rides later milestones.
