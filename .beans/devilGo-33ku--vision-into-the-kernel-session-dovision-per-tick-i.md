---
# devilGo-33ku
title: 'Vision into the kernel session: DoVision per tick, IsTileVisible/IsTileLit read the grid flags'
status: draft
type: task
created_at: 2026-12-01T21:49:43Z
updated_at: 2026-12-01T21:49:43Z
parent: devilGo-qbiy
---

## Goal

The goal5 AI wave ran with IsTileVisible reporting every tile lit (a recorded deviation) and the cursor's IsTileLit gate needs real vision. Port DoVision per tick into the kernel session (light/vision flags on the grid), so IsTileVisible/IsTileLit read the real flags. Upstream pin e1ad0c2b6 (lighting/vision.cpp), triage .hermes/lane/goal6/triage.md; needs research before todo.

## Acceptance criteria

- [ ] RED first: a tile out of vision is NOT lit (the cursor probe's gate takes the real flag).
- [ ] Deterministic per tick; trace-visible where the law demands.

## Skills for coder

- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage

Filed by the parent 2026-12-01 per the goal6 triage; NOT promoted — needs its own research pass (beans triage law). Parented under the Renderer feature (the triage's devilGo-9o2h is a task, not a legal parent — the parent correction is recorded here).
