// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/crawl/workflow_test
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
	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func TestCrawlMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "wechat.videos.crawl" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Maturity() != rpaflow.MaturityExperimental || wf.Risk().Level != rpaflow.RiskMedium {
		t.Fatalf("metadata = %q / %q", wf.Maturity(), wf.Risk().Level)
	}
	if wf.Description() == "" || !json.Valid(wf.InputSchema()) {
		t.Fatal("description or input schema is invalid")
	}
}

func TestNewWithOptionsOverridesDefaults(t *testing.T) {
	wf, err := NewWithOptions(Options{
		ContentURL:      "https://example.test/list",
		DefaultMaxItems: 5,
		MaxAllowedItems: 10,
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if wf.contentURL != "https://example.test/list" || wf.defaultMaxItems != 5 || wf.maxAllowedItems != 10 {
		t.Fatalf("workflow = %+v", wf)
	}
	if _, err := NewWithOptions(Options{DefaultMaxItems: 20, MaxAllowedItems: 10}); err == nil {
		t.Fatal("NewWithOptions with invalid max_items succeeded")
	}
}

func TestCrawlRejectsInvalidInput(t *testing.T) {
	wf := New()
	cases := [][]byte{
		[]byte(`{`),
		[]byte(`{}`),
		[]byte(`{"max_items":-1}`),
		[]byte(`{"max_items":101}`),
	}
	for _, input := range cases {
		if _, err := wf.Run(context.Background(), nil, input); err == nil {
			t.Fatalf("Run(%s) succeeded, want error", input)
		}
	}
}

func TestCrawlPublishedVideos(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockListServer(t)
	wf := New()
	wf.contentURL = server.URL + "/platform/post/list"
	wf.profileURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 10 * time.Second

	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID, MaxItems: 2, MatchTitle: "第二条"})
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
	if output.VisibleCount != 3 || output.TotalCount != 3 || !output.Truncated || len(output.Items) != 2 {
		t.Fatalf("counts = visible %d total %d truncated %v items %d", output.VisibleCount, output.TotalCount, output.Truncated, len(output.Items))
	}
	if len(output.Matched) != 1 || output.Matched[0].Title != "第二条" {
		t.Fatalf("matched = %#v", output.Matched)
	}
	first := output.Items[0]
	if first.PlatformID != "video-1" || first.Title != "第一条" || first.Status != "published" ||
		first.CoverURL == "" || first.Description == "" || first.URL != "https://weixin.qq.com/sph/video-1" ||
		len(first.Comments) != 1 {
		t.Fatalf("first item = %#v", first)
	}
	if first.Metrics["views"] != "100" || first.Metrics["likes"] != "5" || first.Metrics["comments"] != "1" {
		t.Fatalf("metrics = %#v", first.Metrics)
	}
	if output.Profile == nil || output.Profile.Name != "测试达人" || output.Profile.FinderID != "sph_test" ||
		output.Profile.VideoCount == nil || *output.Profile.VideoCount != 3 ||
		output.Profile.Followers == nil || *output.Profile.Followers != 712 {
		t.Fatalf("profile = %#v", output.Profile)
	}
	if output.Profile.AvatarURL != "https://example.test/avatar.jpg" {
		t.Fatalf("profile avatar = %q", output.Profile.AvatarURL)
	}
	if output.SourceURL != server.URL+"/platform/post/list" || output.CapturedAt.IsZero() {
		t.Fatalf("source/captured = %q / %v", output.SourceURL, output.CapturedAt)
	}
}

func TestCrawlNeedsHumanForLogin(t *testing.T) {
	chrome := testChromePath(t)
	server := newLoggedOutServer(t)
	wf := New()
	wf.contentURL = server.URL + "/platform/post/list"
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

func newTestEngine(t *testing.T, wf *CrawlWorkflow, chrome string) (*engine.Engine, string) {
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

func newMockListServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<div class="finder-info-container"><img class="avatar" src="https://example.test/avatar.jpg" alt="视频号头像"></div>
<h2 class="finder-nickname">测试达人</h2>
<span class="finder-uniq-id">sph_test</span>
<div class="finder-content-info">
  <div><span>视频</span><span class="finder-info-num">3</span></div>
  <div><span>关注者</span><span class="finder-info-num">712</span></div>
</div>
</body></html>`)
	})
	mux.HandleFunc("/platform/post/list", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<script>
window._store = {userStore: {fakeUin: '12345', finder: {finderUsername: 'v2_test@finder'}}};
localStorage.setItem('__ml::aid', '"test-aid"');
localStorage.setItem('_finger_print_device_id', 'test-device');
</script>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML =
      '<article data-video-item data-video-id="video-1" data-status="published" data-published-at="2026-12-30T10:00:00+08:00"><a href="/platform/post/detail/video-1"><h3 data-video-title>第一条</h3></a><img src="https://example.test/cover-1.jpg"><span data-metric="views" data-value="100">100</span><span data-metric="likes" data-value="5">5</span></article>' +
      '<article data-video-item data-video-id="video-2" data-status="published" data-published-at="2026-12-29T10:00:00+08:00"><a href="/platform/post/detail/video-2"><h3 data-video-title>第二条</h3></a><img src="https://example.test/cover-2.jpg"><span data-metric="views" data-value="200">200</span></article>' +
      '<article data-video-item data-video-id="video-3" data-status="draft" data-published-at=""><a href="/platform/post/detail/video-3"><h3 data-video-title>第三条</h3></a><img src="https://example.test/cover-3.jpg"></article>';
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/micro/content/cgi-bin/mmfinderassistant-bin/post/post_list", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"errCode": 0,
			"errMsg": "request successful",
			"data": {
				"list": [
					{
						"commentList": [{"commentId": "c1", "content": "测试评论"}],
						"objectId": "video-1",
						"createTime": 1797804495,
						"likeCount": 5,
						"commentCount": 1,
						"readCount": 100,
						"forwardCount": 2,
						"favCount": 3,
						"status": 1,
						"desc": {
							"description": "第一条\\n#标签",
							"shortTitle": [{"shortTitle": "第一条"}],
							"media": [{"coverUrl": "https://example.test/cover-1.jpg", "thumbUrl": "https://example.test/thumb-1.jpg"}]
						}
					},
					{
						"commentList": [],
						"objectId": "video-2",
						"createTime": 1797718095,
						"likeCount": 0,
						"commentCount": 0,
						"readCount": 200,
						"forwardCount": 0,
						"favCount": 0,
						"status": 1,
						"desc": {
							"description": "第二条",
							"shortTitle": [{"shortTitle": "第二条"}],
							"media": [{"coverUrl": "https://example.test/cover-2.jpg", "thumbUrl": ""}]
						}
					},
					{
						"commentList": [],
						"objectId": "video-3",
						"createTime": 0,
						"likeCount": 0,
						"commentCount": 0,
						"readCount": 0,
						"forwardCount": 0,
						"favCount": 0,
						"status": 2,
						"desc": {
							"description": "第三条",
							"shortTitle": [{"shortTitle": "第三条"}],
							"media": []
						}
					}
				],
				"totalCount": 3,
				"continueFlag": false,
				"lastBuff": ""
			}
		}`)
	})
	mux.HandleFunc("/micro/content/cgi-bin/mmfinderassistant-bin/comment/comment_list", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"errCode": 0,
			"errMsg": "request successful",
			"data": {
				"comment": [{"commentId": "c1", "commentNickname": "测试用户", "commentContent": "测试评论", "commentLikeCount": 0}],
				"lastBuff": "",
				"commentCount": 1,
				"downContinueFlag": 0
			}
		}`)
	})
	mux.HandleFunc("/micro/content/cgi-bin/mmfinderassistant-bin/post/get_object_short_link", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"errCode":0,"errMsg":"request successful","data":{"shortUrl":"https://weixin.qq.com/sph/video-1"}}`)
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newLoggedOutServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform/post/list", func(w http.ResponseWriter, _ *http.Request) {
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
