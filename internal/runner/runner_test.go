package runner

import (
	"bytes"
	"context"
	"devicehub/internal/host"
	"devicehub/internal/model"
	"devicehub/internal/testutil"
	"github.com/shirou/gopsutil/v4/process"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCancellationTerminatesChildProcess(t *testing.T) {
	dir := testutil.Dir(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	script := "import subprocess, sys, time\nfrom pathlib import Path\np = subprocess.Popen([sys.executable, '-c', 'import time; time.sleep(60)'])\nPath('child.pid').write_text(str(p.pid))\nprint('ready', flush=True)\ntime.sleep(60)\n"
	a := model.Assignment{TaskID: "child-test", Attempt: 1, Spec: model.TaskSpec{Runtime: "python", Script: script}}
	done := make(chan model.Result, 1)
	var out bytes.Buffer
	go func() { done <- Run(ctx, a, dir, &out) }()
	var pid int
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		b, e := os.ReadFile(filepath.Join(dir, "child.pid"))
		if e == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
			if pid > 0 {
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if pid == 0 {
		cancel()
		<-done
		t.Fatal("child did not start")
	}
	t.Cleanup(func() {
		if p, e := os.FindProcess(pid); e == nil {
			_ = p.Kill()
		}
	})
	cancel()
	select {
	case r := <-done:
		if r.Status != "cancelled" {
			t.Fatal(r)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("cancellation timed out")
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		alive, _ := process.PidExists(int32(pid))
		if !alive {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("child process survived cancellation")
}
func TestExitCodeAndShell(t *testing.T) {
	dir := testutil.Dir(t)
	r := Run(context.Background(), model.Assignment{TaskID: "exit", Spec: model.TaskSpec{Runtime: "python", Script: "raise SystemExit(7)"}}, dir, &bytes.Buffer{})
	if r.Status != "failed" || r.ExitCode != 7 {
		t.Fatal(r)
	}
	if host.Shell() == "" {
		t.Fatal("shell unavailable")
	}
	script := "printf 'shell-ok\\n'"
	if runtime.GOOS == "windows" {
		script = "Write-Output 'shell-ok'"
	}
	var output bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r = Run(ctx, model.Assignment{TaskID: "shell", Spec: model.TaskSpec{Runtime: "shell", Script: script}}, testutil.Dir(t), &output)
	if r.Status != "succeeded" || !strings.Contains(output.String(), "shell-ok") {
		t.Fatalf("shell: %+v %s", r, output.String())
	}
}
