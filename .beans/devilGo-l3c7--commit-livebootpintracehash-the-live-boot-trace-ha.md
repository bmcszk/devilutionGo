---
# devilGo-l3c7
title: Commit liveBootPinTraceHash (the live-boot trace hash is a log measurement, never a pin)
status: todo
type: task
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:09Z
parent: devilGo-1n0a
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-3; the standing
note since the ai-tick wave (objop N3, cursortgt N3, loadrng note 1). Every cite re-read from
disk at master `180968c` and PR #119 `67e9d72`.

### Root cause

The LIVE-BOOT replay (the PRE-demo `spawn_0.sv` + the 4853-tick tape, `replayTheLiveTape`)
pins kills / exp / gold / end tile / the three hero-entry byte classes (`liveboot_oracle_test.go`,
`liveboot_fixture_test.go:64-69`) but NOT its trace hash. The only committed trace literal is
`tapePinTraceHash` (tape_parity_test.go:63) — the REFERENCE-BOOT replay's. So a change that keeps
kills at the floor but reorders the live event stream (exactly the class the post-kill stream
order bean hunts) is INVISIBLE to the live-boot oracle. The live-boot hash exists only as a LOG
measurement: `0x4faf07c482ee81a9` (master, itemgen-result slice 4) and `0x5712e3dd965c6594`
(PR #119, clickpick-result slice 4); grep both literals + `liveBootPinTraceHash` over `*.go` →
ZERO committed hits on either tree.

### Local research

- `internal/integration/tape_parity_test.go:61-63,162-163` — `tapePinTraceHash` + its assertion;
  `timedemo_byteequal_test.go:233` the second consumer.
- `internal/integration/liveboot_oracle_test.go` — the live-boot pins (kills/exp/gold/tile/
  survivors/hero bytes); no hash row.
- `liveboot_fixture_test.go:64` `liveBootKills = 21` (master) / 22 (PR).

### Online research

None needed.

### Scope — ONE worker chunk, TINY (1h): one committed constant + one assertion

Add `liveBootPinTraceHash uint64` beside `liveBootKills` in `liveboot_fixture_test.go`, and
one assertion in the live-boot oracle run (the same shape as tape_parity_test.go:162-163).
The committed value is the PR #119 base's `0x5712e3dd965c6594` (the PR supersedes master's
`0x4faf07c482ee81a9`), so the bean lands ON the PR base or after it merges; the PoW records
OLD→NEW if the land-time value differs from the log measurement (the trace-hash protocol's
one-row form).

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — the live-boot run's hash is unpinned today. Check: add
      the assertion with a deliberately wrong constant →
      `go test -count=1 -run TestLiveBootOracle ./internal/integration/` RED
      ("trace hash = 0x…, want the committed 0x…"); then the measured constant → GREEN.
- [ ] `liveBootPinTraceHash` is committed in `liveboot_fixture_test.go` with a one-line doc
      naming the base it was measured on. Check:
      `grep -n 'liveBootPinTraceHash' internal/integration/liveboot_fixture_test.go` → ≥1 hit.
- [ ] The assertion lives in the live-boot oracle run beside the kills assertion. Check:
      `grep -n 'liveBootPinTraceHash' internal/integration/liveboot_oracle_test.go` → ≥1 hit;
      `go test -count=1 ./internal/integration -run 'TestLiveBootOracle'` → ok.
- [ ] The protocol row: the PoW states the literal, the base (PR #119 `67e9d72`), passes
      4853/4853, and OLD→NEW if the land-time value moved from the log's. Check: the PoW table
      has the row.
- [ ] Gates: `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/integration/` → ok.
- [ ] `Estimate: 1h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — one constant, one assertion; no comment
  beyond the base-naming doc line.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — the smallest possible change.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — repo pattern (the sibling `tapePinTraceHash`).
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — the RED is a wrong-constant run, dated.

## Libraries

Go stdlib only. ebiten untouched.

## Acceptance criteria

- [ ] liveBootPinTraceHash committed (0x5712e3dd965c6594 on the PR #119 base) + one assertion that the live trace folds to it
- [ ] The old-code RED recorded (the unpinned hash was invisible to the suite)
- [ ] gofmt + vet + the integration slice green


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

liveBootPinTraceHash pinned nowhere (grep 0); re-measure at land time, kills moved 21->22 so the old literal is stale
