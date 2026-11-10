package worker

import (
	"context"
	"devicehub/internal/host"
	"devicehub/internal/hub"
	"devicehub/internal/model"
	"devicehub/internal/testutil"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestActualPythonExecutionArtifactsAndCancellation(t *testing.T) {
	if host.Python() == "" {
		t.Fatal("Python required for execution integration test")
	}
	h, e := hub.New(testutil.Dir(t))
	if e != nil {
		t.Fatal(e)
	}
	defer h.Store.DB.Close()
	server := httptest.NewServer((&hub.Server{H: h, Admin: "integration-test-only"}).Handler())
	defer server.Close()
	token, e := h.Register(host.Snapshot())
	if e != nil {
		t.Fatal(e)
	}
	id := h.WorkerID(token)
	w := New(Config{Hub: server.URL, Token: token, ID: id, Data: testutil.Dir(t)})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Error("Worker did not stop")
		}
	}()
	spec := model.TaskSpec{Name: "real Python", Runtime: "python", Script: "from pathlib import Path\nprint('真实执行', flush=True)\nPath('result.json').write_text('{\"ok\": true}', encoding='utf-8')\n", Target: id, TimeoutSeconds: 15, Requirements: model.Requirements{Backend: "cpu"}, OutputPaths: []string{"result.json"}}
	task, e := h.CreateTask(spec)
	if e != nil {
		t.Fatal(e)
	}
	got := waitTask(t, h, task.ID, func(t model.Task) bool { return model.Terminal(t.Status) }, 25*time.Second)
	if got.Status != "succeeded" {
		t.Fatalf("Python execution: %s %s", got.Status, got.Error)
	}
	if len(got.Artifacts) != 1 {
		t.Fatal("missing result artifact")
	}
	b, _, _ := h.Store.Logs(task.ID, 1, 0)
	if !strings.Contains(string(b), "真实执行") {
		t.Fatalf("logs: %q", b)
	}
	b, e = os.ReadFile(filepath.Join(h.ArtifactDir(task.ID, 1), "result.json"))
	if e != nil || !strings.Contains(string(b), "true") {
		t.Fatal("artifact was not collected")
	}
	spec.Name = "cancellation"
	spec.Script = "import time\nprint('started', flush=True)\ntime.sleep(60)\n"
	spec.OutputPaths = []string{}
	spec.TimeoutSeconds = 90
	task, e = h.CreateTask(spec)
	if e != nil {
		t.Fatal(e)
	}
	waitTask(t, h, task.ID, func(t model.Task) bool { return t.LogBytes > 0 }, 20*time.Second)
	if e = h.Cancel(task.ID); e != nil {
		t.Fatal(e)
	}
	got = waitTask(t, h, task.ID, func(t model.Task) bool { return model.Terminal(t.Status) }, 15*time.Second)
	if got.Status != "cancelled" {
		t.Fatalf("cancel result: %s %s", got.Status, got.Error)
	}
}
func waitTask(t *testing.T, h *hub.Engine, id string, predicate func(model.Task) bool, timeout time.Duration) model.Task {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		v, ok := h.Task(id)
		if ok && predicate(v) {
			return v
		}
		time.Sleep(100 * time.Millisecond)
	}
	v, _ := h.Task(id)
	t.Fatalf("task timed out: %+v", v)
	return v
}
func TestOutputPathsRejectTraversal(t *testing.T) {
	for _, s := range []string{"../x", "/tmp/x", "C:/x", "a\\b", "a/../x"} {
		if safeRelative(s) {
			t.Fatal(s)
		}
	}
}
func TestFileLockPreventsDuplicateWorker(t *testing.T) {
	path := filepath.Join(testutil.Dir(t), "worker.lock")
	unlock, e := acquireLock(path)
	if e != nil {
		t.Fatal(e)
	}
	defer unlock()
	if other, e := acquireLock(path); e == nil {
		other()
		t.Fatal("second Worker acquired identity lock")
	}
}
