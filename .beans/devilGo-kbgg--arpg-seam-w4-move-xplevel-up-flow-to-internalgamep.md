---
# devilGo-kbgg
title: 'ARPG seam W4: move XP/level-up flow to internal/game/progression over injected policies'
status: completed
type: task
priority: normal
created_at: 2026-11-29T17:54:11Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-ok51
---

# ARPG seam W4: move XP/level-up flow to internal/game/progression over injected policies

## Goal
Audit rows 23-25: XP award + level-up is a generic FLOW (award on kill tick -> threshold ladder -> stat/vital application). Move the flow to internal/game/progression over three injected policies: Ladder (the thresholds - diablo supplies Experience.tsv numbers), ScalePolicy (the 1 + dlevel/10 scaling - diablo's constant), StatPointRule (StatPts +5, lvlLife/lvlMana adds - diablo's attributes.tsv). Diablo constants stay in internal/diablo/gamedata/experience as the adapter data.

## Acceptance criteria
- [ ] internal/game/progression owns the flow over Ladder + ScalePolicy + StatPointRule; diablo keeps data only.
- [ ] The 44-kills=2024XP=level-2 literal oracle green unchanged (numbers flow in as diablo data).
- [ ] Trace hashes + CompareSaves unchanged; gates per the audit.

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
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
