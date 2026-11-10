package model

import "time"

type GPU struct {
	Name      string `json:"name"`
	MemoryMiB int    `json:"memory_mib"`
}
type Device struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	OS            string     `json:"os"`
	Arch          string     `json:"arch"`
	Transport     string     `json:"transport"`
	Enabled       bool       `json:"enabled"`
	LastSeen      time.Time  `json:"last_seen"`
	Cores         int        `json:"cores"`
	MemoryGiB     float64    `json:"memory_gib"`
	FreeMemoryGiB float64    `json:"free_memory_gib"`
	CPUPercent    float64    `json:"cpu_percent"`
	GPUs          []GPU      `json:"gpus"`
	Runtimes      []string   `json:"runtimes"`
	Backends      []string   `json:"backends"`
	Tags          []string   `json:"tags"`
	SSH           *SSHConfig `json:"ssh,omitempty"`
	Note          string     `json:"note,omitempty"`
	TokenHash     string     `json:"-"`
}
type SSHConfig struct {
	Host   string `json:"host"`
	User   string `json:"user,omitempty"`
	Port   int    `json:"port"`
	Python string `json:"python"`
}
type Requirements struct {
	OS        string   `json:"os,omitempty"`
	Arch      string   `json:"arch,omitempty"`
	Backend   string   `json:"backend,omitempty"`
	MemoryGiB float64  `json:"memory_gib,omitempty"`
	Tags      []string `json:"tags,omitempty"`
}
type TaskSpec struct {
	Name           string            `json:"name"`
	Runtime        string            `json:"runtime"`
	Script         string            `json:"script"`
	Target         string            `json:"target"`
	TimeoutSeconds int               `json:"timeout_seconds"`
	Requirements   Requirements      `json:"requirements"`
	OutputPaths    []string          `json:"output_paths"`
	Env            map[string]string `json:"env,omitempty"`
}
type Task struct {
	ID              string     `json:"id"`
	Spec            TaskSpec   `json:"spec"`
	Status          string     `json:"status"`
	DeviceID        string     `json:"device_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	StartedAt       *time.Time `json:"started_at,omitempty"`
	FinishedAt      *time.Time `json:"finished_at,omitempty"`
	Attempt         int        `json:"attempt"`
	ExitCode        *int       `json:"exit_code,omitempty"`
	Error           string     `json:"error,omitempty"`
	CancelRequested bool       `json:"cancel_requested"`
	LogBytes        int64      `json:"log_bytes"`
	Reason          string     `json:"reason,omitempty"`
	Artifacts       []Artifact `json:"artifacts"`
}
type Artifact struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}
type Assignment struct {
	TaskID  string   `json:"task_id"`
	Attempt int      `json:"attempt"`
	Spec    TaskSpec `json:"spec"`
}
type Result struct {
	Status   string `json:"status"`
	ExitCode int    `json:"exit_code"`
	Error    string `json:"error,omitempty"`
}
type Candidate struct {
	Device   Device   `json:"device"`
	Eligible bool     `json:"eligible"`
	Reasons  []string `json:"reasons"`
	Busy     bool     `json:"busy"`
	Score    float64  `json:"score"`
}

func Terminal(s string) bool {
	return s == "succeeded" || s == "failed" || s == "cancelled" || s == "interrupted"
}
