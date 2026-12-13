package study

import (
	"chess-instructor/internal/analysis"
	"chess-instructor/internal/curriculum"
	"chess-instructor/internal/knowledge"
	"chess-instructor/internal/lesson"
	"chess-instructor/internal/revision"
	"chess-instructor/internal/store"
	"testing"
)

func TestPriorities(t *testing.T) {
	s := Service{Catalog: knowledge.Catalog{}}
	p := curriculum.Plan{Revision: 2}
	for i, id := range []string{"resume", "long", "short", "later", "draft", "obsolete"} {
		minutes := 5
		if i == 1 {
			minutes = 10
		}
		c := knowledge.Concept{ID: id, Minutes: minutes, State: "published", Reviewer: "fixture", Version: 1, Prerequisites: []string{"short"}}
		if id == "short" {
			c.Prerequisites = nil
		}
		if id == "draft" {
			c.State = "draft"
		}
		if id == "obsolete" {
			c.Version = 2
		}
		s.Catalog[id] = c
		p.Items = append(p.Items, curriculum.Item{Concept: id, Minutes: minutes, Version: 1})
	}
	games := []analysis.Summary{
		{Progress: analysis.Progress{ID: "fresh", State: "complete"}, Focus: 3},
		{Progress: analysis.Progress{ID: "waiting", State: "running"}},
		{Progress: analysis.Progress{ID: "saved", State: "complete"}, Cursor: 2},
	}
	queue := []revision.Due{{Concept: "missing", Ready: true}, {Concept: "obsolete", Ready: true}, {Concept: "later"}, {Concept: "long", Ready: true}, {Concept: "short", Ready: true}}
	for _, minutes := range []int{5, 10} {
		got := s.selectWork(minutes, games, p, lesson.State{Course: 2, Revision: 3}, queue)
		want := "short"
		if minutes == 10 {
			want = "long"
		}
		if len(got) != 6 || got[0].ID != "saved" || got[1].Kind != "lesson" || got[2].Kind != "review" || got[2].ID != want || got[3].Ply != 3 || got[4].Kind != "pending" || got[5].Kind != "example" {
			t.Fatal(got)
		}
	}
}

func TestRecurring(t *testing.T) {
	rows := []store.OpeningLinesRow{
		{GameID: "last", Color: "b", Moves: []string{"e4", "c5", "Nf3", "d6"}},
		{GameID: "older", Color: "b", Moves: []string{"e4", "c5", "Nf3", "Nc6"}},
		{GameID: "white", Color: "w", Moves: []string{"e4", "c5", "Nf3"}},
		{GameID: "uncommon", Color: "b", Moves: []string{"d4", "d5"}},
	}
	got := recurring(rows)
	if len(got) != 2 || got[0] != (Opening{"last", 4, "e4 c5 Nf3", 2}) || got[1] != (Opening{"last", 2, "e4", 2}) {
		t.Fatal(got)
	}
}
