// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: xiaohongshu/internal/platform/login
// +----------------------------------------------------------------------
package platform

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const loginPrompt = "请在小红书创作服务平台完成短信登录后确认；无头模式无法输入验证码，请使用可见 Chrome 窗口。"

// LoginRequestData is stored in human.Request.Data.
type LoginRequestData struct {
	URL         string `json:"url"`
	ImageBase64 string `json:"image_base64,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
}

// LoginOptions configures EnsureLoggedIn.
type LoginOptions struct {
	HomeURL      string
	LoginURL     string
	UITimeout    time.Duration
	LoginWait    time.Duration
	PollInterval time.Duration
	CheckLogin   func(context.Context, *Page) bool
}

// EnsureLoggedIn checks HomeURL and requests human SMS login when required.
func EnsureLoggedIn(
	ctx context.Context,
	env rpaflow.Environment,
	page *Page,
	opts LoginOptions,
) (*human.Request, error) {
	if opts.CheckLogin == nil {
		return nil, errors.New("platform: CheckLogin is required")
	}
	if err := page.Navigate(ctx, opts.HomeURL); err != nil {
		return nil, err
	}
	if opts.CheckLogin(ctx, page) {
		return nil, nil
	}
	if err := waitFor(ctx, opts.UITimeout, opts.PollInterval, func() (bool, error) {
		return opts.CheckLogin(ctx, page), nil
	}); err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if opts.CheckLogin(ctx, page) {
		return nil, nil
	}

	if err := page.Navigate(ctx, opts.LoginURL); err != nil {
		return nil, err
	}
	request, err := loginRequest(ctx, page)
	if err != nil {
		return nil, err
	}
	handler := env.Human()
	if handler == nil {
		return request, nil
	}
	if _, err := handler.Request(ctx, *request); err != nil {
		if errors.Is(err, human.ErrUnavailable) {
			return request, nil
		}
		return nil, err
	}
	err = waitFor(ctx, opts.LoginWait, opts.PollInterval, func() (bool, error) {
		return opts.CheckLogin(ctx, page), nil
	})
	if err == nil {
		return nil, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	screenshot, _ := page.Screenshot(ctx)
	data := LoginRequestData{URL: page.URL(ctx)}
	if len(screenshot) > 0 {
		data.ImageBase64 = base64.StdEncoding.EncodeToString(screenshot)
		data.MediaType = "image/png"
	}
	raw, _ := json.Marshal(data)
	return &human.Request{Kind: human.KindOther, Prompt: loginPrompt, Data: raw}, nil
}

func loginRequest(ctx context.Context, page *Page) (*human.Request, error) {
	screenshot, _ := page.Screenshot(ctx)
	data := LoginRequestData{URL: page.URL(ctx)}
	if len(screenshot) > 0 {
		data.ImageBase64 = base64.StdEncoding.EncodeToString(screenshot)
		data.MediaType = "image/png"
	}
	raw, _ := json.Marshal(data)
	return &human.Request{Kind: human.KindOther, Prompt: loginPrompt, Data: raw}, nil
}

func waitFor(
	ctx context.Context,
	timeout time.Duration,
	pollInterval time.Duration,
	check func() (bool, error),
) error {
	if pollInterval <= 0 {
		pollInterval = 500 * time.Millisecond
	}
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
			return errors.New("platform: timed out")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

// LoginPath checks that the current page is not a login URL and has a name box.
func LoginPath() func(context.Context, *Page) bool {
	return func(ctx context.Context, page *Page) bool {
		current := page.URL(ctx)
		if strings.Contains(current, "/login") {
			return false
		}
		raw, err := page.Eval(ctx, `!!document.querySelector('.name-box, .account-name')`)
		if err != nil {
			return false
		}
		value, ok := raw.(bool)
		return ok && value
	}
}
