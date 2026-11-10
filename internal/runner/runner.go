package runner

import (
	"context"
	"devicehub/internal/host"
	"devicehub/internal/model"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func Run(ctx context.Context, a model.Assignment, dir string, output io.Writer) model.Result {
	if ctx.Err() != nil {
		return model.Result{Status: "cancelled", ExitCode: -1, Error: ctx.Err().Error()}
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return model.Result{Status: "failed", ExitCode: -1, Error: e.Error()}
	}
	var cmd *exec.Cmd
	file := "task.py"
	exe := host.Python()
	args := []string{"-u"}
	if a.Spec.Runtime == "shell" {
		exe = host.Shell()
		if runtime.GOOS == "windows" {
			file = "task.ps1"
			args = []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-File"}
		} else {
			file = "task.sh"
			args = []string{}
		}
	}
	if exe == "" {
		return model.Result{Status: "failed", ExitCode: -1, Error: "required runtime is unavailable"}
	}
	script := filepath.Join(dir, file)
	if e := os.WriteFile(script, []byte(a.Spec.Script), 0600); e != nil {
		return model.Result{Status: "failed", ExitCode: -1, Error: e.Error()}
	}
	args = append(args, script)
	cmd = exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Stdout = output
	cmd.Stderr = output
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1", "PYTHONIOENCODING=utf-8", "DEVICEHUB_TASK_ID="+a.TaskID)
	for k, v := range a.Spec.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	prepareProcess(cmd)
	if e := cmd.Start(); e != nil {
		return model.Result{Status: "failed", ExitCode: -1, Error: e.Error()}
	}
	stop, release := protectProcess(cmd)
	defer release()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case e := <-done:
		if e != nil {
			return model.Result{Status: "failed", ExitCode: cmd.ProcessState.ExitCode(), Error: e.Error()}
		}
		return model.Result{Status: "succeeded", ExitCode: 0}
	case <-ctx.Done():
		stopErr := stop()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			return model.Result{Status: "interrupted", ExitCode: -1, Error: "Could not confirm process termination; inspect the Worker before retrying."}
		}
		if stopErr != nil {
			return model.Result{Status: "interrupted", ExitCode: -1, Error: "Process termination could not be confirmed: " + stopErr.Error()}
		}
		fmt.Fprintln(output, "\n[DeviceHub] "+ctx.Err().Error())
		status := "cancelled"
		if ctx.Err() == context.DeadlineExceeded {
			status = "failed"
		}
		return model.Result{Status: status, ExitCode: -1, Error: ctx.Err().Error()}
	}
}
