// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/workflow_test
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

func TestWorkflowMetadata(t *testing.T) {
	wf := New()
	if wf.Name() != "wechat.videos.publish" {
		t.Fatalf("Name = %q", wf.Name())
	}
	if wf.Maturity() != rpaflow.MaturityExperimental || wf.Risk().Level != rpaflow.RiskHigh {
		t.Fatalf("metadata = %q / %q", wf.Maturity(), wf.Risk().Level)
	}
	if wf.Description() == "" {
		t.Fatal("Description is empty")
	}
	if !json.Valid(wf.InputSchema()) {
		t.Fatal("input schema is not valid JSON")
	}
}

func TestNewWithOptionsOverridesDefaults(t *testing.T) {
	wf, err := NewWithOptions(Options{
		HomeURL:   "https://example.test/publish",
		LoginWait: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewWithOptions: %v", err)
	}
	if wf.homeURL != "https://example.test/publish" || wf.loginWait != 5*time.Second || wf.channelName != "web" {
		t.Fatalf("workflow = %+v", wf)
	}
	if _, err := NewWithOptions(Options{LoginWait: -time.Second}); err == nil {
		t.Fatal("NewWithOptions with negative timeout succeeded")
	}
}

func TestBuildDescriptionAndTopics(t *testing.T) {
	got := buildDescription(Input{
		Title:  "深更半夜发个包",
		Topics: []string{"深夜", "#包", " 打工人 ", "深夜", ""},
	})
	want := "深更半夜发个包\n#深夜 #包 #打工人"
	if got != want {
		t.Fatalf("buildDescription = %q, want %q", got, want)
	}
	got = buildDescription(Input{Title: "title", Description: "desc", Topics: []string{"tag"}})
	if got != "desc\n#tag" {
		t.Fatalf("buildDescription with explicit description = %q", got)
	}
}

func TestRunRejectsInvalidInput(t *testing.T) {
	wf := New()
	cases := [][]byte{
		[]byte(`{`),
		[]byte(`{}`),
		[]byte(`{"title":"x"}`),
		[]byte(`{"title":"x","video":"` + filepath.ToSlash(filepath.Join(t.TempDir(), "missing.mp4")) + `"}`),
	}
	for _, input := range cases {
		if _, err := wf.Run(context.Background(), nil, input); err == nil {
			t.Fatalf("Run(%s) succeeded, want error", input)
		}
	}
}

func TestPublishWorkflowPublishesToMockPlatform(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockPlatformServer(t)

	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.coverWait = 100 * time.Millisecond
	wf.uiTimeout = 10 * time.Second
	wf.publishTimeout = 10 * time.Second
	wf.uploadTimeout = 10 * time.Second

	eng, accountID := newTestEngine(t, wf, chrome)

	dir := t.TempDir()
	video := filepath.Join(dir, "video.mp4")
	cover := filepath.Join(dir, "cover.jpg")
	if err := os.WriteFile(video, []byte("video"), 0o600); err != nil {
		t.Fatalf("write video: %v", err)
	}
	if err := os.WriteFile(cover, []byte("cover"), 0o600); err != nil {
		t.Fatalf("write cover: %v", err)
	}
	input, err := json.Marshal(Input{
		AccountID: accountID,
		Video:     video,
		Cover:     cover,
		Title:     "深更半夜发个包",
		Topics:    []string{"深夜", "包", "打工人"},
	})
	if err != nil {
		t.Fatalf("marshal input: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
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
		t.Fatalf("unmarshal output: %v", err)
	}
	if !output.Published || output.DryRun {
		t.Fatalf("output = %+v", output)
	}
	if !strings.HasSuffix(output.FinalURL, "/platform/post/list") {
		t.Fatalf("FinalURL = %q, want post list", output.FinalURL)
	}
	if output.Title != "深更半夜发个包" {
		t.Fatalf("Title = %q", output.Title)
	}
	if !output.BackfillConfirmed || output.PlatformVideoID != "video-published-1" {
		t.Fatalf("backfill = %+v", output)
	}
	if !strings.HasSuffix(output.VideoURL, "/platform/post/detail/video-published-1") {
		t.Fatalf("VideoURL = %q", output.VideoURL)
	}
}

func TestPublishWorkflowDryRun(t *testing.T) {
	chrome := testChromePath(t)
	server := newMockPlatformServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 10 * time.Second
	wf.uploadTimeout = 10 * time.Second
	wf.publishTimeout = 10 * time.Second
	wf.pollInterval = 50 * time.Millisecond

	eng, accountID := newTestEngine(t, wf, chrome)
	video := writeTempFile(t, "video.mp4", "video")
	input, err := json.Marshal(Input{AccountID: accountID, Video: video, Title: "dry-run", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	result, err := eng.Run(ctx, wf.Name(), input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	var output Output
	if err := json.Unmarshal(result.Output, &output); err != nil {
		t.Fatalf("output: %v", err)
	}
	if output.Published || !output.DryRun || !strings.HasSuffix(output.FinalURL, "/platform/post/create") {
		t.Fatalf("output = %+v", output)
	}
}

func TestPublishWorkflowNeedsHumanForRealNameVerification(t *testing.T) {
	chrome := testChromePath(t)
	server := newVerificationMockServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 10 * time.Second
	wf.uploadTimeout = 2 * time.Second
	wf.pollInterval = 50 * time.Millisecond
	video := writeTempFile(t, "video.mp4", "video")

	eng, accountID := newTestEngine(t, wf, chrome)
	input, err := json.Marshal(Input{AccountID: accountID, Video: video, Title: "verify", DryRun: true})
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
	var data verificationRequestData
	if err := json.Unmarshal(result.Human.Data, &data); err != nil {
		t.Fatalf("human data: %v", err)
	}
	if data.ImageBase64 == "" {
		t.Fatalf("human QR data = %+v", data)
	}
}

func TestPublishWorkflowNeedsHumanForLogin(t *testing.T) {
	chrome := testChromePath(t)
	server := newLoggedOutServer(t)
	wf := New()
	wf.homeURL = server.URL + "/platform"
	wf.loginURL = server.URL + "/login.html"
	wf.uiTimeout = 200 * time.Millisecond
	wf.loginWait = 500 * time.Millisecond
	wf.pollInterval = 20 * time.Millisecond

	eng, accountID := newTestEngine(t, wf, chrome)
	video := writeTempFile(t, "video.mp4", "video")
	input, err := json.Marshal(Input{AccountID: accountID, Video: video, Title: "login"})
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
	if data.URL == "" || data.ImageBase64 == "" || data.MediaType != "image/png" {
		t.Fatalf("human data = %+v", data)
	}
}

func newTestEngine(t *testing.T, wf *PublishWorkflow, chrome string) (*engine.Engine, string) {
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

func writeTempFile(t *testing.T, name, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func newLoggedOutServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/platform", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><wujie-app></wujie-app></body></html>`)
	})
	mux.HandleFunc("/login.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body><h1>登录</h1></body></html>`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func newMockPlatformServer(t *testing.T) *httptest.Server {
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
    root.innerHTML = '<button id="create">发表视频</button>';
    root.getElementById('create').addEventListener('click', function () {
      location.href = '/platform/post/create';
    });
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/platform/post/create", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML =
      '<input id="video" type="file" accept="video/mp4,video/*" style="display:none">' +
      '<div class="cover-preview">封面预览 <div id="edit" class="edit-btn">编辑</div></div>' +
      '<div id="modal" style="display:none"><input id="cover" type="file" accept="image/jpeg,image/png" style="display:none"><button id="confirm">确认</button></div>' +
      '<input id="title" placeholder="填写短标题有机会获得更多流量">' +
      '<div id="desc" class="input-editor" contenteditable="true"></div>' +
      '<button id="publish" class="weui-desktop-btn weui-desktop-btn_primary weui-desktop-btn_disabled">发表</button>' +
      '<div id="toast"></div>';
    root.getElementById('video').addEventListener('change', function () {
      root.getElementById('publish').classList.remove('weui-desktop-btn_disabled');
    });
    root.getElementById('edit').addEventListener('click', function () {
      root.getElementById('modal').style.display = 'block';
    });
    root.getElementById('confirm').addEventListener('click', function () {
      root.getElementById('modal').style.display = 'none';
      root.getElementById('toast').textContent = '封面已更新';
    });
    root.getElementById('publish').addEventListener('click', function () {
      if (this.classList.contains('weui-desktop-btn_disabled')) return;
      location.href = '/platform/post/list';
    });
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/platform/post/list", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML = '<article data-video-item data-video-id="video-published-1" data-status="published"><a href="/platform/post/detail/video-published-1"><h3 data-video-title>深更半夜发个包</h3></a></article>';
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

func newVerificationMockServer(t *testing.T) *httptest.Server {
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
    root.innerHTML = '<button id="create">发表视频</button>';
    root.getElementById('create').addEventListener('click', function () {
      location.href = '/platform/post/create';
    });
  }
});
</script></body></html>`)
	})
	mux.HandleFunc("/platform/post/create", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html><body>
<wujie-app></wujie-app>
<script>
customElements.define('wujie-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML =
      '<input id="video" type="file" accept="video/mp4,video/*" style="display:none">' +
      '<input id="title" placeholder="填写短标题有机会获得更多流量">' +
      '<div id="desc" class="input-editor" contenteditable="true"></div>' +
      '<button id="publish" class="weui-desktop-btn weui-desktop-btn_primary weui-desktop-btn_disabled">发表</button>' +
      '<div class="common-dialog mobile-guide-qr-code" style="display:block">' +
      '<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=">' +
      '</div>';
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
