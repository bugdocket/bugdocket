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
