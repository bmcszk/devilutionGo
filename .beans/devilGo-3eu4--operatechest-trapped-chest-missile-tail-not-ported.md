---
# devilGo-3eu4
title: OperateChest trapped-chest missile tail not ported (objects.cpp:2030+)
status: draft
type: bug
created_at: 2026-12-29T13:25:30Z
updated_at: 2026-12-29T13:25:30Z
parent: devilGo-nxxo
---

objop review N2. internal/diablo/inputbridge/operate.go:134 operateChest stops after the loot loop; TrapFlag is decoded and carried but IsTrappedChest -> AddMissile is absent. Unreachable on demo-0 (chests 83/79 are OBJ_CHEST).
