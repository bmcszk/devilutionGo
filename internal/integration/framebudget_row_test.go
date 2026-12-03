// The AC-3 scene-row runner (devilGo-ht4l): one measurement row per process.
//
// The retention that bounds every AC-3 measurement is a property of the PROCESS,
// not of the scene. Presenter.Draw uploads its index and shade textures with
// Image.WritePixels, and ebiten's graphics command queue keeps those buffers live
// until a running loop flushes them — there is no flush a caller outside RunGame
// can reach. Measured on the town scene in one process: the 32-frame p95 holds
// ~5 ms through ~192 cumulative presented frames, then climbs (frames 224-255
// measured 72.8 ms, frames 576-607 measured 162.0 ms) as the collector runs
// against the retained queue.
//
// One row presents frameSamples + frameWarmup = 136 frames, which fits that
// window. AC-3 has two rows, so measuring both in one process puts 272 presented
// frames into one series' window and the later row fails on the earlier row's
// retained queue rather than on its own frame cost (measured: 22-84 ms p95 on
// otherwise idle hardware, both rows, either order). Each row is therefore
// measured in its own process, which is the single-row window the merged gate was
// pinned inside.
//
// A row is measured in the runner class' passes (frameBudgetClass): the CI class
// runs 2 fresh processes and holds the row on any passing pass (measureRowPasses).
package integration_test

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The environment contract between a row's own process and the runner.
const (
	// rowEnv names the scene row the child process measures.
	rowEnv = "DEVILUTIONGO_FRAME_ROW"
	// rowChildTest is the child test name; the parent runs exactly this one.
	rowChildTest = "TestM1FrameRowChild"
	// rowReportPrefix starts the child's one report line.
	rowReportPrefix = "frame-row p95 "
)

// The committed series the local class' budget is derived from (devilGo-p4lw).
const (
	// localBaselineFixture is the committed local baseline series: one row per
	// child run — quiet (N=20 per scene row) then loaded (N=10 per row, nproc-4
	// busy cores) — each carrying that run's total, world and present p95.
	localBaselineFixture = "../testdata/framebudget/local_baseline.tsv"
	// localBaselineQuiet and localBaselineLoaded name the two runner states a
	// series row carries. Only the quiet rows feed the derivation; the loaded
	// rows are the evidence half, showing what a co-tenant costs the same gate.
	localBaselineQuiet  = "quiet"
	localBaselineLoaded = "loaded"
	// localBaselineFields is the width of a series data row: row, state, total
	// p95, world p95, present p95, the three figures in milliseconds.
	localBaselineFields = 5
	// localBudgetFactor is the LOCAL class' budget factor: the measured quiet p95
	// plus half again for day-to-day scheduler variance. It is a class ratio like
	// the CI class' 1.6 — fixed rather than fitted. A wave that tunes it to make
	// the gate green has stopped deriving and started choosing.
	localBudgetFactor = 1.5
	// localWorldCeilingMillis is the STOP ceiling the series must clear before any
	// derivation: 3 x 4.7ms = 14.1ms, where 4.7 is the highest recorded local world
	// p95 of the 2026-11-27 record (4.016ms cathedral local run, 4.691ms town; the
	// prcc PoW records 4.416-4.476ms), rounded up. The world stage is pure CPU, so
	// a quiet box that rasterises the committed layout 3x slower than it did then
	// is a box problem — a co-tenant or a CPU-side regression — not a budget to
	// raise.
	localWorldCeilingMillis = 3 * 4.7
	// budgetDerivationToleranceMillis is how far the pinned constant may sit from
	// the series' derivation: half the 0.01ms the protocol states the agreement
	// to, so a single 0.01ms move of either side is caught.
	budgetDerivationToleranceMillis = 0.005
)

// localBaselineRow is one committed baseline series row: the scene row and state
// the child measured, with that child's own p95 table in milliseconds.
type localBaselineRow struct {
	row     string
	state   string
	total   float64
	world   float64
	present float64
}

// rowPass is one scripted child pass: its combined output and its exit error.
type rowPass struct {
	output string
	err    error
}

// rowPassesCase is one scripted pass-rule case: how many passes the class asks for,
// the child's passes in order, and the verdict, text and pass count it must earn.
type rowPassesCase struct {
	name     string
	passes   int
	script   []rowPass
	wantErr  bool
	wantText []string
	notWant  []string
	wantRuns int
}

// TestM1FrameRowChild measures the row $DEVILUTIONGO_FRAME_ROW names and asserts
// that row's budget. It is the child half of measureRowInOwnProcess and skips
// without the variable, so a plain package run cannot measure a row here and
// quietly admit the retained queue.
func TestM1FrameRowChild(t *testing.T) {
	// given the row label this process was started to measure
	label := os.Getenv(rowEnv)
	if label == "" {
		t.Skip("row child: run through measureRowInOwnProcess")
	}

	name, build, ok := sceneRowFor(label)
	if !ok {
		t.Fatalf("row child: %q names no AC-3 scene row", label)
	}

	samples := budgetSamples()

	// when the row's whole pipeline is sampled frame by frame
	times := measureFrames(build(t), samples)

	// then the row holds this runner class' budget and reports its table
	assertFrameBudgetPin(t, name, samples, frameBudgetClass(), times)

	t.Logf("%s%q: %s", rowReportPrefix, name, stageTable(times))
}

// TestMeasureRowPassesFirstPassThatHolds pins the pass rule the CI class relies on:
// a row holds as soon as one pass holds it, and fails only when every pass missed,
// quoting each. The pre-fix parent (fail on the first failing child) reds the
// fail-then-pass case, so this test is the pin that fix earns.
func TestMeasureRowPassesFirstPassThatHolds(t *testing.T) {
	// when
	subtests := rowPassesCases()
	// then
	for _, test := range subtests {
		t.Run(test.name, func(t *testing.T) {
			checkRowPassesCase(t, test)
		})
	}
}

// TestLocalBudgetIsDerivedFromTheCommittedSeries pins the local class' budget to
// the committed series instead of to a declared number: the constant is the
// protocol's output — max(16.67, ceil10(quiet total p95 highest over both scene
// rows x 1.5)) — and the series must clear the STOP ceiling before it is allowed
// to move the pin at all.
//
// The test reds if either side drifts: a constant that stops matching the
// committed series, or a fixture that smuggles a loaded box past the gate. The
// 16.67 floor means a quiet box measuring under ~11.1ms leaves the pin where the
// declared 60 fps frame time put it, and the derivation is then the evidence for
// that floor rather than a cause to move it.
func TestLocalBudgetIsDerivedFromTheCommittedSeries(t *testing.T) {
	// given the committed baseline series, both states per scene row
	series := readLocalBaseline(t)
	baselineStates(t, series)

	// when the local budget is derived from its quiet rows, STOP rule first
	derived := derivedLocalBudget(t, series)

	// then the pinned constant is that derivation, floored at the declared frame time
	want := math.Max(16.67, derived)
	if gap := math.Abs(budgetFrameMillis - want); gap > budgetDerivationToleranceMillis {
		t.Fatalf("budgetFrameMillis = %.3fms, want max(16.67, ceil10(quiet total p95 x %.1f)) = %.3fms "+
			"(the series derives %.1fms, from %s): a budget that stops matching its measured series "+
			"is a chosen number", budgetFrameMillis, localBudgetFactor, want, derived, localBaselineFixture)
	}

	logBaselineSpread(t, series)

	t.Logf("local budget %.3fms = max(16.67, derived %.1fms), from %d committed child runs",
		budgetFrameMillis, derived, len(series))
}

// measureRowInOwnProcess measures one AC-3 row in the child processes the runner
// class asks for and returns the p95 table of a pass that held the row's budget. A
// row fails the parent only when every pass missed it, with each missed pass's own
// failure text and stage table quoted, so the process boundary cannot hide a
// regression while one stalled process window cannot red the row.
func measureRowInOwnProcess(t *testing.T, label string) string {
	t.Helper()

	table, err := measureRowPasses(label, frameBudgetClass().passes, rowChildProcess(t, label))
	if err != nil {
		t.Fatalf("%v", err)
	}

	return table
}

// rowChildProcess starts one child process told to measure the row label names and
// returns its combined output, logging the p95 table it reported so a passing run's
// log carries every pass' figure, not only the pass that held the row.
func rowChildProcess(t *testing.T, label string) func() (string, error) {
	t.Helper()

	return func() (string, error) {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^"+rowChildTest+"$", "-test.v")
		cmd.Env = append(os.Environ(), rowEnv+"="+label)

		out, err := cmd.CombinedOutput()

		if table, ok := rowReport(string(out), label); ok {
			t.Logf("%s row pass p95 over %d frames: %s", label, budgetSamples(), table)
		}

		return string(out), err
	}
}

// measureRowPasses measures one row by running runChild once per pass and holds the
// row when any pass exits clean and reports its p95 table. It fails only when every
// pass missed, quoting each: a stall lives in one process window, a real regression
// slows all of them.
func measureRowPasses(label string, passes int, runChild func() (string, error)) (string, error) {
	held := ""
	failures := make([]string, 0, passes)

	for pass := 1; pass <= passes; pass++ {
		output, err := runChild()
		if err == nil {
			if table, ok := rowReport(output, label); ok {
				held = table

				continue
			}
		}

		failures = append(failures, rowPassFailure(pass, passes, label, output, err))
	}

	if held != "" {
		return held, nil
	}

	return "", fmt.Errorf("%s row: %d passes, every pass missed:\n%s", label, passes, strings.Join(failures, "\n\n"))
}

// rowPassFailure is one missed pass' text: the child's exit error and output, or the
// missing table when it exited clean. The pass prefix is left off a single pass so
// the local class reports exactly what it reported before.
func rowPassFailure(pass, passes int, label, output string, err error) string {
	prefix := ""
	if passes > 1 {
		prefix = fmt.Sprintf("pass %d/%d: ", pass, passes)
	}

	if err != nil {
		return fmt.Sprintf("%s%s row process failed: %v\n%s", prefix, label, err, output)
	}

	return fmt.Sprintf("%s%s row process reported no p95 table:\n%s", prefix, label, output)
}

// rowPassesCases is the scripted pass-rule matrix: the fail-then-pass walk the rule
// exists for, the all-missed walk that must still fail, the clean-exit-without-table
// walk, and the local single pass whose text must not change.
func rowPassesCases() []rowPassesCase {
	stalled := missedRowPass()
	held := heldRowPass()

	return []rowPassesCase{
		{
			name:     "a second pass holds the row the first pass missed",
			passes:   2,
			script:   []rowPass{stalled, held},
			wantText: []string{"world 15.412"},
			notWant:  []string{"pass 1/", "27.195ms"},
			wantRuns: 2,
		},
		{
			name:     "a row every pass missed fails with every pass quoted",
			passes:   2,
			script:   []rowPass{stalled, stalled},
			wantErr:  true,
			wantText: []string{"pass 1/2:", "pass 2/2:", "27.195ms", "world 22.777", "present 5.169"},
			wantRuns: 2,
		},
		{
			name:     "a clean pass without a table does not hold the row",
			passes:   2,
			script:   []rowPass{{output: "=== RUN   TestM1FrameRowChild\n"}, held},
			wantText: []string{"world 15.412"},
			notWant:  []string{"pass 1/"},
			wantRuns: 2,
		},
		{
			name:     "the local single pass keeps the unfixed failure text",
			passes:   1,
			script:   []rowPass{stalled},
			wantErr:  true,
			wantText: []string{"town row process failed: exit status 1", "27.195ms"},
			notWant:  []string{"pass 1/"},
			wantRuns: 1,
		},
	}
}

// heldRowPass is a child pass that held the town row: its own report line, verbatim.
func heldRowPass() rowPass {
	return rowPass{output: "=== RUN   TestM1FrameRowChild\n" +
		"    " + rowReportPrefix + `"` + townRowLabel + `": world 15.412 panel 0.008 text 0.051 present 1.060` + "\n"}
}

// missedRowPass is a child pass that missed the town row: the child's own budget
// failure, verbatim, with the non-zero exit that carries it.
func missedRowPass() rowPass {
	return rowPass{
		output: "    town_test.go:1: town row: frame pipeline p95 = 27.195ms over 128 frames, " +
			"budget 26.672ms (CI runner): world 22.777 panel 0.008 text 0.051 present 5.169\n",
		err: errors.New("exit status 1"),
	}
}

// checkRowPassesCase runs one scripted case through the pass rule and asserts its
// verdict, the text a reviewer reads and how many passes it was allowed to run.
func checkRowPassesCase(t *testing.T, test rowPassesCase) {
	t.Helper()

	// given a row measured over the class' passes, scripted pass by pass
	runChild, runs := scriptedRowChild(t, test.script)

	// when the parent applies the pass rule
	table, err := measureRowPasses(townRowLabel, test.passes, runChild)

	// then the rule's verdict, text and pass count are the ones it owes
	if got := err != nil; got != test.wantErr {
		t.Fatalf("measureRowPasses error = %v, wantErr %v", err, test.wantErr)
	}

	text := table
	if err != nil {
		text = err.Error()
	}

	checkRowPassesText(t, text, test.wantText, test.notWant)

	if *runs != test.wantRuns {
		t.Fatalf("child ran %d passes, want %d", *runs, test.wantRuns)
	}
}

// checkRowPassesText asserts the pieces the rule's text must carry and must not.
func checkRowPassesText(t *testing.T, text string, want, notWant []string) {
	t.Helper()

	for _, piece := range want {
		if !strings.Contains(text, piece) {
			t.Fatalf("measureRowPasses text %q does not carry %q", text, piece)
		}
	}

	for _, piece := range notWant {
		if strings.Contains(text, piece) {
			t.Fatalf("measureRowPasses text %q carries %q", text, piece)
		}
	}
}

// scriptedRowChild returns a child runner that answers with the scripted passes in
// order and the count of passes it was asked for.
func scriptedRowChild(t *testing.T, script []rowPass) (func() (string, error), *int) {
	t.Helper()

	runs := 0

	return func() (string, error) {
		if runs >= len(script) {
			t.Fatalf("child ran past the scripted %d passes", len(script))
		}

		pass := script[runs]
		runs++

		return pass.output, pass.err
	}, &runs
}

// sceneRowFor resolves a row label to its name and scene builder.
func sceneRowFor(label string) (string, func(testing.TB) *frameScene, bool) {
	for _, row := range frameRows() {
		if row.label == label {
			return row.label, row.build, true
		}
	}

	return "", nil, false
}

// rowReport picks the p95 table one child reported for label.
func rowReport(output, label string) (string, bool) {
	prefix := rowReportPrefix + fmt.Sprintf("%q: ", label)

	for _, line := range strings.Split(output, "\n") {
		// the child's t.Logf line carries the -test.v log prefix, so the marker is
		// located rather than matched at the start
		start := strings.Index(line, prefix)
		if start < 0 {
			continue
		}

		return strings.TrimSpace(line[start+len(prefix):]), true
	}

	return "", false
}

// derivedLocalBudget is the protocol's derivation over the committed series: the
// STOP rule runs first — a series whose quiet world p95 breaches the ceiling is a
// loaded box, and no budget is derived from it — then the highest quiet total p95
// over the two scene rows, half again, rounded up to 0.1ms.
func derivedLocalBudget(t *testing.T, series []localBaselineRow) float64 {
	t.Helper()

	if worst := baselineRowP95(t, series, worldMillis); worst > localWorldCeilingMillis {
		t.Fatalf("baseline series STOP: quiet world p95 = %.3fms > %.1fms (3 x 4.7ms): the box was not "+
			"quiet, so the local class' budget is not re-pinned from this series", worst, localWorldCeilingMillis)
	}

	return ceilToTenMillis(baselineRowP95(t, series, totalMillis) * localBudgetFactor)
}

// baselineRowP95 is the highest quiet-state p95 over the two scene rows of one
// column: the derivation reads the total, the STOP rule reads the world.
func baselineRowP95(t *testing.T, series []localBaselineRow, column func(localBaselineRow) float64) float64 {
	t.Helper()

	worst := 0.0
	for _, label := range []string{cathedralRowLabel, townRowLabel} {
		quiet := localBaselineRows(series, label, localBaselineQuiet)
		if len(quiet) == 0 {
			t.Fatalf("baseline series %s carries no %s %s row", localBaselineFixture, localBaselineQuiet, label)
		}

		worst = math.Max(worst, baselineP95(quiet, column))
	}

	return worst
}

// baselineStates asserts the series carries both runner states for both scene
// rows: the quiet rows the derivation reads and the loaded rows it cites as the
// evidence half.
func baselineStates(t *testing.T, series []localBaselineRow) {
	t.Helper()

	for _, label := range []string{cathedralRowLabel, townRowLabel} {
		for _, state := range []string{localBaselineQuiet, localBaselineLoaded} {
			if len(localBaselineRows(series, label, state)) == 0 {
				t.Fatalf("baseline series %s carries no %s %s row", localBaselineFixture, state, label)
			}
		}
	}
}

// logBaselineSpread writes the series' spread: per scene row the quiet total
// median and p95 the derivation comment quotes, the world p95 the STOP rule reads,
// the present split beside them, and the loaded total p95.
func logBaselineSpread(t *testing.T, series []localBaselineRow) {
	t.Helper()

	for _, label := range []string{cathedralRowLabel, townRowLabel} {
		quiet := localBaselineRows(series, label, localBaselineQuiet)
		loaded := localBaselineRows(series, label, localBaselineLoaded)

		t.Logf("%s: quiet n=%d total median %.3fms p95 %.3fms; world p95 %.3fms; present p95 %.3fms; "+
			"loaded n=%d total p95 %.3fms", label, len(quiet),
			baselineMedian(quiet, totalMillis), baselineP95(quiet, totalMillis),
			baselineP95(quiet, worldMillis), baselineP95(quiet, presentMillis),
			len(loaded), baselineP95(loaded, totalMillis))
	}
}

// totalMillis, worldMillis and presentMillis are the series columns the derivation
// and the STOP rule read.
func totalMillis(row localBaselineRow) float64 { return row.total }

// worldMillis is the pure-CPU stage: the one a co-tenant inflates.
func worldMillis(row localBaselineRow) float64 { return row.world }

// presentMillis is the palette-present stage.
func presentMillis(row localBaselineRow) float64 { return row.present }

// baselineP95 is one column's p95 over the rows, through the gate's own
// nearest-rank rule: the committed figures are 0.001ms-exact, so the round trip
// through time.Duration re-derives them the way the child measured them, with no
// interpolation of its own.
func baselineP95(rows []localBaselineRow, column func(localBaselineRow) float64) float64 {
	series := make([]time.Duration, len(rows))
	for i, row := range rows {
		series[i] = time.Duration(math.Round(column(row)*1000)) * time.Microsecond
	}

	return p95(series)
}

// baselineMedian is one column's median over the rows: the spread figure the
// derivation comment quotes beside the p95, so one lucky run cannot pass for the
// class' centre.
func baselineMedian(rows []localBaselineRow, column func(localBaselineRow) float64) float64 {
	values := make([]float64, len(rows))
	for i, row := range rows {
		values[i] = column(row)
	}

	slices.Sort(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}

	return (values[middle-1] + values[middle]) / 2
}

// ceilToTenMillis rounds a millisecond figure up to the next 0.1ms, the
// precision the protocol states its derivation to.
func ceilToTenMillis(value float64) float64 {
	return math.Ceil(value*10) / 10
}

// localBaselineRows selects the series rows of one scene row in one runner state.
func localBaselineRows(series []localBaselineRow, label, state string) []localBaselineRow {
	selected := make([]localBaselineRow, 0, len(series))
	for _, row := range series {
		if row.row == label && row.state == state {
			selected = append(selected, row)
		}
	}

	return selected
}

// readLocalBaseline reads the committed baseline series: '#'-commented header
// rows are skipped, then one data row per child run of row, state, total p95,
// world p95 and present p95 in milliseconds.
func readLocalBaseline(tb testing.TB) []localBaselineRow {
	tb.Helper()

	file, err := os.Open(localBaselineFixture)
	if err != nil {
		tb.Fatalf("open baseline series %s: %v", localBaselineFixture, err)
	}

	defer func() { _ = file.Close() }()

	rows, err := scanLocalBaseline(file)
	if err != nil {
		tb.Fatalf("read baseline series %s: %v", localBaselineFixture, err)
	}

	if len(rows) == 0 {
		tb.Fatalf("baseline series %s carries no data rows", localBaselineFixture)
	}

	return rows
}

// scanLocalBaseline parses a series stream: '#'-commented header lines and blank
// lines are skipped, every other line is one child run.
func scanLocalBaseline(input io.Reader) ([]localBaselineRow, error) {
	rows := make([]localBaselineRow, 0, 64)
	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		row, err := parseLocalBaselineRow(line)
		if err != nil {
			return nil, err
		}

		rows = append(rows, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan series: %w", err)
	}

	return rows, nil
}

// parseLocalBaselineRow parses one tab-separated series row.
func parseLocalBaselineRow(line string) (localBaselineRow, error) {
	fields := strings.Split(line, "\t")
	if len(fields) != localBaselineFields {
		return localBaselineRow{}, fmt.Errorf("row %q has %d fields, want %d", line, len(fields), localBaselineFields)
	}

	values := make([]float64, 0, localBaselineFields)
	for _, field := range fields[2:] {
		value, err := strconv.ParseFloat(strings.TrimSpace(field), 64)
		if err != nil {
			return localBaselineRow{}, fmt.Errorf("row %q: parse %q: %w", line, field, err)
		}

		values = append(values, value)
	}

	return localBaselineRow{
		row:     strings.TrimSpace(fields[0]),
		state:   strings.TrimSpace(fields[1]),
		total:   values[0],
		world:   values[1],
		present: values[2],
	}, nil
}
