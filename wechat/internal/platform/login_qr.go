// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/internal/platform/login_qr
// +----------------------------------------------------------------------
package platform

import (
	"context"
	"fmt"
	"time"
)

// PrepareLoginScreenshot moves a loaded WeChat QR login iframe into the
// viewport and hides the parent page's stale load-failure mask. The QR code is
// rendered inside an iframe and may be off-screen in the default viewport.
func PrepareLoginScreenshot(ctx context.Context, page *Page) error {
	if page == nil {
		return fmt.Errorf("platform: page is required")
	}
	// The WeChat QR is rendered in a cross-origin iframe after the outer page
	// has loaded. Give that iframe time to render before taking the screenshot.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
	}
	_, err := page.Eval(ctx, `(() => {
		const area = document.querySelector('.qrcode-area');
		if (!area) return false;
		const iframe = area.querySelector('iframe[src*="open.weixin.qq.com/connect/qrconnect"]') || area.querySelector('iframe');
		if (!iframe) return false;
		const mask = area.querySelector('.mask');
		if (mask) mask.style.display = 'none';
		const rect = area.getBoundingClientRect();
		document.body.style.transformOrigin = '0 0';
		document.body.style.transform = 'translate(' + (20 - rect.left) + 'px,' + (20 - rect.top) + 'px)';
		return true;
	})()`)
	return err
}
