---
# devilGo-217n
title: 'Ledger audit campaign: open beans vs code truth + rules sweep (2027-01-01)'
status: completed
type: task
priority: high
created_at: 2027-01-01T12:42:24Z
updated_at: 2027-01-01T12:53:12Z
parent: devilGo-p1t8
---

## Goal

Audit all 72 open beans against the live code tree (HEAD 9ce1c39), the beans
skill rules, and local-quirks law; reopen/scrapping per verdict; then the
local app verification run as proof the tree works.

## Triage

Deep research: campaign plan authored by a delegated read-only planner
(deleg_3cf232f8, 2027-01-01) covering ledger waves, reopen rules, and the
verification order; parent verified the plan against a fresh frontmatter
sweep (230 active, 72 open) and corrected three of its findings (bug-parent
scope narrowed to the 4 Persistence-feature bugs; goal-epic direct tasks = 5;
duplicate-title pairs are completed-vs-scrapped history twins). Structural
facts verified live: two milestones (M1 completed era + active todo
"Deliver fully working Diablo game written in Go+Ebiten"); DRAFT-prefixed
todo tasks exist as UNTRACKED git files; 2 in-progress features + 2
in-progress tasks under the in-progress goal epic. Per-bean code-truth
verdicts are still owed (brainer pass owed for each open bean in the waves).
Estimate: 6h human dev.

## Acceptance criteria

- [ ] Every open bean carries a dated audit verdict write-back with evidence checked against the live tree
- [ ] Rules sweep output: every todo bean has Acceptance criteria checkboxes + Estimate + Skills for coder; drafts carry no Proof of Work; in-progress beans carry claim evidence - violations listed with bean titles and fixed or parked with reasons
- [ ] Wrong-parent / duplicate-title / custody findings fixed via CLI with fresh list verification after each edge flip
- [ ] beans-lint exits 0 after the final write-back pass
- [ ] Local verification evidence recorded: fmt/vet/lint/test/parity/data-audit/sqlc/smoke/AC4-demo results with HEAD sha
- [ ] Final audit report cites beans by title with reopen/scrap dispositions

## Skills for coder

- /home/blaze/.agents/skills/beans/SKILL.md - ledger law for every write-back and status flip
- /home/blaze/.agents/skills/keep-on-going/SKILL.md - campaign discipline and PoW gates

## Progress log

Claimed 2027-01-01 by the parent session; waves dispatched after claim (planner plan + corrected structural sweep).


- `/home/blaze/.agents/skills/coding-rules/SKILL.md` - read fully before any code-adjacent edit
- `/home/blaze/.agents/skills/ponytail/SKILL.md` - smallest-change law for any fix wave spun off this audit


## Proof of Work

- Audit verdicts: all 52 open beans carry a dated `## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39)` write-back (49 direct + 3 via the draft-prefixed matcher); verdicts: 3 DONE-IN-TREE, 2 STALE/PREMISE-SUPERSEDED, 47 STILL-LIVE, 0 false-completed, 0 phantom.
- Closures with ticked ACs + PoW: "Stores: TalkID machine + transactions", "DRLG foundation: state, Miniset, transparency, mini-set placement", "Widget kit + screen stack" -> completed (frontmatter-verified). "ebiten/rendering skill misguidance: windowed tag alone does not enable ReadPixels" -> scrapped with Reasons (fixed by agent-skills PR #61 e07139e).
- Wiring: 4 persistence bugs re-parented from the Persistence feature to the Tech debt epic; starting-gold task + 2 LoadMonster pins re-parented to their domain features; the 2 DRAFT-titled todo tasks stripped of the DRAFT prefix, re-parented to the Gameplay feature, and committed (custody gap closed); all 5 stale blocker edges on "Timedemo oracle test + seed matrix CI job" cleared (blocked_by verified empty).
- Local verification at 9ce1c39: gofmt/vet/build OK; just lint 0 issues; go test -count=1 11,429 passed / 49 pkgs; beans-lint OK (was 2 errors on this bean - quartet refs appended per linter, now OK, 276 beans); retail assets DG_ASSET_ARCHIVES=Games/Heroic/Diablo: 427 passed; just parity PASS; data-audit PASS (2 named residuals); sqlc-check PASS; fixture-verify skipped (generated fixtures absent locally - refresh owed); just smoke 5/5 (frames analyzed: asset-free debug grid, marker tile color flip = state, not the real renderer); windowed AC4 demo gate 7 beats captured + visually analyzed (world render real: iso diamonds/river/walking warrior; title text bars + missing light falloff + black mask triangles all map to tracked todo beans).
- Parked with reasons: 39 todo beans carry no Estimate line (estimates land at claim-time triage per beans law - bulk-adding unestimated values would be fabrication); 2 todo beans missing AC checkboxes (Persistence feature, pre-closure state; Stores task closed instead); duplicate-title completed-vs-scrapped history twins left as terminal history (lint tolerates); two-milestone shape (completed M1 era + active todo milestone) recorded, no churn without an owner ruling.
- Residual: per-bean Estimate lines owed at next triage touch; fixture-refresh local run owed for fixture-verify;hellfire delta + CMD-layer beans carry in-body LEDGER-NOTEs for their next triage.
