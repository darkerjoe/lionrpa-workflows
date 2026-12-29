// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/login
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

const loginPrompt = "请在可见的 Chrome 窗口中使用微信扫描二维码，完成登录后确认；如果使用 Headless 模式，请扫描提示中的登录页截图。"

type loginRequestData struct {
	URL         string `json:"url"`
	ImageBase64 string `json:"image_base64,omitempty"`
	MediaType   string `json:"media_type,omitempty"`
}

func (w *PublishWorkflow) ensureLoggedIn(
	ctx context.Context,
	env rpaflow.Environment,
	page *page,
) (*human.Request, error) {
	if err := page.navigate(ctx, w.homeURL); err != nil {
		return nil, err
	}
	if w.isLoggedIn(ctx, page) {
		return nil, nil
	}

	// Give the platform a short chance to redirect to the login page.
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		if w.isLoggedIn(ctx, page) {
			return true, nil
		}
		return strings.Contains(page.url(ctx), "/login"), nil
	}); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	if w.isLoggedIn(ctx, page) {
		return nil, nil
	}

	if err := page.navigate(ctx, w.loginURL); err != nil {
		return nil, err
	}
	screenshot, _ := page.screenshot(ctx)
	request := w.newLoginRequest(page.url(ctx), screenshot)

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

	err := w.waitFor(ctx, w.loginWait, func() (bool, error) {
		return w.isLoggedIn(ctx, page), nil
	})
	if err == nil {
		return nil, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if screenshot, shotErr := page.screenshot(ctx); shotErr == nil {
		request = w.newLoginRequest(page.url(ctx), screenshot)
	} else {
		request = w.newLoginRequest(page.url(ctx), nil)
	}
	return request, nil
}

func (w *PublishWorkflow) isLoggedIn(ctx context.Context, page *page) bool {
	current := page.url(ctx)
	if !strings.Contains(current, "/platform") || strings.Contains(current, "/login") {
		return false
	}
	raw, err := page.eval(ctx, `(() => {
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

func (w *PublishWorkflow) newLoginRequest(url string, screenshot []byte) *human.Request {
	data := loginRequestData{URL: url}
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
