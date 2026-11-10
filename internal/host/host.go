package host

import (
	"context"
	"devicehub/internal/model"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func Python() string {
	names := []string{"python3", "python"}
	if runtime.GOOS == "windows" {
		names = []string{"python", "python3"}
	}
	for _, p := range names {
		if v, e := exec.LookPath(p); e == nil {
			return v
		}
	}
	return ""
}
func Shell() string {
	names := []string{"sh", "bash"}
	if runtime.GOOS == "windows" {
		names = []string{"pwsh", "powershell"}
	}
	for _, p := range names {
		if v, e := exec.LookPath(p); e == nil {
			return v
		}
	}
	return ""
}
func Snapshot() model.Device {
	name, _ := os.Hostname()
	d := model.Device{Name: name, OS: runtime.GOOS, Arch: runtime.GOARCH, Cores: runtime.NumCPU(), Enabled: true, Transport: "agent", LastSeen: time.Now().UTC(), GPUs: []model.GPU{}, Runtimes: []string{}, Backends: []string{"cpu"}, Tags: []string{}}
	if v, e := mem.VirtualMemory(); e == nil {
		d.MemoryGiB = float64(v.Total) / (1 << 30)
		d.FreeMemoryGiB = float64(v.Available) / (1 << 30)
	}
	if v, e := cpu.Percent(0, false); e == nil && len(v) > 0 {
		d.CPUPercent = v[0]
	}
	if Python() != "" {
		d.Runtimes = append(d.Runtimes, "python")
	}
	if Shell() != "" {
		d.Runtimes = append(d.Runtimes, "shell")
	}
	if p, e := exec.LookPath("nvidia-smi"); e == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		b, e := exec.CommandContext(ctx, p, "--query-gpu=name,memory.total", "--format=csv,noheader,nounits").Output()
		if e == nil {
			for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
				parts := strings.Split(line, ",")
				if len(parts) == 2 {
					n, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
					d.GPUs = append(d.GPUs, model.GPU{Name: strings.TrimSpace(parts[0]), MemoryMiB: n})
				}
			}
			if len(d.GPUs) > 0 {
				d.Backends = append(d.Backends, "cuda")
			}
		}
	}
	// Metal/MPS availability requires a runtime probe; do not infer it from macOS alone.
	return d
}
