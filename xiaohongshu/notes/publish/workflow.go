// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/publish/workflow
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName       = "web"
	defaultHomeURL           = "https://creator.xiaohongshu.com/new/home"
	defaultPublishURL        = "https://creator.xiaohongshu.com/publish/publish?from=menu&target=video"
	defaultNotesURL          = "https://creator.xiaohongshu.com/new/note-manager"
	defaultLoginURL          = "https://creator.xiaohongshu.com/login"
	defaultVideoInput        = "input[type=file]"
	defaultTitleSelector     = `input[placeholder*="填写标题"], [contenteditable="true"][data-placeholder*="标题"]`
	defaultBodySelector      = `div.tiptap.ProseMirror[contenteditable="true"]`
	defaultPublishButtonText = "发布"
	defaultNoteCardSelector  = ".note-card"
	defaultNoteTitleSelector = ".note-card__title"
	defaultNoteURLBase       = "https://www.xiaohongshu.com/explore/"
	defaultMaxTitleRunes     = 20
)

// Options configures Xiaohongshu video-note publishing.
type Options struct {
	ChannelName       string
	HomeURL           string
	PublishURL        string
	NotesURL          string
	LoginURL          string
	VideoInput        string
	TitleSelector     string
	BodySelector      string
	PublishButtonText string
	NoteCardSelector  string
	NoteTitleSelector string
	NoteURLBase       string
	UITimeout         time.Duration
	UploadTimeout     time.Duration
	LoginWait         time.Duration
	BackfillTimeout   time.Duration
	PollInterval      time.Duration
	CookiePersistTTL  time.Duration
}

// DefaultOptions returns current creator-platform defaults.
func DefaultOptions() Options {
	return Options{
		ChannelName:       defaultChannelName,
		HomeURL:           defaultHomeURL,
		PublishURL:        defaultPublishURL,
		NotesURL:          defaultNotesURL,
		LoginURL:          defaultLoginURL,
		VideoInput:        defaultVideoInput,
		TitleSelector:     defaultTitleSelector,
		BodySelector:      defaultBodySelector,
		PublishButtonText: defaultPublishButtonText,
		NoteCardSelector:  defaultNoteCardSelector,
		NoteTitleSelector: defaultNoteTitleSelector,
		NoteURLBase:       defaultNoteURLBase,
		UITimeout:         60 * time.Second,
		UploadTimeout:     5 * time.Minute,
		LoginWait:         2 * time.Minute,
		BackfillTimeout:   30 * time.Second,
		PollInterval:      time.Second,
		CookiePersistTTL:  168 * time.Hour,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = d.ChannelName
	}
	if o.HomeURL == "" {
		o.HomeURL = d.HomeURL
	}
	if o.PublishURL == "" {
		o.PublishURL = d.PublishURL
	}
	if o.NotesURL == "" {
		o.NotesURL = d.NotesURL
	}
	if o.LoginURL == "" {
		o.LoginURL = d.LoginURL
	}
	if o.VideoInput == "" {
		o.VideoInput = d.VideoInput
	}
	if o.TitleSelector == "" {
		o.TitleSelector = d.TitleSelector
	}
	if o.BodySelector == "" {
		o.BodySelector = d.BodySelector
	}
	if o.PublishButtonText == "" {
		o.PublishButtonText = d.PublishButtonText
	}
	if o.NoteCardSelector == "" {
		o.NoteCardSelector = d.NoteCardSelector
	}
	if o.NoteTitleSelector == "" {
		o.NoteTitleSelector = d.NoteTitleSelector
	}
	if o.NoteURLBase == "" {
		o.NoteURLBase = d.NoteURLBase
	}
	if o.UITimeout <= 0 {
		o.UITimeout = d.UITimeout
	}
	if o.UploadTimeout <= 0 {
		o.UploadTimeout = d.UploadTimeout
	}
	if o.LoginWait <= 0 {
		o.LoginWait = d.LoginWait
	}
	if o.BackfillTimeout <= 0 {
		o.BackfillTimeout = d.BackfillTimeout
	}
	if o.PollInterval <= 0 {
		o.PollInterval = d.PollInterval
	}
	if o.CookiePersistTTL <= 0 {
		o.CookiePersistTTL = d.CookiePersistTTL
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.HomeURL == "" || o.PublishURL == "" || o.NotesURL == "" || o.LoginURL == "" ||
		o.VideoInput == "" || o.TitleSelector == "" || o.BodySelector == "" || o.PublishButtonText == "" ||
		o.NoteCardSelector == "" || o.NoteTitleSelector == "" || o.NoteURLBase == "" {
		return errors.New("xiaohongshu publish: url and selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.UploadTimeout <= 0 || o.LoginWait <= 0 || o.BackfillTimeout <= 0 ||
		o.PollInterval <= 0 || o.CookiePersistTTL <= 0 {
		return errors.New("xiaohongshu publish: timing options must be positive")
	}
	return nil
}

// PublishWorkflow publishes a local video as a Xiaohongshu video note.
type PublishWorkflow struct {
	opts Options
}

// New returns the publish workflow with production defaults.
func New() *PublishWorkflow { return &PublishWorkflow{opts: DefaultOptions()} }

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*PublishWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &PublishWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *PublishWorkflow) Name() string { return "xiaohongshu.notes.publish" }

// Version identifies the workflow revision.
func (w *PublishWorkflow) Version() string { return "0.1.0" }

// Description explains the workflow.
func (w *PublishWorkflow) Description() string {
	return "在已登录小红书创作服务平台上传并发布视频笔记"
}

// Maturity marks this workflow as experimental.
func (w *PublishWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares required capabilities.
func (w *PublishWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskHigh,
		Capabilities: []string{"web", "publish", "human"},
		Description:  "真实创建并发布小红书视频笔记；可能触发平台扫码验证",
	}
}

// InputSchema returns the JSON Schema.
func (w *PublishWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the RPA workflow contract.
func (w *PublishWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	topics, err := prepareInput(&input)
	if err != nil {
		return failed(err)
	}
	operationTimeout := w.opts.UITimeout + w.opts.UploadTimeout + w.opts.LoginWait + w.opts.BackfillTimeout + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)
	pending, err := platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      w.opts.PublishURL,
		LoginURL:     w.opts.LoginURL,
		UITimeout:    w.opts.UITimeout,
		LoginWait:    w.opts.LoginWait,
		PollInterval: w.opts.PollInterval,
		CheckLogin:   platform.LoginPath(),
	})
	if err != nil {
		return failed(fmt.Errorf("ensure login: %w", err))
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}
	_ = page.PersistCookies(ctx, []string{"https://creator.xiaohongshu.com"}, w.opts.CookiePersistTTL)

	if err := page.Navigate(ctx, w.opts.PublishURL); err != nil {
		return failed(fmt.Errorf("open publish page: %w", err))
	}
	if err := w.waitForSelector(ctx, page, w.opts.VideoInput, w.opts.UITimeout); err != nil {
		return failed(fmt.Errorf("publish form: %w", err))
	}
	if err := page.Upload(ctx, w.opts.VideoInput, []string{input.Video}); err != nil {
		return failed(fmt.Errorf("upload video: %w", err))
	}
	if err := w.waitForSelector(ctx, page, w.opts.TitleSelector, w.opts.UploadTimeout); err != nil {
		return failed(fmt.Errorf("wait for title field: %w", err))
	}
	if err := w.fillEditable(ctx, page, w.opts.TitleSelector, input.Title); err != nil {
		return failed(fmt.Errorf("fill title: %w", err))
	}
	body := buildBody(input.Description, topics)
	if strings.TrimSpace(body) == "" {
		body = input.Title
	}
	if err := w.fillEditable(ctx, page, w.opts.BodySelector, body); err != nil {
		return failed(fmt.Errorf("fill body: %w", err))
	}
	if err := w.waitForPublishButton(ctx, page, w.opts.UITimeout); err != nil {
		return failed(err)
	}

	if input.DryRun {
		data, err := json.Marshal(Output{
			Published: false,
			DryRun:    true,
			FinalURL:  page.URL(ctx),
			Title:     input.Title,
			Topics:    topics,
		})
		if err != nil {
			return rpaflow.Result{}, err
		}
		return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
	}

	if err := w.clickPublish(ctx, page); err != nil {
		return failed(err)
	}
	verification, err := w.waitForPublishResult(ctx, page, w.opts.UITimeout)
	if err != nil {
		return failed(err)
	}
	if verification {
		request, reqErr := w.verificationRequest(ctx, page)
		if reqErr != nil {
			return failed(reqErr)
		}
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: request}, nil
	}
	noteID, noteURL, confirmed := w.backfill(ctx, page, input.Title)
	data, err := json.Marshal(Output{
		Published:         true,
		FinalURL:          page.URL(ctx),
		Title:             input.Title,
		Topics:            topics,
		PlatformNoteID:    noteID,
		NoteURL:           noteURL,
		BackfillConfirmed: confirmed,
	})
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *PublishWorkflow) waitForSelector(ctx context.Context, page *platform.Page, selector string, timeout time.Duration) error {
	script := fmt.Sprintf(`!!document.querySelector(%q)`, selector)
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("selector was not found in time")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) fillEditable(ctx context.Context, page *platform.Page, selector, value string) error {
	script := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) return {ok:false, reason:'element not found'};
		el.focus();
		if (el.isContentEditable) {
			document.execCommand('selectAll', false, null);
			document.execCommand('insertText', false, %q);
			el.dispatchEvent(new InputEvent('input', {bubbles:true, inputType:'insertText', data:%q}));
		} else {
			const proto = el instanceof HTMLTextAreaElement ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
			const setter = Object.getOwnPropertyDescriptor(proto, 'value').set;
			setter.call(el, %q);
			el.dispatchEvent(new Event('input', {bubbles:true}));
			el.dispatchEvent(new Event('change', {bubbles:true}));
		}
		return {ok:true, text: String(el.value !== undefined ? el.value : (el.innerText || '')).trim()};
	})()`, selector, value, value, value)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	var result struct {
		OK     bool   `json:"ok"`
		Reason string `json:"reason"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return err
	}
	if !result.OK {
		return errors.New(result.Reason)
	}
	if strings.TrimSpace(result.Text) == "" {
		return errors.New("field remained empty after input")
	}
	return nil
}

func (w *PublishWorkflow) waitForPublishButton(ctx context.Context, page *platform.Page, timeout time.Duration) error {
	script := fmt.Sprintf(`(() => {
		const host = document.querySelector('xhs-publish-btn');
		if (host && host.getAttribute('submit-disabled') === 'false' &&
			host.getAttribute('submit-loading') === 'false' &&
			host.getAttribute('is-publish') !== 'false') return true;
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...document.querySelectorAll('button, [role="button"]')].some((el) =>
			visible(el) && (el.innerText || '').trim() === %q && !el.disabled &&
			!String(el.className || '').includes('disabled'));
	})()`, w.opts.PublishButtonText)
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			if ready, ok := raw.(bool); ok && ready {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return errors.New("publish button was not ready")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) clickPublish(ctx context.Context, page *platform.Page) error {
	script := fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const buttons = [...document.querySelectorAll('button, [role="button"]')]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q && !el.disabled);
		if (buttons.length) {
			buttons[buttons.length - 1].click();
			return 'button';
		}
		const host = document.querySelector('xhs-publish-btn');
		if (!host) return '';
		if (host.getAttribute('submit-disabled') === 'true') return 'disabled';
		host.dispatchEvent(new CustomEvent('submit', {bubbles: true}));
		host.dispatchEvent(new CustomEvent('publish', {bubbles: true}));
		host.dispatchEvent(new MouseEvent('click', {bubbles: true, cancelable: true}));
		return 'host-events';
	})()`, w.opts.PublishButtonText)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return err
	}
	switch mode, _ := raw.(string); mode {
	case "button", "host-events":
		return nil
	case "disabled":
		return errors.New("publish button is disabled")
	default:
		return errors.New("publish button was not clickable")
	}
}

func (w *PublishWorkflow) waitForPublishResult(ctx context.Context, page *platform.Page, timeout time.Duration) (bool, error) {
	script := `(() => {
		const text = document.body ? (document.body.innerText || '') : '';
		return {
			url: location.href,
			text: text.slice(0, 5000),
			success: /发布成功|发布完成|笔记已发布/.test(text),
			verification: /扫码验证|身份验证|扫码确认|扫码授权/.test(text)
		};
	})()`
	deadline := time.Now().Add(timeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr == nil {
				var state struct {
					URL          string `json:"url"`
					Success      bool   `json:"success"`
					Verification bool   `json:"verification"`
				}
				if json.Unmarshal(encoded, &state) == nil {
					if state.Verification {
						return true, nil
					}
					if state.Success ||
						strings.Contains(state.URL, "/new/note-manager") || strings.Contains(state.URL, "/new/home") {
						return false, nil
					}
				}
			}
		}
		if time.Now().After(deadline) {
			// The page may keep the compose UI open after a successful publish.
			// Treat the result as unconfirmed and let the note-manager backfill
			// decide; this mirrors the WeChat publish backfill contract.
			return false, nil
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *PublishWorkflow) verificationRequest(ctx context.Context, page *platform.Page) (*human.Request, error) {
	screenshot, err := page.Screenshot(ctx)
	if err != nil {
		return &human.Request{Kind: human.KindOther, Prompt: "请在小红书发布页完成扫码验证后确认。"}, nil
	}
	data, _ := json.Marshal(platform.LoginRequestData{
		URL:         page.URL(ctx),
		ImageBase64: base64.StdEncoding.EncodeToString(screenshot),
		MediaType:   "image/png",
	})
	return &human.Request{Kind: human.KindOther, Prompt: "请在小红书发布页完成扫码验证后确认。", Data: data}, nil
}

func (w *PublishWorkflow) backfill(ctx context.Context, page *platform.Page, title string) (string, string, bool) {
	noteID := ""
	noteURL := ""
	confirmed := false
	_ = page.Navigate(ctx, w.opts.NotesURL)
	script := fmt.Sprintf(`(() => {
		const cards = [...document.querySelectorAll(%q)];
		for (const el of cards) {
			const titleEl = el.querySelector(%q);
			if (!titleEl || (titleEl.innerText || '').trim() !== %q) continue;
			let id = '';
			try {
				const info = JSON.parse(el.getAttribute('data-impression') || '{}');
				id = info?.noteTarget?.value?.noteId || '';
			} catch (e) {}
			if (id) return {id: id, url: %q + id};
		}
		return null;
	})()`, w.opts.NoteCardSelector, w.opts.NoteTitleSelector, title, w.opts.NoteURLBase)
	deadline := time.Now().Add(w.opts.BackfillTimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr == nil {
				var result struct {
					ID  string `json:"id"`
					URL string `json:"url"`
				}
				if json.Unmarshal(encoded, &result) == nil && result.ID != "" {
					return result.ID, result.URL, true
				}
			}
		}
		if time.Now().After(deadline) {
			return noteID, noteURL, confirmed
		}
		select {
		case <-ctx.Done():
			return noteID, noteURL, false
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func prepareInput(input *Input) ([]string, error) {
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return nil, errors.New("account_id is required")
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if utf8.RuneCountInString(input.Title) > defaultMaxTitleRunes {
		return nil, fmt.Errorf("title must be at most %d characters", defaultMaxTitleRunes)
	}
	video, err := filepath.Abs(input.Video)
	if err != nil || !regularFile(video) {
		return nil, errors.New("video file not found or not readable")
	}
	input.Video = video
	topics := make([]string, 0, len(input.Topics))
	seen := make(map[string]bool)
	for _, topic := range input.Topics {
		topic = strings.TrimSpace(strings.TrimPrefix(topic, "#"))
		if topic == "" || seen[topic] {
			continue
		}
		seen[topic] = true
		topics = append(topics, topic)
	}
	input.Topics = topics
	return topics, nil
}

func buildBody(description string, topics []string) string {
	description = strings.TrimSpace(description)
	parts := make([]string, 0, len(topics))
	for _, topic := range topics {
		parts = append(parts, "#"+topic)
	}
	if description == "" {
		description = ""
	}
	if len(parts) > 0 {
		if description != "" {
			description += "\n"
		}
		description += strings.Join(parts, " ")
	}
	return description
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
