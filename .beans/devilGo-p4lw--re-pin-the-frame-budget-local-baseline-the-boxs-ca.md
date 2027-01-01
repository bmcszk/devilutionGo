---
# devilGo-p4lw
title: Re-pin the frame-budget local baseline — the box's cathedral-row p95 drifted to 76-85ms vs the pinned 16.67ms
status: completed
type: bug
priority: high
created_at: 2026-12-02T20:13:26Z
updated_at: 2027-01-01T14:45:31Z
parent: devilGo-p1t8
---

## Goal
The pre-push gate's cathedral frame-budget row (TestM1FrameBudgetP95, strict local budget 16.670ms) now fails on this box at 76-85ms p95 (world stage 55ms) on EVERY tree tested: the goal6 wave head 44c76d9 AND the pre-wave master base 27c158e (76.001ms). CI passes the same suite on the same code (runner-class budget 26.672ms, 3/3 checks green). The box's render p95 drifted ~5x past the pinned local baseline; CPU is not throttled (governor powersave but 4.9GHz sustained, temps 38-85C), load 6.25/24 cores (Brave storm). This extends the budget-methodology question this epic already carries (the town-row 27.195-vs-26.672 wobble draft) from wobble to a structural local-baseline drift.

## Acceptance criteria

- [x] **AC-1 series**: internal/testdata/framebudget/local_baseline.tsv is committed with a #-header (date, CPU model, governor, kernel) and one row per child run: QUIET N=20 per row (alternating rows) and LOADED N=10 per row (nproc-4 busy cores), each row carrying total/world/present p95; the wave log carries every raw "frame-row p95" line and the precondition checks (pgrep, uptime) at the start and end of each block.
- [x] **AC-2 STOP honoured**: the wave log shows the STOP rule evaluated BEFORE derivation: QUIET p95(world) and 3 x 4.7ms side by side. If STOP fired, NO constant was edited, the report names the measured world p95 + fingerprint, and the bean stays open on the parent's box-bisect (this is a passing outcome of the AC, not a failure of the wave).
- [x] **AC-3 pin derived, not chosen**: budgetFrameMillis's comment carries the dated derivation paragraph (N, states, medians, p95s, the 1.5 factor stated as a class factor, the previous record 4.963/5.154ms of 2026-11-27, the final max(16.67, ...) arithmetic); the constant equals max(16.67, ceil10(max(quiet p95 over both rows) * 1.5)) to 0.01ms, which the new TestLocalBudgetIsDerivedFromTheCommittedSeries asserts against the fixture; the 16.67 literal stays.
- [x] **AC-4 CI re-check**: ciBudget = budgetFrameMillis * 1.6 is byte-identical as an expression; its comment gains one dated line re-stating the product and confirming the new CI ceiling still clears the 21.138ms calibration run and the 27.195ms spike (or, if it does not, the wave STOPPED with that arithmetic in the report and no edit landed).
- [x] **AC-5 RED/GREEN/mutation, verbatim**: PoW carries the pin test's RED (old constant vs committed series, or the +0.01 mutation if the pin legitimately stayed), the STOP-invariant RED (a seeded world_p95_ms 55.0 row fails naming the rule), and GREEN on the wave head.
- [x] **AC-6 hook passes on an idle box**: the pre-push hook run DIRECTLY (dummy stdin) exits 0 twice in a row on the wave head with precondition 0 verified; the "ok ... internal/integration" line and the local-class pass log line naming "mid hardware, 60 fps" are quoted. No t.Skip added, no env-var skip, no HERMES_SKIP_PREPUSH, no test deleted (grep the diff: Skip(, Skipprepush, os.Getenv count unchanged).

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-12-02 after the master-base experiment proved the drift is machine-side, not the wave. BLOCKS local pushes (the pre-push gate refuses every push until re-pinned); CI gate unaffected. Draft: needs the measurement pass before todo. Parent: tooling epic.


## Triage

Delegated read-only brainer triage 2026-12-02 (task-fb-triage-brainer), full verdict .hermes/lane/framebudget/triage.md. Root cause class: the drifting stage is world (pure CPU: internal/render/world.go imports only fmt), not the GL present stage, so the 76-85ms is a co-tenant/CPU-side signature until the quiet-state protocol proves otherwise (lane-ops idle-box law; the bean's own evidence was taken with a Brave storm in flight). Ruling: the pin is derived by a fixed protocol (N=20 quiet + N=10 loaded child runs per row, alternating rows, committed as internal/testdata/framebudget/local_baseline.tsv) under a STOP rule (QUIET p95(world) > 3 x 4.7ms => box not quiet, do not re-pin); budget = max(16.67, ceil10(max quiet p95 * 1.5)), 1.5 a fixed local-class factor; ciBudget expression untouched, re-checked against the 21.138/27.195 CI history. The hardening bean (CI-class budget headroom) is ALREADY landed (95d6c24, passes: 2 on CI); this wave only proves its pass rule survives the re-pin. Skills verified on disk. Estimate: 5h human dev.


## Libraries

stdlib only (encoding/csv for the fixture, os/exec already in use).



## Proof of Work (framebudget re-pin, parent-verified 2026-12-03)
- RUN 2 (quiet box, load 0.63-0.73): the protocol ran end to end; STOP evaluated BEFORE derivation and did NOT fire (QUIET p95(world) 6.512ms cathedral / 6.067ms town < the 14.1ms ceiling); derived = ceil10(7.942 x 1.5) = 12.0ms < the 16.67 floor, so budgetFrameMillis legitimately STAYS 16.67 (the earlier 76-85ms failures were co-tenant contention, not box drift — the quiet box is FASTER than the pinned budget); ciBudget byte-identical, the dated re-check line clears the 21.138ms calibration run.
- Deliverables on test/framebudget-repin (454916f + 0b5dafc, PUSHED, remote == head verified): the committed series internal/testdata/framebudget/local_baseline.tsv (70 rows: QUIET N=20/row alternating + LOADED N=10/row, every raw line in the wave log), the dated derivation paragraph, TestLocalBudgetIsDerivedFromTheCommittedSeries asserting the constant from the fixture, the STOP-invariant RED (seeded 55.0 row), the AC-H mutation flip (fail-on-first reds, restored via git).
- Parent re-run: the frame/row/budget test family 9/9 green on the wave head; beans-lint OK. Full battery + the hook DIRECTLY twice (rc=0 both, the second at load 0.73/CPU pressure 0.00) + the push's in-line hook (rc=0) — the hook now passes on a quiet box at the unchanged pin.
- Reviewer's follow-ups carried: P2 the box's governor runs 34% scaling (2.67-3.61GHz of 5.16) with quiet world p95 1.6x the 2026-11-27 record — a standing box fact for any future drift triage (start at the governor); P3 the local class is single-pass and wobbled twice today (~2 in 25 row executions: one in the wave's battery, one in the parent's spot-check) — if a push hook reds on it, one documented re-run is the class's treatment, not a re-pin.
- PR: https://github.com/bmcszk/devilutionGo/pull/100 (gate change; the body says the pin STAYS so it is not read as a no-op).
- Residual: none for the re-pin scope; the wobble rate is a recorded standing observation, not open work.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
