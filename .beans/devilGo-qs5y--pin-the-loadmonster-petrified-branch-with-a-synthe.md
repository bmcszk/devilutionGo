---
# devilGo-qs5y
title: Pin the LoadMonster petrified branch with a synthetic record
status: draft
type: task
priority: normal
created_at: 2026-12-24T02:53:06Z
updated_at: 2027-01-01T12:52:43Z
parent: devilGo-6xu2
---

## Triage
TestLiveBootLoaderAppliesTheMonsterLoadFixes pins the tickCounter stored+1/restored-1 rewrite and the leader 0->NoLeader rewrite; the petrified branch (the third LoadMonster rewrite) is regression-blind - the boot save carries no petrified record. Pin it with a synthetic record in the fixture harness.

## Skills for coder
Read fully: coding-rules/SKILL.md, ponytail/SKILL.md, go-dev/SKILL.md, go-tests/SKILL.md.


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

code leg landed (gamesave/source.go:128-136 mode==15 rewrite) but no synthetic petrified record test exists
