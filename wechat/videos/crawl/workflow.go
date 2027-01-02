// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/crawl/workflow
// +----------------------------------------------------------------------
package crawl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/channel"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const (
	defaultChannelName           = "web"
	defaultContentURL            = "https://channels.weixin.qq.com/platform/post/list"
	defaultContentListPath       = "/micro/content/cgi-bin/mmfinderassistant-bin/post/post_list"
	defaultCommentListPath       = "/micro/content/cgi-bin/mmfinderassistant-bin/comment/comment_list"
	defaultShortLinkPath         = "/micro/content/cgi-bin/mmfinderassistant-bin/post/get_object_short_link"
	defaultProfileURL            = "https://channels.weixin.qq.com/platform"
	defaultLoginURL              = "https://channels.weixin.qq.com/login.html"
	defaultProfileNameSelector   = ".finder-nickname"
	defaultProfileIDSelector     = ".finder-uniq-id"
	defaultProfileMetricSelector = ".finder-info-num"
	defaultProfileAvatarSelector = ".finder-info-container img.avatar"
	defaultProfileVideoLabel     = "视频"
	defaultProfileFollowersLabel = "关注者"
	defaultShadowHost            = "wujie-app"
	defaultItemSelector          = "[data-video-item]"
	defaultTitleSelector         = "[data-video-title]"
	defaultPlatformIDAttribute   = "data-video-id"
	defaultStatusAttribute       = "data-status"
	defaultPublishedAtAttribute  = "data-published-at"
	defaultLinkSelector          = "a"
	defaultImageSelector         = "img"
	defaultMetricSelector        = "[data-metric]"
	defaultMetricNameAttribute   = "data-metric"
	defaultMetricValueAttribute  = "data-value"
	defaultPlatformPathContains  = "/platform"
	defaultLoginPathContains     = "/login"
	defaultMaxItems              = 20
	maxAllowedItems              = 100
	defaultPostPageSize          = 20
	defaultMaxPages              = 100
)

// Options configures the 视频号 crawl workflow. Zero values use safe defaults.
type Options struct {
	ChannelName           string
	ContentURL            string
	ContentListPath       string
	CommentListPath       string
	ShortLinkPath         string
	ProfileURL            string
	LoginURL              string
	ShadowHost            string
	ProfileNameSelector   string
	ProfileIDSelector     string
	ProfileAvatarSelector string
	ProfileMetricSelector string
	ProfileVideoLabel     string
	ProfileFollowersLabel string
	ItemSelector          string
	TitleSelector         string
	PlatformIDAttribute   string
	StatusAttribute       string
	PublishedAtAttribute  string
	LinkSelector          string
	ImageSelector         string
	MetricSelector        string
	MetricNameAttribute   string
	MetricValueAttribute  string
	PlatformPathContains  string
	LoginPathContains     string
	UITimeout             time.Duration
	LoginWait             time.Duration
	PollInterval          time.Duration
	DefaultMaxItems       int
	MaxAllowedItems       int
	PostPageSize          int
	MaxPages              int
}

// DefaultOptions returns the built-in production defaults. Application
// startup should load a config file and override them as needed.
func DefaultOptions() Options {
	return Options{
		ChannelName:           defaultChannelName,
		ContentURL:            defaultContentURL,
		ContentListPath:       defaultContentListPath,
		CommentListPath:       defaultCommentListPath,
		ShortLinkPath:         defaultShortLinkPath,
		ProfileURL:            defaultProfileURL,
		LoginURL:              defaultLoginURL,
		ShadowHost:            defaultShadowHost,
		ProfileNameSelector:   defaultProfileNameSelector,
		ProfileIDSelector:     defaultProfileIDSelector,
		ProfileAvatarSelector: defaultProfileAvatarSelector,
		ProfileMetricSelector: defaultProfileMetricSelector,
		ProfileVideoLabel:     defaultProfileVideoLabel,
		ProfileFollowersLabel: defaultProfileFollowersLabel,
		ItemSelector:          defaultItemSelector,
		TitleSelector:         defaultTitleSelector,
		PlatformIDAttribute:   defaultPlatformIDAttribute,
		StatusAttribute:       defaultStatusAttribute,
		PublishedAtAttribute:  defaultPublishedAtAttribute,
		LinkSelector:          defaultLinkSelector,
		ImageSelector:         defaultImageSelector,
		MetricSelector:        defaultMetricSelector,
		MetricNameAttribute:   defaultMetricNameAttribute,
		MetricValueAttribute:  defaultMetricValueAttribute,
		PlatformPathContains:  defaultPlatformPathContains,
		LoginPathContains:     defaultLoginPathContains,
		UITimeout:             30 * time.Second,
		LoginWait:             2 * time.Minute,
		PollInterval:          500 * time.Millisecond,
		DefaultMaxItems:       defaultMaxItems,
		MaxAllowedItems:       maxAllowedItems,
		PostPageSize:          defaultPostPageSize,
		MaxPages:              defaultMaxPages,
	}
}

func (o Options) withDefaults() Options {
	defaults := DefaultOptions()
	if o.ChannelName == "" {
		o.ChannelName = defaults.ChannelName
	}
	if o.ContentURL == "" {
		o.ContentURL = defaults.ContentURL
	}
	if o.ContentListPath == "" {
		o.ContentListPath = defaults.ContentListPath
	}
	if o.CommentListPath == "" {
		o.CommentListPath = defaults.CommentListPath
	}
	if o.ShortLinkPath == "" {
		o.ShortLinkPath = defaults.ShortLinkPath
	}
	if o.ProfileURL == "" {
		o.ProfileURL = defaults.ProfileURL
	}
	if o.ProfileNameSelector == "" {
		o.ProfileNameSelector = defaults.ProfileNameSelector
	}
	if o.ProfileIDSelector == "" {
		o.ProfileIDSelector = defaults.ProfileIDSelector
	}
	if o.ProfileAvatarSelector == "" {
		o.ProfileAvatarSelector = defaults.ProfileAvatarSelector
	}
	if o.ProfileMetricSelector == "" {
		o.ProfileMetricSelector = defaults.ProfileMetricSelector
	}
	if o.ProfileVideoLabel == "" {
		o.ProfileVideoLabel = defaults.ProfileVideoLabel
	}
	if o.ProfileFollowersLabel == "" {
		o.ProfileFollowersLabel = defaults.ProfileFollowersLabel
	}
	if o.LoginURL == "" {
		o.LoginURL = defaults.LoginURL
	}
	if o.ShadowHost == "" {
		o.ShadowHost = defaults.ShadowHost
	}
	if o.ItemSelector == "" {
		o.ItemSelector = defaults.ItemSelector
	}
	if o.TitleSelector == "" {
		o.TitleSelector = defaults.TitleSelector
	}
	if o.PlatformIDAttribute == "" {
		o.PlatformIDAttribute = defaults.PlatformIDAttribute
	}
	if o.StatusAttribute == "" {
		o.StatusAttribute = defaults.StatusAttribute
	}
	if o.PublishedAtAttribute == "" {
		o.PublishedAtAttribute = defaults.PublishedAtAttribute
	}
	if o.LinkSelector == "" {
		o.LinkSelector = defaults.LinkSelector
	}
	if o.ImageSelector == "" {
		o.ImageSelector = defaults.ImageSelector
	}
	if o.MetricSelector == "" {
		o.MetricSelector = defaults.MetricSelector
	}
	if o.MetricNameAttribute == "" {
		o.MetricNameAttribute = defaults.MetricNameAttribute
	}
	if o.MetricValueAttribute == "" {
		o.MetricValueAttribute = defaults.MetricValueAttribute
	}
	if o.PlatformPathContains == "" {
		o.PlatformPathContains = defaults.PlatformPathContains
	}
	if o.LoginPathContains == "" {
		o.LoginPathContains = defaults.LoginPathContains
	}
	if o.UITimeout <= 0 {
		o.UITimeout = defaults.UITimeout
	}
	if o.LoginWait <= 0 {
		o.LoginWait = defaults.LoginWait
	}
	if o.PollInterval <= 0 {
		o.PollInterval = defaults.PollInterval
	}
	if o.DefaultMaxItems == 0 {
		o.DefaultMaxItems = defaults.DefaultMaxItems
	}
	if o.MaxAllowedItems == 0 {
		o.MaxAllowedItems = defaults.MaxAllowedItems
	}
	if o.PostPageSize == 0 {
		o.PostPageSize = defaults.PostPageSize
	}
	if o.MaxPages == 0 {
		o.MaxPages = defaults.MaxPages
	}
	return o
}

func (o Options) validateRaw() error {
	if o.UITimeout < 0 || o.LoginWait < 0 || o.PollInterval < 0 || o.DefaultMaxItems < 0 || o.MaxAllowedItems < 0 {
		return errors.New("crawl: timeout and max_items options must not be negative")
	}
	return nil
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.ContentURL == "" || o.ContentListPath == "" || o.CommentListPath == "" || o.ShortLinkPath == "" || o.ProfileURL == "" || o.LoginURL == "" || o.ShadowHost == "" ||
		o.ProfileNameSelector == "" || o.ProfileIDSelector == "" || o.ProfileAvatarSelector == "" || o.ProfileMetricSelector == "" ||
		o.ProfileVideoLabel == "" || o.ProfileFollowersLabel == "" ||
		o.ItemSelector == "" || o.TitleSelector == "" || o.PlatformIDAttribute == "" ||
		o.StatusAttribute == "" || o.PublishedAtAttribute == "" || o.LinkSelector == "" ||
		o.ImageSelector == "" || o.MetricSelector == "" || o.MetricNameAttribute == "" ||
		o.MetricValueAttribute == "" || o.PlatformPathContains == "" || o.LoginPathContains == "" {
		return errors.New("crawl: channel/url/selector options must not be empty")
	}
	if o.UITimeout <= 0 || o.LoginWait <= 0 || o.PollInterval <= 0 {
		return errors.New("crawl: timeout options must be positive")
	}
	if o.PostPageSize < 1 || o.MaxPages < 1 {
		return errors.New("crawl: post page size and max pages must be positive")
	}
	if o.DefaultMaxItems <= 0 || o.MaxAllowedItems <= 0 || o.DefaultMaxItems > o.MaxAllowedItems {
		return errors.New("crawl: max_items options are invalid")
	}
	return nil
}

// CrawlWorkflow reads the authenticated 视频号助手 published-video list.
// It is intentionally read-only and limited by max_items.
type CrawlWorkflow struct {
	channelName string

	contentURL            string
	contentListPath       string
	commentListPath       string
	shortLinkPath         string
	profileURL            string
	loginURL              string
	shadowHost            string
	profileNameSelector   string
	profileIDSelector     string
	profileAvatarSelector string
	profileMetricSelector string
	profileVideoLabel     string
	profileFollowersLabel string

	itemSelector         string
	titleSelector        string
	platformIDAttribute  string
	statusAttribute      string
	publishedAtAttribute string
	linkSelector         string
	imageSelector        string
	metricSelector       string
	metricNameAttribute  string
	metricValueAttribute string
	platformPathContains string
	loginPathContains    string

	defaultMaxItems int
	maxAllowedItems int
	postPageSize    int
	maxPages        int

	uiTimeout    time.Duration
	loginWait    time.Duration
	pollInterval time.Duration
}

// New returns the first read-only crawl workflow with production defaults.
func New() *CrawlWorkflow {
	return newCrawlWorkflow(DefaultOptions())
}

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*CrawlWorkflow, error) {
	if err := opts.validateRaw(); err != nil {
		return nil, err
	}
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return newCrawlWorkflow(opts), nil
}

func newCrawlWorkflow(opts Options) *CrawlWorkflow {
	return &CrawlWorkflow{
		channelName:           opts.ChannelName,
		contentURL:            opts.ContentURL,
		contentListPath:       opts.ContentListPath,
		commentListPath:       opts.CommentListPath,
		shortLinkPath:         opts.ShortLinkPath,
		profileURL:            opts.ProfileURL,
		loginURL:              opts.LoginURL,
		shadowHost:            opts.ShadowHost,
		profileNameSelector:   opts.ProfileNameSelector,
		profileIDSelector:     opts.ProfileIDSelector,
		profileAvatarSelector: opts.ProfileAvatarSelector,
		profileMetricSelector: opts.ProfileMetricSelector,
		profileVideoLabel:     opts.ProfileVideoLabel,
		profileFollowersLabel: opts.ProfileFollowersLabel,
		itemSelector:          opts.ItemSelector,
		titleSelector:         opts.TitleSelector,
		platformIDAttribute:   opts.PlatformIDAttribute,
		statusAttribute:       opts.StatusAttribute,
		publishedAtAttribute:  opts.PublishedAtAttribute,
		linkSelector:          opts.LinkSelector,
		imageSelector:         opts.ImageSelector,
		metricSelector:        opts.MetricSelector,
		metricNameAttribute:   opts.MetricNameAttribute,
		metricValueAttribute:  opts.MetricValueAttribute,
		platformPathContains:  opts.PlatformPathContains,
		loginPathContains:     opts.LoginPathContains,
		defaultMaxItems:       opts.DefaultMaxItems,
		maxAllowedItems:       opts.MaxAllowedItems,
		postPageSize:          opts.PostPageSize,
		maxPages:              opts.MaxPages,
		uiTimeout:             opts.UITimeout,
		loginWait:             opts.LoginWait,
		pollInterval:          opts.PollInterval,
	}
}

// Name returns the stable workflow name.
func (w *CrawlWorkflow) Name() string { return "wechat.videos.crawl" }

// Version returns the workflow version.
func (w *CrawlWorkflow) Version() string { return "0.9.0" }

// Description explains what the workflow does.
func (w *CrawlWorkflow) Description() string {
	return "读取已登录视频号助手的创作者资料和已发表视频列表（只读、有限条数）"
}

// Maturity marks this workflow as experimental.
func (w *CrawlWorkflow) Maturity() rpaflow.Maturity {
	return rpaflow.MaturityExperimental
}

// Risk declares the workflow risk and required capabilities.
func (w *CrawlWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "crawl", "human"},
		Description:  "只读抓取已登录视频号助手的已发表视频列表；不修改账号内容",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *CrawlWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the RPA workflow contract.
func (w *CrawlWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
	}
	maxItems := input.MaxItems
	if maxItems == 0 {
		maxItems = w.defaultMaxItems
	}
	if maxItems < 0 || maxItems > w.maxAllowedItems {
		return failed(fmt.Errorf("max_items must be between 1 and %d", w.maxAllowedItems))
	}
	input.AccountID = strings.TrimSpace(input.AccountID)
	if input.AccountID == "" {
		return failed(errors.New("account_id is required"))
	}

	session, err := env.Open(ctx, w.channelName, channel.OpenOptions{AccountID: input.AccountID})
	if err != nil {
		return failed(fmt.Errorf("open %s channel: %w", w.channelName, err))
	}
	defer func() { _ = session.Close() }()

	page := platform.NewPage(session)
	pending, err := platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      w.contentURL,
		LoginURL:     w.loginURL,
		UITimeout:    w.uiTimeout,
		LoginWait:    w.loginWait,
		PollInterval: w.pollInterval,
		CheckLogin:   w.isContentReady,
	})
	if err != nil {
		return failed(err)
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}

	profile, err := w.readProfile(ctx, page)
	if err != nil {
		return failed(fmt.Errorf("read video profile: %w", err))
	}
	if err := page.Navigate(ctx, w.contentURL); err != nil {
		return failed(fmt.Errorf("open content list: %w", err))
	}
	items, visibleCount, totalCount, err := w.listPublished(ctx, page, maxItems)
	if err != nil {
		return failed(err)
	}
	if len(items) > maxItems {
		items = items[:maxItems]
	}
	truncated := totalCount > len(items)
	output := Output{
		SourceURL:    w.contentURL,
		CapturedAt:   time.Now().UTC(),
		Profile:      profile,
		VisibleCount: visibleCount,
		TotalCount:   totalCount,
		Truncated:    truncated,
		MatchTitle:   strings.TrimSpace(input.MatchTitle),
	}
	if output.MatchTitle != "" {
		for _, item := range items {
			if strings.TrimSpace(item.Title) == output.MatchTitle ||
				strings.TrimSpace(item.ShortTitle) == output.MatchTitle ||
				strings.TrimSpace(item.Description) == output.MatchTitle {
				output.Matched = append(output.Matched, item)
			}
		}
	}
	output.Items = items

	data, err := json.Marshal(output)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *CrawlWorkflow) readProfile(ctx context.Context, page *platform.Page) (*Profile, error) {
	if err := page.Navigate(ctx, w.profileURL); err != nil {
		return nil, fmt.Errorf("open profile: %w", err)
	}
	script := fmt.Sprintf(`(() => {
		const nameEl = document.querySelector(%q);
		if (!nameEl) return null;
		const idEl = document.querySelector(%q);
		const avatarEl = document.querySelector(%q);
		const parseCount = (text) => {
			const match = String(text || '').replace(/,/g, '').trim().match(/^(\d+(?:\.\d+)?)(万|亿)?\+?$/);
			if (!match) return null;
			const value = Number(match[1]) * (match[2] === '亿' ? 100000000 : (match[2] === '万' ? 10000 : 1));
			return Math.round(value);
		};
		const metrics = [...document.querySelectorAll(%q)].map((el) => ({
			label: (el.previousElementSibling && el.previousElementSibling.textContent || '').trim(),
			value: (el.textContent || '').trim()
		}));
		const findCount = (label) => {
			const item = metrics.find((metric) => metric.label === label);
			return item ? parseCount(item.value) : null;
		};
		return {
			name: (nameEl.textContent || '').trim(),
			finder_id: idEl ? (idEl.textContent || '').trim() : '',
			avatar_url: avatarEl ? (avatarEl.currentSrc || avatarEl.src || '').trim() : '',
			video_count: findCount(%q),
			followers: findCount(%q)
		};
	})()`, w.profileNameSelector, w.profileIDSelector, w.profileAvatarSelector, w.profileMetricSelector, w.profileVideoLabel, w.profileFollowersLabel)
	deadline := time.Now().Add(w.uiTimeout)
	for {
		raw, err := page.Eval(ctx, script)
		if err == nil && raw != nil {
			encoded, encodeErr := json.Marshal(raw)
			if encodeErr != nil {
				return nil, encodeErr
			}
			var profile Profile
			if decodeErr := json.Unmarshal(encoded, &profile); decodeErr != nil {
				return nil, decodeErr
			}
			if profile.Name != "" {
				return &profile, nil
			}
		}
		if time.Now().After(deadline) {
			return nil, errors.New("video profile was not found")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(w.pollInterval):
		}
	}
}

func (w *CrawlWorkflow) isContentReady(ctx context.Context, page *platform.Page) bool {
	current := page.URL(ctx)
	if !strings.Contains(current, w.platformPathContains) || strings.Contains(current, w.loginPathContains) {
		return false
	}
	raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
		const host = document.querySelector(%q);
		return !!(host && host.shadowRoot);
	})()`, w.shadowHost))
	if err != nil {
		return false
	}
	ready, ok := raw.(bool)
	return ok && ready
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
