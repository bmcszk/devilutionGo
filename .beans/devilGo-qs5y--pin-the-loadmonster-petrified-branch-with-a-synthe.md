---
# devilGo-qs5y
title: Pin the LoadMonster petrified branch with a synthetic record
status: draft
type: task
priority: normal
created_at: 2026-12-24T02:53:06Z
updated_at: 2026-12-24T02:53:09Z
parent: devilGo-i56j
---

## Triage
TestLiveBootLoaderAppliesTheMonsterLoadFixes pins the tickCounter stored+1/restored-1 rewrite and the leader 0->NoLeader rewrite; the petrified branch (the third LoadMonster rewrite) is regression-blind - the boot save carries no petrified record. Pin it with a synthetic record in the fixture harness.

## Skills for coder
Read fully: coding-rules/SKILL.md, ponytail/SKILL.md, go-dev/SKILL.md, go-tests/SKILL.md.
