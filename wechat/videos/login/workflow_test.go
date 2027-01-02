// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/login/workflow_test
// +----------------------------------------------------------------------
package login

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func TestLoginMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "wechat.videos.login" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Maturity() != rpaflow.MaturityExperimental || wf.Risk().Level != rpaflow.RiskLow {
		t.Fatalf("metadata = %q / %q", wf.Maturity(), wf.Risk().Level)
	}
	if wf.Description() == "" || !json.Valid(wf.InputSchema()) {
		t.Fatal("description or input schema is invalid")
	}
}

func TestNewWithOptionsOverridesDefaults(t *testing.T) {
	wf, err := NewWithOptions(Options{
		HomeURL:   "https://example.test/login",
		LoginWait: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if wf.homeURL != "https://example.test/login" || wf.loginWait != 5*time.Second || wf.channelName != "web" {
		t.Fatalf("workflow = %+v", wf)
	}
	if _, err := NewWithOptions(Options{LoginWait: -time.Second}); err == nil {
		t.Fatal("NewWithOptions with negative timeout succeeded")
	}
}

func TestLoginRejectsInvalidInput(t *testing.T) {
	wf := New()
	for _, input := range [][]byte{[]byte(`{`), []byte(`{}`), []byte(`{"account_id":" "}`)} {
		if _, err := wf.Run(context.Background(), nil, input); err == nil {
			t.Fatalf("Run(%s) succeeded, want error", input)
		}
	}
}

func TestLoginCheckSucceedsForLoggedInAccount(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockLoginServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 10 * time.Second

	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	result, err := eng.Run(ctx, wf.Name(), input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Status != rpaflow.StatusSucceeded {
		t.Fatalf("status = %q", result.Status)
	}
	var output Output
	if err := json.Unmarshal(result.Output, &output); err != nil {
		t.Fatalf("output: %v", err)
	}
	if !output.LoggedIn || output.AccountID != accountID || output.CheckedAt.IsZero() {
		t.Fatalf("output = %+v", output)
	}
	if output.FinalURL == "" {
		t.Fatal("FinalURL is empty")
	}
}

func TestLoginSelectsVideoAccount(t *testing.T) {
	chrome := testChromePath(t)
	server := newAccountChooserLoginServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 2 * time.Second

	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID, VideoAccountName: "测试达人"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	result, err := eng.Run(ctx, wf.Name(), input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Status != rpaflow.StatusSucceeded {
		t.Fatalf("status = %q output=%s", result.Status, result.Output)
	}
}

func TestLoginNeedsHumanWhenLoggedOut(t *testing.T) {
	chrome := testChromePath(t)
	server := newLoggedOutLoginServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 200 * time.Millisecond
	wf.loginWait = 500 * time.Millisecond
	wf.pollInterval = 20 * time.Millisecond

	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	result, err := eng.Run(ctx, wf.Name(), input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Status != rpaflow.StatusNeedsHuman || result.Human == nil || result.Human.Kind != human.KindQRCode {
		t.Fatalf("result = %+v", result)
	}
	var data platform.LoginRequestData
	if err := json.Unmarshal(result.Human.Data, &data); err != nil {
		t.Fatalf("human data: %v", err)
	}
	if data.URL == "" {
		t.Fatalf("human data = %+v", data)
	}
}

func newTestEngine(t *testing.T, wf *LoginWorkflow, chrome string) (*engine.Engine, string) {
	t.Helper()
	ctx := context.Background()
	store, err := account.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	acct, err := store.Create(ctx, account.CreateInput{
		ConsumerID: "workflow-test", Platform: "wechat", Product: "videos", Label: "test",
	})
	if err != nil {
		t.Fatalf("account.Create: %v", err)
	}
	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath:      chrome,
		AutoDownloadBrowser: false,
		UserDataRoot:        t.TempDir(),
		Headless:            true,
		NoSandbox:           true,
		MaxWorkers:          1,
	})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = manager.Close() })
	accountManager, err := web.LoadAccounts(ctx, store, manager)
	if err != nil {
		t.Fatalf("web.LoadAccounts: %v", err)
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{wf},
	})
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	return eng, acct.ID
}

func newMockLoginServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newAccountChooserLoginServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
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
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>选择视频号登录</h1>
<button id="account" onclick="window.location='/platform'">测试达人</button>
</body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newLoggedOutLoginServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>请登录</h1></body></html>`)
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func testChromePath(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("LIONGO_BROWSER_PATH"); path != "" {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("LIONGO_BROWSER_PATH: %v", err)
		}
		return path
	}
	for _, path := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	t.Skip("Chrome/Chromium not found; set LIONGO_BROWSER_PATH to run browser workflow tests")
	return ""
}
