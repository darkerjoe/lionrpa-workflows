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

	"github.com/darkerjoe/lionrpa-workflows/wechat/internal/platform"
)

func (w *PublishWorkflow) openCreatePage(ctx context.Context, page *platform.Page) error {
	if err := page.Navigate(ctx, w.homeURL); err != nil {
		return err
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		return w.isLoggedIn(ctx, page), nil
	}); err != nil {
		return err
	}

	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, w.buttonSelector, w.createButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表视频 button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		if !strings.Contains(page.URL(ctx), w.createPathContains) {
			return false, nil
		}
		raw, err := page.Eval(ctx, fmt.Sprintf(`(() => {
			const host = document.querySelector(%q);
			if (!host || !host.shadowRoot) return false;
			return !!host.shadowRoot.querySelector(%q);
		})()`, w.shadowHost, w.videoInput))
		if err != nil {
			return false, nil
		}
		ready, ok := raw.(bool)
		return ok && ready, nil
	})
}

func (w *PublishWorkflow) uploadVideo(ctx context.Context, page *platform.Page, video string) error {
	shadow := page.Shadow(w.shadowHost)
	if err := shadow.Upload(ctx, w.videoInput, []string{video}); err != nil {
		return err
	}
	return w.waitFor(ctx, w.uploadTimeout, func() (bool, error) {
		ready, err := visibleButtonReady(ctx, shadow, w.buttonSelector, w.publishButtonText)
		if err != nil {
			return false, nil
		}
		return ready, nil
	})
}

func (w *PublishWorkflow) uploadCover(ctx context.Context, page *platform.Page, cover string) error {
	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleText(ctx, shadow, w.textSelector, w.coverEditButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover edit control not found")
	}
	if err := w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
		if err != nil {
			return false, nil
		}
		return visible, nil
	}); err != nil {
		return err
	}
	if err := shadow.Upload(ctx, w.coverInput, []string{cover}); err != nil {
		return err
	}
	if err := sleepCtx(ctx, w.coverWait); err != nil {
		return err
	}
	clicked, err = clickVisibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("cover confirm button not found")
	}
	return w.waitFor(ctx, w.uiTimeout, func() (bool, error) {
		visible, err := visibleButton(ctx, shadow, w.buttonSelector, w.confirmButtonText)
		if err != nil {
			return false, nil
		}
		return !visible, nil
	})
}

func (w *PublishWorkflow) fillMetadata(
	ctx context.Context,
	page *platform.Page,
	title string,
	description string,
) error {
	shadow := page.Shadow(w.shadowHost)
	if err := shadow.Fill(ctx, w.titleInput, title); err != nil {
		return err
	}
	if err := shadow.Type(ctx, w.descriptionArea, description); err != nil {
		return err
	}

	titleRaw, err := shadow.Eval(ctx, fmt.Sprintf(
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
	descriptionRaw, err := shadow.Eval(ctx, fmt.Sprintf(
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

func (w *PublishWorkflow) publish(ctx context.Context, page *platform.Page) error {
	shadow := page.Shadow(w.shadowHost)
	clicked, err := clickVisibleButton(ctx, shadow, w.buttonSelector, w.publishButtonText)
	if err != nil {
		return err
	}
	if !clicked {
		return errors.New("发表 button not found")
	}
	return w.waitFor(ctx, w.publishTimeout, func() (bool, error) {
		return strings.Contains(page.URL(ctx), w.listPathContains), nil
	})
}

func clickVisibleButton(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll(%q)]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func clickVisibleText(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const candidates = [...this.querySelectorAll(%q)]
			.filter((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!candidates.length) return false;
		candidates[candidates.length - 1].click();
		return true;
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	clicked, ok := raw.(bool)
	return ok && clicked, nil
}

func visibleButton(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		return [...this.querySelectorAll(%q)]
			.some((el) => visible(el) && (el.innerText || '').trim() === %q);
	})()`, selector, text))
	if err != nil {
		return false, err
	}
	visible, ok := raw.(bool)
	return ok && visible, nil
}

func visibleButtonReady(ctx context.Context, shadow *platform.Region, selector, text string) (bool, error) {
	raw, err := shadow.Eval(ctx, fmt.Sprintf(`(() => {
		const visible = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length);
		const button = [...this.querySelectorAll(%q)]
			.find((el) => visible(el) && (el.innerText || '').trim() === %q);
		if (!button) return false;
		const cls = button.className && button.className.toString ? button.className.toString() : '';
		return !button.disabled && !cls.includes('disabled');
	})()`, selector, text))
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
