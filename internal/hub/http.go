package hub

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"devicehub/internal/model"
	"devicehub/internal/ui"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	H     *Engine
	Admin string
	AI    AIConfig
}

func jsonResponse(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, e any) {
	jsonResponse(w, status, map[string]any{"error": fmt.Sprint(e)})
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 512*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		fail(w, 400, e)
		return false
	}
	if e := d.Decode(&struct{}{}); e != io.EOF {
		fail(w, 400, "request must contain one JSON value")
		return false
	}
	return true
}
func (s *Server) signature(value string) string {
	m := hmac.New(sha256.New, []byte(s.Admin))
	m.Write([]byte(value))
	return hex.EncodeToString(m.Sum(nil))
}
func (s *Server) admin(r *http.Request) bool {
	if t := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "); t != "" && subtle.ConstantTimeCompare([]byte(t), []byte(s.Admin)) == 1 {
		return true
	}
	c, e := r.Cookie("devicehub_session")
	if e != nil {
		return false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 2 {
		return false
	}
	expiry, e := strconv.ParseInt(parts[0], 10, 64)
	return e == nil && expiry > time.Now().Unix() && hmac.Equal([]byte(parts[1]), []byte(s.signature(parts[0])))
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, 200, map[string]any{"status": "ok", "version": Version})
	})
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Token string `json:"token"`
		}
		if !decode(w, r, &b) {
			return
		}
		if subtle.ConstantTimeCompare([]byte(b.Token), []byte(s.Admin)) != 1 {
			time.Sleep(200 * time.Millisecond)
			fail(w, 401, "访问令牌不正确")
			return
		}
		value := strconv.FormatInt(time.Now().Add(12*time.Hour).Unix(), 10)
		http.SetCookie(w, &http.Cookie{Name: "devicehub_session", Value: value + "." + s.signature(value), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: 43200})
		jsonResponse(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("POST /api/worker/register", s.register)
	mux.HandleFunc("/api/worker/", s.worker)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		if !s.admin(r) {
			fail(w, 401, "请使用本机访问令牌登录")
			return
		}
		s.control(w, r)
	})
	assets, e := fs.Sub(ui.Assets, "dist")
	if e != nil {
		panic(e)
	}
	static := http.FileServer(http.FS(assets))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			fail(w, 405, "method not allowed")
			return
		}
		if _, e := fs.Stat(assets, strings.TrimPrefix(r.URL.Path, "/")); e != nil {
			r.URL.Path = "/"
		}
		static.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; font-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, e := url.Parse(origin)
			if e != nil || u.Host != r.Host {
				fail(w, 403, "cross-origin requests are not allowed")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
func (s *Server) control(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/api/")
	parts := strings.Split(p, "/")
	if p == "logout" && r.Method == "POST" {
		http.SetCookie(w, &http.Cookie{Name: "devicehub_session", Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
		jsonResponse(w, 200, map[string]bool{"ok": true})
		return
	}
	if p == "state" && r.Method == "GET" {
		jsonResponse(w, 200, map[string]any{"version": Version, "devices": s.H.Devices(), "tasks": s.H.Tasks(), "ai": s.AI.Public(), "data_dir": s.H.Dir})
		return
	}
	if p == "events" && r.Method == "GET" {
		s.events(w, r)
		return
	}
	if p == "tasks" && r.Method == "POST" {
		var b model.TaskSpec
		if !decode(w, r, &b) {
			return
		}
		t, e := s.H.CreateTask(b)
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonResponse(w, 201, t)
		return
	}
	if p == "candidates" && r.Method == "POST" {
		var b model.TaskSpec
		if !decode(w, r, &b) {
			return
		}
		jsonResponse(w, 200, s.H.Candidates(b))
		return
	}
	if p == "enrollments" && r.Method == "POST" {
		token := RandomToken()
		expires := time.Now().UTC().Add(24 * time.Hour)
		if e := s.H.SaveEnrollment(Hash(token), expires); e != nil {
			fail(w, 500, e)
			return
		}
		jsonResponse(w, 201, map[string]any{"token": token, "expires": expires})
		return
	}
	if p == "devices/ssh" && r.Method == "POST" {
		var b struct {
			Name string           `json:"name"`
			SSH  *model.SSHConfig `json:"ssh"`
		}
		if !decode(w, r, &b) {
			return
		}
		d, e := s.H.AddSSH(model.Device{Name: b.Name, SSH: b.SSH})
		if e != nil {
			fail(w, 400, e)
			return
		}
		jsonResponse(w, 201, d)
		return
	}
	if len(parts) == 2 && parts[0] == "devices" && r.Method == "PATCH" {
		var b struct {
			Name    string   `json:"name"`
			Enabled bool     `json:"enabled"`
			Tags    []string `json:"tags"`
		}
		if !decode(w, r, &b) {
			return
		}
		if b.Name == "" {
			fail(w, 400, "设备名称不能为空")
			return
		}
		if e := s.H.UpdateDevice(parts[1], b.Name, b.Enabled, b.Tags); e != nil {
			fail(w, 400, e)
			return
		}
		jsonResponse(w, 200, map[string]bool{"ok": true})
		return
	}
	if len(parts) == 3 && parts[0] == "devices" && parts[2] == "probe" && r.Method == "POST" {
		d, ok := s.H.Device(parts[1])
		if !ok || d.Transport != "ssh" {
			fail(w, 400, "SSH device not found")
			return
		}
		ok, note := s.H.ProbeSSH(r.Context(), d)
		jsonResponse(w, 200, map[string]any{"ok": ok, "message": note})
		return
	}
	if len(parts) >= 2 && parts[0] == "tasks" {
		t, ok := s.H.Task(parts[1])
		if !ok {
			fail(w, 404, "task not found")
			return
		}
		if len(parts) == 2 && r.Method == "GET" {
			jsonResponse(w, 200, t)
			return
		}
		if len(parts) == 3 && r.Method == "POST" {
			switch parts[2] {
			case "cancel":
				if e := s.H.Cancel(t.ID); e != nil {
					fail(w, 400, e)
					return
				}
				jsonResponse(w, 200, map[string]bool{"ok": true})
				return
			case "retry":
				v, e := s.H.Retry(t.ID)
				if e != nil {
					fail(w, 409, e)
					return
				}
				jsonResponse(w, 200, v)
				return
			}
		}
		if len(parts) == 3 && parts[2] == "logs" && r.Method == "GET" {
			offset, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
			if offset < 0 {
				offset = 0
			}
			attempt := t.Attempt
			if v, e := strconv.Atoi(r.URL.Query().Get("attempt")); e == nil && v > 0 && v <= t.Attempt {
				attempt = v
			}
			b, next, e := s.H.Store.Logs(t.ID, attempt, offset)
			if e != nil {
				fail(w, 500, e)
				return
			}
			jsonResponse(w, 200, map[string]any{"text": strings.ToValidUTF8(string(b), "�"), "next": next, "attempt": attempt, "truncated": t.LogBytes >= MaxLogBytes})
			return
		}
		if len(parts) == 3 && parts[2] == "artifact" && r.Method == "GET" {
			name := r.URL.Query().Get("name")
			found := false
			for _, a := range t.Artifacts {
				if a.Name == name {
					found = true
				}
			}
			if !found || !SafeName(name) {
				fail(w, 404, "artifact not found")
				return
			}
			root := s.H.ArtifactDir(t.ID, t.Attempt)
			file, e := Contained(root, name)
			if e != nil {
				fail(w, 404, e)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(filepath.Base(name))))
			http.ServeFile(w, r, file)
			return
		}
	}
	if p == "ai/plan" && r.Method == "POST" {
		s.aiPlan(w, r)
		return
	}
	fail(w, 404, "endpoint not found")
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		fail(w, 500, "streaming unavailable")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, unsubscribe := s.H.Subscribe()
	defer unsubscribe()
	fmt.Fprint(w, "data: ready\n\n")
	f.Flush()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case kind := <-ch:
			if _, e := fmt.Fprintf(w, "data: %s\n\n", kind); e != nil {
				return
			}
			f.Flush()
		case <-ticker.C:
			fmt.Fprint(w, ": keepalive\n\n")
			f.Flush()
		}
	}
}
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Enrollment string       `json:"enrollment"`
		Device     model.Device `json:"device"`
	}
	if !decode(w, r, &b) {
		return
	}
	if !s.H.ConsumeEnrollment(b.Enrollment) {
		fail(w, 401, "enrollment token expired, invalid or already used")
		return
	}
	token, e := s.H.Register(b.Device)
	if e != nil {
		fail(w, 500, e)
		return
	}
	jsonResponse(w, 201, map[string]string{"id": s.H.WorkerID(token), "token": token})
}
func (s *Server) worker(w http.ResponseWriter, r *http.Request) {
	id := s.H.WorkerID(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if id == "" {
		fail(w, 401, "invalid Worker credential")
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/api/worker/")
	if p == "heartbeat" && r.Method == "POST" {
		var b struct {
			Device  model.Device `json:"device"`
			TaskID  string       `json:"task_id"`
			Attempt int          `json:"attempt"`
			Running bool         `json:"running"`
		}
		if !decode(w, r, &b) {
			return
		}
		if e := s.H.Heartbeat(id, b.Device, b.TaskID, b.Attempt, b.Running); e != nil {
			fail(w, 400, e)
			return
		}
		jsonResponse(w, 200, map[string]bool{"ok": true})
		return
	}
	if p == "claim" && r.Method == "POST" {
		a, e := s.H.Claim(id)
		if e != nil {
			fail(w, 500, e)
			return
		}
		jsonResponse(w, 200, a)
		return
	}
	parts := strings.Split(p, "/")
	if len(parts) != 3 || parts[0] != "tasks" {
		fail(w, 404, "endpoint not found")
		return
	}
	taskID := parts[1]
	attempt, _ := strconv.Atoi(r.URL.Query().Get("attempt"))
	t, ok := s.H.Task(taskID)
	if !ok || t.DeviceID != id || t.Attempt != attempt {
		fail(w, 403, "attempt ownership mismatch")
		return
	}
	if parts[2] == "control" && r.Method == "GET" {
		jsonResponse(w, 200, map[string]any{"cancel": t.CancelRequested || model.Terminal(t.Status), "log_bytes": s.H.Store.LogSize(taskID, attempt)})
		return
	}
	if parts[2] == "logs" && r.Method == "POST" {
		var b struct {
			Offset int64  `json:"offset"`
			Data   []byte `json:"data"`
		}
		if !decode(w, r, &b) {
			return
		}
		n, e := s.H.AppendLog(id, taskID, attempt, b.Offset, b.Data)
		if e != nil {
			jsonResponse(w, 409, map[string]any{"error": e.Error(), "next": n})
			return
		}
		jsonResponse(w, 200, map[string]any{"next": n})
		return
	}
	if parts[2] == "finish" && r.Method == "POST" {
		var b model.Result
		if !decode(w, r, &b) {
			return
		}
		if e := s.H.Finish(id, taskID, attempt, b); e != nil {
			fail(w, 400, e)
			return
		}
		jsonResponse(w, 200, map[string]bool{"ok": true})
		return
	}
	if parts[2] == "artifacts" && r.Method == "POST" {
		if !s.H.Owns(id, taskID, attempt) {
			fail(w, 409, "attempt is no longer active")
			return
		}
		name := r.URL.Query().Get("name")
		if !SafeName(name) || strings.ContainsAny(name, "*?[]") {
			fail(w, 400, "invalid artifact name")
			return
		}
		dir := s.H.ArtifactDir(taskID, attempt)
		file := filepath.Join(dir, filepath.FromSlash(name))
		if e := os.MkdirAll(filepath.Dir(file), 0700); e != nil {
			fail(w, 500, e)
			return
		}
		tmp, e := os.CreateTemp(filepath.Dir(file), ".upload-")
		if e != nil {
			fail(w, 500, e)
			return
		}
		defer os.Remove(tmp.Name())
		defer tmp.Close()
		digest := sha256.New()
		r.Body = http.MaxBytesReader(w, r.Body, MaxArtifactBytes)
		n, e := io.Copy(io.MultiWriter(tmp, digest), r.Body)
		if e != nil {
			fail(w, 413, "artifact exceeds 32 MiB or upload failed")
			return
		}
		if e = tmp.Close(); e != nil {
			fail(w, 500, e)
			return
		}
		a := model.Artifact{Name: name, Size: n, SHA256: hex.EncodeToString(digest.Sum(nil))}
		if existing, err := os.ReadFile(file); err == nil {
			if Hash(string(existing)) != a.SHA256 {
				fail(w, 409, "artifact already exists with different content")
				return
			}
		} else if e = os.Rename(tmp.Name(), file); e != nil {
			fail(w, 500, e)
			return
		}
		if e = s.H.AddArtifact(id, taskID, attempt, a); e != nil {
			fail(w, 409, e)
			return
		}
		jsonResponse(w, 201, a)
		return
	}
	fail(w, 404, "endpoint not found")
}
func Contained(root, name string) (string, error) {
	if !SafeName(name) {
		return "", fmt.Errorf("invalid relative path")
	}
	absRoot, e := filepath.Abs(root)
	if e != nil {
		return "", e
	}
	realRoot, e := filepath.EvalSymlinks(absRoot)
	if e != nil {
		return "", e
	}
	p, e := filepath.EvalSymlinks(filepath.Join(absRoot, filepath.FromSlash(name)))
	if e != nil {
		return "", e
	}
	rel, e := filepath.Rel(realRoot, p)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes artifact root")
	}
	return p, nil
}
