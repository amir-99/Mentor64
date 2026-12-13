package engine

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"chess-instructor/internal/chess"
)

var fool = []chess.Move{"f2f3", "e7e5", "g2g4", "d8h4"}

func TestInput(t *testing.T) {
	for _, r := range []Request{
		{Profile: "verify", Start: QueenEnding + "\nquit"}, {Profile: "screen", Start: QueenEnding}, {}, {Profile: "screen", Root: "a2a5"}, {Profile: "verify", History: []chess.Move{"e2e4\nquit"}},
		{Profile: "screen", Elo: 1450}, {Profile: "opponent", Elo: 1319}, {Profile: "opponent", Root: "e2e4"},
		{Profile: "critical", History: append(fool, "e2e4")}, {Profile: "screen", History: make([]chess.Move, 513)},
	} {
		if _, err := prepare(r); !errors.Is(err, ErrInput) {
			t.Fatal(r)
		}
	}
}

func TestTranscript(t *testing.T) {
	const good = "info depth 8 seldepth 10 multipv 1 score cp 55 lowerbound nodes 400 pv e7e5"
	for _, s := range []string{"depth", "depth -1", "score cp", "score xx 5", "score mate x", "upperbound", "pv e2e4", strings.TrimPrefix(strings.Replace(good, "cp", "invalid", 1), "info ")} {
		if _, _, err := parse(strings.Fields("info "+s), false); err == nil {
			t.Fatal(s)
		}
	}
	idx, line, err := parse(strings.Fields(good), true)
	if err != nil || idx != 1 || line.Bound != "upper" || *line.CP != -55 || line.Mate != nil {
		t.Fatal(line, err)
	}
	_, mate, err := parse(strings.Fields(strings.Replace(good, "cp 55 lowerbound", "mate -2 upperbound", 1)), true)
	if err != nil || mate.Bound != "lower" || *mate.Mate != 2 || mate.CP != nil || consistent(line, mate) {
		t.Fatal(mate, err)
	}
	mate.Bound = "exact"
	if !consistent(mate, mate) {
		t.Fatal(mate)
	}
	it := iterations{7: {1: mate, 2: line}, 8: {1: mate}}
	out, _ := prepare(Request{Profile: "interactive", History: []chess.Move{"e2e4"}})
	got, err := it.finish(out, "e7e5")
	if err != nil || got.Complete || len(got.Lines) != 1 || !got.Lines[0].Stable {
		t.Fatal(got, err)
	}
	it[8][2] = line
	if _, err = it.finish(out, "e7e5"); err == nil {
		t.Fatal("duplicate line")
	}
	delete(it[8], 2)
	for _, m := range []chess.Move{"(none)", "0000", "e2e4"} {
		if _, err = it.finish(out, m); err == nil {
			t.Fatal(m)
		}
	}
	mate.PV = append(mate.PV, "e2e3")
	it[8][1] = mate
	if _, err = it.finish(out, "e7e5"); err == nil {
		t.Fatal("illegal line")
	}
}

const script = `#!/bin/sh
while read -r cmd; do
 case "$cmd" in
 uci) printf 'id name Stockfish 19\noption name Threads type spin\noption name Hash type spin\noption name MultiPV type spin\noption name UCI_Elo type spin\noption name UCI_LimitStrength type check\noption name EvalFile type string default nn-1a298aa575a0.nnue\nuciok\n';;
 isready) echo readyok;;
 go*) printf 'info depth 1 multipv 1 score cp 20 nodes 25 pv e2'; printf 'e4\nbestmove e2e4\n';;
 esac
done
`

func fixture(t *testing.T, s string) *Pool {
	t.Helper()
	path := t.TempDir() + "/fake"
	if err := os.WriteFile(path, []byte(s), 0700); err != nil {
		t.Fatal(err)
	}
	p := NewPool(path)
	t.Cleanup(p.Close)
	return p
}

func TestStartup(t *testing.T) {
	for _, s := range []string{"Stockfish 19", "MultiPV", "nn-1a298aa575a0.nnue", "readyok"} {
		p := fixture(t, strings.Replace(script, s, "wrong", 1))
		if p.Ready(t.Context()) == nil {
			t.Fatal(s)
		}
	}
	p := fixture(t, strings.Replace(script, "echo readyok", ":", 1))
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if err := p.Ready(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	for _, s := range []string{"info depth x", "bad message", "info depth 1 multipv 1 score cp xx"} {
		p = fixture(t, strings.Replace(script, "info depth 1 multipv 1 score cp 20 nodes 25 pv e2", s, 1))
		if _, err := p.Search(t.Context(), Request{Profile: "screen"}); err == nil {
			t.Fatal(s)
		}
	}
}

func TestHTTP(t *testing.T) {
	p := fixture(t, script)
	server := httptest.NewServer(p.Handler())
	defer server.Close()
	c := Client{URL: server.URL}
	if err := c.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	r := Request{Profile: "screen"}
	got, err := c.Search(t.Context(), r)
	if err != nil || got.Best != "e2e4" || !got.Complete {
		t.Fatal(got, err)
	}
	if _, err = c.Search(t.Context(), Request{}); !errors.Is(err, ErrInput) {
		t.Fatal(err)
	}
	res, err := http.Post(server.URL+"/search", "application/json", strings.NewReader(`{"nodes":999999999}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatal(res.Status)
	}
	for range cap(p.queue[0]) {
		p.queue[0] <- struct{}{}
	}
	if _, err = c.Search(t.Context(), r); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if _, err = c.Search(t.Context(), Request{Profile: "opponent"}); err != nil {
		t.Fatal("batch exhausted opponent capacity", err)
	}
	<-p.queue[0]
	p.Close()
	if c.Ready(t.Context()) == nil {
		t.Fatal("closed pool ready")
	}
	if _, err = c.Search(t.Context(), r); err == nil {
		t.Fatal("closed pool searched")
	}
}

func live(t *testing.T) *Pool {
	t.Helper()
	path := os.Getenv("STOCKFISH_TEST_BINARY")
	if path == "" {
		t.Skip("set STOCKFISH_TEST_BINARY for pinned native tests")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil || fmt.Sprintf("%x", h.Sum(nil)) != BinarySHA {
		t.Fatal("wrong binary", err)
	}
	p := NewPool(path)
	t.Cleanup(p.Close)
	if err = p.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNativeProfiles(t *testing.T) {
	p := live(t)
	for _, profile := range []string{"opponent", "interactive", "screen", "critical", "verify"} {
		for _, history := range [][]chess.Move{nil, {"e2e4"}, fool[:3], {"e2e4", "e7e5", "f1c4", "b8c6", "d1h5", "g8f6"}, fool, {"e2e4", "e7e5", "f1c4", "b8c6", "d1h5", "g8f6", "h5f7"}} {
			out, err := p.Search(t.Context(), Request{Profile: profile, History: history})
			if err != nil || out.Complete != (len(out.Lines) == out.Limits.MultiPV) || out.Perspective != "w" {
				t.Fatalf("%s %v: %v %+v", profile, history, err, out)
			}
			if len(history) == 4 || len(history) == 7 {
				if out.Terminal == "" || len(out.Lines) != 0 {
					t.Fatal(out)
				}
				continue
			}
			first := out.Lines[0]
			if len(history) <= 1 {
				if first.CP == nil || *first.CP < -200 || *first.CP > 200 {
					t.Fatal(first)
				}
			} else {
				want := 1
				if len(history) == 3 {
					want = -1
				}
				if first.Mate == nil || *first.Mate != want || first.CP != nil {
					t.Fatal(profile, history, first)
				}
			}
		}
	}
	out, err := p.Search(t.Context(), Request{Profile: "critical", History: fool[:2], Root: "g2g4"})
	if err != nil || out.Best != "g2g4" || out.Lines[0].Mate == nil || *out.Lines[0].Mate >= 0 {
		t.Fatal(out, err)
	}
	before, err := p.Search(t.Context(), Request{Profile: "interactive"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Search(t.Context(), Request{Profile: "opponent", Elo: 1450}); err != nil {
		t.Fatal(err)
	}
	after, err := p.Search(t.Context(), Request{Profile: "interactive"})
	if err != nil || before.Best != after.Best || *before.Lines[0].CP != *after.Lines[0].CP {
		t.Fatal(after, err)
	}
}

func TestNativeFaults(t *testing.T) {
	p := live(t)
	req := Request{Profile: "verify"}
	var wg sync.WaitGroup
	// Kill the child after the slot is acquired and before the node budget completes.
	old := p.slots[0].child
	wg.Go(func() {
		time.Sleep(3 * time.Millisecond)
		_ = old.cmd.Process.Kill()
	})
	if _, err := p.Search(t.Context(), req); err == nil {
		t.Fatal("death concealed")
	}
	wg.Wait()
	if old.cmd.ProcessState == nil {
		t.Fatal("not reaped")
	}
	if _, err := p.Search(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Millisecond)
		_, err := p.Search(ctx, req)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	}
	if _, err := p.Search(t.Context(), Request{Profile: "interactive"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Search(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	var children []*process
	for _, s := range p.slots {
		children = append(children, s.child)
	}
	p.Close()
	for _, child := range children {
		if child.cmd.ProcessState == nil {
			t.Fatal("orphan")
		}
	}
}
