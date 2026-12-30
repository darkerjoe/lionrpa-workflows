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
	defaultChannelName   = "web"
	defaultContentURL    = "https://channels.weixin.qq.com/platform/post/list"
	defaultLoginURL      = "https://channels.weixin.qq.com/login.html"
	defaultShadowHost    = "wujie-app"
	defaultItemSelector  = "[data-video-item]"
	defaultTitleSelector = "[data-video-title]"
	defaultMaxItems      = 20
	maxAllowedItems      = 100
)

// CrawlWorkflow reads the authenticated 视频号助手 published-video list.
// It is intentionally read-only and limited by max_items.
type CrawlWorkflow struct {
	channelName string

	contentURL string
	loginURL   string
	shadowHost string

	itemSelector  string
	titleSelector string

	uiTimeout    time.Duration
	loginWait    time.Duration
	pollInterval time.Duration
}

// New returns the first read-only crawl workflow with production defaults.
func New() *CrawlWorkflow {
	return &CrawlWorkflow{
		channelName:   defaultChannelName,
		contentURL:    defaultContentURL,
		loginURL:      defaultLoginURL,
		shadowHost:    defaultShadowHost,
		itemSelector:  defaultItemSelector,
		titleSelector: defaultTitleSelector,
		uiTimeout:     30 * time.Second,
		loginWait:     2 * time.Minute,
		pollInterval:  500 * time.Millisecond,
	}
}

// Name returns the stable workflow name.
func (w *CrawlWorkflow) Name() string { return "wechat.videos.crawl" }

// Version returns the workflow version.
func (w *CrawlWorkflow) Version() string { return "0.2.0" }

// Description explains what the workflow does.
func (w *CrawlWorkflow) Description() string {
	return "读取已登录视频号助手的已发表视频列表（只读、有限条数）"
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
		maxItems = defaultMaxItems
	}
	if maxItems < 0 || maxItems > maxAllowedItems {
		return failed(fmt.Errorf("max_items must be between 1 and %d", maxAllowedItems))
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

	if err := page.Navigate(ctx, w.contentURL); err != nil {
		return failed(fmt.Errorf("open content list: %w", err))
	}
	internalItems, err := platform.ListVideos(ctx, page, platform.ListOptions{
		ShadowHost:    w.shadowHost,
		ItemSelector:  w.itemSelector,
		TitleSelector: w.titleSelector,
	})
	if err != nil {
		return failed(err)
	}
	items := make([]Video, 0, len(internalItems))
	for _, item := range internalItems {
		items = append(items, Video{
			PlatformID:  item.PlatformID,
			Title:       item.Title,
			Status:      item.Status,
			PublishedAt: item.PublishedAt,
			URL:         item.URL,
			CoverURL:    item.CoverURL,
			Metrics:     item.Metrics,
		})
	}

	visibleCount := len(items)
	truncated := visibleCount > maxItems
	output := Output{
		SourceURL:    page.URL(ctx),
		CapturedAt:   time.Now().UTC(),
		VisibleCount: visibleCount,
		Truncated:    truncated,
		MatchTitle:   strings.TrimSpace(input.MatchTitle),
	}
	if output.MatchTitle != "" {
		for _, item := range items {
			if strings.TrimSpace(item.Title) == output.MatchTitle {
				output.Matched = append(output.Matched, item)
			}
		}
	}
	if truncated {
		items = items[:maxItems]
	}
	output.Items = items

	data, err := json.Marshal(output)
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func (w *CrawlWorkflow) isContentReady(ctx context.Context, page *platform.Page) bool {
	current := page.URL(ctx)
	if !strings.Contains(current, "/platform") || strings.Contains(current, "/login") {
		return false
	}
	raw, err := page.Eval(ctx, `(() => {
		const host = document.querySelector('wujie-app');
		return !!(host && host.shadowRoot);
	})()`)
	if err != nil {
		return false
	}
	ready, ok := raw.(bool)
	return ok && ready
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
