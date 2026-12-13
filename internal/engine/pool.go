package engine

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type process struct {
	cmd   *exec.Cmd
	input io.WriteCloser
	lines chan string
	done  chan struct{}
}

func (p *process) send(cmd string) error {
	_, err := fmt.Fprintln(p.input, cmd)
	return err
}
func (p *process) read(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case line, ok := <-p.lines:
		if !ok {
			return "", io.ErrUnexpectedEOF
		}
		return line, nil
	}
}

func (p *process) ready(ctx context.Context) error {
	if err := p.send("isready"); err != nil {
		return err
	}
	for {
		line, err := p.read(ctx)
		if err != nil {
			return err
		}
		if line == "readyok" {
			return nil
		}
		if !strings.HasPrefix(line, "info string ") {
			return ErrProtocol
		}
	}
}

func (p *process) handshake(ctx context.Context) error {
	if err := p.send("uci"); err != nil {
		return err
	}
	required := map[string]bool{"Hash": true, "Threads": true, "MultiPV": true, "UCI_LimitStrength": true, "UCI_Elo": true, "EvalFile": true}
	identified := false
	for {
		line, err := p.read(ctx)
		if err != nil {
			return err
		}
		if line == "uciok" {
			break
		}
		if strings.HasPrefix(line, "id name ") {
			identified = line == "id name Stockfish 19"
		}
		if strings.HasPrefix(line, "option name ") {
			name, _, ok := strings.Cut(strings.TrimPrefix(line, "option name "), " type ")
			if ok && (name != "EvalFile" || strings.HasSuffix(line, " default "+Network)) {
				delete(required, name)
			}
		}
	}
	if !identified || len(required) != 0 {
		return ErrProtocol
	}
	if err := p.send("setoption name Threads value 1\nsetoption name Hash value 16"); err != nil {
		return err
	}
	return p.ready(ctx)
}

func launch(ctx context.Context, path string) (*process, error) {
	p := &process{cmd: exec.Command(path), lines: make(chan string, 32), done: make(chan struct{})}
	in, err := p.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	p.input = in
	out, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = p.cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		defer close(p.lines)
		s := bufio.NewScanner(out)
		for s.Scan() {
			select {
			case p.lines <- s.Text():
			case <-p.done:
				return
			}
		}
	}()
	if err = p.handshake(ctx); err != nil {
		p.close()
		return nil, err
	}
	return p, nil
}

func (p *process) close() {
	close(p.done)
	_ = p.input.Close()
	_ = p.cmd.Process.Kill()
	for range p.lines {
	}
	_ = p.cmd.Wait()
}

func (p *process) stop() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if p.send("stop") != nil {
		return false
	}
	for {
		line, err := p.read(ctx)
		if err != nil {
			return false
		}
		if strings.HasPrefix(line, "bestmove ") {
			return p.ready(ctx) == nil
		}
	}
}

// One slot per class reserves capacity for interactive work during imports.
// A slot is released only after the old child has been reaped or synchronized.
type slot struct {
	token chan struct{}
	child *process
}
type Pool struct {
	mu     sync.RWMutex
	closed bool
	path   string
	slots  [2]slot
	queue  [2]chan struct{}
}

func NewPool(path string) *Pool {
	p := &Pool{path: path}
	for i := range p.slots {
		p.queue[i] = make(chan struct{}, 4)
		p.slots[i].token = make(chan struct{}, 1)
	}
	return p
}

func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	p.closed = true
	for _, s := range p.slots {
		if s.child != nil {
			s.child.close()
		}
	}
}

func (p *Pool) use(ctx context.Context, index int, out *Result) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.closed {
		return io.ErrClosedPipe
	}
	s := &p.slots[index]
	select {
	case s.token <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.token }()
	if err := ctx.Err(); err != nil {
		return err
	}
	var err error
	if s.child == nil {
		startup, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		s.child, err = launch(startup, p.path)
		if err != nil {
			return err
		}
	}
	if out == nil {
		err = s.child.ready(ctx)
	} else {
		*out, err = s.child.search(ctx, *out)
	}
	if err != nil {
		if out != nil && ctx.Err() != nil && s.child.stop() {
			return ctx.Err()
		}
		slog.Warn("engine process discarded", "pool", index)
		s.child.close()
		s.child = nil
	}
	return err
}

func (p *Pool) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for i := range p.slots {
		if err := p.use(ctx, i, nil); err != nil {
			return err
		}
	}
	return nil
}

func (p *Pool) Search(ctx context.Context, req Request) (Result, error) {
	index := 0
	if req.Profile == "interactive" || req.Profile == "opponent" {
		index = 1
	}
	select {
	case p.queue[index] <- struct{}{}:
	default:
		slog.Warn("engine saturated", "pool", index)
		return Result{}, ErrBusy
	}
	defer func() { <-p.queue[index] }()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := prepare(req)
	if err != nil || out.Terminal != "" {
		return out, err
	}
	err = p.use(ctx, index, &out)
	if err != nil {
		return Result{}, fmt.Errorf("search: %w", err)
	}
	return out, nil
}
