---
# devilGo-w2me
title: 'Production KindSaveSlot loses XP: SessionArchive re-derives the hero Pack from the class source (session_archive.go:21-24)'
status: draft
type: bug
priority: high
created_at: 2026-11-29T16:26:10Z
updated_at: 2027-01-01T12:52:42Z
parent: devilGo-6xu2
---

# Production KindSaveSlot loses XP: SessionArchive re-derives the hero Pack from the class source

## Goal
A production bug found by the goal3 triage: session_archive.go:21-24 - the production KindSaveSlot path re-derives the hero Pack from the CLASS SOURCE instead of the live session state, losing XP (and any runtime hero mutation) on save. Priority HIGH (player-facing data loss on every save).

## Research
Found by the goal3 triage (task-g3-triage-brainer, .hermes/lane/goal3/triage.md) while ruling the persistence layer for the level-up chain. The fix shape: derive the Pack from the live session state (the same SaveGameDataRequest builder the goal3 slice D introduces), not the class defaults.

## Acceptance criteria
- [ ] RED: a session with non-default XP saved via the production KindSaveSlot path loses the XP (failing test committed, verbatim output in PoW).
- [ ] The fix derives the hero Pack from the live session state; the RED goes green; no other save behaviour changes.

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Found by the goal3 triage (task-g3-triage-brainer, 2026-11-28); parent filed. Fix rides after the goal3 slice-D builder lands (it supplies the live-state -> Pack derivation).


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

readSlot still re-derives via StartingPack (session_archive.go:114); cite moved (comment now :21-26, code :114/:150-169) — update cite on next touch
