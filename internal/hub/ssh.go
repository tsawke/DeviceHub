package hub

import (
	"context"
	"devicehub/internal/model"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func SSHArgs(d model.Device, command string) []string {
	args := []string{"-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "ConnectTimeout=8", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=2", "-p", fmt.Sprint(d.SSH.Port)}
	host := d.SSH.Host
	if d.SSH.User != "" {
		host = d.SSH.User + "@" + host
	}
	return append(args, host, command)
}
func (h *Engine) ProbeSSH(ctx context.Context, d model.Device) (bool, string) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	command := "uname -s; uname -m; if command -v " + d.SSH.Python + " >/dev/null 2>&1; then printf 'python=yes'; else printf 'python=no'; fi"
	cmd := exec.CommandContext(ctx, "ssh", SSHArgs(d, command)...)
	b, e := cmd.CombinedOutput()
	note := strings.TrimSpace(string(b))
	if len(note) > 2000 {
		note = note[:2000]
	}
	ok := e == nil
	osName, arch := "", ""
	if ok {
		lines := strings.Split(note, "\n")
		if len(lines) >= 2 {
			osName = strings.ToLower(strings.TrimSpace(lines[0]))
			arch = strings.TrimSpace(lines[1])
			if arch == "x86_64" {
				arch = "amd64"
			}
			if arch == "aarch64" {
				arch = "arm64"
			}
		}
	}
	if e != nil && note == "" {
		note = e.Error()
	}
	_ = h.SSHProbeResult(d.ID, osName, arch, ok, note)
	return ok, note
}

type sshWriter struct {
	h      *Engine
	device string
	a      model.Assignment
	mu     sync.Mutex
	offset int64
}

func (w *sshWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n, e := w.h.AppendLog(w.device, w.a.TaskID, w.a.Attempt, w.offset, b)
	if e == nil {
		w.offset = n
	}
	return len(b), e
}
func (h *Engine) RunSSH(ctx context.Context, d model.Device, a model.Assignment) {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(a.Spec.TimeoutSeconds)*time.Second)
	defer cancel()
	base := "$HOME/.devicehub/runs/" + a.TaskID + "/" + fmt.Sprint(a.Attempt)
	program := "sh -s"
	if a.Spec.Runtime == "python" {
		program = d.SSH.Python + " -u -"
	}
	command := "umask 077; mkdir -p \"" + base + "\" && cd \"" + base + "\" && exec " + program
	cmd := exec.CommandContext(runCtx, "ssh", SSHArgs(d, command)...)
	cmd.Stdin = strings.NewReader(a.Spec.Script)
	writer := &sshWriter{h: h, device: d.ID, a: a}
	cmd.Stdout = writer
	cmd.Stderr = writer
	done := make(chan error, 1)
	go func() { done <- cmd.Run() }()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case e := <-done:
			r := model.Result{Status: "succeeded", ExitCode: 0}
			if e != nil {
				r.Status = "failed"
				r.ExitCode = -1
				r.Error = e.Error()
				if cmd.ProcessState != nil {
					r.ExitCode = cmd.ProcessState.ExitCode()
				}
			}
			if runCtx.Err() != nil {
				r.Status = "interrupted"
				r.Error = "SSH connection stopped. The remote process may still exist; inspect the device before retrying."
			}
			_ = h.Finish(d.ID, a.TaskID, a.Attempt, r)
			return
		case <-tick.C:
			h.SetSSHSeen(d.ID)
			t, ok := h.Task(a.TaskID)
			if !ok || t.CancelRequested {
				cancel()
			}
		}
	}
}
func (h *Engine) RunMaintenance(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	inFlight := sync.Map{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.Reconcile()
			queued := false
			for _, t := range h.Tasks() {
				if t.Status == "queued" {
					queued = true
					break
				}
			}
			if !queued {
				continue
			}
			for _, d := range h.Devices() {
				if d.Transport != "ssh" || !d.Enabled {
					continue
				}
				if _, loaded := inFlight.LoadOrStore(d.ID, true); loaded {
					continue
				}
				go func(d model.Device) {
					defer inFlight.Delete(d.ID)
					if time.Since(d.LastSeen) > 50*time.Second {
						if ok, _ := h.ProbeSSH(ctx, d); !ok {
							return
						}
					}
					a, e := h.Claim(d.ID)
					if e == nil && a != nil {
						h.RunSSH(ctx, d, *a)
					}
				}(d)
			}
		}
	}
}
