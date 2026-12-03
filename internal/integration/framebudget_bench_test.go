// The AC-3 frame budget (devilGo-prcc): a frame-timing benchmark over the whole
// frame pipeline at the parity scene, and the p95 pin that turns the measured
// budget into an asserted one.
//
// Measurement bound (measured, not assumed): Presenter.Draw uploads its index and
// shade textures with Image.WritePixels, and outside a running ebiten loop the
// graphics command queue retains both buffers (2.4 MB per presented frame) until a
// loop flushes it. Frame times are stable for the first few hundred frames and
// drift up after that (measured: 4.3 ms/frame at frames 0-128, 15 ms/frame at
// frames 450+). Every measurement here is therefore bounded to frameSamples frames
// on a freshly built scene, and a long `-bench` run is a comparative tool, not
// budget evidence. Fixing the retention is a render-lane change, not this gate's.
package integration_test

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bmcszk/devilutionGo/internal/render"
)

const (
	// shortSamples is the sample count -short mode measures: 32 frames is enough
	// for a stable nearest-rank p95 without making the smoke slow.
	shortSamples = 32
	// benchFrameBudget is the p95 budget the pin asserts, in milliseconds: the AC-3
	// 60 fps frame time. A frame that misses it drops the rate below 60 on the box
	// that produced it. The number is maintained on budgetFrameMillis' derivation
	// comment (the committed local baseline series), not here.
	benchFrameBudget = budgetFrameMillis
	// ciBudget is the p95 budget on a shared CI runner, in milliseconds: 16.67ms x
	// 1.6 = 26.672ms. The 1.6 is a RATIO of the CI runner class to the mid-hardware
	// budget - how much slower the shared runner runs - not a number re-derived from
	// a quiet afternoon's telemetry, so a date's sample does not move it and a real
	// regression (anything past ~26.7ms) still ranks.
	//
	// History. Calibration run 44656997769 (2026-11-20) measured 21.138ms p95 on the
	// cathedral row. Run 45728266581 (2026-11-25, PR #86, town row) measured
	// 27.195ms - 0.52ms past this budget - and the identical tree passed the same
	// gate on the documented re-run, so that red was runner wobble. Five same-day
	// master runs (2026-11-26, town p95) measured 13.124 / 13.141 / 14.014 / 15.412
	// / 15.985ms: the spike is not the class' centre. Re-deriving the budget from
	// them would make it a date-stamped magic number AND re-create the knife edge
	// (14.3ms x 1.6 = 22.9ms fails the spike harder; ~1.9 clears it by 0.005ms).
	// The knife edge was single-pass p95 against a runner that stalls for one process
	// window, so the gate now asserts the best of frameBudgetClass' passes (2 on CI)
	// and this value stands. Revisit on CI hardware changes.
	//
	// Re-check at the local re-pin (2026-12-03, devilGo-p4lw): the local budget did not
	// move — the committed series derives 12.0 ms, under the 16.67 ms floor — so this
	// product stands at 26.672 ms, still clear of the 21.138 ms calibration run. The
	// 27.195 ms spike remains 0.52 ms past it, which the two-pass rule above absorbs;
	// the budget is not widened for a spike the class' centre does not share.
	ciBudget = budgetFrameMillis * 1.6
	// cathedralRowLabel and townRowLabel name the two scene rows AC-3 measures: the
	// dungeon half and the town half. The milestone AC reads "60fps rendering of
	// town + dungeon", so both rows assert the same budget class through the same
	// pipeline.
	cathedralRowLabel = "cathedral"
	townRowLabel      = "town"
)

// budgetClass is one runner class's p95 budget: the milliseconds the pin asserts,
// the class name a failure message reports, and the number of child-process passes
// a row is measured in.
type budgetClass struct {
	label  string
	millis float64
	passes int
}

// frameRow is one scene row of the bench and the budget pins: the label every
// report names and the scene builder.
type frameRow struct {
	label string
	build func(testing.TB) *frameScene
}

// BenchmarkFramePipeline times the full frame pipeline at every AC-3 scene row:
// the world pass, the panel stage, the text stage and the palette presenter run
// in draw order, one frame per iteration, with one sub-benchmark per stage plus
// the total, per row. Each sub-benchmark builds its own scene, so its numbers are
// the scene's own and not the previous sub-benchmark's retained queue — but the
// queue is per process, so a multi-row run still drifts after the row-single
// window; `-bench 'BenchmarkFramePipeline/<row>/'` measures one row cleanly.
//
// The ns/op figures are comparative; the asserted budget is the p95 the pins
// measure (TestM1FrameBudgetP95 for the dungeon row, TestM1TownFrameBudgetP95 for
// the town row), which the benchmark also logs per stage.
func BenchmarkFramePipeline(b *testing.B) {
	b.ReportAllocs()

	for _, row := range frameRows() {
		b.Run(row.label, func(b *testing.B) {
			benchmarkFrameRow(b, row)
		})
	}
}

// TestM1FrameBudgetP95 pins AC-3's dungeon half: the full frame pipeline's p95
// frame time at the cathedral parity scene stays under the budget of the runner
// class it measures. The AC scopes the 16.67 ms 60 fps frame time to mid hardware,
// so the strict budget is the local baseline and a documented wider budget covers
// the shared CI runner class (frameBudgetClass).
//
// The series is sampled frameSamples times after frameWarmup warm-up frames, and
// the p95 is the nearest-rank value, so one scheduling spike cannot pass for a
// distribution. Short mode (-short) asserts the same budget over shortSamples. The
// row is measured in its own process (measureRowInOwnProcess): the graphics-queue
// retention that bounds the series is per process, so two rows in one process
// would measure each other's queue.
func TestM1FrameBudgetP95(t *testing.T) {
	// when the cathedral row is measured in its own process
	table := measureRowInOwnProcess(t, cathedralRowLabel)

	// then the row reported its per-stage table
	t.Logf("%s row p95 over %d frames: %s", cathedralRowLabel, budgetSamples(), table)
}

// TestM1FrameRowsHoldTheBudget is the AC-3 report the milestone AC reads: both
// scene rows — town and dungeon — measured through the same pipeline and asserting
// the same budget class, one process each, with their p95 tables side by side.
// Either row missing its budget fails here by name through the row runner.
func TestM1FrameRowsHoldTheBudget(t *testing.T) {
	// given the AC-3 scene rows
	rows := frameRows()

	// when every row is measured and asserted
	reports := make(map[string]string, len(rows))
	for _, row := range rows {
		reports[row.label] = measureRowInOwnProcess(t, row.label)
	}

	// then both rows are present, each with a reported total
	for _, row := range rows {
		table, ok := reports[row.label]
		if !ok || table == "" {
			t.Fatalf("%s row reported no p95 table", row.label)
		}
	}

	for _, row := range rows {
		t.Logf("%s row p95 over %d frames: %s", row.label, budgetSamples(), reports[row.label])
	}
}

// TestM1FramePipelineStagesAreNotEmpty pins that the pinned frame pipeline draws
// something: the world pass paints the layout, the panel stage paints its sheet,
// the text stage paints glyphs, and the surface handed to the palette pass carries
// a real spread of palette indices. A budget measured over a no-op pipeline would
// pass while proving nothing.
//
// The presented frame's colour readback needs a live ebiten loop (ReadPixels
// panics outside one), so the assertion stops at the index surface the presenter
// consumes.
func TestM1FramePipelineStagesAreNotEmpty(t *testing.T) {
	// given the parity scene and its pipeline
	scene := newFrameScene(t)
	stages := frameStages()

	// when every stage runs once in draw order
	clear(scene.surface.Pixels)

	painted := make(map[string]int, len(stages))
	before := make([]uint8, len(scene.surface.Pixels))

	for _, stage := range stages {
		copy(before, scene.surface.Pixels)
		stage.run(scene)

		painted[stage.name] = countChanged(before, scene.surface.Pixels)
	}

	// then the world, panel and text stages each changed the frame surface
	for _, name := range []string{stageWorld, stagePanel, stageText} {
		if painted[name] == 0 {
			t.Fatalf("%s stage changed 0 pixels of the frame, want a painted stage: %v", name, painted)
		}
	}

	// and the surface the palette pass resolves is not a flat fill
	if indices := distinctIndices(scene.surface); indices < 16 {
		t.Fatalf("frame surface carries %d distinct palette indices, want the layout's spread", indices)
	}

	t.Logf("pixels changed per stage: %v, distinct indices: %d", painted, distinctIndices(scene.surface))
}

// frameRows is the AC-3 scene matrix in report order.
func frameRows() []frameRow {
	return []frameRow{
		{label: cathedralRowLabel, build: newFrameScene},
		{label: townRowLabel, build: newTownFrameScene},
	}
}

// benchmarkFrameRow times one scene row: the pipeline total, then each stage on
// its own scene. The ns/op figures are comparative only: a `-bench` run of several
// rows accumulates past the per-process retention window measured in the file
// comment, so its p95 lines drift and its later rows are not budget evidence. The
// asserted budgets are the pins' (TestM1FrameBudgetP95, TestM1TownFrameBudgetP95),
// which measure each row in its own process.
func benchmarkFrameRow(b *testing.B, row frameRow) {
	b.Helper()

	b.Run("total", func(b *testing.B) {
		scene := row.build(b)
		// The p95 is measured first, on the fresh scene: it is the bounded sample
		// this gate pins, and b.Loop's own iteration count is the comparative ns/op.
		b.Logf("total p95 over %d frames: %.3fms", frameSamples, p95(measureFrames(scene, frameSamples).total))

		for b.Loop() {
			runFrame(scene, frameStages(), nil)
		}
	})

	for _, stage := range frameStages() {
		b.Run(stage.name, func(b *testing.B) {
			scene := row.build(b)
			b.Logf("%s p95 over %d frames: %.3fms", stage.name, frameSamples, p95(measureStage(scene, stage)))

			for b.Loop() {
				stage.run(scene)
			}
		})
	}
}

// assertFrameBudgetPin is the budget assertion every AC-3 scene row shares: the
// total p95 holds the runner class' budget, and so does every stage's own p95. A
// row that misses the budget fails by name with its whole stage table, so the
// failing row and stage are both in the message.
func assertFrameBudgetPin(t *testing.T, row string, samples int, budget budgetClass, times *frameTimes) {
	t.Helper()

	if got := p95(times.total); got >= budget.millis {
		t.Fatalf("%s row: frame pipeline p95 = %.3fms over %d frames, budget %.3fms (%s): %s",
			row, got, samples, budget.millis, budget.label, stageTable(times))
	}

	for name, series := range times.stages {
		if got := p95(series); got >= budget.millis {
			t.Fatalf("%s row: %s stage p95 = %.3fms over %d frames, budget %.3fms (%s): %s",
				row, name, got, samples, budget.millis, budget.label, stageTable(times))
		}
	}

	t.Logf("%s row: p95 over %d frames (budget %.3fms, %s): %s", row, samples, budget.millis,
		budget.label, stageTable(times))
}

// budgetSamples is the sample count this run measures: frameSamples, or
// shortSamples under -short.
func budgetSamples() int {
	if testing.Short() {
		return shortSamples
	}

	return frameSamples
}

// frameBudgetClass picks the budget of the runner class this process runs on: the
// declared mid-hardware baseline everywhere, the widened class where GitHub CI's
// own environment marks the runner. Both classes assert their own budget; neither
// branch skips the measurement.
//
// passes is how many child processes a row is measured in, the best of them holding
// the row. The CI class measures twice because a shared-runner stall hits a handful
// of frames in one process's window and does not recur in a fresh one, while a real
// regression carries into every pass. The mid-hardware box has no co-tenant wobble,
// so its single strict pass stands.
func frameBudgetClass() budgetClass {
	if os.Getenv("CI") == "true" {
		return budgetClass{label: "CI runner", millis: ciBudget, passes: 2}
	}

	return budgetClass{label: "mid hardware, 60 fps", millis: benchFrameBudget, passes: 1}
}

// countChanged counts the positions where two equal-length buffers differ.
func countChanged(before, after []uint8) int {
	changed := 0
	for i := range before {
		if before[i] != after[i] {
			changed++
		}
	}

	return changed
}

// distinctIndices counts the distinct palette indices a surface carries.
func distinctIndices(surface render.Surface) int {
	seen := make(map[uint8]struct{}, 256)
	for _, index := range surface.Pixels {
		seen[index] = struct{}{}
	}

	return len(seen)
}

// measureStage samples one stage alone over a frame the pipeline just drew: the
// per-stage number a sub-benchmark reports, with the same warm-up and sample count
// the pipeline pin uses.
func measureStage(scene *frameScene, stage frameStage) []time.Duration {
	runFrame(scene, frameStages(), nil)

	series := make([]time.Duration, 0, frameSamples)
	for range frameSamples {
		begin := time.Now()
		stage.run(scene)
		series = append(series, time.Since(begin))
	}

	return series
}

// stageTable renders the per-stage plus total p95 table.
func stageTable(times *frameTimes) string {
	table := make([]string, 0, len(frameStages())+1)
	for _, stage := range frameStages() {
		table = append(table, stage.name+"="+formatMillis(p95(times.stages[stage.name])))
	}

	table = append(table, "total="+formatMillis(p95(times.total)))

	return strings.Join(table, " ")
}

// formatMillis renders one millisecond figure with three decimals: the panel and
// text stages sit in the microseconds, so two decimals would report them as zero.
func formatMillis(value float64) string {
	return strconv.FormatFloat(value, 'f', 3, 64) + "ms"
}
