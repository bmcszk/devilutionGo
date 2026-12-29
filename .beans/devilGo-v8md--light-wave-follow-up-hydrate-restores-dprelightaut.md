---
# devilGo-v8md
title: 'Light-wave follow-up: hydrate restores dPreLight/AutomapView; lane_export passes Lights/AutomapView'
status: todo
type: task
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2026-12-29T14:07:27Z
parent: devilGo-97mn
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-9, the vision
bean's STAYS-OPEN #1, `.hermes/lane/goal7/lightrestore-result.md` + `lightrestore-review-result.md`
(N3/N4). Every cite re-read from disk at master `180968c`.

### Root cause — the draft's premise is MOSTLY STALE; narrowed here

The draft says "gamesave span drops dPreLight/AutomapView (source.go:110-111)". That was the
state BEFORE the light-restore slice (commit `23a5a79`, merged). On master TODAY the import
path and the persist feeder are LANDED:

- `internal/diablo/gamesave/span.go:365-384` reads dPreLight (`s.PreLights = copyCells(preLight)`)
  and AutomapView;
- `internal/diablo/gamesave/source.go:175-176` passes `PreLights: s.PreLights, AutomapView:
  s.AutomapView` into `world.LoadedState`;
- `internal/game/world/session.go:436-461` restores dPreLight (`RestorePreLight`) and the
  automap array onto `world.State`; `session_test.go:671-687` pins dPreLight as the save's
  image and dLight as the recompute;
- `internal/persist/savebuilder.go:87-94` `SessionState.Lights *world.Lights` /
  `AutomapView []uint8`, consumed at :420-421 by `fillSessionLights`/`fillSessionAutomap`;
- `internal/integration/import_export_parity_test.go:67` carries `game.dLight`,
  `game.dPreLight`, `game.AutomapView` in the OWNED set and feeds `Lights:
  p.state.Lights()` / `AutomapView: p.state.AutomapViewGrid()`.

THE ONE REMAINING GAP is the WINDOWED/DEMO LANE's export: `cmd/devilutionGo/lane_export.go:44-80
exportRequest` passes NO `Lights`, NO `AutomapView`, and NO `Words` (`PlayerRecord{Player:
laneHero(...), Mode: mode}` — the `Words` field is unset, so `_pAFNum`, the anim widths and
`_pBaseToBlk` export as the record's zero words). The owner string at
`internal/integration/tape_parity_test.go:247-248` is CORRECT and current: "the windowed/demo
wave (cmd/devilutionGo/lane_export.go passes no Lights/AutomapView)".

### Local research

- `cmd/devilutionGo/lane_export.go:44-80` — the request assembly; the three absent fields.
- `internal/integration/tape_parity_test.go:236-259` `deviationOwnerOf` — the three keys under
  the lane-export owner; `assertDeviationKeysStillDiffer` (:224-232) asserts the recorded
  deviation keys STILL differ, so closing them REQUIRES updating that list in the same commit.
- `persist/savebuilder.go:31-120` `SessionState` — the exact field names to set; the hero's
  `Words` come from the loaded block (`persist.DecodePlayerBlock` returns them) — the lane
  must carry the decoded words the way the integration pin's `pinSession` does.
- The `Words` gap's blast radius: the hero-entry byte classes (4/13/33) — the "destination
  words + tile" class owns the anim words; wiring `Words` may move that class's count.

### Online research

None needed.

### Scope — ONE worker chunk (2h)

Wire the lane's `exportRequest` to the session's lights, automap and the hero's decoded block
words; move the three grid keys from `deviationOwnerOf`'s lane-export row to the owned set in
`tape_parity_test.go`; the `Words` wiring carries the hero-entry class re-measurement.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — `exportRequest` today writes zeros for dPreLight and
      AutomapView. Check: `go test -count=1 -run TestLaneExportCarriesTheSessionLights
      ./cmd/devilutionGo/` RED before (the request's `PreLightGrid`/`AutomapView` are zero at a
      cell the session has lit/explored), GREEN after.
- [ ] `exportRequest` sets `Lights: l.state.Lights()` and `AutomapView: l.state.AutomapViewGrid()`
      (the same two calls the integration pin makes at import_export_parity_test.go:239-240).
      Check: the RED test asserts a known lit cell and a known explored cell land in the request.
- [ ] `exportRequest` sets `PlayerRecord.Words` from the hero's decoded block words (the lane
      carries them from hydrate the way `pinSession` does). Check:
      `-run TestLaneExportCarriesTheHeroBlockWords` asserts `_pAFNum` (the class row's action
      frame, 9 for sword+shield) lands in the composed block.
- [ ] `tape_parity_test.go`: `game.dLight`, `game.dPreLight`, `game.AutomapView` LEAVE
      `deviationOwnerOf`'s lane-export row and join the owned set; `assertDeviationKeysStillDiffer`
      no longer lists them. Check: `grep -n 'lane_export.go passes no' internal/integration/tape_parity_test.go`
      → 0 hits after; `go test -count=1 ./internal/integration -run TestTapeExportDiffersOnlyByTheNamedDeviations` → ok.
- [ ] The hero-entry byte classes are re-measured after the `Words` wiring: the "destination
      words + tile" class count (4) is updated to the measured value with the reason, or stays
      4 with the measurement recorded. Check: `go test -count=1 ./internal/integration -run
      TestLiveBootOracleHeroEntryIsByteEqual` → ok with the updated constant and a PoW row.
- [ ] Trace-hash protocol: the export is not on the trace path (no hash moves). Check: the two
      tape hashes unchanged — `go test -count=1 ./internal/integration -run
      'TestTapeReplayFoldsToTheCommittedTraceHash'` → ok with the committed literal.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 2h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — three field assignments in an existing
  request builder; no new helper unless the words carry needs one.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — mirror the integration pin's two calls; no
  new feeder.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — the lane already holds the session; no new
  dependency injection.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox over `exportRequest`; given/when/then.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the deviation-list edit is a
  deliberate close, named in the commit; never a silent drop.

## Libraries

Go stdlib only. ebiten untouched (export path only; no render change).

## Acceptance criteria

- [ ] lane_export passes the hydrated Lights/AutomapView (and Words where the span carries them) to the export request - RED first: the export row for a level with lights is empty before, populated after
- [ ] The exported artifact carries the light values the session holds (a diff vs the in-session state names zero missing rows)
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped)
