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
	defaultChannelName          = "web"
	defaultHomeURL              = "https://channels.weixin.qq.com/platform"
	defaultLoginURL             = "https://channels.weixin.qq.com/login.html"
	defaultShadowHost           = "wujie-app"
	defaultPlatformPathContains = "/platform"
	defaultLoginPathContains    = "/login"
	defaultLoginButtonSelector  = "button"
	defaultLoginButtonText      = "发表视频"
)

// Options configures the 视频号 login workflow. Zero values use safe defaults.
type Options struct {
	ChannelName          string
	HomeURL              string
	LoginURL             string
	ShadowHost           string
	LoginButtonSelector  string
	LoginButtonText      string
	PlatformPathContains string
	LoginPathContains    string
	UITimeout            time.Duration
	LoginWait            time.Duration
	PollInterval         time.Duration
}

// DefaultOptions returns the built-in production defaults. Application
// startup should load a config file and override them as needed.
func DefaultOptions() Options {
	return Options{
		ChannelName:          defaultChannelName,
		HomeURL:              defaultHomeURL,
		LoginURL:             defaultLoginURL,
		ShadowHost:           defaultShadowHost,
		LoginButtonSelector:  defaultLoginButtonSelector,
		LoginButtonText:      defaultLoginButtonText,
		PlatformPathContains: defaultPlatformPathContains,
		LoginPathContains:    defaultLoginPathContains,
		UITimeout:            30 * time.Second,
		LoginWait:            2 * time.Minute,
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
	if o.LoginButtonSelector == "" {
		o.LoginButtonSelector = defaults.LoginButtonSelector
	}
	if o.LoginButtonText == "" {
		o.LoginButtonText = defaults.LoginButtonText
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
	return o
}

func (o Options) validateRaw() error {
	if o.UITimeout < 0 || o.LoginWait < 0 || o.PollInterval < 0 {
		return errors.New("login: timeout options must not be negative")
	}
	return nil
}

func (o Options) validate() error {
	if o.ChannelName == "" || o.HomeURL == "" || o.LoginURL == "" || o.ShadowHost == "" ||
		o.LoginButtonSelector == "" || o.LoginButtonText == "" ||
		o.PlatformPathContains == "" || o.LoginPathContains == "" {
		return errors.New("login: channel/url/selector/label options must not be empty")
	}
	if o.UITimeout <= 0 || o.LoginWait <= 0 || o.PollInterval <= 0 {
		return errors.New("login: timeout options must be positive")
	}
	return nil
}

// LoginWorkflow verifies the 视频号助手 login state. If a human handler is
// configured, it can complete QR login; without one it returns NeedsHuman.
type LoginWorkflow struct {
	channelName string

	homeURL  string
	loginURL string

	shadowHost           string
	loginButtonSelector  string
	loginButtonText      string
	platformPathContains string
	loginPathContains    string

	uiTimeout    time.Duration
	loginWait    time.Duration
	pollInterval time.Duration
}

// New returns the login-check workflow with production platform settings.
func New() *LoginWorkflow {
	return newLoginWorkflow(DefaultOptions())
}

// NewWithOptions validates and builds the workflow from explicit configuration.
func NewWithOptions(opts Options) (*LoginWorkflow, error) {
	if err := opts.validateRaw(); err != nil {
		return nil, err
	}
	opts = opts.withDefaults()
	if err := opts.validate(); err != nil {
		return nil, err
	}
	return newLoginWorkflow(opts), nil
}

func newLoginWorkflow(opts Options) *LoginWorkflow {
	return &LoginWorkflow{
		channelName:          opts.ChannelName,
		homeURL:              opts.HomeURL,
		loginURL:             opts.LoginURL,
		shadowHost:           opts.ShadowHost,
		loginButtonSelector:  opts.LoginButtonSelector,
		loginButtonText:      opts.LoginButtonText,
		platformPathContains: opts.PlatformPathContains,
		loginPathContains:    opts.LoginPathContains,
		uiTimeout:            opts.UITimeout,
		loginWait:            opts.LoginWait,
		pollInterval:         opts.PollInterval,
	}
}

// Name returns the stable workflow name.
func (w *LoginWorkflow) Name() string { return "wechat.videos.login" }

// Version returns the workflow version.
func (w *LoginWorkflow) Version() string { return "0.3.0" }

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
	if targetName := strings.TrimSpace(input.VideoAccountName); targetName != "" {
		if err := page.Navigate(ctx, w.loginURL); err != nil {
			return failed(fmt.Errorf("open video account chooser: %w", err))
		}
		selection, selectErr := platform.SelectVideoAccount(ctx, page, targetName, w.uiTimeout, w.pollInterval)
		if selectErr != nil {
			return failed(fmt.Errorf("select video account %q: %w", targetName, selectErr))
		}
		if selection.Chooser && !selection.Selected {
			return failed(fmt.Errorf("video account %q was not found on the login page", targetName))
		}
	}
	pending, err := platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:           w.homeURL,
		LoginURL:          w.loginURL,
		LoginPathContains: w.loginPathContains,
		UITimeout:         w.uiTimeout,
		LoginWait:         w.loginWait,
		PollInterval:      w.pollInterval,
		CheckLogin: platform.VideoAssistantLoginCheck(platform.LoginMarkerOptions{
			ShadowHost:           w.shadowHost,
			ButtonSelector:       w.loginButtonSelector,
			ButtonText:           w.loginButtonText,
			PlatformPathContains: w.platformPathContains,
			LoginPathContains:    w.loginPathContains,
		}),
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
