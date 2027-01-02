---
# devilGo-kkgs
title: 'Missiles+tileprops de-transliteration: tuple spies/args (findings 5-8)'
status: completed
type: task
priority: normal
created_at: 2026-10-23T16:10:39Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-gmtn
---

Scope (brainer audit findings 5-8):
1. missiles/collision_test.go:63-78,147-172 — rollArgs mirrors the C++ arg pack; put named want fields (toHit, minD, maxD, ...) on the case struct.
2. game/world/tileprops_test.go:180,199,226-253 — opaque [4]int tuples + gtest-fixture-named tests; use struct{from, to Point}-style named cases; keep upstream citations.
3. missiles/process_ii_test.go:28-29 and process_test.go:58-59 — [][4]int call-record spies; record named call structs (method + fields). Multi-tick tape rounds in process_test keep their when/then-per-tick labels (kc11 rule).

## Acceptance criteria
- [ ] No [4]int arg packs or [][4]int spies remain in the named files (grep 0)
- [ ] Case structs read in domain words; citations preserved
- [ ] All prior scenarios still covered; go test green in touched packages
- [ ] Gates: gofmt/vet/golangci-lint 0/test ok

## Libraries
- none new

## Skills for coder
- /home/blaze/.agents/skills/coding-rules/SKILL.md — read fully BEFORE acting
- /home/blaze/.agents/skills/ponytail/SKILL.md — read fully BEFORE acting
- /home/blaze/.agents/skills/go-dev/SKILL.md — read fully BEFORE acting
- /home/blaze/.agents/skills/port-parity-testing/SKILL.md — read fully BEFORE acting (idiom boundary governs)


## Triage
Brainer audit devilGo-cppaudit-1 findings 5-8 assigned here; parent grepped the tuple patterns live before flipping to todo. Named-struct replacements must preserve every recorded call and citation.


## Progress log
- 2026-10-23 claimed: pi dispatch starting (missiles+tileprops cluster, findings 5-8).

## Proof of Work

- rollArgs (C++ arg-pack mirror) -> rollWant (case-only fields) + rollCall (recorded) + fixedRoll() in collision_test.go; all 7 wantOneRoll call sites updated, keepOnCollision/damageType/shifted still asserted.
- tileprops_test.go: [4]int steps -> step{fromX,fromY,toX,toY}, [][2]int solids -> solidTile{x,y}; gtest-fixture tests stay as plain table tests calling CanStep inline; upstream citations preserved.
- process_ii_test.go / process_test.go: [][4]int/[][3]int spies -> changeLightCall{lid,x,y,radius}, addLightCall, lightOffsetCall named call structs; all assertions rewritten field-named, multi-tick tape when/then labels kept (kc11).
- Gates: gofmt -l (both dirs) empty; go vet both pkgs rc0; go test -count=1 both pkgs ok; golangci-lint run both: 0 issues. grep [4]int/[3]int in the four files: 0.


## Progress log
- 2026-10-23 pi sessions kkgs + kkgs-r2: rollArgs->rollWant, [4]int steps->step{fromX..toY}, solids->solidTile{x,y}, tuple spies->changeLightCall/addLightCall/monsterPair, wantLight tuples->missiles.TilePosition. Residue grep [2]uint/[4]int/[2]int across the four files = 0. Parent gates: gofmt 0, vet rc0, golangci-lint 0, go test 208 passed (missiles+world), build rc0. Commits cc1b4b4.

## Proof of Work
- gofmt -l (missiles, world) empty; go vet both pkgs rc0; golangci-lint 0 issues; go test 208 passed; go build ./... rc0.
- Parent diff re-read: named structs carry domain words; citations preserved; per-tick when/then labels intact in process_test tape rounds; recorded-call assertions present in both spies.
Residual: none.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
