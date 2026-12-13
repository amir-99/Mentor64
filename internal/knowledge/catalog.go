// Package knowledge validates versioned content before exposing published lessons.
package knowledge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"

	"chess-instructor/internal/chess"
)

type Concept struct {
	ID            string       `json:"id"`
	Version       int          `json:"version"`
	Level         string       `json:"level"`
	Objective     string       `json:"objective"`
	Prerequisites []string     `json:"prerequisites"`
	Minutes       int          `json:"minutes"`
	Source        string       `json:"source"`
	Rights        string       `json:"rights"`
	Reviewer      string       `json:"reviewer"`
	State         string       `json:"state"`
	Start         string       `json:"start"`
	History       []chess.Move `json:"history"`
	Examples      []chess.Move `json:"examples"`
	Task          string       `json:"task"`
	Markdown      string       `json:"-"`
}

var validID = regexp.MustCompile("^[a-z][a-z0-9-]{1,63}$")
var ErrCatalog = errors.New("invalid catalog")

func (c Concept) Position() (*chess.Game, error) {
	start := c.Start
	if start == "standard" {
		start = chess.Start
	}
	g, err := chess.New(start)
	if err != nil {
		return nil, err
	}
	for _, move := range c.History {
		if g.Apply("move", move) != nil {
			return nil, chess.ErrIllegal
		}
	}
	return g, nil
}

func (c Concept) valid() bool {
	if !validID.MatchString(c.ID) || c.Version < 1 || c.Minutes < 1 || c.Minutes > 120 || len(c.Examples) == 0 || len(c.History) > 512 ||
		strings.TrimSpace(c.Objective) == "" || strings.TrimSpace(c.Source) == "" || strings.TrimSpace(c.Rights) == "" || strings.TrimSpace(c.Level) == "" ||
		c.State != "draft" && c.State != "published" || c.State == "published" && strings.TrimSpace(c.Reviewer) == "" {
		return false
	}
	if c.Task != "recall" && c.Task != "mate" && c.Task != "avoid-mate" {
		return false
	}
	seen := map[chess.Move]bool{}
	for _, move := range c.Examples {
		g, err := c.Position()
		if err != nil || seen[move] || g.Apply("move", move) != nil {
			return false
		}
		seen[move] = true
		pos := g.Snapshot()
		if c.Task == "mate" && pos.Reason != "Checkmate" {
			return false
		}
		if c.Task == "avoid-mate" {
			for _, reply := range pos.Legal {
				line, _ := c.Position()
				if line.Apply("move", move) != nil || line.Apply("move", reply) != nil || line.Snapshot().Reason == "Checkmate" {
					return false
				}
			}
		}
	}
	return true
}

type Catalog map[string]Concept

// Load checks drafts too, but returns only reviewed, published documents.
func Load(files fs.FS) (Catalog, error) {
	raw, err := fs.ReadFile(files, "catalog.json")
	if err != nil {
		return nil, err
	}
	var concepts []Concept
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&concepts) != nil || dec.Decode(new(any)) != io.EOF || len(concepts) == 0 {
		return nil, ErrCatalog
	}
	all := Catalog{}
	for _, c := range concepts {
		if _, duplicate := all[c.ID]; duplicate || !c.valid() {
			return nil, fmt.Errorf("%w: %s", ErrCatalog, c.ID)
		}
		md, err := fs.ReadFile(files, c.ID+".md")
		c.Markdown = strings.TrimSpace(string(md))
		if err != nil || !strings.HasPrefix(c.Markdown, "# ") || strings.ContainsAny(c.Markdown, "<>[]") {
			return nil, fmt.Errorf("%w: unsafe or missing text for %s", ErrCatalog, c.ID)
		}
		all[c.ID] = c
	}
	state := map[string]int{}
	var visit func(string) bool
	visit = func(id string) bool {
		if state[id] != 0 {
			return state[id] == 2
		}
		c, ok := all[id]
		if !ok {
			return false
		}
		state[id] = 1
		for _, p := range c.Prerequisites {
			if !visit(p) || c.State == "published" && all[p].State != "published" {
				return false
			}
		}
		state[id] = 2
		return true
	}
	published := Catalog{}
	for id, c := range all {
		if !visit(id) {
			return nil, fmt.Errorf("%w: prerequisites of %s", ErrCatalog, id)
		}
		if c.State == "published" {
			published[id] = c
		}
	}
	return published, nil
}
