---
# devilGo-inxa
title: Correct the goal6 negative-space prose count (217 vs the golden's 215) and name the premium constants in the pin
status: draft
type: task
priority: low
created_at: 2026-12-02T19:58:58Z
updated_at: 2027-01-01T12:52:09Z
parent: devilGo-p1t8
---

## Goal
The goal6 re-review APPROVED with one output-neutral wording defect: the fix-round prose (the 44c76d9 commit message and the wave log's fix section) says the negative-space golden carries 217 keys; the committed golden (internal/testdata/demo/demo_0.parity_diff_keys.tsv) carries 215 (98 game.player.* + 59 game.{items,levelSeeds,monsters}.* + 58 premium/singles/view). The pin compares the FILE, so output is unaffected — the prose count is simply wrong. Also fold the reviewer's minor: internal/integration/drops_parity_test.go restates PremiumCount: 6/PremiumLevel: 1 as literals instead of naming the cmd lane's canonical constants (lane_export.go:20-22 referencePremiumCount/referencePremiumLevel).

## Acceptance criteria
- [ ] The commit-message and wave-log prose corrected to 215 (or the wording rewritten to avoid a hand count); the golden untouched.
- [ ] drops_parity_test.go names the canonical constants (a test-side reference to the cmd constants is a legal test->cmd read? verify the import law first; if illegal, define the constants once in a neutral package both read).
- [ ] No behavioural change: the pin still passes byte-equal.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-12-02 from the goal6 re-review (task-g6-rereview-brainer, verdict APPROVE with one named follow-up, output-neutral). Draft: needs its own research pass (the import-law question above) before todo.


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): PREMISE-SUPERSEDED (constants half live)

golden now carries 219 keys after PRs #118/#119 — neither 215 nor 217 matches, so the count half is unexecutable as written; live residue: drops_parity_test.go:430-431 restates PremiumCount/PremiumLevel literals vs lane_export.go:24-25 constants
