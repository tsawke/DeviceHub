package hub

import (
	"bytes"
	"context"
	"devicehub/internal/model"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(t *testing.T, s *httptest.Server, method, path, token string, body any) *http.Response {
	t.Helper()
	var b io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		b = bytes.NewReader(data)
	}
	r, _ := http.NewRequest(method, s.URL+path, b)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := s.Client().Do(r)
	if e != nil {
		t.Fatal(e)
	}
	return resp
}
func TestAuthenticationEnrollmentAndOrigin(t *testing.T) {
	h := engine(t)
	s := httptest.NewServer((&Server{H: h, Admin: "test-admin-token-not-a-real-credential"}).Handler())
	defer s.Close()
	r := request(t, s, "GET", "/api/state", "", nil)
	if r.StatusCode != 401 {
		t.Fatal(r.StatusCode)
	}
	r.Body.Close()
	r = request(t, s, "POST", "/api/enrollments", "test-admin-token-not-a-real-credential", nil)
	var enrol struct{ Token string }
	json.NewDecoder(r.Body).Decode(&enrol)
	r.Body.Close()
	r = request(t, s, "POST", "/api/worker/register", "", map[string]any{"enrollment": enrol.Token, "device": fixtureDevice("remote")})
	var identity struct{ ID, Token string }
	json.NewDecoder(r.Body).Decode(&identity)
	r.Body.Close()
	if identity.ID == "" || identity.Token == "" {
		t.Fatal("registration failed")
	}
	r = request(t, s, "POST", "/api/worker/register", "", map[string]any{"enrollment": enrol.Token, "device": fixtureDevice("duplicate")})
	if r.StatusCode != 401 {
		t.Fatal("reused enrollment accepted")
	}
	r.Body.Close()
	r = request(t, s, "GET", "/api/state", identity.Token, nil)
	if r.StatusCode != 401 {
		t.Fatal("Worker token granted admin access")
	}
	r.Body.Close()
	req, _ := http.NewRequest("POST", s.URL+"/api/tasks", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer test-admin-token-not-a-real-credential")
	req.Header.Set("Origin", "https://attacker.invalid")
	r, _ = s.Client().Do(req)
	if r.StatusCode != 403 {
		t.Fatal("foreign origin accepted")
	}
	r.Body.Close()
}
func TestArtifactUploadIsOwnedAndIdempotent(t *testing.T) {
	h := engine(t)
	token, _ := h.Register(fixtureDevice("one"))
	id := h.WorkerID(token)
	task, _ := h.CreateTask(fixtureTask())
	a, _ := h.Claim(id)
	s := httptest.NewServer((&Server{H: h, Admin: "test-only"}).Handler())
	defer s.Close()
	endpoint := "/api/worker/tasks/" + task.ID + "/artifacts?attempt=1&name=result.txt"
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest("POST", s.URL+endpoint, strings.NewReader("result"))
		req.Header.Set("Authorization", "Bearer "+token)
		r, e := s.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		if r.StatusCode != 201 {
			b, _ := io.ReadAll(r.Body)
			t.Fatalf("upload %d: %d %s", i, r.StatusCode, b)
		}
		r.Body.Close()
	}
	if e := h.Finish(id, task.ID, a.Attempt, model.Result{Status: "succeeded"}); e != nil {
		t.Fatal(e)
	}
	r := request(t, s, "GET", "/api/tasks/"+task.ID+"/artifact?name=result.txt", "test-only", nil)
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != 200 || string(b) != "result" {
		t.Fatal("artifact download mismatch")
	}
}
func TestAIAdapterUsesStructuredResponseWithoutExecution(t *testing.T) {
	h := engine(t)
	register(t, h, "cpu")
	calls := 0
	modelServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body map[string]any
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Fatal(e)
		}
		if body["model"] != "test-model" || body["text"] == nil {
			t.Error("missing model or schema")
		}
		if strings.Contains(body["input"].(string), "TokenHash") {
			t.Error("credential leaked")
		}
		p := Plan{Summary: "测试计划", Changes: []string{}, Warnings: []string{}, Task: fixtureTask()}
		raw, _ := json.Marshal(p)
		jsonResponse(w, 200, map[string]any{"output": []any{map[string]any{"content": []any{map[string]string{"type": "output_text", "text": string(raw)}}}}})
	}))
	defer modelServer.Close()
	s := httptest.NewServer((&Server{H: h, Admin: "test-only", AI: AIConfig{Key: "mock-key", Model: "test-model", Mode: "responses", BaseURL: modelServer.URL}}).Handler())
	defer s.Close()
	r := request(t, s, "POST", "/api/ai/plan", "test-only", map[string]any{"prompt": "创建任务", "consent": false})
	if r.StatusCode != 400 {
		t.Fatal("consent not enforced")
	}
	r.Body.Close()
	r = request(t, s, "POST", "/api/ai/plan", "test-only", map[string]any{"prompt": "创建任务", "consent": true})
	var p Plan
	json.NewDecoder(r.Body).Decode(&p)
	r.Body.Close()
	if r.StatusCode != 200 || p.Task.Name != "test" || calls != 1 {
		t.Fatalf("plan failed: %d %v", r.StatusCode, p)
	}
	if len(h.Tasks()) != 0 {
		t.Fatal("AI plan executed without submission")
	}
	_, e := (AIConfig{BaseURL: "http://remote.invalid", Key: "x", Model: "x"}).Generate(context.Background(), "x", "", "python", "", nil)
	if e == nil {
		t.Fatal("remote cleartext endpoint accepted")
	}
}
