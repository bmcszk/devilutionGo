---
# devilGo-iy1y
title: Fix the new-hero starting gold pile writes Ivalue, reads as 0
status: todo
type: task
priority: normal
created_at: 2026-12-28T19:09:12Z
updated_at: 2026-12-28T19:09:16Z
parent: devilGo-i56j
---

## Triage
Brainer: task-g7-itemgen-review-brainer (the itemgen review's R1, 2026-12-28).
save/heroitems.go:177 writes the NEW-HERO starting gold pile into Ivalue (_iIvalue); upstream sets _ivalue (loadsave.cpp:3048-3056). Since the itemgen wave fixed the gold reader to Item.Value, the starting pile READS AS 0 on a freshly created hero.

## Fix shape
RED: create a hero, read InvList[0].Value, expect the starting gold (100). Fix the writer field. Owner: the save/new-hero wave.

## Skills for coder

- `~/.agents/skills/coding-rules/SKILL.md`
- `~/.agents/skills/ponytail/SKILL.md`
- `~/.agents/skills/go-dev/SKILL.md`
- `~/.agents/skills/go-tests/SKILL.md`

## Acceptance criteria

- [ ] RED first: create a hero, read InvList[0].Value, observe 0 (the failing test committed)
- [ ] The writer field is Value (_ivalue), matching loadsave.cpp:3048-3056
- [ ] GREEN: the test passes; the save round-trip keeps the starting gold

## Libraries

- github.com/hajimehoshi/ebiten/v2 (already in go.mod) + stdlib
