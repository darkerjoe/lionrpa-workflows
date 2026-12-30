// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/internal/platform/login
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

const loginPrompt = "请在可见的 Chrome 窗口中使用微信扫描二维码，完成登录后确认；如果使用 Headless 模式，请扫描提示中的登录页截图。"

// LoginRequestData is stored in human.Request.Data for QR login.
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

// EnsureLoggedIn checks login on HomeURL and requests human QR login when needed.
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
		if opts.CheckLogin(ctx, page) {
			return true, nil
		}
		return strings.Contains(page.URL(ctx), "/login"), nil
	}); err != nil && ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if opts.CheckLogin(ctx, page) {
		return nil, nil
	}

	if err := page.Navigate(ctx, opts.LoginURL); err != nil {
		return nil, err
	}
	screenshot, _ := page.Screenshot(ctx)
	request := newLoginRequest(page.URL(ctx), screenshot)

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

	err := waitFor(ctx, opts.LoginWait, opts.PollInterval, func() (bool, error) {
		return opts.CheckLogin(ctx, page), nil
	})
	if err == nil {
		return nil, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if screenshot, shotErr := page.Screenshot(ctx); shotErr == nil {
		return newLoginRequest(page.URL(ctx), screenshot), nil
	}
	return newLoginRequest(page.URL(ctx), nil), nil
}

// VideoAssistantLoggedIn checks the 视频号助手 logged-in marker.
func VideoAssistantLoggedIn(ctx context.Context, page *Page) bool {
	current := page.URL(ctx)
	if !strings.Contains(current, "/platform") || strings.Contains(current, "/login") {
		return false
	}
	raw, err := page.Eval(ctx, `(() => {
		const host = document.querySelector('wujie-app');
		if (!host || !host.shadowRoot) return false;
		const button = [...host.shadowRoot.querySelectorAll('button')]
			.find((el) => (el.innerText || '').includes('发表视频'));
		return !!button;
	})()`)
	if err != nil {
		return false
	}
	loggedIn, ok := raw.(bool)
	return ok && loggedIn
}

func newLoginRequest(url string, screenshot []byte) *human.Request {
	data := LoginRequestData{URL: url}
	if len(screenshot) > 0 {
		data.ImageBase64 = base64.StdEncoding.EncodeToString(screenshot)
		data.MediaType = "image/png"
	}
	raw, _ := json.Marshal(data)
	return &human.Request{
		Kind:   human.KindQRCode,
		Prompt: loginPrompt,
		Data:   raw,
	}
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
