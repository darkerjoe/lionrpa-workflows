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

	"github.com/darkerjoe/lionrpa/human"
	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func (w *PublishWorkflow) ensureLoggedIn(
	ctx context.Context,
	env rpaflow.Environment,
	page *platform.Page,
) (*human.Request, error) {
	return platform.EnsureLoggedIn(ctx, env, page, platform.LoginOptions{
		HomeURL:      w.homeURL,
		LoginURL:     w.loginURL,
		UITimeout:    w.uiTimeout,
		LoginWait:    w.loginWait,
		PollInterval: w.pollInterval,
		CheckLogin:   platform.VideoAssistantLoggedIn,
	})
}

func (w *PublishWorkflow) isLoggedIn(ctx context.Context, page *platform.Page) bool {
	return platform.VideoAssistantLoggedIn(ctx, page)
}
