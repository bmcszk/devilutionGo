---
# devilGo-bnws
title: 'ADR-022: monster domain is generic ARPG mechanism; Diablo supplies data and overrides'
status: completed
type: task
priority: high
created_at: 2026-11-29T17:54:11Z
updated_at: 2027-01-01T14:45:29Z
parent: devilGo-ok51
---

# ADR-022: monster domain is generic ARPG mechanism; Diablo supplies data and overrides

## Goal
Amend the layer law per the owner directive (2026-11-28): "monsters mechanism is not only for diablo, it is more generic, global. Diablo can have monster specific mechanics e.g. Butcher. But every arpg will have melee and ranged monsters, with magic, prefixes, abilities etc."
RULED (goal4 audit): internal/game is the generic-ARPG shell - mechanism (monster registry with stable ids, tile occupancy, pack placement as algorithm, hit/damage resolution as a pipeline over explicit inputs, XP award + level-up as a flow, the kernel verb vocabulary) lives there, parameterised by data and injected RNG. internal/diablo keeps CONTENT + OVERRIDES: the .tsv corpus + schema, Diablo's exact constants (1 + dlevel/10 scaling, 5..95 clamp, SP HP halving, MaxMonsters=200), Diablo-specific behaviour records (Butcher, Gargoyle's animation exception, Skeleton King's 30-pack), and the adapters binding Diablo data to generic seams.
Evidence: kernel.go:13-30 (laws with zero Diablo vocabulary); command.go Kind names are ARPG verbs; ADR-018 closing line already ruled the division ("The ARPG framework ships these six laws as code. Diablo 1 ships content", adr-018.md:103-105); ADR-008's "combat stays in internal/diablo" was a context-bound placement note (written before combat had entities), not a layer law; the binding law is game does-not-import diablo (adr-008.md:14, game/doc.go:5, diablo/doc.go:7-8).

## Acceptance criteria
- [ ] ADR-022 written (docs/adrs/adr-022-*.md): status Accepted; the seam paragraph above verbatim; candidates (b) new internal/arpg layer and (c) interface-seam REJECTED with reasons; the taxonomy table carried from the audit; future generic domain named (melee/ranged/caster behaviour classes, prefixes/affixes as generic modifiers, abilities as generic data) with the diablo specialization path (Butcher = a diablo monster record carrying ability data).
- [ ] ADR-008's "combat stays in internal/diablo" line amended to cite ADR-022 (superseded-for-monsters note); README ADR row added.
- [ ] The seam waves (W1, W2, W2b, W3, W4) cite ADR-022.

## Libraries
Docs only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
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
