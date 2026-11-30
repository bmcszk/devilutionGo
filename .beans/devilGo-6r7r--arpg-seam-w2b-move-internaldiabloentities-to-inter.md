---
# devilGo-6r7r
title: 'ARPG seam W2b: move internal/diablo/entities to internal/game/entities (import flip in persist; Plr* rename pass)'
status: draft
type: task
created_at: 2026-11-29T17:54:11Z
updated_at: 2026-11-29T17:54:11Z
parent: devilGo-ok51
---

# ARPG seam W2b: move internal/diablo/entities to internal/game/entities

## Goal
Audit rows 29-33: entities.Monster/Player/Corpse/Item/Object are structurally generic (plain data, zero methods, zero diablo imports beyond animation.Info; field names are PORT CITATIONS not semantics). Move the package to internal/game/entities (generic ARPG shell), flip persist's import, run the Plr* rename pass per the audit's L-table (PlrLevel->Level, IMinDam-> inventory-damage word, etc.), keep upstream cites as comments.

## Acceptance criteria
- [ ] internal/diablo/entities -> internal/game/entities; import flip in persist + consumers; no behaviour change.
- [ ] Plr* rename pass per the audit table (cites stay).
- [ ] Trace hashes + CompareSaves unchanged; gates per the audit.

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
## Gates (every seam wave)
- Trace hashes UNCHANGED: TestPlacePackTraceHashIsDeterministic + the integration capstone CompareSaves == DemoSame pass WITHOUT literal edits - that is the proof the move is behaviour-neutral.
- gofmt -l empty; go vet rc0 both tags; scripts/lint.sh 0 issues; simpurity: internal/game internal/diablo clean; full suite ok; beans-lint ok.
- Scope jail: only the audit's row-set paths; no .beans/ writes; no gate arithmetic.
Full audit: .hermes/lane/goal4/triage.md (task-g4-triage-brainer, 2026-11-29).
