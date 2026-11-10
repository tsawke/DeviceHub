package hub

import (
	"devicehub/internal/model"
	"devicehub/internal/testutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func engine(t *testing.T) *Engine {
	t.Helper()
	h, e := New(testutil.Dir(t))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { h.Store.DB.Close() })
	return h
}
func fixtureDevice(name string) model.Device {
	return model.Device{Name: name, OS: "linux", Arch: "amd64", Enabled: true, Cores: 8, MemoryGiB: 16, FreeMemoryGiB: 12, Runtimes: []string{"python", "shell"}, Backends: []string{"cpu"}, GPUs: []model.GPU{}, Tags: []string{}}
}
func fixtureTask() model.TaskSpec {
	return model.TaskSpec{Name: "test", Runtime: "python", Script: "print('hello')", Target: "auto", TimeoutSeconds: 10, Requirements: model.Requirements{Backend: "cpu"}, OutputPaths: []string{}}
}
func register(t *testing.T, h *Engine, name string) string {
	t.Helper()
	token, e := h.Register(fixtureDevice(name))
	if e != nil {
		t.Fatal(e)
	}
	return h.WorkerID(token)
}
func TestSchedulingOwnershipRetryAndLogs(t *testing.T) {
	h := engine(t)
	id := register(t, h, "first")
	other := register(t, h, "second")
	s := fixtureTask()
	s.Target = id
	task, e := h.CreateTask(s)
	if e != nil {
		t.Fatal(e)
	}
	if a, _ := h.Claim(other); a != nil {
		t.Fatal("wrong device claimed task")
	}
	a, e := h.Claim(id)
	if e != nil || a == nil {
		t.Fatalf("claim: %v", e)
	}
	if b, _ := h.Claim(id); b != nil {
		t.Fatal("double dispatch")
	}
	if _, e = h.AppendLog(other, task.ID, 1, 0, []byte("bad")); e == nil {
		t.Fatal("cross-Worker append accepted")
	}
	n, e := h.AppendLog(id, task.ID, 1, 0, []byte("你好\n"))
	if e != nil {
		t.Fatal(e)
	}
	if duplicate, _ := h.AppendLog(id, task.ID, 1, 0, []byte("你好\n")); duplicate != n {
		t.Fatal("duplicate log was not idempotent")
	}
	b, next, e := h.Store.Logs(task.ID, 1, 3)
	if e != nil || next != n || !strings.Contains(string(b), "好") {
		t.Fatalf("incremental logs: %q %d %v", b, next, e)
	}
	if _, e = h.Retry(task.ID); e == nil {
		t.Fatal("running task was retried")
	}
	if e = h.Finish(id, task.ID, 1, model.Result{Status: "succeeded"}); e != nil {
		t.Fatal(e)
	}
	if _, e = h.Retry(task.ID); e != nil {
		t.Fatal(e)
	}
	a, e = h.Claim(id)
	if e != nil || a == nil || a.Attempt != 2 {
		t.Fatal("retry did not create second attempt")
	}
	if _, e = h.AppendLog(id, task.ID, 1, n, []byte("stale")); e == nil {
		t.Fatal("stale attempt accepted")
	}
	b, _, _ = h.Store.Logs(task.ID, 1, 0)
	if string(b) != "你好\n" {
		t.Fatal("prior logs changed")
	}
}
func TestRestartReconcilesWithoutDuplicateExecution(t *testing.T) {
	dir := testutil.Dir(t)
	h, e := New(dir)
	if e != nil {
		t.Fatal(e)
	}
	id := register(t, h, "worker")
	task, _ := h.CreateTask(fixtureTask())
	a, _ := h.Claim(id)
	h.Store.DB.Close()
	h, e = New(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer h.Store.DB.Close()
	got, _ := h.Task(task.ID)
	if got.Status != "unknown" {
		t.Fatal(got.Status)
	}
	if v, _ := h.Claim(id); v != nil {
		t.Fatal("unknown execution redispatched")
	}
	if e = h.Heartbeat(id, fixtureDevice("worker"), task.ID, a.Attempt, true); e != nil {
		t.Fatal(e)
	}
	got, _ = h.Task(task.ID)
	if got.Status != "running" {
		t.Fatal("heartbeat did not reconcile")
	}
	if e = h.Finish(id, task.ID, 1, model.Result{Status: "succeeded"}); e != nil {
		t.Fatal(e)
	}
}
func TestConstraintsAndQueuedCancellation(t *testing.T) {
	h := engine(t)
	id := register(t, h, "cpu")
	s := fixtureTask()
	s.Requirements.Backend = "cuda"
	task, _ := h.CreateTask(s)
	if a, _ := h.Claim(id); a != nil {
		t.Fatal("CPU claimed CUDA task")
	}
	cs := h.Candidates(s)
	if len(cs) != 1 || cs[0].Eligible {
		t.Fatal("invalid compatibility preview")
	}
	if e := h.Cancel(task.ID); e != nil {
		t.Fatal(e)
	}
	got, _ := h.Task(task.ID)
	if got.Status != "cancelled" {
		t.Fatal(got.Status)
	}
	h.mu.Lock()
	h.devices[id].LastSeen = time.Now().Add(-2 * time.Minute)
	h.mu.Unlock()
	s = fixtureTask()
	if h.Candidates(s)[0].Eligible {
		t.Fatal("offline device eligible")
	}
}
func TestArtifactContainment(t *testing.T) {
	for _, name := range []string{"../secret", "/absolute", "C:/secret", "a\\b", "a/../../b", "a//b"} {
		if SafeName(name) {
			t.Fatalf("unsafe path accepted %q", name)
		}
	}
	root := testutil.Dir(t)
	if e := os.WriteFile(filepath.Join(root, "safe.txt"), []byte("ok"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := Contained(root, "safe.txt"); e != nil {
		t.Fatal(e)
	}
	outside := testutil.Dir(t)
	if e := os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, filepath.Join(root, "link")); e != nil {
		t.Log("symlink creation unavailable on this host; traversal checks remain verified")
		return
	}
	if _, e := Contained(root, "link/secret"); e == nil {
		t.Fatal("symlink escaped artifact root")
	}
}
func TestSSHUsesExistingKeysAndStrictHostVerification(t *testing.T) {
	args := strings.Join(SSHArgs(model.Device{SSH: &model.SSHConfig{Host: "my-alias", Port: 22}}, "uname -s"), " ")
	if !strings.Contains(args, "StrictHostKeyChecking=yes") || !strings.Contains(args, "BatchMode=yes") {
		t.Fatal(args)
	}
	h := engine(t)
	if _, e := h.AddSSH(model.Device{SSH: &model.SSHConfig{Host: "-oProxyCommand=bad"}}); e == nil {
		t.Fatal("SSH option injection accepted")
	}
}
