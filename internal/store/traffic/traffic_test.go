package traffic

import (
	"errors"
	"math"
	"testing"
	"time"

	"dash/internal/model"
	pgtest "dash/internal/testutil/postgres"
)

func mustRule(t testing.TB, mode BillingCycleMode, day int, anchor string, loc *time.Location) cycleRule {
	t.Helper()
	rule, err := newCycleRule(mode, day, anchor, loc)
	if err != nil {
		t.Fatalf("newCycleRule() error = %v", err)
	}
	return rule
}

func mustCycle(t testing.TB, mode BillingCycleMode, day int, anchor string, loc *time.Location, ref time.Time) TrafficCycle {
	t.Helper()
	cycle, err := mustRule(t, mode, day, anchor, loc).at(ref)
	if err != nil {
		t.Fatalf("cycleRule.at() error = %v", err)
	}
	return cycle
}

func TestTrafficBytesAtKeepsSignedCounterBoundary(t *testing.T) {
	if got := trafficBytesAt(math.MaxInt64, 1, 1); got != math.MaxInt64 {
		t.Fatalf("trafficBytesAt(max, end) = %d, want %d", got, int64(math.MaxInt64))
	}
	if got := trafficBytesAt(math.MaxInt64, 0.5, 1); got < 0 {
		t.Fatalf("trafficBytesAt(max, midpoint) = %d", got)
	}
}

func TestBuildTrafficStatRejectsOverflow(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	_, err := buildTrafficStat(
		[]trafficBucket{{InBytes: math.MaxInt64, OutBytes: 1}},
		start,
		start.Add(trafficBucketSize),
		false,
		TrafficSnapshotProvisional,
		DirectionBoth,
		UsageBilling,
		false,
	)
	if !errors.Is(err, ErrTrafficDataOverflow) {
		t.Fatalf("buildTrafficStat() error = %v, want %v", err, ErrTrafficDataOverflow)
	}
}

func TestTrafficCycleCalendarMonth(t *testing.T) {
	loc := time.UTC
	ref := time.Date(2026, time.April, 26, 12, 0, 0, 0, loc)

	cycle := mustCycle(t, CycleCalendarMonth, 1, "", loc, ref)

	wantStart := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	if !cycle.Start.Equal(wantStart) || !cycle.End.Equal(wantEnd) {
		t.Fatalf("cycle = %s..%s, want %s..%s", cycle.Start, cycle.End, wantStart, wantEnd)
	}
	if cycle.BillingStartDay != 1 {
		t.Fatalf("billing day = %d, want 1", cycle.BillingStartDay)
	}
}

func TestTrafficCycleClampMonthEnd(t *testing.T) {
	loc := time.UTC
	ref := time.Date(2026, time.February, 15, 12, 0, 0, 0, loc)

	cycle := mustCycle(t, CycleClampMonthEnd, 31, "", loc, ref)

	wantStart := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.February, 28, 0, 0, 0, 0, time.UTC)
	if !cycle.Start.Equal(wantStart) || !cycle.End.Equal(wantEnd) {
		t.Fatalf("cycle = %s..%s, want %s..%s", cycle.Start, cycle.End, wantStart, wantEnd)
	}
}

func TestTrafficCycleWHMCSCompatible(t *testing.T) {
	loc := time.UTC
	ref := time.Date(2026, time.February, 15, 12, 0, 0, 0, loc)

	cycle := mustCycle(t, CycleWHMCS, 31, "2026-01-31", loc, ref)

	wantStart := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.March, 3, 0, 0, 0, 0, time.UTC)
	if !cycle.Start.Equal(wantStart) || !cycle.End.Equal(wantEnd) {
		t.Fatalf("cycle = %s..%s, want %s..%s", cycle.Start, cycle.End, wantStart, wantEnd)
	}

	ref = time.Date(2026, time.March, 15, 12, 0, 0, 0, loc)
	cycle = mustCycle(t, CycleWHMCS, 31, "2026-01-31", loc, ref)
	wantStart = time.Date(2026, time.March, 3, 0, 0, 0, 0, time.UTC)
	wantEnd = time.Date(2026, time.April, 3, 0, 0, 0, 0, time.UTC)
	if !cycle.Start.Equal(wantStart) || !cycle.End.Equal(wantEnd) {
		t.Fatalf("cycle = %s..%s, want %s..%s", cycle.Start, cycle.End, wantStart, wantEnd)
	}
}

func TestTrafficCycleWHMCSUsesAnchor(t *testing.T) {
	loc := time.UTC
	ref := time.Date(2026, time.February, 15, 12, 0, 0, 0, loc)

	cycle := mustCycle(t, CycleWHMCS, 30, "2026-01-30", loc, ref)

	wantStart := time.Date(2026, time.January, 30, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.March, 2, 0, 0, 0, 0, time.UTC)
	if !cycle.Start.Equal(wantStart) || !cycle.End.Equal(wantEnd) {
		t.Fatalf("cycle = %s..%s, want %s..%s", cycle.Start, cycle.End, wantStart, wantEnd)
	}
	if cycle.BillingStartDay != 30 {
		t.Fatalf("billing day = %d, want 30", cycle.BillingStartDay)
	}
	if cycle.BillingAnchorDate != "2026-01-30" {
		t.Fatalf("anchor = %q, want 2026-01-30", cycle.BillingAnchorDate)
	}
}

func TestNewCycleRuleRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		mode   BillingCycleMode
		day    int
		anchor string
		loc    *time.Location
	}{
		{name: "mode", mode: "unknown", day: 1, loc: time.UTC},
		{name: "day", mode: CycleClampMonthEnd, day: 0, loc: time.UTC},
		{name: "location", mode: CycleCalendarMonth, day: 1},
		{name: "calendar fields", mode: CycleCalendarMonth, day: 2, loc: time.UTC},
		{name: "WHMCS anchor", mode: CycleWHMCS, day: 31, loc: time.UTC},
		{name: "WHMCS day", mode: CycleWHMCS, day: 31, anchor: "2026-01-30", loc: time.UTC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := newCycleRule(tt.mode, tt.day, tt.anchor, tt.loc); err == nil {
				t.Fatal("newCycleRule() error = nil")
			}
		})
	}
}

func TestSplitTrafficSamplesAcrossBuckets(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 4, 0, 0, time.UTC)
	end := time.Date(2026, time.April, 1, 0, 9, 0, 0, time.UTC)

	samples := splitTrafficSamplesWindow(7, "eth0", start, end, start, end, 300, 600)

	if len(samples) != 2 {
		t.Fatalf("samples = %d, want 2", len(samples))
	}
	wantBuckets := []time.Time{
		time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.April, 1, 0, 5, 0, 0, time.UTC),
	}
	wantIn := []int64{60, 240}
	wantOut := []int64{120, 480}
	var inTotal int64
	var outTotal int64
	for i, sample := range samples {
		if !sample.Bucket.Equal(wantBuckets[i]) {
			t.Fatalf("sample %d bucket = %s, want %s", i, sample.Bucket, wantBuckets[i])
		}
		if sample.InBytes != wantIn[i] || sample.OutBytes != wantOut[i] {
			t.Fatalf("sample %d bytes = %d/%d, want %d/%d", i, sample.InBytes, sample.OutBytes, wantIn[i], wantOut[i])
		}
		inTotal += sample.InBytes
		outTotal += sample.OutBytes
	}
	if inTotal != 300 || outTotal != 600 {
		t.Fatalf("totals = %d/%d, want 300/600", inTotal, outTotal)
	}
	for i, sample := range samples {
		if !sample.Valid {
			t.Fatalf("sample %d should be valid", i)
		}
	}
}

func TestMergeTrafficUsagePairClampsToWindowEnd(t *testing.T) {
	start := time.Date(2026, time.April, 1, 6, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	prev := trafficUsageNICRow{
		ServerID:    7,
		Iface:       "eth0",
		CollectedAt: start.Add(-time.Minute),
	}
	current := trafficUsageNICRow{
		ServerID:    7,
		Iface:       "eth0",
		CollectedAt: start.Add(10 * time.Minute),
		BytesRecv:   1100,
		BytesSent:   2200,
	}
	usage := map[trafficUsageKey]*trafficUsageAccumulator{}
	progress := map[trafficUsageKey]time.Time{}

	if err := mergeTrafficUsagePair(
		usage,
		progress,
		mustRule(t, CycleCalendarMonth, 1, "", time.UTC),
		start,
		end,
		prev,
		current,
	); err != nil {
		t.Fatalf("mergeTrafficUsagePair() error = %v", err)
	}

	if len(usage) != 1 {
		t.Fatalf("usage rows = %d, want 1", len(usage))
	}
	for _, acc := range usage {
		if !acc.row.LastCollectedAt.Equal(end) || !acc.row.CoveredUntil.Equal(end) {
			t.Fatalf("covered = %s/%s, want %s", acc.row.LastCollectedAt, acc.row.CoveredUntil, end)
		}
		if acc.row.InBytes != 500 || acc.row.OutBytes != 1000 {
			t.Fatalf("bytes = %d/%d, want 500/1000", acc.row.InBytes, acc.row.OutBytes)
		}
	}
}

func TestMergeTrafficUsagePairUsesRetentionFloor(t *testing.T) {
	pairStart := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	floor := pairStart.Add(time.Hour)
	end := pairStart.Add(7 * time.Hour)
	prev := trafficUsageNICRow{ServerID: 7, Iface: "eth0", CollectedAt: pairStart}
	current := trafficUsageNICRow{
		ServerID:    7,
		Iface:       "eth0",
		CollectedAt: pairStart.Add(6 * time.Hour),
		BytesRecv:   21600,
		BytesSent:   43200,
	}
	usage := map[trafficUsageKey]*trafficUsageAccumulator{}
	progress := map[trafficUsageKey]time.Time{}

	if err := mergeTrafficUsagePair(
		usage,
		progress,
		mustRule(t, CycleCalendarMonth, 1, "", time.UTC),
		floor,
		end,
		prev,
		current,
	); err != nil {
		t.Fatalf("mergeTrafficUsagePair() error = %v", err)
	}

	if len(usage) != 1 {
		t.Fatalf("usage rows = %d, want 1", len(usage))
	}
	for _, acc := range usage {
		if acc.row.InBytes != 18000 || acc.row.OutBytes != 36000 {
			t.Fatalf("bytes = %d/%d, want 18000/36000", acc.row.InBytes, acc.row.OutBytes)
		}
		if !acc.row.LastCollectedAt.Equal(current.CollectedAt) || !acc.row.CoveredUntil.Equal(current.CollectedAt) {
			t.Fatalf("covered = %s/%s, want %s", acc.row.LastCollectedAt, acc.row.CoveredUntil, current.CollectedAt)
		}
		if acc.row.SampleCount != 0 || acc.row.GapCount != 1 {
			t.Fatalf("samples/gaps = %d/%d, want 0/1", acc.row.SampleCount, acc.row.GapCount)
		}
	}
}

func TestBuildTrafficMonthUsageRowsUsesPairSpanningWindow(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 30, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	rows := []trafficUsageNICRow{
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start.Add(-30 * time.Minute), BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: end.Add(30 * time.Minute), BytesRecv: 7200, BytesSent: 14400},
	}

	items := mustBuildTrafficMonthUsageRows(t, rows, defaultSettings(), time.UTC, start, end, map[trafficUsageKey]time.Time{})

	if len(items) != 1 {
		t.Fatalf("usage rows = %d, want 1", len(items))
	}
	item := items[0]
	if item.InBytes != 3600 || item.OutBytes != 7200 {
		t.Fatalf("bytes = %d/%d, want 3600/7200", item.InBytes, item.OutBytes)
	}
	if item.SampleCount != 0 || item.GapCount != 1 {
		t.Fatalf("samples/gaps = %d/%d, want 0/1", item.SampleCount, item.GapCount)
	}
	if !item.LastCollectedAt.Equal(end) || !item.CoveredUntil.Equal(end) {
		t.Fatalf("covered = %s/%s, want %s", item.LastCollectedAt, item.CoveredUntil, end)
	}
}

func TestBuildTrafficMonthUsageRowsDoesNotRoundEachSegment(t *testing.T) {
	start := time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC)
	end := start.Add(2 * time.Second)
	rows := []trafficUsageNICRow{
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start, BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: end, BytesRecv: 1, BytesSent: 1},
	}

	items := mustBuildTrafficMonthUsageRows(t, rows, defaultSettings(), time.UTC, start, end, map[trafficUsageKey]time.Time{})

	var inBytes int64
	var outBytes int64
	for _, item := range items {
		inBytes += item.InBytes
		outBytes += item.OutBytes
	}
	if inBytes != 1 || outBytes != 1 {
		t.Fatalf("bytes = %d/%d, want 1/1", inBytes, outBytes)
	}
}

func TestSplitTrafficSamplesMarksLongGapInvalid(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)

	samples := splitTrafficSamplesWindow(7, "eth0", start, end, start, end, 1800, 3600)

	if len(samples) != 6 {
		t.Fatalf("samples = %d, want 6", len(samples))
	}
	if samples[0].Gap != 1 {
		t.Fatalf("first gap = %d, want 1", samples[0].Gap)
	}
	for i, sample := range samples {
		if sample.Valid {
			t.Fatalf("sample %d should be invalid", i)
		}
		if sample.InRate != 0 || sample.OutRate != 0 {
			t.Fatalf("sample %d rate = %v/%v, want 0/0", i, sample.InRate, sample.OutRate)
		}
	}
}

func TestTrafficCoverageDoesNotTreatGapBucketsAsSamples(t *testing.T) {
	cycle := TrafficCycle{
		Start: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.April, 1, 0, 30, 0, 0, time.UTC),
	}
	rows := []trafficBucket{
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2, GapCount: 1},
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2},
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2},
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2},
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2},
		{InBytes: 300, OutBytes: 600, InRateBytesPerSec: 1, OutRateBytesPerSec: 2, InPeakBytesPerSec: 1, OutPeakBytesPerSec: 2},
	}

	stat, err := buildTrafficStat(rows, cycle.Start, cycle.End, true, TrafficSnapshotSealed, DirectionBoth, UsageBilling, true)
	if err != nil {
		t.Fatalf("buildTrafficStat() error = %v", err)
	}

	if stat.SampleCount != 0 {
		t.Fatalf("sample count = %d, want 0", stat.SampleCount)
	}
	if stat.CoverageRatio != 0 {
		t.Fatalf("coverage = %v, want 0", stat.CoverageRatio)
	}
	if stat.DataComplete {
		t.Fatal("data complete = true, want false")
	}
}

func TestTrafficStatEndUsesCompletedBucketForCurrentCycle(t *testing.T) {
	cycle := TrafficCycle{
		Start: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.April, 1, 1, 0, 0, 0, time.UTC),
	}
	ref := time.Date(2026, time.April, 1, 0, 17, 30, 0, time.UTC)

	end, complete := trafficStatEnd(cycle, ref)
	if complete {
		t.Fatalf("complete = true, want false")
	}
	wantEnd := time.Date(2026, time.April, 1, 0, 15, 0, 0, time.UTC)
	if !end.Equal(wantEnd) {
		t.Fatalf("stat end = %s, want %s", end, wantEnd)
	}

	stat := emptyTrafficStat(cycle.Start, end, complete, TrafficSnapshotProvisional)
	if stat.ExpectedSampleCount != 3 {
		t.Fatalf("expected samples = %d, want 3", stat.ExpectedSampleCount)
	}
	if stat.CycleComplete {
		t.Fatalf("cycle complete = true, want false")
	}
}

func TestTrafficDailyKeepsCurrentDayIncomplete(t *testing.T) {
	statEnd := time.Date(2026, time.April, 2, 12, 0, 0, 0, time.UTC)
	items, err := buildTrafficDaily(
		TrafficQuery{
			ServerID:      7,
			Iface:         "eth0",
			UsageMode:     UsageBilling,
			DirectionMode: DirectionOut,
			Location:      time.UTC,
			P95Enabled:    true,
		},
		[]trafficBucket{
			{
				Bucket:             time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
				InBytes:            300,
				OutBytes:           600,
				InRateBytesPerSec:  1,
				OutRateBytesPerSec: 2,
				SampleCount:        1,
			},
			{
				Bucket:             time.Date(2026, time.April, 2, 11, 55, 0, 0, time.UTC),
				InBytes:            30,
				OutBytes:           60,
				InRateBytesPerSec:  1,
				OutRateBytesPerSec: 2,
				SampleCount:        1,
			},
		},
		time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		statEnd,
		false,
		TrafficSnapshotProvisional,
	)
	if err != nil {
		t.Fatalf("buildTrafficDaily() error = %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("daily items = %d, want 2", len(items))
	}
	if items[0].Stat.InBytes != 300 || items[1].Stat.InBytes != 30 {
		t.Fatalf("daily inbound bytes = %d, %d", items[0].Stat.InBytes, items[1].Stat.InBytes)
	}
	if !items[0].Stat.CycleComplete {
		t.Fatal("closed day complete = false, want true")
	}
	if items[1].Stat.CycleComplete {
		t.Fatal("current day complete = true, want false")
	}
}

func TestTrafficInvalidBucketIgnoredForP95AndPeak(t *testing.T) {
	cycle := TrafficCycle{
		Start: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.April, 1, 0, 10, 0, 0, time.UTC),
	}
	rows := []trafficBucket{
		{
			InBytes:            300,
			OutBytes:           600,
			InRateBytesPerSec:  999,
			OutRateBytesPerSec: 999,
			InPeakBytesPerSec:  999,
			OutPeakBytesPerSec: 999,
			SampleCount:        0,
			GapCount:           1,
		},
	}

	stat, err := buildTrafficStat(rows, cycle.Start, cycle.End, true, TrafficSnapshotSealed, DirectionBoth, UsageBilling, true)
	if err != nil {
		t.Fatalf("buildTrafficStat() error = %v", err)
	}

	if stat.InP95BytesPerSec != 0 || stat.OutP95BytesPerSec != 0 {
		t.Fatalf("p95 = %v/%v, want 0/0", stat.InP95BytesPerSec, stat.OutP95BytesPerSec)
	}
	if stat.InPeakBytesPerSec != 0 || stat.OutPeakBytesPerSec != 0 {
		t.Fatalf("peak = %v/%v, want 0/0", stat.InPeakBytesPerSec, stat.OutPeakBytesPerSec)
	}
	if stat.InBytes != 300 || stat.OutBytes != 600 {
		t.Fatalf("bytes = %d/%d, want 300/600", stat.InBytes, stat.OutBytes)
	}
}

func TestTrafficMonthlyPartialSnapshotStaysRecoverable(t *testing.T) {
	summary := TrafficSummary{
		Stat: TrafficStat{
			Status:        TrafficSnapshotSealed,
			CycleComplete: true,
			DataComplete:  false,
		},
	}

	recoverable := trafficMonthlySaveable(summary, true)
	if recoverable.Stat.Status != TrafficSnapshotGrace {
		t.Fatalf("recoverable status = %s, want grace", recoverable.Stat.Status)
	}

	expired := trafficMonthlySaveable(summary, false)
	if expired.Stat.Status != TrafficSnapshotStale {
		t.Fatalf("expired status = %s, want stale", expired.Stat.Status)
	}
}

func TestTrafficMonthlySealedPartialReusableOnlyAfterSourceExpires(t *testing.T) {
	row := &model.TrafficMonthly{
		Status:              string(TrafficSnapshotStale),
		SampleCount:         1,
		ExpectedSampleCount: 2,
	}

	reusable, err := trafficMonthlySnapshotReusable(row, true)
	if err != nil {
		t.Fatalf("trafficMonthlySnapshotReusable() error = %v", err)
	}
	if reusable {
		t.Fatalf("partial snapshot should be recomputed while source is available")
	}
	reusable, err = trafficMonthlySnapshotReusable(row, false)
	if err != nil {
		t.Fatalf("trafficMonthlySnapshotReusable() error = %v", err)
	}
	if !reusable {
		t.Fatalf("partial snapshot should be reusable after source expires")
	}
}

func TestTrafficMonthlySnapshotRejectsUnknownStatus(t *testing.T) {
	row := &model.TrafficMonthly{
		Status:              "unknown",
		SampleCount:         2,
		ExpectedSampleCount: 2,
	}

	if _, err := trafficMonthlySnapshotReusable(row, true); err == nil {
		t.Fatalf("unknown snapshot status should be rejected")
	}
}

func TestBuildTraffic5mRowsAggregatesCounters(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Minute)
	rows := []trafficNICRow{
		{ServerID: 7, Iface: "eth0", CollectedAt: start, BytesRecv: 100, BytesSent: 200},
		{ServerID: 7, Iface: "eth0", CollectedAt: start.Add(5 * time.Minute), BytesRecv: 400, BytesSent: 800},
		{ServerID: 7, Iface: "eth0", CollectedAt: end, BytesRecv: 700, BytesSent: 1400},
	}

	items := buildTraffic5mRows(rows, start, end)
	if len(items) != 2 {
		t.Fatalf("rows = %d, want 2", len(items))
	}
	for i, row := range items {
		if row.InBytes != 300 || row.OutBytes != 600 {
			t.Fatalf("row %d bytes = %d/%d, want 300/600", i, row.InBytes, row.OutBytes)
		}
		if row.SampleCount != 1 {
			t.Fatalf("row %d sample_count = %d, want 1", i, row.SampleCount)
		}
	}
}

func TestBuildTraffic5mRowsKeepsCoveredZeroTrafficBucket(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	rows := []trafficNICRow{
		{ServerID: 7, Iface: "eth0", CollectedAt: start, BytesRecv: 100, BytesSent: 200},
		{ServerID: 7, Iface: "eth0", CollectedAt: end, BytesRecv: 100, BytesSent: 200},
	}

	items := buildTraffic5mRows(rows, start, end)

	if len(items) != 1 {
		t.Fatalf("rows = %d, want 1", len(items))
	}
	if items[0].InBytes != 0 || items[0].OutBytes != 0 {
		t.Fatalf("bytes = %d/%d, want 0/0", items[0].InBytes, items[0].OutBytes)
	}
	if items[0].SampleCount != 1 {
		t.Fatalf("sample_count = %d, want 1", items[0].SampleCount)
	}
}

func TestBuildTraffic5mRowsUsesBoundaryRowsOutsideWindow(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 5, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	rows := []trafficNICRow{
		{ServerID: 7, Iface: "eth0", CollectedAt: start.Add(-5 * time.Minute), BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", CollectedAt: end, BytesRecv: 600, BytesSent: 1200},
	}

	items := buildTraffic5mRows(rows, start, end)

	if len(items) != 1 {
		t.Fatalf("rows = %d, want 1", len(items))
	}
	item := items[0]
	if !item.Bucket.Equal(start) {
		t.Fatalf("bucket = %s, want %s", item.Bucket, start)
	}
	if item.InBytes != 300 || item.OutBytes != 600 {
		t.Fatalf("bytes = %d/%d, want 300/600", item.InBytes, item.OutBytes)
	}
	if item.CoveredSec != 300 {
		t.Fatalf("covered_sec = %v, want 300", item.CoveredSec)
	}
	if item.SampleCount != 0 {
		t.Fatalf("sample_count = %d, want 0 for a long gap", item.SampleCount)
	}
	if item.GapCount != 0 {
		t.Fatalf("gap_count = %d, want 0 because the gap started outside this window", item.GapCount)
	}
}

func TestBuildTraffic5mRowsGapCountDoesNotDependOnChunks(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	mid := start.Add(6 * time.Hour)
	end := start.Add(12 * time.Hour)
	rows := []trafficNICRow{
		{ServerID: 7, Iface: "eth0", CollectedAt: start, BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", CollectedAt: end, BytesRecv: 43200, BytesSent: 86400},
	}

	fullGapCount := traffic5mGapCount(buildTraffic5mRows(rows, start, end))
	chunkGapCount := traffic5mGapCount(buildTraffic5mRows(rows, start, mid)) +
		traffic5mGapCount(buildTraffic5mRows(rows, mid, end))

	if fullGapCount != 1 {
		t.Fatalf("full gap_count = %d, want 1", fullGapCount)
	}
	if chunkGapCount != fullGapCount {
		t.Fatalf("chunk gap_count = %d, want %d", chunkGapCount, fullGapCount)
	}
}

func traffic5mGapCount(rows []model.Traffic5m) int32 {
	var out int32
	for _, row := range rows {
		out += row.GapCount
	}
	return out
}

func TestBuildTrafficMonthUsageRowsKeepsIfaceRowsSeparate(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	settings := defaultSettings()
	settings.CycleMode = CycleCalendarMonth
	settings.BillingStartDay = 1
	rows := []trafficUsageNICRow{
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start.Add(time.Second), BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start.Add(6 * time.Second), BytesRecv: 300, BytesSent: 600},
		{ServerID: 7, Iface: "eth1", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start.Add(2 * time.Second), BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth1", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start.Add(7 * time.Second), BytesRecv: 900, BytesSent: 1200},
	}

	items := mustBuildTrafficMonthUsageRows(t, rows, settings, time.UTC, start, start.Add(5*time.Minute), map[trafficUsageKey]time.Time{})

	byIface := make(map[string]usageCounters)
	for _, item := range items {
		byIface[item.Iface] = usageCounters{
			inBytes:  item.InBytes,
			outBytes: item.OutBytes,
			inPeak:   item.InPeakBytesPerSec,
			outPeak:  item.OutPeakBytesPerSec,
		}
	}
	if _, ok := byIface["all"]; ok {
		t.Fatalf("all aggregate row should not be persisted")
	}
	eth0 := byIface["eth0"]
	if eth0.inBytes != 300 || eth0.outBytes != 600 {
		t.Fatalf("eth0 bytes = %d/%d, want 300/600", eth0.inBytes, eth0.outBytes)
	}
	eth1 := byIface["eth1"]
	if eth1.inBytes != 900 || eth1.outBytes != 1200 {
		t.Fatalf("eth1 bytes = %d/%d, want 900/1200", eth1.inBytes, eth1.outBytes)
	}
}

func TestBuildTrafficMonthUsageRowsKeepsGapBytesOutOfPeak(t *testing.T) {
	start := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Minute)
	settings := defaultSettings()
	settings.CycleMode = CycleCalendarMonth
	settings.BillingStartDay = 1
	rows := []trafficUsageNICRow{
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start, BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: end, BytesRecv: 600, BytesSent: 1200},
	}

	items := mustBuildTrafficMonthUsageRows(t, rows, settings, time.UTC, start, end, map[trafficUsageKey]time.Time{})

	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	item := items[0]
	if item.InBytes != 600 || item.OutBytes != 1200 {
		t.Fatalf("bytes = %d/%d, want 600/1200", item.InBytes, item.OutBytes)
	}
	if item.SampleCount != 0 || item.GapCount != 1 {
		t.Fatalf("sample/gap = %d/%d, want 0/1", item.SampleCount, item.GapCount)
	}
	if item.InPeakBytesPerSec != 0 || item.OutPeakBytesPerSec != 0 {
		t.Fatalf("peak = %v/%v, want 0/0", item.InPeakBytesPerSec, item.OutPeakBytesPerSec)
	}
}

func TestBuildTrafficMonthUsageRowsUsesGivenLocation(t *testing.T) {
	loc := time.FixedZone("Asia/Test", 8*60*60)
	start := time.Date(2026, time.March, 31, 16, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	settings := defaultSettings()
	settings.CycleMode = CycleCalendarMonth
	settings.BillingStartDay = 1
	rows := []trafficUsageNICRow{
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: start, BytesRecv: 0, BytesSent: 0},
		{ServerID: 7, Iface: "eth0", ServerCycleMode: string(CycleCalendarMonth), BillingStartDay: 1, CollectedAt: end, BytesRecv: 120, BytesSent: 240},
	}

	items := mustBuildTrafficMonthUsageRows(t, rows, settings, loc, start, end, map[trafficUsageKey]time.Time{})

	if len(items) == 0 {
		t.Fatalf("usage rows are missing")
	}
	wantStart := time.Date(2026, time.March, 31, 16, 0, 0, 0, time.UTC)
	for _, item := range items {
		if !item.CycleStart.Equal(wantStart) {
			t.Fatalf("cycle start = %s, want %s", item.CycleStart, wantStart)
		}
		if item.Timezone != loc.String() {
			t.Fatalf("timezone = %s, want %s", item.Timezone, loc.String())
		}
	}
}

func TestBuildTrafficMonthUsageRowsUsesServerCycleOverride(t *testing.T) {
	start := time.Date(2026, time.April, 16, 0, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)
	settings := defaultSettings()
	settings.CycleMode = CycleCalendarMonth
	settings.BillingStartDay = 1
	rows := []trafficUsageNICRow{
		{
			ServerID:        7,
			Iface:           "eth0",
			ServerCycleMode: string(CycleClampMonthEnd),
			BillingStartDay: 15,
			CollectedAt:     start,
			BytesRecv:       0,
			BytesSent:       0,
		},
		{
			ServerID:        7,
			Iface:           "eth0",
			ServerCycleMode: string(CycleClampMonthEnd),
			BillingStartDay: 15,
			CollectedAt:     end,
			BytesRecv:       120,
			BytesSent:       240,
		},
	}

	items, err := buildTrafficMonthUsageRows(rows, settings, time.UTC, start, end, map[trafficUsageKey]time.Time{})
	if err != nil {
		t.Fatalf("buildTrafficMonthUsageRows() error = %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	item := items[0]
	if item.CycleMode != string(CycleClampMonthEnd) {
		t.Fatalf("cycle mode = %q, want %q", item.CycleMode, CycleClampMonthEnd)
	}
	if item.BillingStartDay != 15 {
		t.Fatalf("billing day = %d, want 15", item.BillingStartDay)
	}
	wantStart := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)
	if !item.CycleStart.Equal(wantStart) {
		t.Fatalf("cycle start = %s, want %s", item.CycleStart, wantStart)
	}
}

type usageCounters struct {
	inBytes  int64
	outBytes int64
	inPeak   float64
	outPeak  float64
}

func mustBuildTrafficMonthUsageRows(t *testing.T, rows []trafficUsageNICRow, settings Settings, loc *time.Location, start, end time.Time, progress map[trafficUsageKey]time.Time) []model.TrafficMonthUsage {
	t.Helper()
	items, err := buildTrafficMonthUsageRows(rows, settings, loc, start, end, progress)
	if err != nil {
		t.Fatalf("buildTrafficMonthUsageRows() error = %v", err)
	}
	return items
}

func TestTrafficBillingSelection(t *testing.T) {
	cycle := TrafficCycle{
		Start: time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2026, time.April, 1, 8, 20, 0, 0, time.UTC),
	}
	rows := make([]trafficBucket, 100)
	for i := range rows {
		inRate := float64(1001 + i)
		outRate := float64(1 + i)
		rows[i] = trafficBucket{
			InBytes:            int64(inRate),
			OutBytes:           int64(outRate),
			InRateBytesPerSec:  inRate,
			OutRateBytesPerSec: outRate,
			InPeakBytesPerSec:  inRate,
			OutPeakBytesPerSec: outRate,
			SampleCount:        1,
		}
	}
	tests := []struct {
		name      string
		direction DirectionMode
		check     func(*testing.T, TrafficStat)
	}{
		{
			name:      "outbound",
			direction: DirectionOut,
			check: func(t *testing.T, stat TrafficStat) {
				if stat.OutP95BytesPerSec != 95 || stat.InP95BytesPerSec != 1095 {
					t.Fatalf("p95 = in %v out %v, want in 1095 out 95", stat.InP95BytesPerSec, stat.OutP95BytesPerSec)
				}
				if stat.SelectedP95BytesPerSec == nil || *stat.SelectedP95BytesPerSec != stat.OutP95BytesPerSec || stat.SelectedP95Direction != TrafficDirectionOutKey {
					t.Fatalf("selected p95 = %v/%s, want outbound %v", stat.SelectedP95BytesPerSec, stat.SelectedP95Direction, stat.OutP95BytesPerSec)
				}
				if stat.SelectedPeakBytesPerSec != stat.OutPeakBytesPerSec || stat.SelectedPeakDirection != TrafficDirectionOutKey {
					t.Fatalf("selected peak = %v/%s, want outbound %v", stat.SelectedPeakBytesPerSec, stat.SelectedPeakDirection, stat.OutPeakBytesPerSec)
				}
			},
		},
		{
			name:      "both",
			direction: DirectionBoth,
			check: func(t *testing.T, stat TrafficStat) {
				if stat.SelectedBytes != stat.InBytes+stat.OutBytes || stat.SelectedBytesDirection != TrafficDirectionTotal {
					t.Fatalf("selected bytes = %d/%s, want total %d", stat.SelectedBytes, stat.SelectedBytesDirection, stat.InBytes+stat.OutBytes)
				}
				if stat.BothP95BytesPerSec != 1190 {
					t.Fatalf("both p95 = %v, want 1190", stat.BothP95BytesPerSec)
				}
				if stat.SelectedP95BytesPerSec == nil || *stat.SelectedP95BytesPerSec != stat.BothP95BytesPerSec || stat.SelectedP95Direction != TrafficDirectionTotal {
					t.Fatalf("selected p95 = %v/%s, want total %v", stat.SelectedP95BytesPerSec, stat.SelectedP95Direction, stat.BothP95BytesPerSec)
				}
				if stat.SelectedPeakBytesPerSec != stat.BothPeakBytesPerSec || stat.SelectedPeakDirection != TrafficDirectionTotal {
					t.Fatalf("selected peak = %v/%s, want total %v", stat.SelectedPeakBytesPerSec, stat.SelectedPeakDirection, stat.BothPeakBytesPerSec)
				}
			},
		},
		{
			name:      "maximum direction",
			direction: DirectionMax,
			check: func(t *testing.T, stat TrafficStat) {
				if stat.SelectedBytes != stat.InBytes || stat.SelectedBytesDirection != TrafficDirectionInKey {
					t.Fatalf("selected bytes = %d/%s, want inbound %d", stat.SelectedBytes, stat.SelectedBytesDirection, stat.InBytes)
				}
				if stat.SelectedP95BytesPerSec == nil || *stat.SelectedP95BytesPerSec != stat.InP95BytesPerSec || stat.SelectedP95Direction != TrafficDirectionInKey {
					t.Fatalf("selected p95 = %v/%s, want inbound %v", stat.SelectedP95BytesPerSec, stat.SelectedP95Direction, stat.InP95BytesPerSec)
				}
				if stat.SelectedPeakBytesPerSec != stat.InPeakBytesPerSec || stat.SelectedPeakDirection != TrafficDirectionInKey {
					t.Fatalf("selected peak = %v/%s, want inbound %v", stat.SelectedPeakBytesPerSec, stat.SelectedPeakDirection, stat.InPeakBytesPerSec)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stat, err := buildTrafficStat(
				rows,
				cycle.Start,
				cycle.End,
				true,
				TrafficSnapshotSealed,
				tt.direction,
				UsageBilling,
				true,
			)
			if err != nil {
				t.Fatalf("buildTrafficStat() error = %v", err)
			}
			tt.check(t, stat)
		})
	}
}

func TestIntegrationBucketMaxP95MonthlySnapshot(t *testing.T) {
	db := pgtest.NewDB(t)
	store := New(db)
	ctx := t.Context()
	ref := time.Now().UTC()
	rule := mustRule(t, CycleCalendarMonth, 1, "", time.UTC)
	cycle, err := rule.previous(mustCycle(t, CycleCalendarMonth, 1, "", time.UTC, ref))
	if err != nil {
		t.Fatal(err)
	}
	server := model.Server{Name: "p95", Hostname: "p95", Secret: "p95-secret"}
	if err := db.Create(&server).Error; err != nil {
		t.Fatalf("create server: %v", err)
	}
	rows := make([]trafficBucket, 100)
	for i := range rows {
		inRate, outRate := 10.0, 10.0
		if i < 3 {
			inRate = 100
		} else if i < 6 {
			outRate = 100
		}
		rows[i] = trafficBucket{
			InBytes:            int64(inRate) * 300,
			OutBytes:           int64(outRate) * 300,
			InRateBytesPerSec:  inRate,
			OutRateBytesPerSec: outRate,
			InPeakBytesPerSec:  2 * inRate,
			OutPeakBytesPerSec: 2 * outRate,
			SampleCount:        1,
		}
	}
	start := cycle.End.Add(-time.Duration(len(rows)) * trafficBucketSize)
	stat, err := buildTrafficStat(rows, start, cycle.End, true, TrafficSnapshotSealed, DirectionMax, UsageBilling, true)
	if err != nil {
		t.Fatal(err)
	}
	summary := TrafficSummary{ServerID: server.ID, Iface: "eth0", UsageMode: UsageBilling, Cycle: cycle, Stat: stat}
	query := TrafficMonthlyQuery{
		ServerID: server.ID, Iface: "eth0", UsageMode: UsageBilling,
		CycleMode: CycleCalendarMonth, BillingStartDay: 1, DirectionMode: DirectionMaxBucketP95,
		P95Enabled: true, Location: time.UTC, Ref: ref, Period: TrafficPeriodPrev, Months: 1,
	}
	read := func() TrafficStat {
		t.Helper()
		got, err := store.TrafficMonthly(ctx, query)
		if err != nil || len(got) != 1 {
			t.Fatalf("TrafficMonthly() returned %d cycles, error %v", len(got), err)
		}
		return got[0].Stat
	}

	summary.Stat.MaxBucketP95BytesPerSec = nil
	if err := store.saveTrafficMonthly(ctx, summary); err != nil {
		t.Fatalf("save legacy snapshot: %v", err)
	}

	// The same refresh must keep the sealed eth0 snapshot and create the missing eth1 snapshot.
	if err := db.Create(&[]model.Traffic5m{
		{ServerID: server.ID, Iface: "eth0", Bucket: start, SampleCount: 1, InBytes: 10},
		{ServerID: server.ID, Iface: "eth1", Bucket: start, SampleCount: 1, InBytes: 20},
	}).Error; err != nil {
		t.Fatal(err)
	}
	settings := Settings{
		GuestAccessMode: GuestAccessDisabled, UsageMode: UsageBilling, DirectionMode: DirectionMax,
		CycleMode: CycleCalendarMonth, BillingStartDay: 1,
	}
	if err := store.RefreshTrafficMonthlySnapshots(ctx, settings, time.UTC, ref, ref.Sub(cycle.Start)); err != nil {
		t.Fatal(err)
	}
	var snapshot model.TrafficMonthly
	if err := db.Where("server_id = ? AND iface = ?", server.ID, "eth1").Take(&snapshot).Error; err != nil {
		t.Fatal(err)
	}
	if snapshot.InBytes != 20 || !snapshot.CycleStart.Equal(cycle.Start) {
		t.Fatalf("unexpected eth1 snapshot: %+v", snapshot)
	}
	legacy := read()
	if legacy.SelectedP95BytesPerSec != nil || legacy.InP95BytesPerSec != 10 || legacy.OutP95BytesPerSec != 10 {
		t.Fatalf("legacy snapshot lost directional P95 or reported an unavailable bucket P95: %+v", legacy)
	}

	summary.Stat = stat
	if err := store.saveTrafficMonthly(ctx, summary); err != nil {
		t.Fatalf("update snapshot: %v", err)
	}
	bucket := read()
	if bucket.SelectedP95BytesPerSec == nil || *bucket.SelectedP95BytesPerSec != 100 || bucket.SelectedP95Direction != "" {
		t.Fatalf("bucket P95 or direction is incorrect: %+v", bucket)
	}
	query.DirectionMode = DirectionMax
	directional := read()
	if directional.SelectedP95BytesPerSec == nil || *directional.SelectedP95BytesPerSec != 10 {
		t.Fatalf("directional P95 is incorrect: %+v", directional)
	}
	if bucket.SelectedBytes != 381000 || bucket.SelectedBytes != directional.SelectedBytes ||
		bucket.SelectedPeakBytesPerSec != 200 || bucket.SelectedPeakBytesPerSec != directional.SelectedPeakBytesPerSec {
		t.Fatalf("selected bytes or peak changed: bucket %+v, directional %+v", bucket, directional)
	}
}
