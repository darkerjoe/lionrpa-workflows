// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/creators/crawl/workflow
package crawl

import (
	"context"
	"encoding/json"

	videoscrawl "github.com/darkerjoe/lionrpa-workflows/wechat/videos/crawl"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

// Workflow exposes the creator-facing WeChat Channels crawl under an explicit
// creator workflow name. The browser implementation and input/result shape are
// shared with wechat.videos.crawl so both workflows remain consistent.
type Workflow struct {
	inner *videoscrawl.CrawlWorkflow
}

// New wraps an existing videos crawl workflow. A nil inner workflow uses the
// built-in video crawl defaults.
func New(inner *videoscrawl.CrawlWorkflow) *Workflow {
	if inner == nil {
		inner = videoscrawl.New()
	}
	return &Workflow{inner: inner}
}

// Name returns the creator crawl workflow identifier.
func (w *Workflow) Name() string { return "wechat.creators.crawl" }

// Version returns the workflow version.
func (w *Workflow) Version() string { return "0.1.0" }

// Description explains what the workflow does.
func (w *Workflow) Description() string {
	return "读取已登录视频号助手的创作者资料和已发表视频（只读、有限条数）"
}

// Maturity marks this workflow as experimental.
func (w *Workflow) Maturity() rpaflow.Maturity { return rpaflow.MaturityExperimental }

// Risk declares the workflow risk and required capabilities.
func (w *Workflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskMedium,
		Capabilities: []string{"web", "crawl", "human"},
		Description:  "只读读取已登录视频号助手的创作者资料和已发表视频；不修改账号内容",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *Workflow) InputSchema() json.RawMessage { return w.inner.InputSchema() }

// Run delegates to the shared browser crawl implementation.
func (w *Workflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	return w.inner.Run(ctx, env, raw)
}
