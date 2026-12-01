---
# devilGo-r6n8
title: 'Program decision: one global LCG re-anchored per kill (SetRndSeed rndItemSeed) vs kernel named streams, for tape equality'
status: draft
type: task
priority: normal
created_at: 2026-12-01T21:49:30Z
updated_at: 2026-12-01T21:49:30Z
parent: devilGo-xc37
---

## Goal
A PROGRAM-LEVEL decision the goal6 triage surfaced: upstream re-anchors the ONE global LCG to the dying monster's rndItemSeed before every drop roll (monster.cpp:4013) — our kernel uses named streams (ADR-015). For tape equality the decision must be ruled: emulate the global-LCG re-anchor semantics inside the kernel stream model (how?), or accept the deviation with a documented translation. Blocks the byte-equal attempt. Triage .hermes/lane/goal6/triage.md; needs research before todo.

## Acceptance criteria
- [ ] The decision recorded as an ADR (or an epic-body DECIDED note) with the mechanics: how the kernel reproduces the upstream stream state at every kill.
- [ ] A proof: two same-seed runs with a kill in between draw identical subsequent AI/drop rolls, matching upstream's re-anchored stream.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-12-01 per the goal6 triage; NOT promoted — needs its own research pass (beans triage law).
