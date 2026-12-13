package revision

import (
	"testing"
	"time"
)

func TestIntervals(t *testing.T) {
	for _, tc := range []struct{ day, miss, hint, success string }{
		{"2026-03-07T23:59:00-05:00", "2026-03-08T05:09:00Z", "2026-03-08T13:00:00Z", "2026-03-10T13:00:00Z"},
		{"2026-10-31T23:59:00-04:00", "2026-11-01T04:09:00Z", "2026-11-01T14:00:00Z", "2026-11-03T14:00:00Z"},
		{"2026-11-02T00:00:00-05:00", "2026-11-02T05:10:00Z", "2026-11-03T14:00:00Z", "2026-11-05T14:00:00Z"},
	} {
		at, _ := time.Parse(time.RFC3339, tc.day)
		for i, want := range []string{tc.miss, tc.hint, tc.success} {
			due, err := Next(at, "America/New_York", i != 0, i == 1)
			if err != nil || due.Format(time.RFC3339) != want {
				t.Fatal(tc.day, want, due, err)
			}
		}
	}
	if _, err := Next(time.Now(), "Invalid/Zone", true, false); err == nil {
		t.Fatal("invalid zone")
	}
}
