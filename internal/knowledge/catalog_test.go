package knowledge

import (
	"encoding/json"
	"testing"
	"testing/fstest"

	"chess-instructor/content"
	"chess-instructor/internal/chess"
)

func TestCatalog(t *testing.T) {
	if _, err := Load(content.Files); err != nil {
		t.Fatal(err)
	}
	data, err := content.Files.ReadFile("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	load := func(change func([]Concept), unsafe bool) (Catalog, error) {
		var entries []Concept
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		fs := fstest.MapFS{}
		for i, c := range entries {
			entries[i].Reviewer = "fixture reviewer"
			entries[i].State = "published"
			text, _ := content.Files.ReadFile(c.ID + ".md")
			fs[c.ID+".md"] = &fstest.MapFile{Data: text}
		}
		if unsafe {
			fs["king-safety.md"].Data = []byte("# Bad\n<img src='x'>")
		}
		change(entries)
		bytes, _ := json.Marshal(entries)
		fs["catalog.json"] = &fstest.MapFile{Data: bytes}
		return Load(fs)
	}
	unchanged := func(_ []Concept) {}
	catalog, err := load(unchanged, false)
	if err != nil || len(catalog) != 4 || catalog["queen-mate"].Markdown == "" {
		t.Fatal(catalog, err)
	}
	if _, err = load(unchanged, true); err == nil {
		t.Fatal("unsafe text")
	}
	for name, change := range map[string]func([]Concept){
		"cycle":        func(c []Concept) { c[0].Prerequisites = []string{"queen-mate"} },
		"missing":      func(c []Concept) { c[0].Prerequisites = []string{"unknown"} },
		"draft parent": func(c []Concept) { c[0].State = "draft" },
		"duplicate":    func(c []Concept) { c[1].ID = c[0].ID },
		"review":       func(c []Concept) { c[1].Reviewer = "" },
		"rights":       func(c []Concept) { c[1].Rights = "" },
		"fen":          func(c []Concept) { c[0].Start = "bad" },
		"history":      func(c []Concept) { c[0].History = []chess.Move{"a1a8"} },
		"example":      func(c []Concept) { c[0].Examples = []chess.Move{"a1a8"} },
		"mate":         func(c []Concept) { c[3].Examples = []chess.Move{"g6g5"} },
		"refuted":      func(c []Concept) { c[0].Examples = []chess.Move{"g2g4"} },
		"task":         func(c []Concept) { c[1].Task = "unrestricted" },
	} {
		if _, err = load(change, false); err == nil {
			t.Fatal(name)
		}
	}
}
