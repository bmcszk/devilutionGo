---
# devilGo-vzx1
title: PackEnv's read-side item remap is a scan inversion, not upstream's From* chain
status: todo
type: bug
priority: normal
created_at: 2026-12-11T14:54:19Z
updated_at: 2027-01-01T12:52:43Z
parent: devilGo-6xu2
---

# devilGo-or7p
title: PackEnv's read-side item remap is a scan inversion, not upstream's From* chain
status: todo
type: bug
priority: normal
tags:
    - parity
    - persist
created_at: 2026-12-11T14:30:00Z
parent: devilGo-6xu2
blocked_by: []
---

# PackEnv's read-side remap

## Goal
UnpackItem via PackEnv must use upstream's verbatim RemapItemIdxFromSpawn ->
RemapItemIdxFromDiablo chain (loadsave.cpp:2204-2302, already ported verbatim
at internal/persist/itemremap.go:21,66 and used by the production hydrate at
playerblock_decode.go:462-472) instead of unremapIndex's linear scan inversion
(packitem.go:129-137), which equals upstream only on injective rows.

## Root cause (the oracle review's finding, operator-checked)
- The scan's premise "the upstream remaps are item-table permutations" is
  false: RemapItemIdxToDiablo maps rows 83-86, 92 and >=161 to -1
  (non-injective); RemapItemIdxToSpawn collapses the gaps 71..80 and 96..104.
- Counterexample: a record holding Diablo row 5 (IDI_SORCERER_DIABLO) unmaps
  to upstream 166; the scan returns 5 — a different item.
- Pre-existing at base c0dd9d2; OFF the byte-equal oracle's path (the
  production hydrate never routes a hero entry through UnpackPlayer/PackEnv);
  TestPackItemRemapBranches only exercises injective toy remaps (idx+1,
  idx+2), so it cannot catch this.

## Acceptance criteria
- [ ] TDD RED: a fixture test whose packed record holds a non-injective
  region row (e.g. Diablo row 5) — UnpackItem yields upstream's 166, the
  scan yields 5 (observed RED against the scan).
- [ ] PackEnv carries the From* functions (or unremapIndex is replaced by
  them) and the RED goes green with the verbatim chain, upstream order
  (FromSpawn then FromDiablo, pack.cpp:297-303).
- [ ] No oracle or production-import behavior changes (the hydrate path is
  untouched; the import-equals-export pin stays green).
- [ ] The toy-remap test is retired or rewritten against the real tables.

## Libraries
- stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md — read fully BEFORE acting
- ~/.agents/skills/ponytail/SKILL.md — read fully BEFORE acting
- ~/.agents/skills/go-dev/SKILL.md — read fully BEFORE acting
- ~/.agents/skills/go-tests/SKILL.md — CI-friendly skips and reports

## Triage
task-g7-oracle-review-brainer (TASK-G7-ORACLE-REVIEW-DONE; oracle-review-result.md
## 3 + ## 11) — upstream pin e1ad0c2b6, pack.cpp:297-303, loadsave.cpp:2204-2302.

## Estimate
2h human dev.


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

UnpackItem still routes through the linear-scan unremapIndex; From* chain exists only in itemremap.go used by hydrate, never PackEnv
