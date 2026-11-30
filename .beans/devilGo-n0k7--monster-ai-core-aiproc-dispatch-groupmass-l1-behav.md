---
# devilGo-n0k7
title: Monster AI core (AiProc dispatch, GroupMass, L1 behaviours) — upstream parity
status: draft
type: task
priority: normal
created_at: 2026-11-30T17:01:00Z
updated_at: 2026-11-30T17:01:12Z
parent: devilGo-nxxo
---

# Monster AI core (AiProc dispatch, GroupMass, the L1 monster behaviours) — upstream parity

## Goal
The last big machinery piece for the timedemo oracle (uc44 box 5): monsters must ACT. Port upstream monster AI as generic mechanism (ADR-022 home: internal/game/monsters) over injected data/policies: the AiProc dispatch (monster.cpp AiProc -> per-mode behaviours), GroupMass group cohesion, mode transitions (stand->attack->hit->dead), and the L1-roster behaviours the WarriorLevel1to2 tape exercises (skeleton, fallen + their group/flee logic, zombie, gargoyle IF present on L1). Diablo supplies the per-monster AI constants as data (the monstdat Ai/AiProc column + ai tables).

## Research
Upstream pin e1ad0c2b6: monster.cpp AiProc + the mode state machine, GroupMass (group.cpp?), M_FallenFear (fallen flee — goal3 deferred it here), M_Talker/M_GoalReduce etc. as needed by L1 kinds only. The goal4 audit ruled the generic home; the y1mv combat handler feeds kills; h2zj's registry holds the monsters. Kernel law: AI runs in the ordered pass, consumes kernel RNG, events out (mode changes in the trace hash).

## Acceptance criteria
- [ ] TDD: REDs first for the dispatch + one full behaviour walk (hand-derived from upstream code reading, committed expectations, no C++ probe).
- [ ] AiProc dispatch ports the mode machine for the L1 roster; modes are trace-hash-visible events.
- [ ] GroupMass + fallen flee (M_FallenFear) as generic policies over injected data; the audit's deferred item closes here.
- [ ] Deterministic: same seed + same tape => same AI trajectory (TraceHash twice + fresh kernel).
- [ ] L1-kind coverage table: which monstdat Ai kinds the WarriorLevel1to2 tape can meet, each with a behaviour test; non-L1 kinds deferred with named homes.
- [ ] Sim purity (no os/clock/rendering); the audit gates (trace hashes + capstone unchanged).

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
Filed by the parent 2026-11-29 after the #97 drill: uc44 box 5 needs AI (no bean existed). ADR-022 home. Blocked-by: nothing (the mechanism it needs is merged).
