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
	defaultHomeURL         = "https://channels.weixin.qq.com/platform"
	defaultLoginURL        = "https://channels.weixin.qq.com/login.html"
	defaultShadowHost      = "wujie-app"
	defaultVideoInput      = `input[type=file][accept*="video"]`
	defaultCoverInput      = `input[type=file][accept*="image"]`
	defaultTitleInput      = `input[placeholder="填写短标题有机会获得更多流量"]`
	defaultDescriptionArea = ".input-editor"
)

// PublishWorkflow publishes a local video to 视频号助手.
type PublishWorkflow struct {
	channelName string

	homeURL  string
	loginURL string

	shadowHost      string
	videoInput      string
	coverInput      string
	titleInput      string
	descriptionArea string

	loginWait       time.Duration
	uploadTimeout   time.Duration
	uiTimeout       time.Duration
	publishTimeout  time.Duration
	backfillTimeout time.Duration
	coverWait       time.Duration
	pollInterval    time.Duration
}

// New returns the 视频号 publish workflow with production platform settings.
func New() *PublishWorkflow {
	return &PublishWorkflow{
		channelName:     "web",
		homeURL:         defaultHomeURL,
		loginURL:        defaultLoginURL,
		shadowHost:      defaultShadowHost,
		videoInput:      defaultVideoInput,
		coverInput:      defaultCoverInput,
		titleInput:      defaultTitleInput,
		descriptionArea: defaultDescriptionArea,
		loginWait:       2 * time.Minute,
		uploadTimeout:   3 * time.Minute,
		uiTimeout:       30 * time.Second,
		publishTimeout:  30 * time.Second,
		backfillTimeout: 10 * time.Second,
		coverWait:       8 * time.Second,
		pollInterval:    500 * time.Millisecond,
	}
}

// Name returns the stable workflow name.
func (w *PublishWorkflow) Name() string { return "wechat.videos.publish" }

// Version returns the workflow version.
func (w *PublishWorkflow) Version() string { return "0.3.0" }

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
	if err := w.uploadVideo(ctx, page, input.Video); err != nil {
		return failed(err)
	}
	if input.Cover != "" {
		if err := w.uploadCover(ctx, page, input.Cover); err != nil {
			return failed(err)
		}
	}
	if err := w.fillMetadata(ctx, page, input.Title, buildDescription(input)); err != nil {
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

	if err := w.publish(ctx, page); err != nil {
		return failed(err)
	}
	backfill, confirmed := w.backfill(ctx, page, input.Title)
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

func (w *PublishWorkflow) backfill(ctx context.Context, page *platform.Page, title string) (platform.Video, bool) {
	var found platform.Video
	ok := false
	_ = w.waitFor(ctx, w.backfillTimeout, func() (bool, error) {
		items, err := platform.ListVideos(ctx, page, platform.ListOptions{ShadowHost: w.shadowHost})
		if err != nil {
			return false, nil
		}
		for _, item := range items {
			if strings.TrimSpace(item.Title) == strings.TrimSpace(title) {
				found = item
				ok = true
				return true, nil
			}
		}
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
