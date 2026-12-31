// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/notes/detail/workflow
// +----------------------------------------------------------------------
package detail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/xiaohongshu/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName         = "web"
	defaultTitleSelector       = "#detail-title"
	defaultDescriptionSelector = "#detail-desc"
)

// Options configures public note detail collection.
type Options struct {
	ChannelName         string
	TitleSelector       string
	DescriptionSelector string
	UITimeout           time.Duration
	PollInterval        time.Duration
	CookiePersistTTL    time.Duration
}

// DefaultOptions returns current XHS web defaults.
func DefaultOptions() Options {
	return Options{
		ChannelName:         defaultChannelName,
		TitleSelector:       defaultTitleSelector,
		DescriptionSelector: defaultDescriptionSelector,
		UITimeout:           60 * time.Second,
		PollInterval:        time.Second,
		CookiePersistTTL:    168 * time.Hour,
	}
}

func (o Options) withDefaults() Options {
	d := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = d.ChannelName
	}
	if o.TitleSelector == "" {
		o.TitleSelector = d.TitleSelector
	}
	if o.DescriptionSelector == "" {
		o.DescriptionSelector = d.DescriptionSelector
	}
	if o.UITimeout <= 0 {
		o.UITimeout = d.UITimeout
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
	if o.ChannelName == "" || o.TitleSelector == "" || o.DescriptionSelector == "" {
		return errors.New("xiaohongshu detail: selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.PollInterval <= 0 || o.CookiePersistTTL <= 0 {
		return errors.New("xiaohongshu detail: timing options must be positive")
	}
	return nil
}

// DetailWorkflow reads public note details from the note page state.
type DetailWorkflow struct {
	opts Options
}

// New returns the detail workflow with defaults.
func New() *DetailWorkflow {
	return &DetailWorkflow{opts: DefaultOptions()}
}

// NewWithOptions validates and builds a detail workflow.
func NewWithOptions(opts Options) (*DetailWorkflow, error) {
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return &DetailWorkflow{opts: opts}, nil
}

// Name identifies the workflow.
func (w *DetailWorkflow) Name() string { return "xiaohongshu.notes.detail" }

// Version identifies the workflow revision.
func (w *DetailWorkflow) Version() string { return "0.1.0" }

// Description explains the workflow.
func (w *DetailWorkflow) Description() string {
	return "读取小红书公开笔记详情、作者、媒体和互动数据"
}

// Maturity marks the workflow as experimental.
func (w *DetailWorkflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares capabilities.
func (w *DetailWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "read"},
		Description:  "读取公开笔记详情；不写入平台",
	}
}

// InputSchema returns the JSON Schema.
func (w *DetailWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the workflow contract.
func (w *DetailWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	if err := w.prepareInput(&input); err != nil {
		return failed(err)
	}
	operationTimeout := w.opts.UITimeout + time.Minute
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	session, err := env.Open(ctx, w.opts.ChannelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.opts.ChannelName, err))
	}
	defer func() { _ = session.Close() }()
	page := platform.NewPage(session)
	_ = page.PersistCookies(ctx, []string{"https://www.xiaohongshu.com"}, w.opts.CookiePersistTTL)
	if err := page.Navigate(ctx, input.URL); err != nil {
		return failed(fmt.Errorf("open note page: %w", err))
	}
	loginWall, err := w.waitForState(ctx, page)
	if err != nil {
		return failed(err)
	}
	if loginWall {
		request, reqErr := loginRequest(ctx, page)
		if reqErr != nil {
			return failed(reqErr)
		}
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: request}, nil
	}
	rawNote, err := w.readDetail(ctx, page)
	if err != nil {
		return failed(err)
	}
	state, err := decodeDetail(rawNote)
	if err != nil {
		return failed(err)
	}
	sourceURL := page.URL(ctx)
	output := Output{
		NoteID:         state.NoteID,
		SourceURL:      sourceURL,
		AccessURL:      sourceURL,
		XSecToken:      queryToken(sourceURL),
		Type:           state.Type,
		MediaType:      state.MediaType,
		Title:          state.Title,
		Description:    state.Description,
		DescriptionRaw: state.DescriptionRaw,
		Tags:           state.Tags,
		IPLocation:     state.IPLocation,
		Author:         state.Author,
		Metrics:        state.Metrics,
		Images:         state.Images,
		Video:          state.Video,
		CapturedAt:     time.Now().UTC(),
	}
	if output.NoteID == "" {
		output.NoteID = noteID(input.URL)
	}
	if len(output.Images) > 0 {
		output.CoverURL = output.Images[0].URL
	}
	if output.Tags == nil {
		output.Tags = []string{}
	}
	if output.Images == nil {
		output.Images = []Image{}
	}
	if state.TimeMS > 0 {
		output.PublishedAt = time.UnixMilli(state.TimeMS).In(chinaLocation).Format(time.RFC3339)
	}
	if output.Title == "" {
		output.Title = state.TitleDOM
	}
	if output.Description == "" {
		output.Description = state.DescriptionDOM
	}
	// Prefer the DOM description because the initial-state description contains
	// XHS topic markup such as "#电动车[话题]#".
	if state.DescriptionDOM != "" {
		output.Description = state.DescriptionDOM
	}
	data, err := json.Marshal(output)
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *DetailWorkflow) prepareInput(input *Input) error {
	input.AccountID = strings.TrimSpace(input.AccountID)
	input.URL = strings.TrimSpace(input.URL)
	if input.AccountID == "" {
		return errors.New("account_id is required")
	}
	if input.URL == "" {
		return errors.New("url is required")
	}
	parsed, err := url.Parse(input.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return errors.New("url must be an http(s) URL")
	}
	host := strings.ToLower(parsed.Hostname())
	if host != "xiaohongshu.com" && !strings.HasSuffix(host, ".xiaohongshu.com") {
		return errors.New("url must be a xiaohongshu.com URL")
	}
	return nil
}

func (w *DetailWorkflow) waitForState(ctx context.Context, page *platform.Page) (bool, error) {
	script := `(() => {
		const login = !!document.querySelector('.login-container, .login-modal, .login-modal-wrapper') ||
			location.pathname === '/login';
		const map = window.__INITIAL_STATE__?.note?.noteDetailMap || {};
		const entries = Object.values(map).filter((item) => item && item.note);
		const hasStream = (note) => {
			const h264 = note?.video?.media?.stream?.h264 || {};
			return Object.values(h264).some((stream) => stream && stream.masterUrl);
		};
		const ready = entries.some((item) => {
			if (!item.note.noteId) return false;
			return item.note.type !== 'video' || hasStream(item.note);
		});
		return {login, ready};
	})()`
	deadline := time.Now().Add(w.opts.UITimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil {
			var state struct {
				Login bool `json:"login"`
				Ready bool `json:"ready"`
			}
			if decodeErr := decodeResult(raw, &state); decodeErr == nil {
				if state.Login {
					return true, nil
				}
				if state.Ready {
					return false, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return false, errors.New("note detail state did not appear in time")
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(w.opts.PollInterval):
		}
	}
}

func (w *DetailWorkflow) readDetail(ctx context.Context, page *platform.Page) (any, error) {
	script := fmt.Sprintf(`(() => {
		const map = window.__INITIAL_STATE__?.note?.noteDetailMap || {};
		const entries = Object.values(map).filter((item) => item && item.note);
		const current = location.pathname.split('/').pop();
		const entry = entries.find((item) => item.note.noteId === current) || entries.find((item) => item.note.noteId);
		if (!entry) return null;
		const n = entry.note;
		const streams = Object.values(n.video?.media?.stream?.h264 || {}).filter((s) => s && s.masterUrl);
		const video = streams.find((s) => s.defaultStream) ||
			streams.sort((a, b) => ((b.width || 0) * (b.height || 0)) - ((a.width || 0) * (a.height || 0)))[0];
		return {
			note_id: n.noteId || '',
			type: n.type || '',
			title: n.title || '',
			description: n.desc || '',
			tags: (n.tagList || []).map((tag) => tag.name).filter(Boolean),
			time_ms: Number(n.time || 0),
			ip_location: n.ipLocation || '',
			author: {
				id: n.user?.userId || '',
				name: n.user?.nickname || '',
				avatar_url: n.user?.avatar || ''
			},
			metrics: {
				likes: String(n.interactInfo?.likedCount ?? ''),
				comments: String(n.interactInfo?.commentCount ?? ''),
				favorites: String(n.interactInfo?.collectedCount ?? ''),
				shares: String(n.interactInfo?.shareCount ?? '')
			},
			images: (n.imageList || []).map((image) => ({
				url: image.urlDefault || image.url || image.urlPre || '',
				width: image.width || 0,
				height: image.height || 0
			})).filter((image) => image.url),
			video: video ? {
				url: video.masterUrl || '',
				backup_urls: video.backupUrls || [],
				width: video.width || 0,
				height: video.height || 0,
				codec: video.videoCodec || '',
				format: video.format || '',
				bitrate: Number(video.videoBitrate || 0),
				default: !!video.defaultStream
			} : null,
			title_dom: (document.querySelector(%q)?.innerText || '').trim(),
			description_dom: (document.querySelector(%q)?.innerText || '').trim()
		};
	})()`, w.opts.TitleSelector, w.opts.DescriptionSelector)
	raw, err := page.Eval(ctx, script)
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func loginRequest(ctx context.Context, page *platform.Page) (*human.Request, error) {
	screenshot, err := page.Screenshot(ctx)
	if err != nil {
		return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试笔记详情采集。"}, nil
	}
	data, _ := json.Marshal(platform.LoginRequestData{
		URL:         page.URL(ctx),
		ImageBase64: base64.StdEncoding.EncodeToString(screenshot),
		MediaType:   "image/png",
	})
	return &human.Request{Kind: human.KindOther, Prompt: "请登录小红书后重试笔记详情采集。", Data: data}, nil
}

type noteState struct {
	NoteID         string
	Type           string
	MediaType      string
	Title          string
	Description    string
	DescriptionRaw string
	Tags           []string
	TimeMS         int64
	IPLocation     string
	Author         Author
	Metrics        Metrics
	Images         []Image
	Video          *Video
	TitleDOM       string
	DescriptionDOM string
}

func decodeDetail(raw any) (noteState, error) {
	var tmp struct {
		NoteID         string   `json:"note_id"`
		Type           string   `json:"type"`
		Title          string   `json:"title"`
		Description    string   `json:"description"`
		Tags           []string `json:"tags"`
		TimeMS         int64    `json:"time_ms"`
		IPLocation     string   `json:"ip_location"`
		Author         Author   `json:"author"`
		Metrics        Metrics  `json:"metrics"`
		Images         []Image  `json:"images"`
		Video          *Video   `json:"video"`
		TitleDOM       string   `json:"title_dom"`
		DescriptionDOM string   `json:"description_dom"`
	}
	if err := decodeResult(raw, &tmp); err != nil {
		return noteState{}, err
	}
	state := noteState{
		NoteID:         tmp.NoteID,
		Type:           tmp.Type,
		Title:          tmp.Title,
		Description:    tmp.Description,
		DescriptionRaw: tmp.Description,
		Tags:           tmp.Tags,
		TimeMS:         tmp.TimeMS,
		IPLocation:     tmp.IPLocation,
		Author:         tmp.Author,
		Metrics:        tmp.Metrics,
		Images:         tmp.Images,
		Video:          tmp.Video,
		TitleDOM:       tmp.TitleDOM,
		DescriptionDOM: tmp.DescriptionDOM,
	}
	if state.Type == "video" {
		state.MediaType = "video"
	} else {
		state.MediaType = "image"
	}
	return state, nil
}

var chinaLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

func queryToken(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return parsed.Query().Get("xsec_token")
}

func noteID(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) >= 2 && (parts[0] == "explore" || parts[0] == "discovery") && parts[1] == "item" {
		if len(parts) > 2 {
			return parts[2]
		}
		return ""
	}
	if len(parts) >= 2 && parts[0] == "explore" {
		return parts[1]
	}
	return ""
}

func decodeResult(raw any, target any) error {
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, target)
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
