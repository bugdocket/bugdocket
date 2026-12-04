package store

import (
	"testing"
	"time"
)

func TestUTCWindows(t *testing.T) {
	t.Parallel()
	thu := time.Date(2026, 11, 26, 15, 4, 5, 0, time.UTC)
	today, week, month := utcWindows(thu)
	if !today.Equal(time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("today %s", today)
	}
	if !week.Equal(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("week %s", week)
	}
	if !month.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("month %s", month)
	}

	sun := time.Date(2026, 11, 29, 1, 0, 0, 0, time.UTC)
	_, week, _ = utcWindows(sun)
	if !week.Equal(time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("sunday week %s", week)
	}

	mon := time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC)
	today, week, _ = utcWindows(mon)
	if !today.Equal(week) {
		t.Fatalf("monday today=%s week=%s", today, week)
	}
}

func TestFillDailyBuckets(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	got := fillDailyBuckets(start, 3, map[string]int{"2026-11-02": 4})
	if len(got) != 3 {
		t.Fatalf("len %d", len(got))
	}
	if got[0] != (TrendBucket{Date: "2026-11-01", Count: 0}) {
		t.Fatalf("day0 %+v", got[0])
	}
	if got[1] != (TrendBucket{Date: "2026-11-02", Count: 4}) {
		t.Fatalf("day1 %+v", got[1])
	}
	if got[2] != (TrendBucket{Date: "2026-11-03", Count: 0}) {
		t.Fatalf("day2 %+v", got[2])
	}
}

func TestIngestDailyStart(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 26, 15, 4, 5, 0, time.UTC)
	got := ingestDailyStart(now)
	want := time.Date(2026, 10, 28, 0, 0, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("start %s want %s", got, want)
	}
}

func TestIngestWindowsAtPreviousElapsed(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 26, 15, 4, 5, 0, time.UTC)
	w := ingestWindowsAt(now)
	elapsedDay := now.Sub(w.today)
	if !w.prevDayStart.Equal(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("prev day start %s", w.prevDayStart)
	}
	if !w.prevDayEnd.Equal(w.prevDayStart.Add(elapsedDay)) {
		t.Fatalf("prev day end %s", w.prevDayEnd)
	}
	if !w.prevWeekStart.Equal(time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("prev week start %s", w.prevWeekStart)
	}
	if !w.prevMonthStart.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("prev month start %s", w.prevMonthStart)
	}
}

func TestPreviousMonthStartsTheIngestScan(t *testing.T) {
	t.Parallel()
	// dashboardIngest bounds the events scan at prevMonthStart. That instant has
	// to be at or before every window the six counters read.
	start := time.Date(2024, 1, 1, 0, 30, 0, 0, time.UTC)
	for i := 0; i < 800; i++ {
		now := start.AddDate(0, 0, i).Add(15 * time.Hour)
		w := ingestWindowsAt(now)
		for _, bound := range []time.Time{w.today, w.week, w.month, w.prevDayStart, w.prevWeekStart} {
			if w.prevMonthStart.After(bound) {
				t.Fatalf("prev month %s is after %s at %s", w.prevMonthStart, bound, now)
			}
		}
	}
}
