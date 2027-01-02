---
# devilGo-lqgg
title: 'ARPG seam W1: drop Diablo vocabulary from internal/game/world (DMonster→Occupancy, DFlags/DItem/DObject/DPiece, MAXDUNX/Y→SizeX/Y, delete game.MaxMonsters)'
status: completed
type: task
priority: normal
created_at: 2026-11-29T17:54:11Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-ok51
---

# ARPG seam W1: drop Diablo vocabulary from internal/game/world

## Goal
Naming-leak ledger L1/L2/L4 (audit .hermes/lane/goal4/triage.md): Grid gets ONE Occupancy struct (Monster/Player/Item/Object arrays) - DMonster->Occupancy.Monster (grid.go:93, monsteroccupancy.go, grid.go:269), DObject->Occupancy.Object (grid.go:87), DItem->Occupancy.Item (grid.go:89); DFlags->Flags (grid.go:80, state.go:91, session.go:117, monsteroccupancy.go:89, grid.go:266); DPiece->Piece (grid.go:85,164,276, session.go:162,178); MAXDUNX/MAXDUNY -> world.SizeX/SizeY (drop the abbreviation, keep the 112x112 value + the upstream cite - save-format critical path); LevelKind.IsTown rename per L4; delete game.MaxMonsters duplicate (the Registry owns the budget). Upstream-name CITES stay as comments (AGENTS.md 1b). dFlags/dMonster in-flight sign encoding: keep the comment, it is the save format's.

## Acceptance criteria
- [ ] Occupancy struct + accessors replace the D* fields; all L1 call sites updated; no behaviour change (trace hashes unchanged).
- [ ] MAXDUNX/Y -> SizeX/SizeY with the cite; kernel payload math (Y*SizeX+X) updated; save format untouched.
- [ ] game.MaxMonsters duplicate deleted; the Registry's budget is the single source.
- [ ] Gates green per the audit (trace hashes + CompareSaves unchanged, simpurity clean).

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



## Proof of Work (parent 2026-11-29)
ABSORBED by PR #97 (squash bf66046, merged) — the owner directive landed the seam re-homing IN the level-up-chain PR instead of separate waves; this bean's full scope executed there (commits 33d0dee..87a154c on feat/level-up-chain). Neutrality gates held: the goal3 oracle diff = ONLY the PlrLevel->Level mechanical rename (literals 46/1, 1978/1, 2024/2 untouched); TestPlacePackTraceHashIsDeterministic + the CompareSaves capstone green WITHOUT literal edits; 0 diablo imports under internal/game (non-test); 0 math/rand in non-test sim; 59 pkgs + parity + data-audit + beans-lint(250) green; reviews APPROVE (goal3 8 claims + goal3b seam 8 claims).


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
