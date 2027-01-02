---
# devilGo-8qj7
title: the reference hero per-tick track from an upstream reference-tape run
status: completed
type: task
priority: high
created_at: 2027-01-02T15:59:40Z
updated_at: 2027-01-02T16:59:27Z
parent: devilGo-nxxo
---

# The reference hero per-tick track from an upstream reference-tape run

## Problem (measured)

The goal7 fidelity waves are stuck in a guess-measure-revert loop: every combat or pickup wiring
piece moves the hero's trajectory, a recorded press then resolves the sarcophagus at {47,72},
the faithful operate activates dormant monster id 4 (seed 1893935951), and the u3sm guard reverts
the piece. Measured per-unit divergence rows: the HeroView unit armed the operate at tick 3314
(hero {45,69}, cursor {48,71}) and the weapon unit at tick 3438 (hero {43,70})
(herocombat-result.md:104-108, :152-155); the census variant armed at t3405 with hero {47,71}
(liveboot_id4_census_test.go variant run). The port census measures the port's own per-tick
behavior, but the REFERENCE's own per-tick hero trajectory exists in no committed artifact: the
reference save holds the end state only. So the waves cannot answer "where does the port's hero
track first leave the reference's track", and each new piece is guessed. This bean owns the
instrument that produces the reference track and the port-side test that names the first
divergence tick and row.

## Root cause (triaged 2027-01-02, read-only research at upstream pin e1ad0c2b6c)

The instrument is feasible and the input bytes are already proven identical. Evidence, upstream at
pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2 (read via git show, anchor clone clean):

- Demo replay: `--demo <#>` / `--timedemo` drive demo::InitPlayBack (diablo.cpp:1031-1033, :1204,
  parser DiabloParseFlags :1068); the tape file is `<pref>/demo_<n>.dmo` with a version byte, LE32
  gSaveNumber and a settings block (engine/demomode.cpp:511-524, :41 Version=3, ReadSettings
  :141-185). The boot save path is built from gSaveNumber (pfile.cpp:80-94); the end-state
  reference is `demo_<n>_reference_<prefix><n>.sv` (pfile.cpp:657-663, :665-680) and CompareSaves
  byte-compares hero, game, additionalMissiles and level members (pfile.cpp:476-524).
- Headless runner: upstream's own gtest test/timedemo_test.cpp:33-108 sets HeadlessMode = true
  (:76), loads the tape, boots spawn_0.sv, runs StartGame(false, true) (:92, diablo.cpp:2686-2723
  full RunGameLoop), and asserts pfile_compare_hero_demo (:94). gtest main sets HeadlessMode for
  all tests (test/main.cpp:83). Fixtures are copied into the build tree by test/Fixtures.cmake
  (timedemo/WarriorLevel1to2 files plus memory_map field maps). MPQs resolve from the binary dir,
  pref/config dirs, XDG dirs or PWD (engine/assets.cpp:447-508; paths.cpp:96-99).
- Per-tick loop and rows: in demo mode one GameLogic call = one game tick (game_loop
  diablo.cpp:3491-3505 breaks after one iteration; GetRunGameLoop demomode.cpp:679-733 returns
  true per GameTick; the simulated clock is LogicTick*50, demomode.cpp:985 via utils/timer.cpp:13).
  The dump patch logs at the END of GameLogic (diablo.cpp:1523-1569): tick, MyPlayer
  position.tile and position.future (player.h:303), `_pmode` as NAME (player.h:260, PLR_MODE
  :109-124), destAction as NAME plus destParam1..4 (player.h:263-267), and the press-resolved
  cursor tile plus cursor object id.
- Byte identity, measured this pass: the port's boot save hex decodes byte-identical to upstream's
  test/fixtures/timedemo/WarriorLevel1to2/spawn_0.sv (574799 bytes, sha256
  7a16077788921e9866f8762b76133d68fb973ae9183a488d96f399aed051cd43); the reference save hex
  decodes byte-identical to demo_0_reference_spawn_0.sv (sha256
  78c0708ab632c23abfdd5ed75d633aafcf2777c6738dd300e38a170ca6c95597); the port tape decodes to
  79012 bytes (sha256 d67b63989bf2a5c5a3ad648d70e824f0ba0222c5c11cd3e439669c3b8a20787b) which
  equal upstream's demo_0.dmo except ONE settings byte at offset 22 (randomizeQuests: port 0,
  upstream fixture 1). The port decoder declares the same v3 format with demomode.cpp cites
  (internal/engine/demo/format.go:1, :11-13, :19, :146-148).
- Port side: the shared lane harness carries the hook seams the new test binds (tapeLaneHooks
  internal/integration/tape_parity_test.go:126-128, replayTheTapeWith :305, newTapeLaneWith :343,
  registerTapeHandlers :418); the census internal/integration/liveboot_id4_census_test.go is the
  sibling shape (package integration_test, test-only, env-gated variant switch). The port's hero
  Mode enum numbers differ from upstream PLR_MODE (internal/game/entities/player.go:9-13 vs
  player.h:109-124), so the manifest maps by name.
- Divergence is a measured fact, not a hypothesis: on the baseline the live replay matches the
  reference save in 87 of 88 monster survivors with hero-entry bytes already off by 13
  (combat-result.md:16-19, :88-90), so the port's per-tick track leaves the reference's track
  somewhere and the instrument's job is to name the first tick and row.

## Scope

Two slices, one worker run, cut from the combat branch; split into two workers is allowed, slice 2
is blocked by slice 1.

1. Upstream dump slice (throwaway upstream worktree): add a worktree off the upstream pin
   (anchor clone stays clean), apply the env-gated GameLogic TSV patch (about 40 lines), build
   with BUILD_TESTING=ON, symlink DIABDAT.MPQ next to the test binary, replace the copied
   demo_0.dmo fixture with the decode of the port's internal/testdata/demo/demo_0.dmo.hex, run
   Timedemo.WarriorLevel1to2, and collect the per-tick dump for all 4853 game ticks. Record the
   run's end-state comparison outcome (Same or Difference, with message) either way.
2. Port manifest + track-diff slice (test-only, sibling of the census): commit the normalized
   reference track as a manifest fixture (one TSV row per tick, the columns above, names not
   numbers, provenance header naming the pin and the tape sha), and add the integration test that
   replays the live-boot tape through the shared lane hooks, decodes both sides, and asserts the
   first divergence tick and row. The test ships with mutation-proof evidence, not logs.

Estimate: 6h human dev

Out of scope (named residuals, owners unchanged):
- Every production fidelity piece stays with its bean: the HeroView unit and the weapon unit (the
  hero combat bean), the gold routing (the pickup bean). This bean lands no production Go change.
- Making the port track equal the reference track is successor waves' work; this bean only pins
  the first divergence and gives them the directed target.
- The upstream build toolchain (vcpkg, CMake, Ninja) is worker-time tooling, never a repo
  dependency or a game-repo file.
- Monster-target per-tick rows on the upstream side stay optional; the hero, destination and
  cursor rows are the bisect minimum (the port census already carries the monster side).

## Acceptance criteria

- [x] The upstream-side patch lives ONLY in a throwaway worktree of the upstream clone created
  from pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2; after the slice, `git -C
  ~/github/bmcszk/devilutionX status --porcelain` is empty and HEAD is still the pin. The game
  repo carries no C++ and no upstream code.
- [x] The dump run replays the PORT's tape bytes: the fixture demo_0.dmo fed to upstream is the
  decode of internal/testdata/demo/demo_0.dmo.hex (79012 bytes, sha256
  d67b63989bf2a5c5a3ad648d70e824f0ba0222c5c11cd3e439669c3b8a20787b), not upstream's fixture copy;
  the decode uses the documented xxd dump format (comment lines skipped), proven by byte count and
  sha in the wave log.
- [x] The dump covers the whole tape: one row per game tick, row count equals the port census's
  4853 game ticks; if the two counters disagree, the offset mapping is measured and recorded in
  the manifest provenance before any tick number is pinned.
- [x] The committed manifest (sibling of the census fixtures, testdata of the integration package)
  carries a provenance line naming the upstream pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2, the
  tape sha256 above, the run's end-state comparison outcome, and the mode/action NAME mapping
  (upstream player.h:109-124 and player.h:126+ vs port internal/game/entities/player.go:9-13).
- [x] The port-side track-diff test is RED-first, proven non-vacuous BEFORE the real row is
  pinned: run against a manifest whose first-divergence tick is deliberately wrong, it FAILS
  naming the correct first divergence tick and row; the RED tail is recorded verbatim in the wave
  log before the correct row lands.
- [x] On the landed tree the test PASSES asserting the measured divergence: the port replay's
  track leaves the reference manifest's track, and the assertion names the first divergence tick
  and the diverging row (both committed). A mutation probe (flip or truncate the manifest row)
  REDs it naming the mismatch; both tails are in the PoW.
- [x] No production change beyond the test fixture: the branch diff touches only
  internal/integration test files, the committed manifest, and a shared xxd decode helper if one
  is missing; no game-state shape changes, so no comparator is regenerated or weakened
  (tapePinTraceHash / tapePinPasses / tapePinGameTicks stay untouched).
- [x] Every input that succeeded before still succeeds: the existing integration suite (census OFF
  and ON, tape parity, oracle and fixture tests) passes unchanged on the landed tree; the only new
  failure allowed is the probe runs' recorded REDs, removed before pr-ready.
- [x] Gates on the touched packages: gofmt -l empty, go vet rc 0, scripts/lint.sh 0 issues, tails
  in the PoW; the divergence story and cites live in the wave log, not in code comments.

## Skills for coder

- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; intent functions, minimal diff, the comment law
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; smallest change that proves the instrument
- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go rules for the test and decode helper
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the given/when/then test shape
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; pin from bytes, committed fixture provenance, no comparator weakened
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; throwaway upstream worktree law, fixture byte-identity law, wave log appends per slice
- `~/.hermes/skills/coding-rules-notes/SKILL.md` - user amendments, read with coding-rules

## Libraries

- Go stdlib only for the manifest reader, the decode helper and the test (`testing`, `os`,
  `encoding/csv` or bufio, `strings`, `fmt`)
- No new dependency; a substitution is a defect (AGENTS.md dependency authority)
- The upstream build toolchain (cmake, ninja, vcpkg, g++) is worker-time tooling on the throwaway
  worktree, never a repo dependency of the game

## Triage

- 2027-01-02 triaged read-only by the reference-track triager (a brainer pass: research only, no
  code). Verdict and cites in .hermes/lane/goal7/triage-bodies/devilGo-8qj7.md. The draft's open
  questions were answered by measurement: the tape, boot save and reference save are upstream
  formats and the saves are byte-identical to upstream's fixtures at pin e1ad0c2b6c; the tape
  differs from upstream's fixture in exactly one settings byte (offset 22, randomizeQuests), so
  the reference run must replay the port's tape bytes. Headless is upstream's own timedemo gtest
  (HeadlessMode global), not a CLI flag or a dummy video driver; the dump patch in a throwaway
  upstream worktree is the decided instrument shape, and the manifest compares hero modes by NAME
  because the two engines' mode enum numbers differ.

## Proof of Work

Parent verification of the reference-track wave (2027-01-02), at branch head
f3ee0842 + the R1 repair commit:
- Test-only delta vs the stack base: `git diff --name-only bb70279f..HEAD` = the track test
  + the manifest (two new files); no production, `.beans/`, C++, or pin/comparator path.
- The manifest: 4904 lines (44 provenance/header + 4853 data rows), sha256 a118c47f...;
  the raw dump 4854 lines, sha256 7c0a1215...; the provenance header carries the pin, the
  tape sha256, the `HeroCompareResult::Same` outcome, the tick mapping (offset 0, the ESC
  pause rows 4732..4852) and the mode/action NAME mapping.
- Both tests PASS at HEAD (parent run): the track-diff test and the census OFF
  (hash 0x5f35a883cb819917 unchanged, 4853/4853).
- RED-first verified: the wrong-tick manifest RED names the computed tick and both rows;
  the truncation probe (parent re-run, 252-line cut) REDs at tick 201 with the zero
  reference row while naming the committed correct tick 203 rows; the manifest restored,
  sha256 re-verified, tree clean after.
- Measured divergence: ticks 0..202 identical; tick 203 the port attacks one tile early
  (port mode=Attack future {90,48} vs reference Walk future {91,48} with ACTION_ATTACKMON
  armed); first tile divergence tick 211 ({90,48} vs {91,48}); the successor directed
  target filed ("the hero attack start clears the destination one tile early (first track
  divergence tick 203)").
- The ESC pause finding recorded as an observation (upstream stops processing at tick 4732;
  the port treats the key as ClosePanels and keeps ticking); no port edit landed.
- Upstream side clean: the throwaway worktree removed, the anchor clone re-verified clean
  at pin e1ad0c2b6c (parent re-run: status empty, HEAD = the pin).
- Gates: gofmt empty, vet rc 0, lint 0 issues, the touched package suite green (17.4s),
  comment law (0 standalone comments, three given/when/then markers), the comparator
  enumeration 29 existing + 1 new fixture, no existing comparator touched, pins 4853/4853.
- Push verified: f3ee0842 == ls-remote; the R1 repair commit rides unpushed to the PR.
- Review: APPROVE (static) by the read-only brainer
  (.hermes/lane/goal7/track-review-result.md), no blocking finding; R1 fixed by the repair
  dispatch, R2/R3/R4 are PR-body wording (carried in the body).
Residual: the instrument's cursor-track columns diverge at tick 0 (the reference's
uninitialised mouse position) - recorded in the manifest and the PR body, a known
instrument boundary, not a defect.
