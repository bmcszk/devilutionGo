---
# devilGo-vwvy
title: 'Hero destination actions: MakePlrPath, walkpath stepping, DoAttack and PickupItem at the action frame (CMD_ATTACKID / ACTION_PICKUP are not instant)'
status: draft
type: task
priority: high
created_at: 2026-12-01T21:49:30Z
updated_at: 2026-12-01T21:49:30Z
parent: devilGo-nxxo
---

## Goal
Upstream hero actions are DESTINATION-based: MakePlrPath builds the walk path, walkpath steps per tick, DoAttack/PickupItem fire at the ACTION FRAME (CMD_ATTACKID / ACTION_PICKUP are not instant). The goal5 cursor resolution landed the probe; this bean lands the hero-side destination semantics the tape needs. Upstream pin e1ad0c2b6 (player.cpp/controls.cpp), triage .hermes/lane/goal6/triage.md. Needs its own research pass before todo.

## Acceptance criteria
- [ ] RED first: a destination attack resolves over ticks (not instant); the action fires at the frame the upstream walkpath dictates.
- [ ] Deterministic pathing over the kernel RNG; trace-visible events.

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
