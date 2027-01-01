---
# devilGo-4vv7
title: Port LoadMonster talkMsg TEXT_KING1 to TEXT_NONE for the L2+ tapes
status: draft
type: task
priority: normal
created_at: 2026-12-24T02:53:06Z
updated_at: 2026-12-24T02:53:09Z
parent: devilGo-i56j
---

## Triage
LoadMonster's talkMsg == TEXT_KING1 -> TEXT_NONE rewrite (loadsave.cpp:760-762) is not ported in gamesave/source.go; unreached by L1 tapes. Named omission in the AI-tick wave (R5). Reachable by L2+ tapes - port it when a tape reaches it, with a synthetic-record pin like the petrified branch.

## Skills for coder
Read fully: coding-rules/SKILL.md, ponytail/SKILL.md, go-dev/SKILL.md, go-tests/SKILL.md.
