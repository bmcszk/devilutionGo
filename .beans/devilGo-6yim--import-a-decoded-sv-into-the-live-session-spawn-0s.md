---
# devilGo-6yim
title: Import a decoded .sv into the live session (spawn_0.sv -> entities.Player + grids + registry); the timedemo tape starts from a LOADED hero
status: draft
type: task
priority: high
created_at: 2026-12-01T21:49:14Z
updated_at: 2026-12-01T21:49:14Z
parent: devilGo-6xu2
---

# Import a decoded .sv into the live session (spawn_0.sv -> entities.Player + grids + registry); the timedemo tape starts from a LOADED hero

## Goal
The timedemo oracle needs the tape to run FROM the reference save's initial state: decode spawn_0.sv through the project's readers and hydrate a live session (entities.Player, world grids, the monster registry, items). Today the chain builds sessions from scratch. Upstream pin e1ad0c2b6; the goal6 triage (.hermes/lane/goal6/triage.md) filed this as the prerequisite the goal5 triage named but never landed (the ledger defect).

## Acceptance criteria
- [ ] RED first: a loaded session's hero decodes back equal (round-trip through the same readers).
- [ ] The hydrated session feeds the export builder byte-equal to the loader's inputs.
- [ ] Determinism: same save => same session state (no wall-clock/os).

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-12-01 per the goal6 triage (task-g6-triage-brainer): needs its own research pass before todo. Parent: Persistence feature.
