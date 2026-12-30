// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/accountapi/server_test
// +----------------------------------------------------------------------
package accountapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/accountapi"
	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

func TestAccountAPICreateListGetAndAuth(t *testing.T) {
	server, _ := newTestServer(t, nil)
	handler := server.Handler()

	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", recorder.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBufferString(`{"label":"主号"}`))
	request.Header.Set("Authorization", "Bearer test-token")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &created); err != nil {
		t.Fatalf("create response: %v", err)
	}
	accountID, _ := created["id"].(string)
	if accountID == "" || created["status"] != "pending_login" {
		t.Fatalf("created = %#v", created)
	}
	if _, exists := created["profile_ref"]; exists {
		t.Fatalf("profile_ref leaked: %#v", created)
	}

	request = httptest.NewRequest(http.MethodGet, "/accounts/"+accountID, nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get status = %d body=%s", recorder.Code, recorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/accounts", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var listed struct {
		Accounts []map[string]any `json:"accounts"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &listed); err != nil || len(listed.Accounts) != 1 {
		t.Fatalf("list = %s, err=%v", recorder.Body.String(), err)
	}
}

func TestAccountAPITaskEnqueueListGet(t *testing.T) {
	_, handler := newTestServer(t, nil)
	handlerServer := httptest.NewServer(handler)
	defer handlerServer.Close()
	client := handlerServer.Client()

	created := doJSON(t, client, http.MethodPost, handlerServer.URL+"/accounts", `{"label":"task-owner"}`)
	accountID, _ := created["id"].(string)
	if accountID == "" {
		t.Fatalf("created = %#v", created)
	}
	body := fmt.Sprintf(`{"workflow":"wechat.videos.publish","input":{"account_id":%q,"title":"demo"},"max_attempts":2}`, accountID)
	taskResponse := doJSON(t, client, http.MethodPost, handlerServer.URL+"/tasks", body)
	taskID, _ := taskResponse["id"].(string)
	if taskID == "" || taskResponse["status"] != "pending" || taskResponse["consumer_id"] != "test-consumer" {
		t.Fatalf("task = %#v", taskResponse)
	}
	if taskResponse["workflow"] != "wechat.videos.publish" || taskResponse["max_attempts"] != float64(2) {
		t.Fatalf("task metadata = %#v", taskResponse)
	}

	listed := doJSON(t, client, http.MethodGet, handlerServer.URL+"/tasks", "")
	tasks, _ := listed["tasks"].([]any)
	if len(tasks) != 1 {
		t.Fatalf("tasks = %#v", listed)
	}
	got := doJSON(t, client, http.MethodGet, handlerServer.URL+"/tasks/"+taskID, "")
	if got["id"] != taskID || got["status"] != "pending" {
		t.Fatalf("task get = %#v", got)
	}

	missingAccount := doJSONStatus(t, client, http.MethodPost, handlerServer.URL+"/tasks",
		`{"workflow":"wechat.videos.publish","input":{"account_id":"acc-missing"}}`)
	if missingAccount != http.StatusNotFound {
		t.Fatalf("missing account status = %d", missingAccount)
	}
	cancelled := doJSON(t, client, http.MethodPost, handlerServer.URL+"/tasks/"+taskID+"/cancel", "")
	if cancelled["status"] != "cancelled" {
		t.Fatalf("cancelled task = %#v", cancelled)
	}
	if status := doJSONStatus(t, client, http.MethodPost, handlerServer.URL+"/tasks/"+taskID+"/cancel", ""); status != http.StatusConflict {
		t.Fatalf("second cancel status = %d", status)
	}
}

func TestAccountAPILoginSession(t *testing.T) {
	chrome := findChrome()
	if chrome == "" {
		t.Skip("Chrome/Chromium not installed; set LIONGO_BROWSER_PATH to run API login test")
	}
	mockLogin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		switch r.URL.Path {
		case "/platform":
			fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML = '<button>发表视频</button>';
  }
});
</script></body></html>`)
		case "/login.html":
			fmt.Fprint(w, `<!doctype html><html><body>login</body></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockLogin.Close()

	wfCfg := config.Default()
	wfCfg.Login.HomeURL = mockLogin.URL + "/platform"
	wfCfg.Login.LoginURL = mockLogin.URL + "/login.html"
	_, handler := newTestServer(t, &wfCfg)

	api := httptest.NewServer(handler)
	defer api.Close()
	httpClient := api.Client()

	created := doJSON(t, httpClient, http.MethodPost, api.URL+"/accounts", `{"label":"api-login"}`)
	accountID, _ := created["id"].(string)
	if accountID == "" {
		t.Fatalf("created = %#v", created)
	}
	loginResponse := doJSON(t, httpClient, http.MethodPost, api.URL+"/accounts/"+accountID+"/login", `{}`)
	sessionID, _ := loginResponse["session_id"].(string)
	if sessionID == "" {
		t.Fatalf("login start = %#v", loginResponse)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		request, _ := http.NewRequest(http.MethodGet, api.URL+"/accounts/"+accountID+"/login/"+sessionID, nil)
		request.Header.Set("Authorization", "Bearer test-token")
		resp, err := httpClient.Do(request)
		if err != nil {
			t.Fatalf("poll login: %v", err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		var state struct {
			State string `json:"state"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(raw, &state); err != nil {
			t.Fatalf("poll body %s: %v", raw, err)
		}
		if state.State == "succeeded" {
			break
		}
		if state.State == "failed" {
			t.Fatalf("login failed: %s", state.Error)
		}
		if time.Now().After(deadline) {
			t.Fatalf("login timed out: %s", raw)
		}
		time.Sleep(50 * time.Millisecond)
	}
	got := doJSON(t, httpClient, http.MethodGet, api.URL+"/accounts/"+accountID, "")
	if got["status"] != "active" {
		t.Fatalf("account after login = %#v", got)
	}
}

func newTestServer(t *testing.T, wfCfg *config.File) (*accountapi.Server, http.Handler) {
	t.Helper()
	root := t.TempDir()
	// The API tests need a browser only for the login-session test; the CRUD
	// test does not launch browser sessions.
	chrome := findChrome()
	rpaCfg := coreconfig.File{
		Account: coreconfig.AccountConfig{StoreRoot: filepath.Join(root, "store")},
		Browser: coreconfig.BrowserConfig{
			ExecutablePath: chrome,
			UserDataRoot:   filepath.Join(root, "profiles"),
			Headless:       true,
			NoSandbox:      true,
			MaxWorkers:     1,
		},
		API:   coreconfig.APIConfig{Listen: "127.0.0.1:0", ConsumerID: "test-consumer"},
		Tasks: coreconfig.TasksConfig{StoreRoot: filepath.Join(root, "tasks")},
	}
	if wfCfg == nil {
		defaultConfig := config.Default()
		wfCfg = &defaultConfig
	}
	server, err := accountapi.New(accountapi.Options{
		Runtime: rpaCfg,
		WeChat:  *wfCfg,
		Token:   "test-token",
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("accountapi.New: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = ctx
		_ = server.Close()
	})
	return server, server.Handler()
}

func doJSON(t *testing.T, client *http.Client, method, target, body string) map[string]any {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	request, err := http.NewRequest(method, target, reader)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer test-token")
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.Fatalf("%s %s status %d: %s", method, target, resp.StatusCode, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s %s body %s: %v", method, target, raw, err)
	}
	return out
}

func doJSONStatus(t *testing.T, client *http.Client, method, target, body string) int {
	t.Helper()
	request, err := http.NewRequest(method, target, bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, target, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func findChrome() string {
	if p := os.Getenv("LIONGO_BROWSER_PATH"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, path := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/usr/bin/chromium",
	} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return ""
}
