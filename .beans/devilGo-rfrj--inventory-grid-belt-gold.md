---
# devilGo-rfrj
title: Inventory grid + belt + gold
status: todo
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - inv
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-12-01T21:49:04Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
---

---
# devilGo-rfrj
title: Inventory grid + belt + gold
status: todo
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - inv
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-10-21T11:07:45Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
---

# Inventory

## Goal
40-cell grid packing, 8-slot belt, gold stacks, cursor hold item.

## Research
player.h:38-39,218-227; inv.cpp placement rules; tests inv_test.cpp, inventory_ui_test.cpp.

## Scope
internal/gameplay/inventory.go: place/remove/auto-arrange, belt transfer, 2x3 item shapes, gold max.

## Acceptance criteria
- [ ] inv_test cases pass
- [ ] Belt hotkeys consume potions/scrolls correctly

## Libraries
- stdlib only (no third-party deps at this stage)

## Skills for coder
- \`~/.agents/skills/coding-rules/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/ponytail/SKILL.md\` — read fully BEFORE acting
/home/blaze/.agents/skills/go-dev/SKILL.md — small array logic

## Dependencies & blockers
devilGo-r462.

## Open questions
None.


## Fidelity & TDD gates (program mandate devilGo-i56j — binding)
- [ ] TDD: failing test written FIRST (golden / C++-fixture parity / unit — per domain) before implementation; PoW includes the failing→passing run.
- [ ] 1:1 parity evidence in PoW: state-hash vs C++ fixture, golden file, byte-compat roundtrip, or row-exact data table (pick per domain; no approximations).
- [ ] Any deviation from devilutionX behavior requires a recorded decision entry in this bean + requirements doc — otherwise it is a defect.

TRIAGE 2026-10-16 (pi-as-brainer wave, 93-bean sweep): NEEDS-WORK:remap-deps (S1/S2 only)


## IMPL NOTES (triage 2026-10-16)
1 root: 40-cell grid packing, 8-slot belt, gold stacks, cursor hold; = devilGo-rfrj.
2 local: beans show ✓; player.h:38-39 EXACT lines = `InventoryGridCells = 40` / `MaxBeltItems = 8` ✓; inv.cpp exists ✓; test/inv_test.cpp + test/inventory_ui_test.cpp exist ✓ (both found by find).
3 online: n/a
4 solution: remap deps (devilGo-r462→devilGo-r462); S2 pkg root (AGENTS.md names internal/game/inventory explicitly); AC could enumerate which inv_test cases, but "inv_test cases pass" is testable as-is.
5 understanding: game-layer inventory logic consumed by itemgen/stores/persistence; UI part goes to panels epic (devilGo-mlv2).
6 repro: beans show devilGo-rfrj; sed -n '38,39p' devilutionX/Source/player.h; ls devilutionX/test/inv_test.cpp devilutionX/test/inventory_ui_test.cpp
7 fix: beans update devilGo-rfrj --blocked-by devilGo-r462; body-append id map.
8 validation: beans show lists blocked_by devilGo-r462.
9 related: devilGo-r462, devilGo-onlm, devilGo-0qnd, devilGo-mlv2
VERDICT: NEEDS-WORK:remap-deps (S1/S2 only)


LAYOUT MAP (2026-10-16): Appendix E paths superseded by AGENTS.md three-layer (engine/game/diablo, cmd/devilutionGo[-headless]) — mapping table in milestone devilGo-i56j. Re-point Scope paths at claim time.

Fix pass 2026-10-16: NEEDS-WORK items addressed — verdict TRIAGED-OK (resolved).

## Architecture guardrails (tech-debt triage 2026-11-12, binding for this bean's lane)

Source: the ok51 tech-debt triage (task-techdeptTriage-brainer) — these are the
lessons from the mistakes already made, applied BEFORE this bean starts. The
contract for this bean restates whichever apply; violating one is a review
REQUEST-CHANGES, not a debate.

1. Fidelity mandate (ADR-002): 1:1 behavior against the pinned upstream anchor
   ca91d778f (NOT upstream HEAD — the checkout sits on a fork feature branch;
   line numbers there have drifted; see the TD-7 triage). Cite file:line at
   the pin. Deviations get recorded entries, never silent adjustments.
2. Event sourcing (ADR-018) applies wherever the content touches sim state:
   commands in, events out, gate at the edge.



## Findings 2026-12-01 (goal6 triage)
heroitems is NOT a compare target (pfile.cpp:473-484; comparedEntries drops it). The inventory reaches the comparison ONLY through SavePlayer's item block. The goal6 wave lands only the hero-block item IMAGE (InvBody/InvList/InvGrid/SpdList/HoldItem/_pGold via CreatePlrItems as data — replacing cmd's hand literal boot_pack.go); grid packing, belt hotkeys, gold stacks, cursor hold stay deferred with this bean as the named home. Estimate: 3h human dev. Skills: + port-parity-testing.
