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

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	"github.com/darkerjoe/lionrpa/human"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func (w *PublishWorkflow) ensureLoggedIn(
	ctx context.Context,
	env rpaflow.Environment,
	page *platform.Page,
) (*human.Request, error) {
	return platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:           w.homeURL,
		LoginURL:          w.loginURL,
		LoginPathContains: w.loginPathContains,
		UITimeout:         w.uiTimeout,
		LoginWait:         w.loginWait,
		PollInterval:      w.pollInterval,
		CheckLogin:        w.loginCheck(),
	})
}

func (w *PublishWorkflow) isLoggedIn(ctx context.Context, page *platform.Page) bool {
	return w.loginCheck()(ctx, page)
}

func (w *PublishWorkflow) loginCheck() func(context.Context, *platform.Page) bool {
	return platform.VideoAssistantLoginCheck(platform.LoginMarkerOptions{
		ShadowHost:           w.shadowHost,
		ButtonSelector:       w.loginButtonSelector,
		ButtonText:           w.loginButtonText,
		PlatformPathContains: w.platformPathContains,
		LoginPathContains:    w.loginPathContains,
	})
}
