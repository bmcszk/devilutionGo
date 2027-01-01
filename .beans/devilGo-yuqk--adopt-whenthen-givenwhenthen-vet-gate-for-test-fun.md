---
# devilGo-yuqk
title: Adopt whenthen given/when/then vet gate for test functions
status: completed
type: task
priority: normal
created_at: 2026-10-26T18:03:13Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-1n0a
---

## Goal
Adopt the whenthen given/when/then vet gate for test functions. RE-SCOPED 2026-11-27 (parity-close triage): the gate ALREADY runs on every 'just lint' via the vettool and ALREADY covers test functions - the historical 79 findings were fixed and the gate made blocking. The residual is documentation only: this bean closes as already-adopted with a fresh-run PoW.

## Acceptance criteria
- [x] 'just lint' (which runs the whenthen vettool) exits 0; tail in PoW.
- [x] Bean records the decision: the gate is in 'just ci' via 'just lint'; the earlier .so-plugin CI problem was resolved by the separate vettool step.
- [x] AC text corrected (the old 'just lint-tests' command does not exist).
- [x] Proof of Work with a fresh run (RED evidence = the historical 79-finding count in the body; GREEN = this run).
- [x] No //nolint and no excluded files added for this purpose (wave diff clean of them).

## Libraries
None new - the gate and vettool are already wired; this bean changes documentation and records a PoW.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Parity-close triage 2026-11-27 (task-pc-triage-brainer): PROMOTE-PARTIAL epic plan; this child = already-adopted, close with fresh PoW.



## Proof of Work (parity-close wave, parent-verified 2026-11-27)

- Fresh run: 'just lint' green (the whenthen vettool step inside it) - tail in the wave result file; parent re-ran scripts/lint.sh + the gate suite at head 787a487, all green.
- The gate already covered test functions: no source change was needed (wave diff contains no whenthen/vettool edits - verified). RED evidence = the historical 79-finding count in the body; GREEN = the fresh run.
- No //nolint, no exclusions added (diff clean).
- Status: closed as already-adopted (the honest close the triage ruled).


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
