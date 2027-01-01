---
# devilGo-f6zv
title: 'ebiten/rendering skill misguidance: windowed tag alone does not enable ReadPixels'
status: scrapped
type: task
priority: normal
created_at: 2026-11-26T11:51:14Z
updated_at: 2027-01-01T12:52:33Z
parent: devilGo-p1t8
---

SKILL.md lines 41+49 imply //go:build windowed alone satisfies the ebiten ReadPixels guard; it only links ebiten - running is set solely under ebiten.RunGame (ui.go:164-167). Produced the 7bij panic. Fix in bmcszk/agent-skills (public repo - no house vocabulary): state tag necessary-not-sufficient, point at lane-ops visual-verification law. Evidence: .hermes/lane/m2-followups/triage-result.md (7bij verdict).


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STALE

fixed outside the bean: agent-skills PR #61 (commit e07139e) corrected the guidance; both skill roots carry the corrected anti-pattern row today


## Reasons for Scrapping

The defect was fixed outside this bean: agent-skills PR #61 (commit e07139e, merged 2026-11-27) corrected the ReadPixels windowed-tag guidance; both skill roots carry the corrected anti-pattern row as of the 2027-01-01 audit (wave 9). No code or skill edit remains.
