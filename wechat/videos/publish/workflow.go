// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/workflow
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName     = "web"
	defaultHomeURL         = "https://channels.weixin.qq.com/platform"
	defaultLoginURL        = "https://channels.weixin.qq.com/login.html"
	defaultShadowHost      = "wujie-app"
	defaultVideoInput      = `input[type=file][accept*="video"]`
	defaultCoverInput      = `input[type=file][accept*="image"]`
	defaultContentListPath = "/micro/content/cgi-bin/mmfinderassistant-bin/post/post_list"
	defaultShortLinkPath   = "/micro/content/cgi-bin/mmfinderassistant-bin/post/get_object_short_link"
	defaultTitleInput      = `input[placeholder="填写短标题有机会获得更多流量"]`
	defaultDescriptionArea = ".input-editor"

	defaultPlatformPathContains = "/platform"
	defaultLoginPathContains    = "/login"
	defaultCreatePathContains   = "/platform/post/create"
	defaultListPathContains     = "/platform/post/list"
	defaultLoginButtonSelector  = "button"
	defaultLoginButtonText      = "发表视频"
	defaultCreateButtonText     = "发表视频"
	defaultPublishButtonText    = "发表"
	defaultCoverEditButtonText  = "编辑"
	defaultConfirmButtonText    = "确认"
	defaultButtonSelector       = `button, [role="button"]`
	defaultTextSelector         = "*"
)

// Options configures the 视频号 publish workflow. Zero values use safe defaults.
type Options struct {
	ChannelName      string
	HomeURL          string
	LoginURL         string
	ShadowHost       string
	VideoInput       string
	CoverInput       string
	TitleInput       string
	DescriptionArea  string
	ContentListPath  string
	ShortLinkPath    string
	BackfillPageSize int

	PlatformPathContains string
	LoginPathContains    string
	CreatePathContains   string
	ListPathContains     string
	LoginButtonSelector  string
	LoginButtonText      string
	CreateButtonText     string
	PublishButtonText    string
	CoverEditButtonText  string
	ConfirmButtonText    string
	ButtonSelector       string
	TextSelector         string

	LoginWait       time.Duration
	UploadTimeout   time.Duration
	UITimeout       time.Duration
	PublishTimeout  time.Duration
	BackfillTimeout time.Duration
	BackfillStable  time.Duration
	CoverWait       time.Duration
	PollInterval    time.Duration
}

// DefaultOptions returns the built-in production defaults. Application
// startup should load a config file and override them as needed.
func DefaultOptions() Options {
	return Options{
		ChannelName:          defaultChannelName,
		HomeURL:              defaultHomeURL,
		LoginURL:             defaultLoginURL,
		ShadowHost:           defaultShadowHost,
		VideoInput:           defaultVideoInput,
		CoverInput:           defaultCoverInput,
		TitleInput:           defaultTitleInput,
		DescriptionArea:      defaultDescriptionArea,
		ContentListPath:      defaultContentListPath,
		ShortLinkPath:        defaultShortLinkPath,
		BackfillPageSize:     50,
		PlatformPathContains: defaultPlatformPathContains,
		LoginPathContains:    defaultLoginPathContains,
		CreatePathContains:   defaultCreatePathContains,
		ListPathContains:     defaultListPathContains,
		LoginButtonSelector:  defaultLoginButtonSelector,
		LoginButtonText:      defaultLoginButtonText,
		CreateButtonText:     defaultCreateButtonText,
		PublishButtonText:    defaultPublishButtonText,
		CoverEditButtonText:  defaultCoverEditButtonText,
		ConfirmButtonText:    defaultConfirmButtonText,
		ButtonSelector:       defaultButtonSelector,
		TextSelector:         defaultTextSelector,
		LoginWait:            2 * time.Minute,
		UploadTimeout:        3 * time.Minute,
		UITimeout:            30 * time.Second,
		PublishTimeout:       30 * time.Second,
		BackfillTimeout:      60 * time.Second,
		BackfillStable:       15 * time.Second,
		CoverWait:            8 * time.Second,
		PollInterval:         500 * time.Millisecond,
	}
}

func (o Options) withDefaults() Options {
	defaults := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = defaults.ChannelName
	}
	if o.HomeURL == "" {
		o.HomeURL = defaults.HomeURL
	}
	if o.LoginURL == "" {
		o.LoginURL = defaults.LoginURL
	}
	if o.ShadowHost == "" {
		o.ShadowHost = defaults.ShadowHost
	}
	if o.VideoInput == "" {
		o.VideoInput = defaults.VideoInput
	}
	if o.CoverInput == "" {
		o.CoverInput = defaults.CoverInput
	}
	if o.TitleInput == "" {
		o.TitleInput = defaults.TitleInput
	}
	if o.DescriptionArea == "" {
		o.DescriptionArea = defaults.DescriptionArea
	}
	if o.ContentListPath == "" {
		o.ContentListPath = defaults.ContentListPath
	}
	if o.ShortLinkPath == "" {
		o.ShortLinkPath = defaults.ShortLinkPath
	}
	if o.BackfillPageSize == 0 {
		o.BackfillPageSize = defaults.BackfillPageSize
	}
	if o.PlatformPathContains == "" {
		o.PlatformPathContains = defaults.PlatformPathContains
	}
	if o.LoginPathContains == "" {
		o.LoginPathContains = defaults.LoginPathContains
	}
	if o.CreatePathContains == "" {
		o.CreatePathContains = defaults.CreatePathContains
	}
	if o.ListPathContains == "" {
		o.ListPathContains = defaults.ListPathContains
	}
	if o.LoginButtonSelector == "" {
		o.LoginButtonSelector = defaults.LoginButtonSelector
	}
	if o.LoginButtonText == "" {
		o.LoginButtonText = defaults.LoginButtonText
	}
	if o.CreateButtonText == "" {
		o.CreateButtonText = defaults.CreateButtonText
	}
	if o.PublishButtonText == "" {
		o.PublishButtonText = defaults.PublishButtonText
	}
	if o.CoverEditButtonText == "" {
		o.CoverEditButtonText = defaults.CoverEditButtonText
	}
	if o.ConfirmButtonText == "" {
		o.ConfirmButtonText = defaults.ConfirmButtonText
	}
	if o.ButtonSelector == "" {
		o.ButtonSelector = defaults.ButtonSelector
	}
	if o.TextSelector == "" {
		o.TextSelector = defaults.TextSelector
	}
	if o.LoginWait <= 0 {
		o.LoginWait = defaults.LoginWait
	}
	if o.UploadTimeout <= 0 {
		o.UploadTimeout = defaults.UploadTimeout
	}
	if o.UITimeout <= 0 {
		o.UITimeout = defaults.UITimeout
	}
	if o.PublishTimeout <= 0 {
		o.PublishTimeout = defaults.PublishTimeout
	}
	if o.BackfillTimeout <= 0 {
		o.BackfillTimeout = defaults.BackfillTimeout
	}
	if o.BackfillStable <= 0 {
		o.BackfillStable = defaults.BackfillStable
	}
	if o.CoverWait <= 0 {
		o.CoverWait = defaults.CoverWait
	}
	if o.PollInterval <= 0 {
		o.PollInterval = defaults.PollInterval
	}
	return o
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.HomeURL == "" || o.LoginURL == "" || o.ShadowHost == "" ||
		o.VideoInput == "" || o.CoverInput == "" || o.TitleInput == "" || o.DescriptionArea == "" ||
		o.ContentListPath == "" || o.ShortLinkPath == "" ||
		o.PlatformPathContains == "" || o.LoginPathContains == "" || o.CreatePathContains == "" ||
		o.ListPathContains == "" || o.LoginButtonSelector == "" || o.LoginButtonText == "" ||
		o.CreateButtonText == "" || o.PublishButtonText == "" || o.CoverEditButtonText == "" ||
		o.ConfirmButtonText == "" || o.ButtonSelector == "" || o.TextSelector == "" {
		return errors.New("publish: channel/url/selector/label options must not be empty")
	}
	if o.LoginWait <= 0 || o.UploadTimeout <= 0 || o.UITimeout <= 0 || o.PublishTimeout <= 0 ||
		o.BackfillTimeout <= 0 || o.BackfillStable <= 0 || o.CoverWait <= 0 || o.PollInterval <= 0 {
		return errors.New("publish: timeout options must be positive")
	}
	if o.BackfillPageSize < 1 {
		return errors.New("publish: backfill page size must be positive")
	}
	return nil
}

func (o Options) validateRaw() error {
	if o.LoginWait < 0 || o.UploadTimeout < 0 || o.UITimeout < 0 || o.PublishTimeout < 0 ||
		o.BackfillTimeout < 0 || o.BackfillStable < 0 || o.CoverWait < 0 || o.PollInterval < 0 {
		return errors.New("publish: timeout options must not be negative")
	}
	return nil
}

// PublishWorkflow publishes a local video to 视频号助手.
type PublishWorkflow struct {
	channelName string

	homeURL  string
	loginURL string

	shadowHost       string
	videoInput       string
	coverInput       string
	titleInput       string
	descriptionArea  string
	contentListPath  string
	shortLinkPath    string
	backfillPageSize int

	platformPathContains string
	loginPathContains    string
	createPathContains   string
	listPathContains     string
	loginButtonSelector  string
	loginButtonText      string
	createButtonText     string
	publishButtonText    string
	coverEditButtonText  string
	confirmButtonText    string
	buttonSelector       string
	textSelector         string

	loginWait       time.Duration
	uploadTimeout   time.Duration
	uiTimeout       time.Duration
	publishTimeout  time.Duration
	backfillTimeout time.Duration
	backfillStable  time.Duration
	coverWait       time.Duration
	pollInterval    time.Duration
}

// New returns the 视频号 publish workflow with production platform settings.
func New() *PublishWorkflow {
	return newPublishWorkflow(DefaultOptions())
}

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*PublishWorkflow, error) {
	if err := opts.validateRaw(); err != nil {
		return nil, err
	}
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return newPublishWorkflow(opts), nil
}

func newPublishWorkflow(opts Options) *PublishWorkflow {
	return &PublishWorkflow{
		channelName:          opts.ChannelName,
		homeURL:              opts.HomeURL,
		loginURL:             opts.LoginURL,
		shadowHost:           opts.ShadowHost,
		videoInput:           opts.VideoInput,
		coverInput:           opts.CoverInput,
		titleInput:           opts.TitleInput,
		descriptionArea:      opts.DescriptionArea,
		contentListPath:      opts.ContentListPath,
		shortLinkPath:        opts.ShortLinkPath,
		backfillPageSize:     opts.BackfillPageSize,
		platformPathContains: opts.PlatformPathContains,
		loginPathContains:    opts.LoginPathContains,
		createPathContains:   opts.CreatePathContains,
		listPathContains:     opts.ListPathContains,
		loginButtonSelector:  opts.LoginButtonSelector,
		loginButtonText:      opts.LoginButtonText,
		createButtonText:     opts.CreateButtonText,
		publishButtonText:    opts.PublishButtonText,
		coverEditButtonText:  opts.CoverEditButtonText,
		confirmButtonText:    opts.ConfirmButtonText,
		buttonSelector:       opts.ButtonSelector,
		textSelector:         opts.TextSelector,
		loginWait:            opts.LoginWait,
		uploadTimeout:        opts.UploadTimeout,
		uiTimeout:            opts.UITimeout,
		publishTimeout:       opts.PublishTimeout,
		backfillTimeout:      opts.BackfillTimeout,
		backfillStable:       opts.BackfillStable,
		coverWait:            opts.CoverWait,
		pollInterval:         opts.PollInterval,
	}
}

// Name returns the stable workflow name.
func (w *PublishWorkflow) Name() string { return "wechat.videos.publish" }

// Version returns the workflow version.
func (w *PublishWorkflow) Version() string { return "0.7.3" }

// Description explains what the workflow does.
func (w *PublishWorkflow) Description() string {
	return "发布视频到微信视频号助手"
}

// Maturity marks this workflow as experimental.
func (w *PublishWorkflow) Maturity() rpaflow.Maturity {
	return rpaflow.MaturityExperimental
}

// Risk declares the workflow risk and required capabilities.
func (w *PublishWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskHigh,
		Capabilities: []string{"web", "upload", "publish", "human"},
		Description:  "上传视频、封面并测试发布到视频号助手；发布可能产生公开内容",
	}
}

// InputSchema returns the JSON Schema for workflow input.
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

	session, err := env.Open(ctx, w.channelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.channelName, err))
	}
	defer func() { _ = session.Close() }()

	page := platform.NewPage(session)
	if pending, err := w.ensureLoggedIn(ctx, env, page); err != nil {
		return failed(err)
	} else if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}

	if err := w.openCreatePage(ctx, page); err != nil {
		return failed(err)
	}
	if verification, err := w.uploadVideo(ctx, page, input.Video); err != nil {
		return failed(err)
	} else if verification != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: verification}, nil
	}
	if input.Cover != "" {
		if err := w.uploadCover(ctx, page, input.Cover); err != nil {
			return failed(err)
		}
	}
	if err := w.fillMetadata(ctx, page, input.Title, buildDescription(input)); err != nil {
		return failed(err)
	}
	if verification, err := w.waitForPublishReady(ctx, page); err != nil {
		return failed(err)
	} else if verification != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: verification}, nil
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

	publishStartUnix := time.Now().Unix()
	if err := w.publish(ctx, page); err != nil {
		return failed(err)
	}
	backfill, confirmed := w.backfill(ctx, page, input.Title, publishStartUnix)
	data, err := json.Marshal(Output{
		Published:         true,
		FinalURL:          page.URL(ctx),
		Title:             input.Title,
		Topics:            topics,
		PlatformVideoID:   backfill.PlatformID,
		VideoURL:          backfill.URL,
		BackfillConfirmed: confirmed,
	})
	if err != nil {
		return rpaflow.Result{}, err
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *PublishWorkflow) backfill(ctx context.Context, page *platform.Page, title string, sinceUnix int64) (platform.Video, bool) {
	var found platform.Video
	ok := false
	candidateID := ""
	var candidateSince time.Time
	_ = w.waitFor(ctx, w.backfillTimeout, func() (bool, error) {
		items, err := platform.ListVideos(ctx, page, platform.ListOptions{ShadowHost: w.shadowHost})
		if err == nil {
			for _, item := range items {
				if strings.TrimSpace(item.Title) == strings.TrimSpace(title) {
					if shortURL, shortErr := w.fetchShortLink(ctx, page, item.PlatformID); shortErr == nil {
						item.URL = shortURL
					}
					found = item
					ok = true
					return true, nil
				}
			}
		}
		item, apiOK, apiErr := w.findPublishedViaAPI(ctx, page, title, sinceUnix)
		if apiErr == nil && apiOK {
			if item.PlatformID != candidateID {
				candidateID = item.PlatformID
				candidateSince = time.Now()
				return false, nil
			}
			if time.Since(candidateSince) >= w.backfillStable {
				if shortURL, shortErr := w.fetchShortLink(ctx, page, item.PlatformID); shortErr == nil {
					item.URL = shortURL
				}
				found = item
				ok = true
				return true, nil
			}
			return false, nil
		}
		candidateID = ""
		candidateSince = time.Time{}
		return false, nil
	})
	return found, ok
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}

func prepareInput(input *Input) ([]string, error) {
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return nil, errors.New("account_id is required")
	}
	if strings.TrimSpace(input.Title) == "" {
		return nil, errors.New("title is required")
	}
	video, err := filepath.Abs(input.Video)
	if err != nil || !regularFile(video) {
		return nil, errors.New("video file not found or not readable")
	}
	input.Video = video
	if strings.TrimSpace(input.Cover) != "" {
		cover, err := filepath.Abs(input.Cover)
		if err != nil || !regularFile(cover) {
			return nil, errors.New("cover file not found or not readable")
		}
		input.Cover = cover
	}
	topics := normalizeTopics(input.Topics)
	input.Topics = topics
	return topics, nil
}

func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func normalizeTopics(topics []string) []string {
	out := make([]string, 0, len(topics))
	seen := make(map[string]struct{}, len(topics))
	for _, topic := range topics {
		topic = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(topic), "#"))
		if topic == "" {
			continue
		}
		if _, exists := seen[topic]; exists {
			continue
		}
		seen[topic] = struct{}{}
		out = append(out, topic)
	}
	return out
}

func buildDescription(input Input) string {
	description := strings.TrimSpace(input.Description)
	if description == "" {
		description = strings.TrimSpace(input.Title)
	}
	topics := normalizeTopics(input.Topics)
	if len(topics) == 0 {
		return description
	}
	hashtags := make([]string, 0, len(topics))
	for _, topic := range topics {
		hashtags = append(hashtags, "#"+topic)
	}
	if description != "" {
		description += "\n"
	}
	return description + strings.Join(hashtags, " ")
}

func (w *PublishWorkflow) waitFor(
	ctx context.Context,
	timeout time.Duration,
	check func() (bool, error),
) error {
	deadline := time.Now().Add(timeout)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := check()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s", timeout)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(w.pollInterval):
		}
	}
}
