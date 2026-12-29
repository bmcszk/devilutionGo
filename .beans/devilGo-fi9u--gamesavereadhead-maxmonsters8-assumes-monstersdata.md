---
# devilGo-fi9u
title: gamesave.readHead MaxMonsters*8 assumes MonstersData.size()==200 (a Hellfire stream would mis-slice)
status: draft
type: bug
created_at: 2026-12-29T13:25:30Z
updated_at: 2026-12-29T13:25:30Z
parent: devilGo-6xu2
---

objop review N1. internal/diablo/gamesave/span.go:182 persist.MaxMonsters*8 = kill counts (800) + 800 that only equals padding+ActiveMonsters ids when MonstersData.size()==200. Holds for both committed saves.
