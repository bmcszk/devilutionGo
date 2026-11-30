---
# devilGo-mhw0
title: 'Tile-true input resolution: demo mouse records -> world tile -> monster-id hit test'
status: draft
type: task
priority: normal
created_at: 2026-11-30T17:01:00Z
updated_at: 2026-11-30T17:01:12Z
parent: devilGo-nxxo
---

# Tile-true input resolution: demo mouse records -> world tile -> monster-id hit test

## Goal
The timedemo tape's mouse records carry screen/tile coordinates; the kernel's KindMouseAttack needs PRODUCTION resolution: click -> world tile -> monster/occupancy hit test -> attack target id. Today the goal3 attack handler attacks by explicit id (the tests script it). This bean wires the tape path: the inputbridge/click path resolves through world.Occupancy + the monster Registry (generic homes, ADR-022), matching upstream's demo input semantics (monster.cpp M_TryM2MHit? / the click resolution in control/pcurs-era code at pin e1ad0c2b6).

## Research
Upstream: how demo records resolve to attacks (engine demo replay -> mouse -> tile -> monster). The goal2 slice B replayed the tape into kernel commands (record accounting); this bean completes the semantics. Generic home: internal/game (the click->tile->id resolution is ARPG-generic); Diablo keeps pcurs/PLR_MODE parity semantics (ADR-008).

## Acceptance criteria
- [ ] TDD: REDs first (a click on an occupied tile resolves the id; an empty tile does not attack; the resolution is pure + deterministic).
- [ ] The production resolution replaces any scripted id-attack in the tape path (the goal3 scripted attack stays for unit tests; the DEMO path uses tile resolution).
- [ ] Trace-hash determinism proven with a resolved-attack stream.
- [ ] Upstream resolution semantics cited (the click->monster rule + its corner cases as hand-derived tests).

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-11-29 after the #97 drill: uc44 box 5 needs tape-true input resolution (the goal2 slice B replay stopped at command accounting).
