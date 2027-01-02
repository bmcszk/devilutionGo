---
# devilGo-a155
title: Warrior/Barbarian bow idle override reachable, not ported (anim.go:119-127)
status: todo
type: bug
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-ok51
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-16, the actions
review N2 (`.hermes/lane/goal7/actions-review-result.md`, REQUEST-CHANGES round) and its
re-approval note. Every cite re-read from disk at master `180968c`.

### Root cause

Upstream `SetPlrAnims` (player.cpp:2270-2271) applies a Warrior/Barbarian BOW idle override:
`if (gn == ANIM_ID_Bow && leveltype != DTYPE_TOWN) { if (IsAnyOf(pc, PC_WARRIOR, PC_BARBARIAN))
player._pNFrames = 8; }` — a warrior holding a bow in a dungeon idles over 8 frames, not the
class row's 10. The Go `applyWeaponIndependentFrames` (`internal/game/player/anim.go:128-136`)
writes only `frameD`, `frameS`, `SFNum`; its doc comment (:119-127) records the override as
REACHABLE and NOT ported ("guarded on the class, the bow graphic and leveltype != DTYPE_TOWN,
independent of the armour index — so a warrior holding a bow keeps the row's 10 idle frames
here where upstream writes 8"). `applyAttackFrames` (:86-121) handles `WeaponBow` for the
A/AFNum pair only.

Reachability: REAL — a warrior with a bow equipped in the dungeon. The session can produce it
(`AutoEquip` lands a bow into HAND_LEFT; the class row + bow graphic drive `SetPlrAnims`). The
demo-0 reference hero is sword+shield, so the tape never hits it.

### Local research

- `internal/game/player/anim.go:86-136` — the two functions named above; the override's slot.
- The class row: `internal/testdata/assets/txtdata/upstream/classes/warrior/animations.tsv`
  `idleFrames 10` (the actions review's spot-check).
- The town carve-out (actions review N1): `applyAttackFrames` and the H/B writes run
  unconditionally in Go while upstream's `switch (gn)` sits inside the non-town `else`
  (player.cpp:2221-2267). N1 is a SIBLING defect, recorded here as a named deferral with its
  home (the same function, a separate one-line fix; the coder does NOT fold it in — minimal
  change — and names it in the PoW).
- `TestSetPlrAnimsInTownUsesTheTownRow` pins N/W in town only; it cannot see this override.

### Online research

None needed — the pinned upstream `e1ad0c2b6` is the source.

### Scope — ONE worker chunk (1h)

Add the override to `applyWeaponIndependentFrames` (or the weapon-graphic branch, wherever the
session knows `gn` and the level kind), gated exactly as upstream: class ∈ {Warrior, Barbarian}
∧ weapon graphic == bow ∧ level not town. One branch, one constant, one test.

### Before / after (the change touches a derived-value path: the idle frame count)

| Hero | Weapon | Level | Before `_pNFrames` | After |
|---|---|---|---|---|
| Warrior | bow | dungeon | 10 (the row) | **8** (upstream override) |
| Barbarian | bow | dungeon | 10 | **8** |
| Warrior | bow | town | 10 | 10 (town carve-out) |
| Warrior | sword / sword+shield / unarmed / staff | any | row value | row value (unchanged) |
| Rogue / Sorcerer | bow | dungeon | row value | row value (class gate) |

Every input that succeeded before still succeeds: the override is additive and gated on three
conditions; the reference hero (sword+shield) is untouched, so no tape hash moves.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a warrior with a bow in a dungeon idles over 10 frames
      today. Check: `go test -count=1 -run TestSetPlrAnimsWarriorBowIdlesEightFrames ./internal/game/player/`
      RED before, GREEN after.
- [ ] The override is 1:1 (player.cpp:2270-2271): the table test covers the six rows above,
      each expected value hand-derived from the class row + the override. Check:
      `-run TestSetPlrAnimsBowIdleOverrideTable` — one `t.Run` per row.
- [ ] The town carve-out holds for the override (bow + town → row value). Check: the table's
      town row.
- [ ] The reference hero is untouched: the landed `SetPlrAnims` pins and the tape hashes stay
      green. Check: `go test -count=1 ./internal/game/player/` → ok;
      `go test -count=1 ./internal/integration -run 'TestTapeReplayFoldsToTheCommittedTraceHash'` → ok.
- [ ] The sibling N1 (the attack/H/B writes running in town) is recorded as a named deferral
      with its home in the PoW, NOT fixed here. Check: the PoW's "Residual:" line names N1.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 1h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — one branch in the existing function; the
  comment on the override is deleted (it now describes code that exists) and replaced by
  nothing the code cannot show.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — one `if`, one constant; no refactor.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — repo pattern for the level-kind check
  (`s.State.Level()` / `LevelKind.IsTown`).
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — table-driven, one outcome per test.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the three-condition gate is the
  parity fact; cite the line.

## Libraries

Go stdlib only. ebiten untouched (a frame-count value; no render API).

## Acceptance criteria

- [ ] The bow idle override branch (class + bow + non-town) ported with a RED: a warrior with a bow in the dungeon plays the idle override, not the stand frame
- [ ] The town carve-out deferral named in the PoW (not silently folded)
- [ ] The demo-0 oracle unchanged; gofmt + vet + slice tests green


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

refusal comment verified live at player/anim.go:119-127 (recorded deviation); no class+bow+non-town gate ported
