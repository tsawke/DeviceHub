package worker

import (
	"bytes"
	"context"
	"devicehub/internal/host"
	"devicehub/internal/model"
	"devicehub/internal/runner"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxLog = 16 << 20
const maxSpool = 64 << 20

type Config struct {
	Hub   string `json:"hub"`
	Token string `json:"token"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Data  string `json:"-"`
}
type pending struct {
	Assignment model.Assignment `json:"assignment"`
	Result     *model.Result    `json:"result,omitempty"`
}
type transientError struct{ err error }

func (e transientError) Error() string { return e.err.Error() }

type Worker struct {
	Config  Config
	Client  *http.Client
	mu      sync.Mutex
	current *pending
	running bool
}

func New(c Config) *Worker {
	return &Worker{Config: c, Client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, v []*http.Request) error { return http.ErrUseLastResponse }}}
}
func WriteJSON(file string, v any) error {
	if e := os.MkdirAll(filepath.Dir(file), 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	tmp := file + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, file)
}
func (w *Worker) Request(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		b, e := json.Marshal(input)
		if e != nil {
			return e
		}
		body = bytes.NewReader(b)
	}
	req, e := http.NewRequestWithContext(ctx, method, strings.TrimRight(w.Config.Hub, "/")+path, body)
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.Config.Token)
	resp, e := w.Client.Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("Hub HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	if output != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(output)
	}
	return nil
}
func (w *Worker) Register(ctx context.Context, enrollment string) error {
	d := host.Snapshot()
	if w.Config.Name != "" {
		d.Name = w.Config.Name
	}
	var result struct{ ID, Token string }
	if e := w.Request(ctx, "POST", "/api/worker/register", map[string]any{"enrollment": enrollment, "device": d}, &result); e != nil {
		return e
	}
	w.Config.ID = result.ID
	w.Config.Token = result.Token
	return WriteJSON(filepath.Join(w.Config.Data, "identity.json"), w.Config)
}
func (w *Worker) heartbeat(ctx context.Context) {
	d := host.Snapshot()
	if w.Config.Name != "" {
		d.Name = w.Config.Name
	}
	w.mu.Lock()
	id := ""
	attempt := 0
	if w.current != nil {
		id = w.current.Assignment.TaskID
		attempt = w.current.Assignment.Attempt
	}
	running := w.running
	w.mu.Unlock()
	if e := w.Request(ctx, "POST", "/api/worker/heartbeat", map[string]any{"device": d, "task_id": id, "attempt": attempt, "running": running}, nil); e != nil {
		log.Printf("heartbeat unavailable; keeping local state")
	}
}
func (w *Worker) Run(ctx context.Context) error {
	if e := os.MkdirAll(w.Config.Data, 0700); e != nil {
		return e
	}
	unlock, e := acquireLock(filepath.Join(w.Config.Data, "worker.lock"))
	if e != nil {
		return e
	}
	defer unlock()
	if w.Config.Token == "" {
		return errors.New("Worker identity is missing; enroll first")
	}
	stateFile := filepath.Join(w.Config.Data, "current.json")
	if b, e := os.ReadFile(stateFile); e == nil {
		var p pending
		if e = json.Unmarshal(b, &p); e != nil {
			return e
		}
		if p.Result == nil {
			p.Result = &model.Result{Status: "interrupted", ExitCode: -1, Error: "Worker restarted during execution. Inspect the previous process before retrying; no automatic re-execution was performed."}
			if e = WriteJSON(stateFile, p); e != nil {
				return e
			}
		}
		w.current = &p
	}
	w.heartbeat(ctx)
	hbCtx, hbCancel := context.WithCancel(ctx)
	defer hbCancel()
	go func() {
		timer := time.NewTicker(15 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-timer.C:
				w.heartbeat(hbCtx)
			}
		}
	}()
	for ctx.Err() == nil {
		w.mu.Lock()
		p := w.current
		w.mu.Unlock()
		if p != nil {
			if e = w.report(ctx, p); e != nil {
				log.Print("result delivery pending; retrying after reconnect")
				if !sleep(ctx, 5*time.Second) {
					break
				}
				continue
			}
			if e = os.Remove(stateFile); e != nil && !os.IsNotExist(e) {
				return e
			}
			w.mu.Lock()
			w.current = nil
			w.mu.Unlock()
			continue
		}
		var a *model.Assignment
		if e = w.Request(ctx, "POST", "/api/worker/claim", nil, &a); e != nil {
			if !sleep(ctx, 5*time.Second) {
				break
			}
			continue
		}
		if a == nil {
			if !sleep(ctx, 2*time.Second) {
				break
			}
			continue
		}
		p = &pending{Assignment: *a}
		if e = WriteJSON(stateFile, p); e != nil {
			return e
		}
		w.mu.Lock()
		w.current = p
		w.running = true
		w.mu.Unlock()
		dir := w.runDir(*a)
		if e = os.MkdirAll(dir, 0700); e != nil {
			return e
		}
		out, e := os.OpenFile(filepath.Join(dir, "output.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if e != nil {
			return e
		}
		runCtx, runCancel := context.WithTimeout(ctx, time.Duration(a.Spec.TimeoutSeconds)*time.Second)
		done := make(chan model.Result, 1)
		go func() { done <- runner.Run(runCtx, *a, dir, &limitedWriter{w: out, remaining: maxSpool}) }()
		tick := time.NewTicker(2 * time.Second)
		var result model.Result
		executing := true
		for executing {
			select {
			case result = <-done:
				executing = false
			case <-tick.C:
				var control struct {
					Cancel bool `json:"cancel"`
				}
				if w.Request(ctx, "GET", w.taskURL(*a, "control"), nil, &control) == nil && control.Cancel {
					runCancel()
				}
				_ = w.uploadLogs(ctx, *a)
			}
		}
		tick.Stop()
		runCancel()
		_ = out.Close()
		p.Result = &result
		if e = WriteJSON(stateFile, p); e != nil {
			return e
		}
		w.mu.Lock()
		w.running = false
		w.mu.Unlock()
	}
	return ctx.Err()
}

type limitedWriter struct {
	w         io.Writer
	remaining int
}

func (l *limitedWriter) Write(b []byte) (int, error) {
	original := len(b)
	if l.remaining <= 0 {
		return original, nil
	}
	if len(b) > l.remaining {
		b = b[:l.remaining]
	}
	n, e := l.w.Write(b)
	l.remaining -= n
	return original, e
}
func (w *Worker) runDir(a model.Assignment) string {
	return filepath.Join(w.Config.Data, "runs", a.TaskID, strconv.Itoa(a.Attempt))
}
func (w *Worker) taskURL(a model.Assignment, action string) string {
	return "/api/worker/tasks/" + a.TaskID + "/" + action + "?attempt=" + strconv.Itoa(a.Attempt)
}
func (w *Worker) uploadLogs(ctx context.Context, a model.Assignment) error {
	var control struct {
		LogBytes int64 `json:"log_bytes"`
	}
	if e := w.Request(ctx, "GET", w.taskURL(a, "control"), nil, &control); e != nil {
		return e
	}
	f, e := os.Open(filepath.Join(w.runDir(a), "output.log"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	defer f.Close()
	offset := control.LogBytes
	if _, e = f.Seek(offset, io.SeekStart); e != nil {
		return e
	}
	buf := make([]byte, 64*1024)
	for offset < maxLog {
		n, readErr := f.Read(buf)
		if n > 0 {
			var result struct {
				Next int64 `json:"next"`
			}
			if e = w.Request(ctx, "POST", w.taskURL(a, "logs"), map[string]any{"offset": offset, "data": buf[:n]}, &result); e != nil {
				return e
			}
			if result.Next <= offset {
				break
			}
			offset = result.Next
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	return nil
}
func (w *Worker) report(ctx context.Context, p *pending) error {
	if e := w.uploadLogs(ctx, p.Assignment); e != nil {
		return e
	}
	if p.Result.Status == "succeeded" {
		if e := w.uploadArtifacts(ctx, p.Assignment); e != nil {
			var transient transientError
			if errors.As(e, &transient) {
				return e
			}
			p.Result.Status = "failed"
			p.Result.Error = "Execution succeeded, but artifact collection failed: " + e.Error()
			_ = WriteJSON(filepath.Join(w.Config.Data, "current.json"), p)
		}
	}
	return w.Request(ctx, "POST", w.taskURL(p.Assignment, "finish"), p.Result, nil)
}
func (w *Worker) uploadArtifacts(ctx context.Context, a model.Assignment) error {
	root := w.runDir(a)
	realRoot, e := filepath.EvalSymlinks(root)
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	count := 0
	for _, pattern := range a.Spec.OutputPaths {
		if !safeRelative(pattern) {
			return errors.New("invalid output pattern")
		}
		matches, e := filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
		if e != nil {
			return e
		}
		if len(matches) == 0 {
			return fmt.Errorf("declared output was not created: %s", pattern)
		}
		for _, p := range matches {
			info, e := os.Lstat(p)
			if e != nil {
				return e
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("output must be a regular file: %s", pattern)
			}
			real, e := filepath.EvalSymlinks(p)
			if e != nil {
				return e
			}
			rel, e := filepath.Rel(realRoot, real)
			if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return errors.New("output escapes task directory")
			}
			name := filepath.ToSlash(rel)
			if seen[name] {
				continue
			}
			seen[name] = true
			count++
			if count > 64 || info.Size() > 32<<20 {
				return errors.New("artifact limit: 64 files, 32 MiB per file")
			}
			f, e := os.Open(real)
			if e != nil {
				return e
			}
			req, e := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(w.Config.Hub, "/")+w.taskURL(a, "artifacts")+"&name="+url.QueryEscape(name), f)
			if e != nil {
				f.Close()
				return e
			}
			req.Header.Set("Authorization", "Bearer "+w.Config.Token)
			req.Header.Set("Content-Type", "application/octet-stream")
			resp, e := w.Client.Do(req)
			f.Close()
			if e != nil {
				return transientError{e}
			}
			io.Copy(io.Discard, io.LimitReader(resp.Body, 2048))
			resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				if resp.StatusCode >= 500 {
					return transientError{fmt.Errorf("artifact upload HTTP %d", resp.StatusCode)}
				}
				return fmt.Errorf("artifact upload HTTP %d", resp.StatusCode)
			}
		}
	}
	return nil
}
func safeRelative(p string) bool {
	if p == "" || strings.ContainsAny(p, "\\:\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	for _, s := range strings.Split(p, "/") {
		if s == ".." || s == "." || s == "" {
			return false
		}
	}
	return true
}
func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
