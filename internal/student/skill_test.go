package student

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestReplay(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	event := func(id string, pass bool, mode string) Event {
		return Event{ID: id, At: now, Concept: "king-safety", Control: "300+0", Mode: mode, Success: pass}
	}
	miss := event("a", false, "import")
	hit := event("b", true, "independent")
	hint := event("c", true, "assisted")
	old := miss
	old.At = now.AddDate(0, 0, -31)
	for _, tc := range []struct {
		name       string
		events     []Event
		score      int
		confidence string
		mastery    bool
		samples    int
	}{
		{"starter", nil, 0, "", false, 0},
		{"sparse", []Event{miss, miss}, 0, "low", false, 1},
		{"recurring", []Event{miss, event("2", false, "import"), event("3", false, "import")}, 0, "medium", false, 3},
		{"conflict", []Event{miss, hit}, 50, "low", false, 2},
		{"recency", []Event{old, hit}, 66, "low", false, 2},
		{"hint", []Event{miss, hint}, 20, "low", false, 2},
		{"only assisted", []Event{hint, event("1", true, "assisted"), event("2", true, "assisted"), event("3", true, "assisted"), event("4", true, "assisted")}, 100, "low", false, 5},
		{"independent", []Event{hit, event("1", true, "independent"), event("2", true, "independent"), event("3", true, "independent"), event("4", true, "independent")}, 100, "high", true, 5},
		{"removed", []Event{hit}, 100, "low", false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Replay(now, tc.events)
			slices.Reverse(tc.events)
			if !reflect.DeepEqual(got, Replay(now, tc.events)) {
				t.Fatal("order")
			}
			if tc.samples == 0 {
				if len(got) != 0 {
					t.Fatal(got)
				}
				return
			}
			if len(got) != 1 || got[0].Samples != tc.samples || got[0].Score != tc.score || got[0].Confidence != tc.confidence || got[0].Mastery != tc.mastery {
				t.Fatal(got)
			}
		})
	}
	practice := event("d", true, "practice")
	practice.Delayed = true
	detail := replay(now, []Event{hint, practice, miss, miss, hit}, true)[0]
	if len(detail.Observations) != detail.Samples || detail.Observations[0].Success || detail.Observations[1].Mode != "independent" || detail.Observations[2].Mode != "assisted" || !detail.Observations[3].Delayed || detail.DelayedCorrect != 1 {
		t.Fatal(detail)
	}
	hit.Control = "60+0"
	if len(Replay(now, []Event{miss, hit})) != 2 {
		t.Fatal("controls merged")
	}
}
