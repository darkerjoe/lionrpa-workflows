// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/cmd/wechat-account-admin
// +----------------------------------------------------------------------
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/darkerjoe/lionrpa-workflows/wechat/config"
	"github.com/darkerjoe/lionrpa/account"
	coreconfig "github.com/darkerjoe/lionrpa/config"
)

func TestLoginCommandMarksAccountActive(t *testing.T) {
	chrome := findChrome()
	if chrome == "" {
		t.Skip("Chrome/Chromium not installed; set LIONGO_BROWSER_PATH to run admin login test")
	}
	root := t.TempDir()
	rpaCfg := coreconfig.File{
		Account: coreconfig.AccountConfig{StoreRoot: filepath.Join(root, "store")},
		Browser: coreconfig.BrowserConfig{
			ExecutablePath: chrome,
			UserDataRoot:   filepath.Join(root, "profiles"),
			Headless:       true,
			NoSandbox:      true,
			MaxWorkers:     1,
		},
	}
	rpaPath := writeJSON(t, "rpa.json", rpaCfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	defer server.Close()

	wfCfg := config.Default()
	wfCfg.Login.HomeURL = server.URL + "/platform"
	wfCfg.Login.LoginURL = server.URL + "/login.html"
	wfPath := writeJSON(t, "wechat.json", wfCfg)

	store, err := account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	acct, err := store.Create(context.Background(), account.CreateInput{
		ConsumerID: "test", Platform: "wechat", Product: "videos", Label: "test",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if err := runLogin([]string{
		"-rpa-config", rpaPath,
		"-wechat-config", wfPath,
		"-account", acct.ID,
	}); err != nil {
		t.Fatalf("runLogin: %v", err)
	}

	store, err = account.NewFileStore(rpaCfg.Account.StoreRoot)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer store.Close()
	got, err := store.Get(context.Background(), acct.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Status != account.StatusActive || got.LastLoginAt == nil || got.LastVerifiedAt == nil {
		t.Fatalf("account = %+v", got)
	}
}

func writeJSON(t *testing.T, name string, value any) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %s: %v", name, err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func findChrome() string {
	if path := os.Getenv("LIONGO_BROWSER_PATH"); path != "" {
		if _, err := os.Stat(path); err == nil {
			return path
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
