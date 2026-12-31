// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/crawl/workflow_test
// +----------------------------------------------------------------------
package crawl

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
	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func TestCrawlMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "xiaohongshu.notes.crawl" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Version() != "0.1.0" {
		t.Fatalf("Version = %q", wf.Version())
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is invalid")
	}
}

func TestCrawlRejectsInvalidInput(t *testing.T) {
	wf := New()
	cases := [][]byte{
		[]byte(`{`),
		[]byte(`{}`),
		[]byte(`{"account_id":"a","max_items":-1}`),
		[]byte(`{"account_id":"a","max_items":101}`),
	}
	for _, input := range cases {
		if _, err := wf.Run(context.Background(), nil, input); err == nil {
			t.Fatalf("Run(%s) succeeded, want error", input)
		}
	}
}

func TestCrawlPublishedNotes(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockCreatorServer(t)
	wf, err := NewWithOptions(Options{
		HomeURL:         server.URL + "/new/home",
		NotesURL:        server.URL + "/new/note-manager",
		LoginURL:        server.URL + "/login",
		UITimeout:       10 * time.Second,
		LoginWait:       500 * time.Millisecond,
		PollInterval:    50 * time.Millisecond,
		ScrollWait:      50 * time.Millisecond,
		DefaultMaxItems: 20,
		MaxAllowedItems: 100,
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID, MaxItems: 1})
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
	if output.Profile == nil || output.Profile.Name != "测试达人" || output.Profile.XHSID != "95577760877" ||
		output.Profile.Following != 3 || output.Profile.Followers != 1 || output.Profile.LikesAndFavorites != 9 {
		t.Fatalf("profile = %#v", output.Profile)
	}
	if output.VisibleCount != 1 || output.TotalCount != 2 || !output.Truncated || len(output.Items) != 1 {
		t.Fatalf("counts = visible %d total %d truncated %v items %d", output.VisibleCount, output.TotalCount, output.Truncated, len(output.Items))
	}
	item := output.Items[0]
	if item.PlatformID != "note-1" || item.Title != "测试笔记一" || item.Type != "image" ||
		item.URL != "https://www.xiaohongshu.com/explore/note-1" ||
		item.CoverURL != "https://example.test/cover-1.jpg" || item.PublishedAt == "" {
		t.Fatalf("item = %#v", item)
	}
	if item.Metrics["views"] != "100" || item.Metrics["comments"] != "5" || item.Metrics["likes"] != "10" ||
		item.Metrics["favorites"] != "2" || item.Metrics["shares"] != "1" {
		t.Fatalf("metrics = %#v", item.Metrics)
	}
	if output.SourceURL != server.URL+"/new/note-manager" || output.CapturedAt.IsZero() {
		t.Fatalf("source/captured = %q / %v", output.SourceURL, output.CapturedAt)
	}
}

func TestCrawlNeedsHumanForLogin(t *testing.T) {
	chrome := testChromePath(t)
	server := newLoggedOutServer(t)
	wf, err := NewWithOptions(Options{
		HomeURL:      server.URL + "/new/home",
		NotesURL:     server.URL + "/new/note-manager",
		LoginURL:     server.URL + "/login",
		UITimeout:    200 * time.Millisecond,
		LoginWait:    500 * time.Millisecond,
		PollInterval: 20 * time.Millisecond,
		ScrollWait:   20 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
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
	if result.Status != rpaflow.StatusNeedsHuman || result.Human == nil || result.Human.Kind != human.KindOther {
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

func newMockCreatorServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/new/home", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<span class="name-box">测试达人</span>
<div class="description-text">小红书账号: 95577760877 还会写一点内容</div>
<button class="relation-link"><span class="numerical">3</span><span>关注数</span></button>
<button class="relation-link"><span class="numerical">1</span><span>粉丝数</span></button>
<button class="relation-link"><span class="numerical">9</span><span>获赞与收藏</span></button>
</body></html>`)
	})
	mux.HandleFunc("/new/note-manager", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<span class="name-box">测试达人</span>
<span>全部 2</span>
<div class="content">
  <div class="note-card" data-impression='{"noteTarget":{"value":{"noteId":"note-1"}}}'>
    <div class="note-card__media"><img src="https://example.test/cover-1.jpg"></div>
    <span class="note-card__title">测试笔记一</span>
    <span class="note-card__time">2026-12-30 10:00</span>
    <div class="note-card__stat">100</div>
    <div class="note-card__stat">5</div>
    <div class="note-card__stat">10</div>
    <div class="note-card__stat">2</div>
    <div class="note-card__stat">1</div>
  </div>
  <div class="note-card" data-impression='{"noteTarget":{"value":{"noteId":"note-2"}}}'>
    <div class="note-card__media"><img src="https://example.test/cover-2.jpg"></div>
    <div class="play_time">00:08</div>
    <span class="note-card__title">测试视频笔记</span>
    <span class="note-card__time">2026-12-29 10:00</span>
    <div class="note-card__stat">20</div>
    <div class="note-card__stat">0</div>
    <div class="note-card__stat">1</div>
    <div class="note-card__stat">0</div>
    <div class="note-card__stat">0</div>
  </div>
</div>
</body></html>`)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>短信登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newLoggedOutServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/new/home", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>短信登录</h1></body></html>`)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>短信登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newTestEngine(t *testing.T, wf *CrawlWorkflow, chrome string) (*engine.Engine, string) {
	t.Helper()
	ctx := context.Background()
	store, err := account.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	acct, err := store.Create(ctx, account.CreateInput{
		ConsumerID: "workflow-test", Platform: "xiaohongshu", Product: "notes", Label: "test",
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
