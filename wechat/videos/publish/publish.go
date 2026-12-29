// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/videos/publish/publish
// +----------------------------------------------------------------------
package publish

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (w *PublishWorkflow) openCreatePage(ctx context.Context, page *page) error {
	if err := page.navigate(ctx, w.homeURL); err != nil {
		return err
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		return w.isLoggedIn(ctx, page), nil
	}); err != nil {
		return err
	}

	shadow := page.shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, "发表视频")
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表视频 button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		if !strings.Contains(page.url(ctx), "/platform/post/create") {
			return false, nil
		}
		raw, err := page.eval(ctx, fmt.Sprintf(`(() => {
			const host = document.querySelector('wujie-app');
			if (!host || !host.shadowRoot) return false;
			return !!host.shadowRoot.querySelector(%q);
		})()`, w.videoInput))
		if err != nil {
			return false, nil
		}
		ready, ok := raw.(bool)
		return ok && ready, nil
	})
}

func (w *PublishWorkflow) uploadVideo(ctx context.Context, page *page, video string) error {
	shadow := page.shadow(w.shadowHost)
	if err := shadow.upload(ctx, w.videoInput, []string{video}); err != nil {
		return err
	}
	return w.waitFor(ctx, w.uploadTimeout, func() (bool, error) {
		ready, err := visibleButtonReady(ctx, shadow, "发表")
		if err != nil {
			return false, nil
		}
		return ready, nil
	})
}

func (w *PublishWorkflow) uploadCover(ctx context.Context, page *page, cover string) error {
	shadow := page.shadow(w.shadowHost)
	clicked, err := clickVisibleText(ctx, shadow, "编辑")
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover edit control not found")
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, "确认")
		if err != nil {
			return false, nil
		}
		return visible, nil
	}); err != nil {
		return err
	}
	if err := shadow.upload(ctx, w.coverInput, []string{cover}); err != nil {
		return err
	}
	if err := sleepCtx(ctx, w.coverWait); err != nil {
		return err
	}
	clicked, err = clickVisibleButton(ctx, shadow, "确认")
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover confirm button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, "确认")
		if err != nil {
			return false, nil
		}
		return !visible, nil
	})
}

func (w *PublishWorkflow) fillMetadata(
	ctx context.Context,
	page *page,
	title string,
	description string,
) error {
	shadow := page.shadow(w.shadowHost)
	if err := shadow.fill(ctx, w.titleInput, title); err != nil {
		return err
	}
	if err := shadow.typeText(ctx, w.descriptionArea, description); err != nil {
		return err
	}

	titleRaw, err := shadow.eval(ctx, fmt.Sprintf(
		`(() => { const el = this.querySelector(%q); return el ? el.value : ''; })()`,
		w.titleInput,
	))
	if err != nil {
		return err
	}
	titleNow, _ := titleRaw.(string)
	if titleNow != title {
		return errors.New("short title was not applied")
	}
	descriptionRaw, err := shadow.eval(ctx, fmt.Sprintf(
		`(() => { const el = this.querySelector(%q); return el ? el.innerText : ''; })()`,
		w.descriptionArea,
	))
	if err != nil {
		return err
	}
	descriptionNow, _ := descriptionRaw.(string)
	if strings.TrimSpace(descriptionNow) != strings.TrimSpace(description) {
		return errors.New("description was not applied")
	}
	return nil
}

func (w *PublishWorkflow) publish(ctx context.Context, page *page) error {
	shadow := page.shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, "发表")
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表 button not found")
	}
	return w.waitFor(ctx, w.publishTimeout, func() (bool, error) {
		return strings.Contains(page.url(ctx), "/platform/post/list"), nil
	})
}

func clickVisibleButton(ctx context.Context, shadow *region, text string) (bool, error) {
	raw, err := shadow.eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll('button, [role="button"]')]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func clickVisibleText(ctx context.Context, shadow *region, text string) (bool, error) {
	raw, err := shadow.eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll('*')]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func visibleButton(ctx context.Context, shadow *region, text string) (bool, error) {
	raw, err := shadow.eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...this.querySelectorAll('button, [role="button"]')]
			.some((el) => visible(el) && (el.innerText || '').trim() === %q);
	})()`, text))
	if err != nil {
		return false, err
	}
	visible, ok := raw.(bool)
	return ok && visible, nil
}

func visibleButtonReady(ctx context.Context, shadow *region, text string) (bool, error) {
	raw, err := shadow.eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...this.querySelectorAll('button, [role="button"]')]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!button) return false;
		const cls = button.className && button.className.toString ? button.className.toString() : '';
		return !button.disabled && !cls.includes('disabled');
	})()`, text))
	if err != nil {
		return false, err
	}
	ready, ok := raw.(bool)
	return ok && ready, nil
}

func sleepCtx(ctx context.Context, duration time.Duration) error {
	if duration <= 0 {
		return nil
	}
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
