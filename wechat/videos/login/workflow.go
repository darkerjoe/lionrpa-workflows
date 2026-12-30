// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/login/workflow
// +----------------------------------------------------------------------
package login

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
	defaultChannelName = "web"
	defaultHomeURL     = "https://channels.weixin.qq.com/platform"
	defaultLoginURL    = "https://channels.weixin.qq.com/login.html"
)

// LoginWorkflow verifies the 视频号助手 login state. If a human handler is
// configured, it can complete QR login; without one it returns NeedsHuman.
type LoginWorkflow struct {
	channelName string

	homeURL  string
	loginURL string

	uiTimeout    time.Duration
	loginWait    time.Duration
	pollInterval time.Duration
}

// New returns the login-check workflow with production platform settings.
func New() *LoginWorkflow {
	return &LoginWorkflow{
		channelName:  defaultChannelName,
		homeURL:      defaultHomeURL,
		loginURL:     defaultLoginURL,
		uiTimeout:    30 * time.Second,
		loginWait:    2 * time.Minute,
		pollInterval: 500 * time.Millisecond,
	}
}

// Name returns the stable workflow name.
func (w *LoginWorkflow) Name() string { return "wechat.videos.login" }

// Version returns the workflow version.
func (w *LoginWorkflow) Version() string { return "0.1.0" }

// Description explains what the workflow does.
func (w *LoginWorkflow) Description() string {
	return "检查视频号助手登录态；登录失效时返回人工二维码请求"
}

// Maturity marks this workflow as experimental.
func (w *LoginWorkflow) Maturity() rpaflow.Maturity {
	return rpaflow.MaturityExperimental
}

// Risk declares the workflow risk and required capabilities.
func (w *LoginWorkflow) Risk() rpaflow.Risk {
	return rpaflow.Risk{
		Level:        rpaflow.RiskLow,
		Capabilities: []string{"web", "login", "human"},
		Description:  "只检查视频号助手登录态；不发布、不修改内容",
	}
}

// InputSchema returns the JSON Schema for workflow input.
func (w *LoginWorkflow) InputSchema() json.RawMessage { return inputSchema }

// Run implements the RPA workflow contract.
func (w *LoginWorkflow) Run(
	ctx context.Context,
	env rpaflow.Environment,
	raw json.RawMessage,
) (rpaflow.Result, error) {
	var input Input
	if err := json.Unmarshal(raw, &input); err != nil {
		return failed(errors.New("invalid input"))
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
		HomeURL:      w.homeURL,
		LoginURL:     w.loginURL,
		UITimeout:    w.uiTimeout,
		LoginWait:    w.loginWait,
		PollInterval: w.pollInterval,
		CheckLogin:   platform.VideoAssistantLoggedIn,
	})
	if err != nil {
		return failed(err)
	}
	if pending != nil {
		return rpaflow.Result{Status: rpaflow.StatusNeedsHuman, Human: pending}, nil
	}

	data, err := json.Marshal(Output{
		AccountID: input.AccountID,
		LoggedIn:  true,
		FinalURL:  page.URL(ctx),
		CheckedAt: time.Now().UTC(),
	})
	if err != nil {
		return failed(fmt.Errorf("encode output: %w", err))
	}
	return rpaflow.Result{Status: rpaflow.StatusSucceeded, Output: data}, nil
}

func failed(err error) (rpaflow.Result, error) {
	return rpaflow.Result{Status: rpaflow.StatusFailed}, err
}
