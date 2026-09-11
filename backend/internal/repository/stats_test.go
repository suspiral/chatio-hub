package repository

import (
	"testing"
	"time"
)

func TestDashboardWindow(t *testing.T) {
	for _, tc := range []struct {
		now, start string
		days       int
	}{
		{"2026-09-11T17:20:00Z", "2026-09-06T00:00:00+08:00", 7},
		{"2026-09-11T17:20:00Z", "2026-08-14T00:00:00+08:00", 30},
		{"2026-01-01T00:00:00+08:00", "2025-12-26T00:00:00+08:00", 7},
		{"2024-03-01T12:00:00+08:00", "2024-02-24T00:00:00+08:00", 7},
	} {
		now, _ := time.Parse(time.RFC3339, tc.now)
		start, end, err := dashboardWindow(now, tc.days)
		if err != nil || start.Format(time.RFC3339) != tc.start || !end.Equal(now) {
			t.Fatalf("days=%d: start=%s end=%s err=%v", tc.days, start, end, err)
		}
	}
}

func TestDashboardWindowRejectsInvalidRange(t *testing.T) {
	for _, days := range []int{-1, 0, 1, 31, 10000} {
		if _, _, err := dashboardWindow(time.Now(), days); err == nil {
			t.Fatalf("应拒绝范围 %d", days)
		}
	}
}
