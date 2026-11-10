package hub

import (
	"crypto/rand"
	"crypto/sha256"
	"devicehub/internal/model"
	"devicehub/internal/store"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const Version = "0.1.0"
const MaxLogBytes = 16 << 20
const MaxArtifactBytes = 32 << 20

type Engine struct {
	mu          sync.Mutex
	Store       *store.Store
	Dir         string
	devices     map[string]*model.Device
	tasks       map[string]*model.Task
	subscribers map[chan string]bool
}

func RandomToken() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func Hash(s string) string       { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func newID(prefix string) string { return prefix + RandomToken()[:16] }
func New(dir string) (*Engine, error) {
	absolute, e := filepath.Abs(dir)
	if e != nil {
		return nil, e
	}
	s, e := store.Open(absolute)
	if e != nil {
		return nil, e
	}
	h := &Engine{Store: s, Dir: absolute, devices: map[string]*model.Device{}, tasks: map[string]*model.Task{}, subscribers: map[chan string]bool{}}
	var ds []*model.Device
	var ts []*model.Task
	if e = s.Load("device", &ds); e != nil {
		return nil, e
	}
	if e = s.Load("task", &ts); e != nil {
		return nil, e
	}
	for _, d := range ds {
		d.TokenHash = s.Credential(d.ID)
		h.devices[d.ID] = d
	}
	for _, t := range ts {
		t.LogBytes = s.LogSize(t.ID, t.Attempt)
		if t.Status == "running" {
			if d := h.devices[t.DeviceID]; d != nil && d.Transport == "ssh" {
				t.Status = "interrupted"
				t.Error = "Hub restarted during SSH execution; check the remote process before retrying."
				now := time.Now().UTC()
				t.FinishedAt = &now
			} else {
				t.Status = "unknown"
				t.Error = "Waiting for Worker reconciliation after Hub restart."
			}
			if e = s.Put("task", t.ID, t); e != nil {
				return nil, e
			}
		}
		h.tasks[t.ID] = t
	}
	return h, nil
}
func copyValue[T any](v T) T { b, _ := json.Marshal(v); var c T; _ = json.Unmarshal(b, &c); return c }
func (h *Engine) emit(kind string) {
	for ch := range h.subscribers {
		select {
		case ch <- kind:
		default:
		}
	}
}
func (h *Engine) Subscribe() (chan string, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan string, 16)
	h.subscribers[ch] = true
	return ch, func() { h.mu.Lock(); delete(h.subscribers, ch); h.mu.Unlock() }
}
func (h *Engine) Devices() []model.Device {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := []model.Device{}
	for _, d := range h.devices {
		out = append(out, copyValue(*d))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (h *Engine) Tasks() []model.Task {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := []model.Task{}
	for _, t := range h.tasks {
		out = append(out, copyValue(*t))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}
func (h *Engine) Task(id string) (model.Task, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t, ok := h.tasks[id]
	if !ok {
		return model.Task{}, false
	}
	return copyValue(*t), true
}
func (h *Engine) Device(id string) (model.Device, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d, ok := h.devices[id]
	if !ok {
		return model.Device{}, false
	}
	return copyValue(*d), true
}
func (h *Engine) Register(d model.Device) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d.ID = newID("dev_")
	token := RandomToken()
	d.TokenHash = Hash(token)
	d.Transport = "agent"
	d.Enabled = true
	d.LastSeen = time.Now().UTC()
	if d.Name == "" {
		d.Name = "Worker"
	}
	if e := h.Store.SetCredential(d.ID, d.TokenHash); e != nil {
		return "", e
	}
	if e := h.Store.Put("device", d.ID, d); e != nil {
		return "", e
	}
	h.devices[d.ID] = &d
	h.emit("devices")
	return token, nil
}
func (h *Engine) EnsureLocal(d model.Device) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	d.ID = "local"
	d.Transport = "agent"
	if old := h.devices["local"]; old != nil {
		return "", nil
	}
	token := RandomToken()
	d.TokenHash = Hash(token)
	d.LastSeen = time.Time{}
	if e := h.Store.SetCredential(d.ID, d.TokenHash); e != nil {
		return "", e
	}
	if e := h.Store.Put("device", d.ID, d); e != nil {
		return "", e
	}
	h.devices[d.ID] = &d
	return token, nil
}
func (h *Engine) WorkerID(token string) string {
	hash := Hash(token)
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, d := range h.devices {
		if d.Transport == "agent" && d.TokenHash == hash {
			return id
		}
	}
	return ""
}
func (h *Engine) Heartbeat(id string, d model.Device, taskID string, attempt int, running bool) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	old := h.devices[id]
	if old == nil {
		return errors.New("unknown Worker")
	}
	d.ID = id
	d.Name = old.Name
	d.Transport = old.Transport
	d.Enabled = old.Enabled
	d.Tags = old.Tags
	d.TokenHash = old.TokenHash
	d.LastSeen = time.Now().UTC()
	if e := h.Store.Put("device", id, d); e != nil {
		return e
	}
	h.devices[id] = &d
	if t := h.tasks[taskID]; t != nil && t.DeviceID == id && t.Attempt == attempt && t.Status == "unknown" && running {
		t.Status = "running"
		t.Error = ""
		if e := h.Store.Put("task", t.ID, t); e != nil {
			return e
		}
		h.emit("tasks")
	}
	h.emit("devices")
	return nil
}
func (h *Engine) UpdateDevice(id, name string, enabled bool, tags []string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.devices[id]
	if d == nil {
		return errors.New("device not found")
	}
	d.Name = name
	d.Enabled = enabled
	d.Tags = tags
	if e := h.Store.Put("device", id, d); e != nil {
		return e
	}
	h.emit("devices")
	return nil
}
func ValidateSpec(s *model.TaskSpec) error {
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" || len(s.Name) > 160 {
		return errors.New("task name must contain 1–160 bytes")
	}
	if s.Runtime != "python" && s.Runtime != "shell" {
		return errors.New("runtime must be python or shell")
	}
	if strings.TrimSpace(s.Script) == "" || len(s.Script) > 256*1024 {
		return errors.New("script must contain 1–262144 bytes")
	}
	if s.Target == "" {
		s.Target = "auto"
	}
	if s.TimeoutSeconds == 0 {
		s.TimeoutSeconds = 3600
	}
	if s.TimeoutSeconds < 1 || s.TimeoutSeconds > 604800 {
		return errors.New("timeout must be between 1 and 604800 seconds")
	}
	if s.Requirements.MemoryGiB < 0 {
		return errors.New("memory requirement must be non-negative")
	}
	if s.Requirements.Backend == "" {
		s.Requirements.Backend = "cpu"
		if strings.Contains(s.Script, ".cuda(") || strings.Contains(s.Script, "device=\"cuda") || strings.Contains(s.Script, "device='cuda") {
			s.Requirements.Backend = "cuda"
		}
	}
	if s.Requirements.Backend != "cpu" && s.Requirements.Backend != "cuda" && s.Requirements.Backend != "mps" {
		return errors.New("unsupported backend")
	}
	if len(s.OutputPaths) > 32 {
		return errors.New("at most 32 output patterns are allowed")
	}
	for _, p := range s.OutputPaths {
		if !SafeName(p) {
			return errors.New("outputs must be relative paths without parent traversal or wildcards in directories")
		}
		if _, e := path.Match(p, "test"); e != nil {
			return errors.New("invalid output pattern")
		}
	}
	validEnv := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	for k, v := range s.Env {
		if !validEnv.MatchString(k) || strings.IndexByte(v, 0) >= 0 {
			return errors.New("invalid environment variable")
		}
	}
	return nil
}
func SafeName(p string) bool {
	if p == "" || len(p) > 240 || strings.ContainsAny(p, "\\:\x00") || strings.HasPrefix(p, "/") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." || part == "" {
			return false
		}
	}
	return true
}
func (h *Engine) CreateTask(s model.TaskSpec) (model.Task, error) {
	if e := ValidateSpec(&s); e != nil {
		return model.Task{}, e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if s.Target != "auto" && h.devices[s.Target] == nil {
		return model.Task{}, errors.New("target device not found")
	}
	t := model.Task{ID: newID("task_"), Spec: s, Status: "queued", CreatedAt: time.Now().UTC(), Artifacts: []model.Artifact{}}
	if e := h.Store.Put("task", t.ID, t); e != nil {
		return t, e
	}
	h.tasks[t.ID] = &t
	h.emit("tasks")
	return copyValue(t), nil
}
func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}
func (h *Engine) busy(id string) bool {
	for _, t := range h.tasks {
		if t.DeviceID == id && (t.Status == "running" || t.Status == "unknown") {
			return true
		}
	}
	return false
}
func (h *Engine) candidates(s model.TaskSpec) []model.Candidate {
	out := []model.Candidate{}
	for _, d := range h.devices {
		c := model.Candidate{Device: copyValue(*d), Eligible: true, Reasons: []string{}, Busy: h.busy(d.ID)}
		reject := func(r string) { c.Eligible = false; c.Reasons = append(c.Reasons, r) }
		if !d.Enabled {
			reject("设备已暂停接收新任务")
		}
		if time.Since(d.LastSeen) > 75*time.Second {
			reject("设备离线或心跳已过期")
		}
		if s.Target != "" && s.Target != "auto" && s.Target != d.ID {
			reject("未被指定为目标设备")
		}
		if !contains(d.Runtimes, s.Runtime) {
			reject("缺少 " + s.Runtime + " 运行环境")
		}
		if s.Requirements.OS != "" && s.Requirements.OS != d.OS {
			reject("操作系统不匹配")
		}
		if s.Requirements.Arch != "" && s.Requirements.Arch != d.Arch {
			reject("处理器架构不匹配")
		}
		if s.Requirements.Backend != "" && !contains(d.Backends, s.Requirements.Backend) {
			reject("未验证 " + s.Requirements.Backend + " 后端")
		}
		if s.Requirements.MemoryGiB > d.FreeMemoryGiB {
			reject("可用内存不足")
		}
		for _, tag := range s.Requirements.Tags {
			if !contains(d.Tags, tag) {
				reject("缺少标签 " + tag)
			}
		}
		if d.Transport == "ssh" && len(s.OutputPaths) > 0 {
			reject("SSH v0.1 仅收集日志；结果文件收集请使用 Worker")
		}
		c.Score = d.FreeMemoryGiB + float64(d.Cores)/2 - d.CPUPercent/10
		if c.Busy {
			c.Score -= 1000
			c.Reasons = append(c.Reasons, "正在执行任务，将排队")
		}
		if c.Eligible {
			c.Reasons = append(c.Reasons, "运行环境与资源条件匹配")
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Eligible != out[j].Eligible {
			return out[i].Eligible
		}
		if out[i].Score == out[j].Score {
			return out[i].Device.ID < out[j].Device.ID
		}
		return out[i].Score > out[j].Score
	})
	return out
}
func (h *Engine) Candidates(s model.TaskSpec) []model.Candidate {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.candidates(s)
}
func (h *Engine) Claim(id string) (*model.Assignment, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.busy(id) {
		return nil, nil
	}
	tasks := []*model.Task{}
	for _, t := range h.tasks {
		if t.Status == "queued" {
			tasks = append(tasks, t)
		}
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].CreatedAt.Before(tasks[j].CreatedAt) })
	for _, t := range tasks {
		cs := h.candidates(t.Spec)
		var chosen *model.Candidate
		for i := range cs {
			if cs[i].Eligible && !cs[i].Busy {
				chosen = &cs[i]
				break
			}
		}
		if chosen == nil || chosen.Device.ID != id {
			continue
		}
		now := time.Now().UTC()
		t.Status = "running"
		t.DeviceID = id
		t.Attempt++
		t.StartedAt = &now
		t.FinishedAt = nil
		t.LogBytes = 0
		t.ExitCode = nil
		t.Error = ""
		t.Reason = "能力匹配后，按可用内存、核心数与当前负载选择；每设备串行执行。"
		t.Artifacts = []model.Artifact{}
		if e := h.Store.Put("task", t.ID, t); e != nil {
			return nil, e
		}
		h.emit("tasks")
		return &model.Assignment{TaskID: t.ID, Attempt: t.Attempt, Spec: t.Spec}, nil
	}
	return nil, nil
}
func (h *Engine) Owns(device, id string, attempt int) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	return t != nil && t.DeviceID == device && t.Attempt == attempt && (t.Status == "running" || t.Status == "unknown")
}
func (h *Engine) AppendLog(device, id string, attempt int, offset int64, b []byte) (int64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	if t == nil || t.DeviceID != device || t.Attempt != attempt {
		return 0, errors.New("attempt ownership mismatch")
	}
	n := h.Store.LogSize(id, attempt)
	if offset < n {
		return n, nil
	}
	if offset != n {
		return n, errors.New("log offset mismatch")
	}
	if len(b) > 128*1024 {
		return n, errors.New("log chunk too large")
	}
	if n >= MaxLogBytes {
		return n, nil
	}
	if n+int64(len(b)) > MaxLogBytes {
		b = b[:MaxLogBytes-n]
	}
	if len(b) > 0 {
		if e := h.Store.AppendLog(id, attempt, n, b); e != nil {
			return n, e
		}
		n += int64(len(b))
	}
	t.LogBytes = n
	h.emit("log:" + id)
	return n, nil
}
func (h *Engine) Finish(device, id string, attempt int, r model.Result) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	if t == nil || t.DeviceID != device || t.Attempt != attempt {
		return errors.New("attempt ownership mismatch")
	}
	if model.Terminal(t.Status) {
		return nil
	}
	if !model.Terminal(r.Status) {
		return errors.New("invalid final status")
	}
	now := time.Now().UTC()
	t.Status = r.Status
	t.ExitCode = &r.ExitCode
	t.Error = r.Error
	t.FinishedAt = &now
	if e := h.Store.Put("task", id, t); e != nil {
		return e
	}
	h.emit("tasks")
	return nil
}
func (h *Engine) Cancel(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	if t == nil {
		return errors.New("task not found")
	}
	if model.Terminal(t.Status) {
		return nil
	}
	t.CancelRequested = true
	if t.Status == "queued" {
		now := time.Now().UTC()
		t.Status = "cancelled"
		t.FinishedAt = &now
	}
	if e := h.Store.Put("task", id, t); e != nil {
		return e
	}
	h.emit("tasks")
	return nil
}
func (h *Engine) Retry(id string) (model.Task, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	if t == nil || !model.Terminal(t.Status) {
		return model.Task{}, errors.New("only finished tasks can be retried; unknown executions must be reconciled first")
	}
	t.Status = "queued"
	t.CancelRequested = false
	t.Error = ""
	t.FinishedAt = nil
	if e := h.Store.Put("task", id, t); e != nil {
		return model.Task{}, e
	}
	h.emit("tasks")
	return copyValue(*t), nil
}
func (h *Engine) Reconcile() {
	h.mu.Lock()
	defer h.mu.Unlock()
	changed := false
	for _, t := range h.tasks {
		if t.Status == "running" {
			d := h.devices[t.DeviceID]
			if d != nil && d.Transport == "agent" && time.Since(d.LastSeen) > 75*time.Second {
				t.Status = "unknown"
				t.Error = "Worker heartbeat expired. Execution may still be active; waiting for reconciliation."
				if h.Store.Put("task", t.ID, t) == nil {
					changed = true
				}
			}
		}
	}
	if changed {
		h.emit("tasks")
	}
}
func (h *Engine) ArtifactDir(id string, attempt int) string {
	return filepath.Join(h.Dir, "artifacts", id, fmt.Sprint(attempt))
}
func (h *Engine) AddArtifact(device, id string, attempt int, a model.Artifact) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.tasks[id]
	if t == nil || t.DeviceID != device || t.Attempt != attempt || model.Terminal(t.Status) {
		return errors.New("attempt ownership mismatch")
	}
	for i, old := range t.Artifacts {
		if old.Name == a.Name {
			t.Artifacts[i] = a
			return h.Store.Put("task", id, t)
		}
	}
	if len(t.Artifacts) >= 64 {
		return errors.New("artifact limit is 64 files per attempt")
	}
	t.Artifacts = append(t.Artifacts, a)
	return h.Store.Put("task", id, t)
}
func (h *Engine) AddSSH(d model.Device) (model.Device, error) {
	if d.SSH == nil || d.SSH.Host == "" || strings.HasPrefix(d.SSH.Host, "-") || strings.ContainsAny(d.SSH.Host, " \t\r\n\x00") {
		return d, errors.New("invalid SSH host or alias")
	}
	if d.SSH.Port == 0 {
		d.SSH.Port = 22
	}
	if d.SSH.Port < 1 || d.SSH.Port > 65535 {
		return d, errors.New("invalid SSH port")
	}
	if d.SSH.User != "" && !regexp.MustCompile(`^[A-Za-z0-9_.-]+$`).MatchString(d.SSH.User) {
		return d, errors.New("invalid SSH user")
	}
	if d.SSH.Python == "" {
		d.SSH.Python = "python3"
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_./-]+$`).MatchString(d.SSH.Python) {
		return d, errors.New("invalid Python executable")
	}
	d.ID = newID("ssh_")
	d.Transport = "ssh"
	d.Enabled = true
	d.LastSeen = time.Time{}
	d.Runtimes = []string{}
	d.Backends = []string{"cpu"}
	d.Tags = []string{}
	d.GPUs = []model.GPU{}
	if d.Name == "" {
		d.Name = d.SSH.Host
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if e := h.Store.Put("device", d.ID, d); e != nil {
		return d, e
	}
	h.devices[d.ID] = &d
	h.emit("devices")
	return d, nil
}
func (h *Engine) SSHProbeResult(id, osName, arch string, ok bool, note string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	d := h.devices[id]
	if d == nil {
		return errors.New("device not found")
	}
	d.Note = note
	if ok {
		d.LastSeen = time.Now().UTC()
		d.OS = osName
		d.Arch = arch
		d.Runtimes = []string{"shell"}
		if strings.Contains(note, "python=yes") {
			d.Runtimes = append(d.Runtimes, "python")
		}
	}
	if e := h.Store.Put("device", id, d); e != nil {
		return e
	}
	h.emit("devices")
	return nil
}
func (h *Engine) SetSSHSeen(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if d := h.devices[id]; d != nil {
		d.LastSeen = time.Now().UTC()
	}
}
func (h *Engine) SaveEnrollment(hash string, expiry time.Time) error {
	return h.Store.Put("enrollment", hash, map[string]any{"hash": hash, "expires": expiry})
}
func (h *Engine) ConsumeEnrollment(token string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	var es []struct {
		Hash    string    `json:"hash"`
		Expires time.Time `json:"expires"`
		Used    bool      `json:"used"`
	}
	if h.Store.Load("enrollment", &es) != nil {
		return false
	}
	for _, e := range es {
		if e.Hash == Hash(token) && !e.Used && time.Now().Before(e.Expires) {
			e.Used = true
			return h.Store.Put("enrollment", e.Hash, e) == nil
		}
	}
	return false
}
